package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"livedoki/internal/atomicfile"
	"livedoki/internal/buildinfo"
)

// dataDir is the per-user directory of the app's public data: the
// configuration, the announcement cache and the pinned artists.
func dataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	current := filepath.Join(base, buildinfo.Name)
	legacy := filepath.Join(base, "Live Calendar")
	// Reuse the old installation in place. Never merge two profiles or
	// move the user's files just because the app was renamed.
	if _, err := os.Stat(current); errors.Is(err, fs.ErrNotExist) {
		if info, err := os.Stat(legacy); err == nil && info.IsDir() {
			return legacy, nil
		}
	}
	return current, nil
}

// UserPath is the configuration file of the user, which Load reads
// before the one of the project and the built-in copy.
func UserPath() (string, error) {
	return dataPath("sources.yaml")
}

func dataPath(name string) (string, error) {
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// Missing settings leave the caller's defaults in place.
func readJSON(path string, dst any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(b, '\n'), 0o644)
}
