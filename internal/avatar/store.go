// Package avatar finds each artist's picture and takes their theme color
// from a representative group of related hues in the image.
//
// Pictures are looked up by name in Deezer's public artist search API (no
// key needed) unless the configuration gives one. The search is an API call,
// not page crawling: it goes through its own rate-limited Getter (Lookup),
// while the pictures themselves are downloaded through the polite crawler
// Getter (robots.txt, one request per host at a time). The pictures are
// kept in memory; the app may save them in internal/cache's JSON snapshot.
package avatar

import (
	"context"
	"image"
	"image/color"
	"sync"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

// CurrentColorVersion identifies the persisted color-extraction format.
// Bump it when extractHues changes so restored caches recompute once.
const CurrentColorVersion = 1

// revalidateTTL skips revalidating recently fetched avatars at startup;
// upstream CDNs typically serve them with multi-week Cache-Control headers.
const revalidateTTL = 7 * 24 * time.Hour

// Avatar source identifiers stored in Avatar.Source and persisted in cache.
const (
	SourceConfig = "config"
	SourceDeezer = "Deezer"
	SourceQQ     = "QQ"
	SourceITunes = "iTunes"
)

// Avatar is an artist's picture and theme color.
type Avatar struct {
	// Alternate and RelativeScore are persisted with ColorVersion so startup
	// restore can skip re-scanning cached pixels when the extractor matches.
	Alternate     color.RGBA
	RelativeScore float64
	ColorVersion  int

	ArtistID string
	URL      string // the picture's address
	Source   string // one of SourceDeezer, SourceQQ, SourceITunes, SourceConfig
	Image    image.Image
	Color    color.RGBA // the theme color
	Share    float64    // fraction supporting the chosen hue, zero if unavailable
	Manual   bool       // Color was configured, not taken from the picture
	Err      string     // why there is no picture
	// The cache uses these to avoid downloading and replacing a picture
	// that did not change: the HTTP validators of the copy and the hash of
	// its bytes.
	ETag         string
	LastModified string
	Hash         string
	FetchedAt    time.Time
}

// Store holds the avatars found so far; it is safe for concurrent use.
type Store struct {
	Now func() time.Time // clock override for tests; nil uses time.Now

	mu             sync.RWMutex
	m              map[string]Avatar
	version        int
	running        bool
	needsMigration bool
	// unreachable records that the last pass stopped because the lookup
	// could not reach any catalog at all (a network that needs a proxy, say),
	// which the settings page says out loud: every artist fails the same
	// way, so nothing else explains the missing pictures.
	unreachable bool

	// OnChange is called (on the fetching goroutine) after each avatar.
	OnChange func(artistID string)
}

// NewStore returns an empty store.
func NewStore() *Store { return &Store{m: map[string]Avatar{}} }

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Get returns the avatar of an artist.
func (s *Store) Get(id string) (Avatar, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.m[id]
	return a, ok
}

// Version changes whenever an avatar is added or updated.
func (s *Store) Version() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}

// Clear drops cached pictures and lookup state without firing OnChange.
// Stop the fetch workers first so they cannot repopulate the store.
// Palette still reads configured colors from the supplied artists.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = make(map[string]Avatar)
	s.needsMigration = false
	s.unreachable = false
	s.version++
}

// NeedsMigration reports whether Restore loaded legacy cache entries whose
// persisted color/image metadata predates CurrentColorVersion.
func (s *Store) NeedsMigration() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.needsMigration
}

// ClearMigration marks legacy cache migration as completed after saving.
func (s *Store) ClearMigration() {
	s.mu.Lock()
	s.needsMigration = false
	s.mu.Unlock()
}

// Unreachable reports whether the last pass gave up because catalogs could
// not be reached at all.
func (s *Store) Unreachable() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.unreachable
}

// Running reports whether Fetch is running.
func (s *Store) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// Restore fills the store with avatars loaded from the disk cache, before
// the first frame. It does not call OnChange: there is nothing to redraw
// yet. When ColorVersion matches CurrentColorVersion, pixel extraction is
// skipped to keep startup fast.
func (s *Store) Restore(m map[string]Avatar) {
	s.mu.Lock()
	if s.m == nil {
		s.m = map[string]Avatar{}
	}
	migrate := false
	for id, a := range m {
		if a.Image != nil && !a.Manual && a.ColorVersion != CurrentColorVersion {
			a.extractColor()
			migrate = true
		} else if a.ColorVersion < CurrentColorVersion {
			migrate = true
		}
		s.m[id] = a
	}
	if migrate {
		s.needsMigration = true
	}
	s.version++
	s.mu.Unlock()
}

// Snapshot returns a copy of the avatars, for the disk cache.
func (s *Store) Snapshot() map[string]Avatar {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]Avatar, len(s.m))
	for id, a := range s.m {
		out[id] = a
	}
	return out
}

func (s *Store) put(a Avatar) {
	s.mu.Lock()
	s.m[a.ArtistID] = a
	s.version++
	f := s.OnChange
	s.mu.Unlock()
	if f != nil {
		f(a.ArtistID)
	}
}

// ArtistID is the catalog's identifier of a configured artist.
func ArtistID(a domain.Artist) string {
	if a.ID != "" {
		return a.ID
	}
	return normalize.ID("a-", normalize.Key(a.Name))
}

// Fetch finds the avatars of the artists that have none yet, one after
// another. Artists with a configured color and no picture keep the color.
func (s *Store) Fetch(ctx context.Context, g Getters, artists []domain.Artist) bool {
	return s.fetch(ctx, g, artists, false)
}

// Revalidate checks the pictures already stored for changes, with
// conditional requests: an unchanged picture (304 or the same bytes) keeps
// its cached copy, so only a real update replaces it. Pictures fetched
// within revalidateTTL skip network checks unless configuration changed.
func (s *Store) Revalidate(ctx context.Context, g Getters, artists []domain.Artist) bool {
	return s.fetch(ctx, g, artists, true)
}

// fetch returns whether it ran: a pass skipped because another one is
// running must not make the caller save a partial snapshot.
func (s *Store) fetch(ctx context.Context, g Getters, artists []domain.Artist, refresh bool) bool {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return false
	}
	s.running = true
	s.unreachable = false
	s.mu.Unlock()
	var state lookupState
	now := s.now()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
	for _, ar := range artists {
		if ctx.Err() != nil {
			return true
		}
		id := ArtistID(ar)
		old, ok := s.Get(id)
		itemRefresh := refresh
		hdUpgrade := false
		if itemRefresh {
			if !ok || old.Image == nil || old.URL == "" {
				continue
			}
			// The configuration may have changed since the cache was
			// written: fetch the new URL (or no picture) instead of
			// revalidating the old one.
			configChanged := ar.AvatarURL == "none" ||
				(ar.AvatarURL != "" && ar.AvatarURL != old.URL) ||
				(ar.AvatarURL == "" && old.Source == SourceConfig)
			hdUpgrade = !configChanged && needsHDUpgrade(old, ar)
			if configChanged {
				itemRefresh = false
			} else if hdUpgrade {
				old.URL = upgradeImageURL(old.URL, old.Source)
				old.ETag, old.LastModified, old.Hash = "", "", ""
			} else if !old.FetchedAt.IsZero() && old.Err == "" && !now.Before(old.FetchedAt) && now.Sub(old.FetchedAt) < revalidateTTL {
				// Apply manual color updates locally without hitting the network.
				updated := applyManualColor(old, ar)
				if updated.Manual != old.Manual || updated.Color != old.Color {
					s.put(updated)
				}
				continue
			}
		} else if ok && old.Err == "" {
			continue
		}
		next, offline := fetchOne(ctx, g, ar, id, old, itemRefresh, now, &state)
		if hdUpgrade && next.Err != "" {
			// Keep the existing cached thumbnail and URL intact so a later online pass retries.
			continue
		}
		if itemRefresh && !hdUpgrade && next.Hash == old.Hash && next.Err == old.Err && next.Manual == old.Manual && next.Color == old.Color {
			if !next.FetchedAt.Equal(old.FetchedAt) || next.ETag != old.ETag || next.LastModified != old.LastModified {
				// Persist refreshed validation metadata without triggering a UI redraw.
				s.mu.Lock()
				s.m[next.ArtistID] = next
				s.version++
				s.mu.Unlock()
			}
			continue // unchanged: keep the cached picture, no redraw
		}
		s.put(next)
		if offline {
			// Neither catalog could be reached: the rest of the artists
			// would spend their seconds failing the same way, so the pass
			// stops here. The next pass (a launch, a sync) tries again.
			s.mu.Lock()
			s.unreachable = true
			s.mu.Unlock()
			return true
		}
	}
	return true
}
