package cache

import (
	"errors"
	"time"

	"livedoki/internal/wallart"
	"livedoki/locales"
)

const wallVersion = 1

type wallFile struct {
	Version int                           `json:"version"`
	SavedAt time.Time                     `json:"saved_at"`
	Artists map[string]wallart.Collection `json:"artists"`
}

// LoadWallArt restores the compressed sleeves. The background thumbnail
// worker validates each picture independently while creating its texture.
func LoadWallArt(path string) (map[string]wallart.Collection, error) {
	var f wallFile
	ok, err := readSnapshot(path, locales.CacheKindWallArt(), &f)
	if err != nil {
		return nil, err
	}
	if ok && f.Version != wallVersion {
		return nil, errors.New(locales.CacheVersionUnsupported(locales.CacheKindWallArt(), f.Version, wallVersion))
	}
	if f.Artists == nil {
		f.Artists = make(map[string]wallart.Collection)
	}
	return f.Artists, nil
}

func SaveWallArt(path string, library map[string]wallart.Collection) error {
	return writeSnapshot(path, locales.CacheKindWallArt(), wallFile{Version: wallVersion, SavedAt: time.Now(), Artists: library})
}
