// Package dedup keeps each announcement once and folds the announcements
// that describe the same show or ticket round into one record.
package dedup

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

// Outcome is what storing an announcement did.
type Outcome int

const (
	Unchanged Outcome = iota
	New
	Updated
	Unreadable
)

// Store holds announcements keyed by their normalized URL.
type Store struct {
	mu    sync.Mutex
	byKey map[string]*domain.PublicAnnouncement
}

// NewStore returns an empty store.
func NewStore() *Store { return &Store{byKey: map[string]*domain.PublicAnnouncement{}} }

func key(a domain.PublicAnnouncement) string {
	if a.URL != "" {
		// One page can hold several announcements (a list page whose items
		// are inline): the anchor is what tells them apart, so it belongs
		// to the identity the way a fragment belongs to a page.
		if a.Anchor != "" {
			return normalize.URL(a.URL) + "#" + a.Anchor
		}
		return normalize.URL(a.URL)
	}
	return a.SourceID + ":" + a.ID
}

// Put stores a, reporting whether it is new, changed or the same as the
// stored copy. A title-only copy never replaces a stored body.
func (s *Store) Put(a domain.PublicAnnouncement) Outcome {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(a)
	if a.ID == "" {
		a.ID = normalize.ID("n-", k)
	}
	if a.ContentHash == "" {
		a.ContentHash = normalize.Hash(a.Title + "\n" + a.RawText)
	}
	old, ok := s.byKey[k]
	if !ok {
		if a.Revision == 0 { // a copy restored from the cache keeps its revision
			a.Revision = 1
		}
		s.byKey[k] = &a
		return New
	}
	if a.ContentHash == old.ContentHash || (a.MetadataOnly && !old.MetadataOnly) {
		if a.FetchedAt.After(old.FetchedAt) {
			old.FetchedAt = a.FetchedAt
		}
		// Both official layers can link the same tour feature. The live
		// source owns identical schedule content regardless of arrival order.
		// Do not replace its evidence, ID or increment the content revision.
		if old.ContentHash == a.ContentHash && !a.MetadataOnly && !old.MetadataOnly && a.Schedule && old.Schedule &&
			strings.HasPrefix(a.SourceID, "official-") && old.SourceID == a.SourceID+"-news" &&
			len(a.ArtistHints) == 1 && slices.Equal(a.ArtistHints, old.ArtistHints) {
			old.SourceID = a.SourceID
			return Updated
		}
		return Unchanged
	}
	a.ID = old.ID
	a.Revision = old.Revision + 1
	// Even a caller revising a copy of the old announcement must
	// re-validate supplemental evidence against the replacement text.
	a.Checks = nil
	a.Social = nil
	if a.PublishedAt.IsZero() {
		a.PublishedAt = old.PublishedAt
	}
	edits, valid := revisionEdits(*old, a)
	if !valid {
		return Unreadable
	}
	a.Edits = edits
	s.byKey[k] = &a
	return Updated
}

// Has reports whether the full text of url is stored.
func (s *Store) Has(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.byKey[normalize.URL(url)]
	return ok && !a.MetadataOnly
}

// All returns the announcements oldest first.
func (s *Store) All() []domain.PublicAnnouncement {
	s.mu.Lock()
	out := make([]domain.PublicAnnouncement, 0, len(s.byKey))
	for _, a := range s.byKey {
		out = append(out, *a)
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if !out[i].PublishedAt.Equal(out[j].PublishedAt) {
			return out[i].PublishedAt.Before(out[j].PublishedAt)
		}
		if out[i].URL != out[j].URL {
			return out[i].URL < out[j].URL
		}
		return out[i].Anchor < out[j].Anchor
	})
	return out
}

// Count returns how many announcements each source has.
func (s *Store) Count() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int{}
	for _, a := range s.byKey {
		out[a.SourceID]++
	}
	return out
}

// DeleteSource removes every announcement belonging to sourceID and returns
// how many were dropped.
func (s *Store) DeleteSource(sourceID string) int {
	return s.PruneSources(func(id string) bool { return id != sourceID })
}

// PruneSources removes every announcement whose SourceID is rejected by keep
// and returns how many were dropped.
func (s *Store) PruneSources(keep func(sourceID string) bool) int {
	if keep == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dropped := 0
	for k, a := range s.byKey {
		if !keep(a.SourceID) {
			delete(s.byKey, k)
			dropped++
		}
	}
	return dropped
}

func published(a domain.PublicAnnouncement) time.Time {
	if !a.PublishedAt.IsZero() {
		return a.PublishedAt
	}
	return a.FetchedAt
}
