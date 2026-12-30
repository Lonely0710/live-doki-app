package dedup

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/parser"
)

// A tour-wide, clockless listing may be published after both shows have
// been announced. Attach it to both known performances rather than creating
// a third placeholder or changing a particular performance's status.
func (b *builder) sharedListing(a domain.PublicAnnouncement, pe parser.Event, artists []string) []string {
	if pe.StartAt != nil || pe.OpenAt != nil || pe.Venue == "" || pe.Status != "" || !a.Schedule {
		return nil
	}
	var ids []string
	for _, e := range b.eventsByDate[pe.Date] {
		if e.StartAt == nil || !overlap(artists, e.ArtistIDs) || !venueMatch(pe.Venue, e.VenueName) || pe.Prefecture != "" && e.Prefecture != "" && pe.Prefecture != e.Prefecture {
			continue
		}
		title := pe.Tour
		if title == "" {
			title = a.Title
		}
		if normalize.Key(title) == "" || normalize.Key(title) != normalize.Key(e.Title) {
			continue
		}
		ids = append(ids, e.ID)
	}
	if len(ids) < 2 {
		return nil
	}
	for _, id := range ids {
		e := b.eventsByID[id]
		e.AnnouncementIDs = appendUnique(e.AnnouncementIDs, a.ID)
		e.SourceIDs = appendUnique(e.SourceIDs, a.SourceID)
	}
	return ids
}

func (b *builder) mergeEvent(a domain.PublicAnnouncement, when time.Time, pe parser.Event, artistIDs, annNotes []string, multi bool) *domain.PublicEvent {
	var same, unsure, exact []*domain.PublicEvent
	for _, e := range b.eventsByDate[pe.Date] {
		if !overlap(e.ArtistIDs, artistIDs) {
			continue
		}
		differentTime := e.StartAt != nil && pe.StartAt != nil && *e.StartAt != *pe.StartAt
		if e.Prefecture != "" && pe.Prefecture != "" && e.Prefecture != pe.Prefecture {
			continue
		}
		if differentTime && (multi || contains(e.AnnouncementIDs, a.ID) || (pe.Tour != "" && e.Tour != "" && !tourMatch(pe.Tour, e.Tour))) {
			continue
		}
		switch {
		case venueMatch(e.VenueName, pe.Venue):
			same = append(same, e)
			if pe.StartAt != nil && e.StartAt != nil && !differentTime {
				exact = append(exact, e)
			}
		case differentTime:
			continue
		case e.VenueName == "" || pe.Venue == "":
			unsure = append(unsure, e)

		default:
			// Another venue, times unknown: a moved venue, a typo or a
			// second show. Kept apart and flagged for review.
			unsure = append(unsure, e)
		}
	}
	var e *domain.PublicEvent
	switch {
	case len(exact) == 1:
		e = exact[0]
	case len(same) == 1:
		e = same[0]
	case len(same) > 1:
		unsure = append(unsure, same...)
	case len(unsure) == 1 && (unsure[0].VenueName == "" || pe.Venue == ""):
		e = unsure[0]
		addNote(e, b.msgs().NoteVenueIncomplete())
	}
	if e == nil {
		e = b.newEvent(a, when, pe, artistIDs)
		for _, o := range unsure {
			addNote(e, b.msgs().NotePossibleSame(o.Title, o.VenueName))
			addNote(o, b.msgs().NotePossibleSame(e.Title, e.VenueName))
		}
	} else {
		b.update(e, a, when, pe)
	}
	for _, id := range artistIDs {
		e.ArtistIDs = appendUnique(e.ArtistIDs, id)
	}
	for _, n := range append(append([]string(nil), annNotes...), pe.Notes...) {
		if n == b.msgs().NoteNoVenue() && e.VenueName != "" {
			continue
		}
		addNote(e, n)
	}
	for _, n := range pe.Info {
		e.Notes = appendUnique(e.Notes, n)
	}
	e.AnnouncementIDs = appendUnique(e.AnnouncementIDs, a.ID)
	e.SourceIDs = appendUnique(e.SourceIDs, a.SourceID)
	return e
}

func (b *builder) newEvent(a domain.PublicAnnouncement, when time.Time, pe parser.Event, artistIDs []string) *domain.PublicEvent {
	title := pe.Tour
	if title == "" {
		title = strings.TrimSpace(a.Title)
	}
	e := &domain.PublicEvent{
		ID:         normalize.ID("e-", pe.Date.String(), strings.Join(artistIDs, ","), normalize.Key(pe.Venue), a.ID),
		Title:      title,
		Tour:       pe.Tour,
		Type:       pe.Type,
		Status:     domain.StatusAnnounced,
		Timezone:   domain.TokyoName,
		StartDate:  pe.Date,
		OpenAt:     pe.OpenAt,
		StartAt:    pe.StartAt,
		VenueName:  pe.Venue,
		Prefecture: pe.Prefecture,
		TicketURL:  pe.TicketURL,
		FirstSeen:  when,
		UpdatedAt:  when,
	}
	if pe.Status != "" {
		e.Status = pe.Status
	}
	if b.eventsByID[e.ID] != nil {
		start := ""
		if pe.StartAt != nil {
			start = pe.StartAt.String()
		}
		e.ID = normalize.ID("e-", e.ID, start, pe.Prefecture, pe.Tour)
	}
	b.setVenue(e)
	b.events = append(b.events, e)
	b.eventsByDate[e.StartDate] = append(b.eventsByDate[e.StartDate], e)
	b.eventsByID[e.ID] = e
	return e
}

func (b *builder) setVenue(e *domain.PublicEvent) {
	if e.VenueName == "" {
		return
	}
	k := venueKey(e.VenueName)
	if v := b.venues[k]; v != nil {
		e.VenueID = v.ID
		if v.Prefecture == "" {
			v.Prefecture = e.Prefecture
		}
		return
	}
	v := &domain.Venue{ID: normalize.ID("v-", k), Name: e.VenueName, Prefecture: e.Prefecture}
	b.venues[k] = v
	e.VenueID = v.ID
}

func change(field, old, new string, a domain.PublicAnnouncement, when time.Time) domain.Change {
	return domain.Change{Field: field, Old: old, New: new, At: when, Source: a.URL}
}

func (b *builder) clockText(c *domain.Clock) string {
	if c == nil {
		return b.msgs().CommonTba()
	}
	return c.String()
}

func (b *builder) update(e *domain.PublicEvent, a domain.PublicAnnouncement, when time.Time, pe parser.Event) {
	setClock := func(field string, cur **domain.Clock, v *domain.Clock) {
		if v == nil || (*cur != nil && **cur == *v) {
			return
		}
		if *cur != nil {
			first, second := (*cur).String(), v.String()
			addNote(e, b.msgs().NoteClockConflict(field, min(first, second)+" / "+max(first, second)))
		}
		e.Changes = append(e.Changes, change(field, b.clockText(*cur), v.String(), a, when))
		*cur = v
	}
	setClock(b.msgs().ChangeFieldOpenTime(), &e.OpenAt, pe.OpenAt)
	setClock(b.msgs().ChangeFieldStartTime(), &e.StartAt, pe.StartAt)
	if e.VenueName == "" && pe.Venue != "" {
		e.Changes = append(e.Changes, change(b.msgs().FieldVenue(), b.msgs().CommonTba(), pe.Venue, a, when))
		e.VenueName, e.Prefecture = pe.Venue, pe.Prefecture
		b.setVenue(e)
		removeNote(e, b.msgs().NoteNoVenue())
	}
	if e.TicketURL == "" && pe.TicketURL != "" {
		e.TicketURL = pe.TicketURL
	}
	if e.Prefecture == "" && pe.Prefecture != "" {
		e.Prefecture = pe.Prefecture
	}
	if e.Tour == "" && pe.Tour != "" {
		e.Tour = pe.Tour
		e.Title = pe.Tour
	}
	if pe.Status != "" && pe.Status != e.Status {
		e.Changes = append(e.Changes, change(b.msgs().ChangeFieldStatus(), e.Status.Label(b.opt.Locale), pe.Status.Label(b.opt.Locale), a, when))
		e.Status = pe.Status
	}
	if when.After(e.UpdatedAt) {
		e.UpdatedAt = when
	}
}

var roundModeSuffixRe = regexp.MustCompile(`\s*[(（]\s*(?:抽選受付|抽選制|抽選|先着受付|先着順|先着)\s*[)）]\s*$`) // i18n:ignore Japanese announcement pattern

func roundKey(artistIDs []string, tour string, r parser.Round) string {
	ids := append([]string(nil), artistIDs...)
	sort.Strings(ids)
	name := roundName(r.Name)
	return strings.Join(ids, ",") + "|" + normalize.Key(tour) + "|" + string(r.Type) + "|" + normalize.Key(name)
}

func momentKey(m *domain.Moment) string {
	if m == nil {
		return ""
	}
	return m.String()
}

func (b *builder) momentText(m *domain.Moment) string {
	if m == nil {
		return b.msgs().CommonTba()
	}
	return m.String()
}

func roundName(name string) string {
	name = roundModeSuffixRe.ReplaceAllString(strings.TrimSpace(name), "")
	return strings.ReplaceAll(name, "オフィシャルHP先行", "オフィシャル先行") // i18n:ignore Japanese source text
}

// Repeated names may refer to several non-overlapping sales on one
// tour. Keep an overlapping deadline extension on the original round.
func separateSales(r *domain.PublicTicketRound, p parser.Round) bool {
	if r.OpensAt == nil || p.OpensAt == nil {
		return false
	}
	if r.ClosesAt != nil && r.ClosesAt.Date.Before(p.OpensAt.Date) {
		return true
	}
	if p.ClosesAt != nil && p.ClosesAt.Date.Before(r.OpensAt.Date) {
		return true
	}
	return r.ClosesAt == nil && p.ClosesAt == nil && r.OpensAt.Date != p.OpensAt.Date
}

func (b *builder) findRound(k, tour string, ids []string, p parser.Round, touched []string) *domain.PublicTicketRound {
	for _, r := range b.roundBy[k] {
		if !separateSales(r, p) && (tour != "" || overlap(touched, r.EventIDs) || (p.OpensAt != nil && r.OpensAt != nil && r.OpensAt.Equal(*p.OpensAt))) {
			return r
		}
	}
	// A news headline can omit the artist from the tour name. Require
	// identical windows and actual shared shows for this narrower fallback.
	for _, r := range b.rounds {
		if r.Type != p.Type || !overlap(ids, r.ArtistIDs) || !overlap(touched, r.EventIDs) || !tourMatch(tour, r.Tour) {
			continue
		}
		if p.OpensAt == nil || r.OpensAt == nil || !p.OpensAt.Equal(*r.OpensAt) {
			continue
		}
		if b.sameStopSale(r, p, touched) || normalize.Key(roundName(p.Name)) == normalize.Key(roundName(r.Name)) && !separateSales(r, p) {
			return r
		}
	}
	return nil
}

func (b *builder) mergeRound(a domain.PublicAnnouncement, when time.Time, pr parser.Round, tour string, artistIDs, annNotes, touched []string) *domain.PublicTicketRound {
	k := roundKey(artistIDs, tour, pr)
	r := b.findRound(k, tour, artistIDs, pr, touched)
	if r == nil {
		id := normalize.ID("r-", k)
		if len(b.roundBy[k]) > 0 {
			id = normalize.ID("r-", k, a.ID, momentKey(pr.OpensAt), momentKey(pr.ClosesAt))
		}
		r = &domain.PublicTicketRound{
			ID:          id,
			Name:        pr.Name,
			Type:        pr.Type,
			Lottery:     pr.Lottery,
			ArtistIDs:   artistIDs,
			Tour:        tour,
			OpensAt:     pr.OpensAt,
			ClosesAt:    pr.ClosesAt,
			ResultAt:    pr.ResultAt,
			PurchaseURL: pr.URL,
			SourceURL:   a.URL,
		}
		b.roundBy[k] = append(b.roundBy[k], r)
		b.rounds = append(b.rounds, r)
	} else {
		if b.sameStopSale(r, pr, touched) && len(touched) < len(r.EventIDs) {
			r.Name = pr.Name
			r.EventIDs = nil
		}
		set := func(field string, cur **domain.Moment, v *domain.Moment) {
			if v == nil || (*cur != nil && (*cur).Equal(*v)) {
				return
			}
			r.Changes = append(r.Changes, change(field, b.momentText(*cur), v.String(), a, when))
			*cur = v
		}
		set(b.msgs().EntryKindLotteryOpen(), &r.OpensAt, pr.OpensAt)
		set(b.msgs().EntryKindLotteryClose(), &r.ClosesAt, pr.ClosesAt)
		set(b.msgs().LegendResult(), &r.ResultAt, pr.ResultAt)
		if pr.URL != "" && pr.URL != r.PurchaseURL {
			if r.PurchaseURL != "" {
				r.Changes = append(r.Changes, change(b.msgs().ChangeFieldTicketUrl(), r.PurchaseURL, pr.URL, a, when))
			}
			r.PurchaseURL = pr.URL
		}
		r.SourceURL = a.URL
	}
	for _, n := range append(append([]string(nil), annNotes...), pr.Notes...) {
		if !contains(r.ReviewNotes, n) {
			r.ReviewNotes = append(r.ReviewNotes, n)
			r.NeedsReview = true
		}
	}
	r.AnnouncementIDs = appendUnique(r.AnnouncementIDs, a.ID)
	r.SourceIDs = appendUnique(r.SourceIDs, a.SourceID)
	return r
}

// A second announcement may spell out the stop for a presale whose
// first notice just gave the name. Require the exact same sales window,
// a strict subset of shows, and a location explicitly in that subset.
func (b *builder) sameStopSale(r *domain.PublicTicketRound, p parser.Round, scope []string) bool {
	if len(r.EventIDs) == len(scope) || p.ClosesAt == nil || r.ClosesAt == nil || !p.ClosesAt.Equal(*r.ClosesAt) {
		return false
	}
	broad, narrow, base, specific := r.EventIDs, scope, r.Name, p.Name
	if len(broad) < len(narrow) {
		broad, narrow, base, specific = narrow, broad, specific, base
	}
	if len(narrow) == 0 {
		return false
	}
	for _, id := range narrow {
		e := b.eventsByID[id]
		if !contains(broad, id) || e.Prefecture == "" || normalize.Key(roundName(specific)) != normalize.Key(roundName(base)+e.Prefecture+"公演") { // i18n:ignore Japanese source text
			return false
		}
	}
	return true
}
