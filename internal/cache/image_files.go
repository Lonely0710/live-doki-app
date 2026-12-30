package cache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ImageFiles names the independent public image snapshots. Empty paths
// disable individual caches.
type ImageFiles struct {
	Avatars, Brands, Wall string
}

// ImageUsage is the on-disk file length in bytes, including JSON overhead.
type ImageUsage struct {
	Avatars, Brands, Wall int64
}

func (u ImageUsage) Total() int64 {
	return u.Avatars + u.Brands + u.Wall
}

// Usage counts the available files even if one of the others is inaccessible.
func (f ImageFiles) Usage() (ImageUsage, error) {
	return f.visit(false)
}

// Clear removes only regular files with the expected snapshot name. A missing
// file is already clear. The caller serializes this with snapshot writers.
func (f ImageFiles) Clear() error {
	_, err := f.visit(true)
	return err
}

func (f ImageFiles) visit(clear bool) (ImageUsage, error) {
	var usage ImageUsage
	var failures []error
	op := "lstat"
	if clear {
		op = "remove"
	}
	for _, item := range []struct {
		path, name string
		size       *int64
	}{
		{f.Avatars, "avatars.json", &usage.Avatars},
		{f.Brands, "brands.json", &usage.Brands},
		{f.Wall, "wall-art.json", &usage.Wall},
	} {
		if strings.TrimSpace(item.path) == "" {
			continue
		}
		size, err := imageFile(item.path, item.name, clear)
		if err == nil {
			*item.size = size
		} else if !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, &os.PathError{Op: op, Path: item.path, Err: err})
		}
	}
	return usage, errors.Join(failures...)
}

func imageFile(path, name string, clear bool) (int64, error) {
	if filepath.Base(path) != name || filepath.Clean(path) != path {
		return 0, fs.ErrInvalid
	}
	dir, err := imageDir(filepath.Dir(path))
	if err != nil {
		return 0, err
	}
	defer dir.Close()
	info, err := dir.Lstat(name)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, fs.ErrInvalid
	}
	if clear {
		return 0, dir.Remove(name)
	}
	return info.Size(), nil
}

// Open a component at a time so a link in the parent path cannot redirect
// removal to another profile. The OS temporary root may itself be an alias
// (e.g. /var/folders on macOS). Only trust that root, never its children.
func imageDir(path string) (*os.Root, error) {
	parent := filepath.Dir(path)
	if parent == path || path == filepath.Clean(os.TempDir()) {
		return os.OpenRoot(path)
	}
	root, err := imageDir(parent)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := filepath.Base(path)
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return nil, fs.ErrInvalid
	}
	return root.OpenRoot(name)
}
