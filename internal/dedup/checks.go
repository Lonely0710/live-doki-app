package dedup

import (
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/parser"
)

// A check belongs to one revision of the artist's announcement. Store.Put
// retains it on an unchanged response and drops it on a new revision.
// Never apply a check to another show, even on the same tour.
func checkMatches(c domain.ScheduleCheck, date domain.Date, venue string) bool {
	return c.URL != "" && c.Text != "" && !c.FetchedAt.IsZero() && c.Date == date && (c.Venue != "" || !c.CancelledAt.IsZero()) && c.Venue == venue
}

func confirmedAppearance(checks []domain.ScheduleCheck, events []parser.Event) *domain.ScheduleCheck {
	var match *domain.ScheduleCheck
	for i, c := range checks {
		if !c.OnlyAppearance || c.DateOnly {
			continue
		}
		for _, pe := range events {
			if !checkMatches(c, pe.Date, pe.Venue) {
				continue
			}
			if match != nil && match.Date != c.Date {
				return nil
			}
			match = &checks[i]
		}
	}
	if match != nil {
		for _, other := range checks {
			if other.Date != match.Date && other.Venue == match.Venue && other.Start != nil && validProof(other) {
				return nil
			}
		}
	}
	return match
}

// Merge on the announced local date first. Otherwise North American
// and European confirmations can create a second show on the next day.
func (b *builder) applyChecks(anns []domain.PublicAnnouncement) []domain.PublicAnnouncement {
	type candidate struct {
		proof  domain.ScheduleCheck
		source domain.PublicAnnouncement
	}
	grouped := make(map[*domain.PublicEvent][]candidate)
	for _, a := range anns {
		for _, c := range a.Checks {
			if !checkMatches(c, c.Date, c.Venue) || !validProof(c) && !(c.OnlyAppearance && c.Start == nil && !c.DateOnly) {
				continue
			}
			var match *domain.PublicEvent
			for _, e := range b.eventsByDate[c.Date] {
				if !contains(e.AnnouncementIDs, a.ID) || !(venueMatch(e.VenueName, c.Venue) || !c.CancelledAt.IsZero() && e.VenueName == "") {
					continue
				}
				if match != nil {
					match = nil
					break
				}
				match = e
			}
			if match == nil || match.Status == domain.StatusPostponed || match.Status == domain.StatusCancelled {
				continue
			}
			// A second announcement can split a previously untimed slot into
			// matinee and evening shows. The original date is now ambiguous.
			ambiguous := false
			for _, other := range b.eventsByDate[c.Date] {
				if other != match && overlap(other.ArtistIDs, match.ArtistIDs) && (!c.CancelledAt.IsZero() || venueMatch(other.VenueName, c.Venue)) {
					ambiguous = true
					break
				}
			}
			if ambiguous {
				continue
			}
			ev := domain.PublicAnnouncement{
				ID: normalize.ID("n-", a.ID, normalize.URL(c.URL), c.Date.String(), venueKey(c.Venue)), SourceID: a.SourceID, URL: c.URL, Title: a.Title,
				FetchedAt: c.FetchedAt, RawText: c.Text, ArtistHints: a.ArtistHints,
			}
			if !c.CancelledAt.IsZero() {
				ev.ID = normalize.ID("n-", normalize.URL(c.URL))
				ev.PublishedAt = c.CancelledAt
				ev.Title, _, _ = strings.Cut(c.Text, "\n")
			}
			grouped[match] = append(grouped[match], candidate{c, ev})
		}
	}
	// Resolve all sources before mutating dates. Competing clocks of
	// equal authority are a review item, never a first-response race.
	var evidence []domain.PublicAnnouncement
	// The same notice can cover multiple shows or already be in NEWS.
	cancellations := map[string]string{}
	for _, a := range anns {
		if a.Anchor == "" {
			cancellations[normalize.URL(a.URL)] = a.ID
		}
	}
	for _, e := range b.events {
		list := grouped[e]
		for _, item := range list {
			if item.proof.CancelledAt.IsZero() {
				continue
			}
			ev := item.source
			if id := cancellations[normalize.URL(ev.URL)]; id != "" {
				ev.ID = id
			} else {
				evidence = append(evidence, ev)
				cancellations[normalize.URL(ev.URL)] = ev.ID
			}
			e.AnnouncementIDs = appendUnique(e.AnnouncementIDs, ev.ID)
			e.Changes = append(e.Changes, change(b.msgs().ChangeFieldStatus(), e.Status.Label(b.opt.Locale), domain.StatusCancelled.Label(b.opt.Locale), ev, ev.PublishedAt))
			e.Status = domain.StatusCancelled
			removeNote(e, b.msgs().NoteNoVenue())
			if ev.FetchedAt.After(e.UpdatedAt) {
				e.UpdatedAt = ev.FetchedAt
			}
			break
		}
		if e.Status == domain.StatusCancelled {
			continue
		}
		var best *candidate
		conflict := false
		for i := range list {
			c := &list[i]
			if c.proof.Start == nil || e.StartAt != nil {
				continue
			}
			if best == nil || best.proof.NeedsReview && !c.proof.NeedsReview {
				best, conflict = c, false
				continue
			}
			x, y := best.proof, c.proof
			if x.NeedsReview != y.NeedsReview {
				continue
			}
			if !x.Start.Equal(*y.Start) || x.Open != nil && y.Open != nil && !x.Open.Equal(*y.Open) {
				conflict = true
			} else if x.Open == nil && y.Open != nil {
				best = c
			}
		}
		seen := map[string]bool{}
		for i := range list {
			c, ev := list[i].proof, list[i].source
			if !c.OnlyAppearance && !c.DateOnly {
				if best == nil || c.NeedsReview != best.proof.NeedsReview || !conflict && &list[i] != best {
					continue
				}
			}
			if conflict || c.NeedsReview {
				addNote(e, b.msgs().CalendarNeedsReview()+" ("+ev.URL+")")
			}
			if !conflict && &list[i] == best && !b.applyTimes(e, c, ev) && !c.OnlyAppearance {
				continue
			}
			if !conflict && &list[i] == best && !c.NeedsReview && c.Date == e.StartDate && e.StartAt != nil && e.VenueName != "" {
				b.confirmedSlots[e] = e.StartAt
			}
			if key := normalize.URL(ev.URL); !seen[key] {
				seen[key] = true
				e.AnnouncementIDs = appendUnique(e.AnnouncementIDs, ev.ID)
				evidence = append(evidence, ev)
			}
		}
	}
	return evidence
}

func (b *builder) applyTimes(e *domain.PublicEvent, c domain.ScheduleCheck, ev domain.PublicAnnouncement) bool {
	if e.StartAt != nil || (c.Start == nil && c.Open == nil) {
		return false
	}
	day := c.Date
	if c.Start != nil {
		if domain.DateOf(*c.Start, c.Start.Location()) != c.Date {
			return false
		}
		day = domain.DateOf(*c.Start, domain.Tokyo)
	}
	if e.OpenAt != nil && c.Start != nil {
		local := c.Start.In(domain.Tokyo)
		if day != c.Date || e.OpenAt.Minutes() > local.Hour()*60+local.Minute() {
			return false
		}
	}
	if c.Open != nil && (domain.DateOf(*c.Open, domain.Tokyo) != day || c.Start != nil && c.Start.Before(*c.Open)) {
		return false
	}
	set := func(field string, clock **domain.Clock, t *time.Time) {
		if t == nil || *clock != nil {
			return
		}
		local := t.In(domain.Tokyo)
		*clock = &domain.Clock{Hour: local.Hour(), Minute: local.Minute()}
		e.Changes = append(e.Changes, change(field, b.msgs().CommonTba(), (*clock).String(), ev, c.FetchedAt))
	}
	if day != c.Date {
		e.Changes = append(e.Changes, change(b.msgs().ChangeFieldStartTime(), c.Date.String(), day.String(), ev, c.FetchedAt))
	}
	e.StartDate = day
	set(b.msgs().ChangeFieldOpenTime(), &e.OpenAt, c.Open)
	set(b.msgs().ChangeFieldStartTime(), &e.StartAt, c.Start)
	if c.FetchedAt.After(e.UpdatedAt) {
		e.UpdatedAt = c.FetchedAt
	}
	return true
}
