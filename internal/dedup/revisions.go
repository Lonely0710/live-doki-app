package dedup

import (
	"slices"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/parser"
)

// The merge already compares different announcements. An in-place edit
// has just one URL, so retain the field changes before replacing its text.
// Never import obsolete shows or ticket rounds into the current calendar.
func revisionEdits(old, current domain.PublicAnnouncement) ([]domain.RevisionEdit, bool) {
	edits := slices.Clone(old.Edits)
	if old.MetadataOnly || current.MetadataOnly || old.SourceID != current.SourceID {
		return edits, true
	}
	parse := func(a domain.PublicAnnouncement) parser.Result {
		return parser.Parse(parser.Input{Title: a.Title, Text: a.RawText, Published: published(a), ArtistHints: a.ArtistHints, Schedule: a.Schedule})
	}
	before, after := parse(old), parse(current)
	// A maintenance screen or a changed template can still be HTTP 200.
	// Do not silently erase every event and ticket from a known article.
	if len(before.Events)+len(before.Rounds) > 0 && len(after.Events)+len(after.Rounds) == 0 {
		return nil, false
	}
	record := func(key, field, from, to string) {
		if from != to {
			edits = append(edits, domain.RevisionEdit{Key: key, Field: field, Old: from, New: to, At: current.FetchedAt})
		}
	}
	clock := func(v *domain.Clock) string {
		if v == nil {
			return ""
		}
		return v.String()
	}
	moment := func(v *domain.Moment) string {
		if v == nil {
			return ""
		}
		return v.String()
	}
	for k, pair := range revisionPairs(before.Events, after.Events, eventKey) {
		a, b := pair[0], pair[1]
		record(k, "open", clock(a.OpenAt), clock(b.OpenAt))
		record(k, "start", clock(a.StartAt), clock(b.StartAt))
		record(k, "status", string(a.Status), string(b.Status))
		record(k, "url", a.TicketURL, b.TicketURL)
	}
	for k, pair := range revisionPairs(before.Rounds, after.Rounds, ticketKey) {
		a, b := pair[0], pair[1]
		record(k, "opens", moment(a.OpensAt), moment(b.OpensAt))
		record(k, "closes", moment(a.ClosesAt), moment(b.ClosesAt))
		record(k, "result", moment(a.ResultAt), moment(b.ResultAt))
		record(k, "url", a.URL, b.URL)
	}
	return edits, true
}

func eventKey(e parser.Event) string {
	return normalize.ID("show-", e.Date.String(), normalize.Key(e.Venue))
}
func ticketKey(r parser.Round) string {
	return normalize.ID("round-", string(r.Type), normalize.Key(r.Name))
}

// Only compare unambiguous one-to-one matches within a page.
func revisionPairs[T any](before, after []T, key func(T) string) map[string][2]T {
	unique := func(items []T) map[string]T {
		seen := map[string]bool{}
		out := map[string]T{}
		for _, v := range items {
			k := key(v)
			if seen[k] {
				delete(out, k)
				continue
			}
			seen[k] = true
			out[k] = v
		}
		return out
	}
	previous := unique(before)
	pairs := map[string][2]T{}
	for k, v := range unique(after) {
		if old, ok := previous[k]; ok {
			pairs[k] = [2]T{old, v}
		}
	}
	return pairs
}

func (b *builder) edits(a domain.PublicAnnouncement, key string) []domain.Change {
	msg := b.msgs()
	var out []domain.Change
	for _, edit := range a.Edits {
		if edit.Key != key {
			continue
		}
		var field string
		old, newValue := edit.Old, edit.New
		switch edit.Field {
		case "open":
			field = msg.ChangeFieldOpenTime()
		case "start":
			field = msg.ChangeFieldStartTime()
		case "status":
			field = msg.ChangeFieldStatus()
			old = domain.Status(old).Label(b.opt.Locale)
			newValue = domain.Status(newValue).Label(b.opt.Locale)
		case "opens":
			field = msg.EntryKindLotteryOpen()
		case "closes":
			field = msg.EntryKindLotteryClose()
		case "result":
			field = msg.LegendResult()
		case "url":
			field = msg.ChangeFieldTicketUrl()
		default:
			continue
		}
		if old == "" {
			old = msg.CommonTba()
		}
		if newValue == "" {
			newValue = msg.CommonTba()
		}
		out = append(out, change(field, old, newValue, a, edit.At))
	}
	return out
}
