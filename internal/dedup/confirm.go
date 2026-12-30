package dedup

import (
	"slices"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
)

// Confirm commits a secondary observation only to the revision it checked.
// Copy the slices first: published snapshots may still refer to their arrays.
func (s *Store) Confirm(parent domain.PublicAnnouncement, c domain.ScheduleCheck) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.byKey[key(parent)]
	if a == nil || a.ID != parent.ID || a.SourceID != parent.SourceID || a.ContentHash != parent.ContentHash ||
		!checkMatches(c, c.Date, c.Venue) || !validProof(c) {
		return false
	}
	for i, prev := range a.Checks {
		if prev.Date != c.Date || prev.Venue != c.Venue {
			continue
		}
		if prev.FetchedAt.After(c.FetchedAt) || prev.Start != nil && (c.DateOnly || c.NeedsReview && !prev.NeedsReview) {
			return false
		}
		stamp := func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.In(domain.Tokyo).Format("2006-01-02 15:04")
		}
		changed := !prev.CancelledAt.Equal(c.CancelledAt) || prev.Text != c.Text || prev.URL != c.URL || prev.OnlyAppearance != c.OnlyAppearance || prev.NeedsReview != c.NeedsReview || prev.DateOnly != c.DateOnly
		record := func(field string, old, newTime *time.Time) {
			if stamp(old) == stamp(newTime) {
				return
			}
			changed = true
			a.Edits = append(slices.Clone(a.Edits), domain.RevisionEdit{
				Key: eventKey(parser.Event{Date: c.Date, Venue: c.Venue}), Field: field, Old: stamp(old), New: stamp(newTime), At: c.FetchedAt,
			})
		}
		// A first published clock is already logged by applyTimes.
		if !prev.DateOnly {
			record("open", prev.Open, c.Open)
			record("start", prev.Start, c.Start)
		}
		a.Checks = slices.Clone(a.Checks)
		a.Checks[i] = c
		return changed
	}
	a.Checks = append(slices.Clone(a.Checks), c)
	return true
}

func validProof(c domain.ScheduleCheck) bool {
	if !c.CancelledAt.IsZero() {
		return c.Venue == "" && c.Start == nil && c.Open == nil && !c.DateOnly && !c.OnlyAppearance && c.Date.Year > 0 && domain.DateOf(c.Date.Time(domain.Tokyo), domain.Tokyo) == c.Date
	}
	if c.DateOnly {
		return !c.OnlyAppearance && c.Open == nil && c.Start == nil && c.Date.Year > 0 &&
			domain.DateOf(c.Date.Time(domain.Tokyo), domain.Tokyo) == c.Date
	}
	return c.Start != nil && domain.DateOf(*c.Start, c.Start.Location()) == c.Date &&
		(c.Open == nil || !c.Open.After(*c.Start))
}

// RecordLookup stores one result per source revision. The caller has
// checked any retained link against the current official accounts.
func (s *Store) RecordLookup(parent domain.PublicAnnouncement, result domain.SocialLookup) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.byKey[key(parent)]
	if a == nil || a.ID != parent.ID || a.SourceID != parent.SourceID || a.ContentHash != parent.ContentHash || result.CheckedAt.IsZero() || result.Query == "" {
		return false
	}
	prev := a.Social
	if prev != nil && prev.CheckedAt.After(result.CheckedAt) {
		return false
	}
	a.Social = &result
	if prev == nil {
		return result.Post != ""
	}
	return prev.Post != result.Post || prev.Target != result.Target
}
