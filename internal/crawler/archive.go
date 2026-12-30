package crawler

import (
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
)

// ArchivedSchedule keeps deep archive pages from being imported as new
// shows. Keep the entire current calendar year and at least six months.
// Never decide by the age of the post or the tour title alone.
func ArchivedSchedule(a domain.PublicAnnouncement, now time.Time) bool {
	if !strings.HasPrefix(a.SourceID, "official-") || !a.Schedule || a.MetadataOnly || len(a.Edits) > 0 || len(a.Checks) > 0 || now.IsZero() {
		return false
	}
	ref := a.PublishedAt
	if ref.IsZero() {
		ref = a.FetchedAt
	}
	if ref.IsZero() {
		return false
	}
	today := domain.DateOf(now, domain.Tokyo)
	old := func(d domain.Date) bool { return d.Year > 0 && d.Year < today.Year && d.Before(today.AddMonths(-6)) }
	result := parser.Parse(parser.Input{Title: a.Title, Text: a.RawText, Published: ref, ArtistHints: a.ArtistHints, Schedule: true})
	if len(result.Events) == 0 || result.Status == domain.StatusCancelled || result.Status == domain.StatusPostponed {
		return false
	}
	for _, e := range result.Events {
		if !old(e.Date) || e.Status == domain.StatusCancelled || e.Status == domain.StatusPostponed {
			return false
		}
	}
	for _, r := range result.Rounds {
		if r.OpensAt == nil && r.ClosesAt == nil && r.ResultAt == nil {
			return false
		}
		for _, m := range []*domain.Moment{r.OpensAt, r.ClosesAt, r.ResultAt} {
			if m != nil && !old(m.Date) {
				return false
			}
		}
	}
	return true
}
