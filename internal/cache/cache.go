package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"livedoki/internal/atomicfile"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/locales"
)

// Version is the layout of the cache file. Bump it when the saved shape
// or the meaning of the announcements changes; older files are then
// ignored rather than misread.
const Version = 1

type file struct {
	crawler.RefreshState
	Version       int                         `json:"version"`
	SavedAt       time.Time                   `json:"saved_at"`
	AppVersion    string                      `json:"app_version,omitempty"`
	Announcements []domain.PublicAnnouncement `json:"announcements"`
}

// Load reads the announcements of path. A missing file is not an error.
// A corrupt file is renamed to "<path>.corrupt" (best effort) and
// reported, so the app can start empty and write a new snapshot.
func Load(path string) ([]domain.PublicAnnouncement, error) {
	anns, _, err := LoadWithRefresh(path)
	return anns, err
}

// LoadWithRefresh also reads the per-source refresh times and website links.
func LoadWithRefresh(path string) ([]domain.PublicAnnouncement, crawler.RefreshState, error) {
	var f file
	if ok, err := readSnapshot(path, locales.CacheKindMain(), &f); !ok || err != nil {
		return nil, crawler.RefreshState{}, err
	}
	if f.Version != Version {
		return nil, crawler.RefreshState{}, errors.New(locales.CacheVersionUnsupported(locales.CacheKindMain(), f.Version, Version))
	}
	return f.Announcements, f.RefreshState, nil
}

// Save writes the announcements to path atomically. An empty list keeps
// the previous snapshot: nothing new was learned, and a cache that failed
// to load must not be replaced by an empty one.
func Save(path, appVersion string, anns []domain.PublicAnnouncement) error {
	return SaveWithRefresh(path, appVersion, anns, crawler.RefreshState{})
}

// SaveWithRefresh commits the schedule and its data in the same write.
func SaveWithRefresh(path, appVersion string, anns []domain.PublicAnnouncement, state crawler.RefreshState) error {
	if len(anns) == 0 {
		return nil
	}
	return writeSnapshot(path, locales.CacheKindMain(), file{
		Version:       Version,
		SavedAt:       time.Now(),
		AppVersion:    appVersion,
		Announcements: anns,
		RefreshState:  state,
	})
}

// readSnapshot reports whether a snapshot was loaded. Both caches quarantine
// malformed JSON but leave unsupported versions in place.
func readSnapshot(path, label string, dst any) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", locales.CacheReadFailed(label, path), err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		moved := path + ".corrupt"
		if rerr := os.Rename(path, moved); rerr != nil {
			return false, fmt.Errorf("%s: %w", locales.CacheCorruptMoveFailed(label, moved, rerr.Error()), err)
		}
		return false, fmt.Errorf("%s: %w", locales.CacheCorruptMoved(label, moved), err)
	}
	return true, nil
}

func writeSnapshot(path, label string, snapshot any) error {
	b, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("%s: %w", locales.CacheEncodeFailed(label), err)
	}
	if err := atomicfile.Write(path, b, 0o600); err != nil {
		return fmt.Errorf("%s: %w", locales.CacheWriteFailed(label, path), err)
	}
	return nil
}
