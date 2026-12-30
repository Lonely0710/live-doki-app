package cache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImageFilesUsageAndClear(t *testing.T) {
	dir := t.TempDir()
	files := ImageFiles{
		Avatars: filepath.Join(dir, "avatars.json"),
		Brands:  filepath.Join(dir, "brands.json"),
		Wall:    filepath.Join(dir, "wall-art.json"),
	}
	// Measure the JSON byte length, even for truncated snapshots. Neither
	// operation should decode, rewrite, or quarantine any of the files.
	for path, data := range map[string]string{
		files.Avatars: "{}",
		files.Brands:  "ábc",
		files.Wall:    "{",
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	protected := []string{"cache.json", "sources.yaml", "pins.json", "avatars.json.corrupt", ".brands.tmp"}
	for _, name := range protected {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.Usage()
	if err != nil || got != (ImageUsage{Avatars: 2, Brands: 4, Wall: 1}) || got.Total() != 7 {
		t.Fatalf("usage = %+v, %v", got, err)
	}
	for range 2 {
		if err := files.Clear(); err != nil {
			t.Fatal(err)
		}
		if got, err := files.Usage(); err != nil || got != (ImageUsage{}) {
			t.Fatalf("after clear = %+v, %v", got, err)
		}
	}
	for _, path := range []string{files.Avatars, files.Brands, files.Wall} {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("unexpected cache at %s: %v", path, err)
		}
	}
	for _, name := range protected {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(b) != name {
			t.Errorf("changed %s: %q, %v", name, b, err)
		}
	}
}

func TestImageFilesMissingAndDisabled(t *testing.T) {
	files := ImageFiles{Brands: "  ", Wall: filepath.Join(t.TempDir(), "missing", "wall-art.json")}
	if got, err := files.Usage(); err != nil || got.Total() != 0 {
		t.Fatalf("usage = %+v, %v", got, err)
	}
	if err := files.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(files.Wall)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected directory: %v", err)
	}
}

func TestImageFilesPartialFailure(t *testing.T) {
	dir := t.TempDir()
	files := ImageFiles{Avatars: filepath.Join(dir, "avatars.json"), Brands: filepath.Join(dir, "cache.json"), Wall: filepath.Join(dir, "wall-art.json")}
	if err := os.Mkdir(files.Avatars, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{files.Brands, files.Wall} {
		if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.Usage()
	if got != (ImageUsage{Wall: 2}) {
		t.Fatalf("partial usage = %+v", got)
	}
	for _, e := range []error{err, files.Clear()} {
		if !errors.Is(e, fs.ErrInvalid) || !strings.Contains(e.Error(), files.Avatars) || !strings.Contains(e.Error(), files.Brands) {
			t.Fatalf("missing failed paths: %v", e)
		}
	}
	if _, err := os.Lstat(files.Wall); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("regular file not removed: %v", err)
	}
	if info, err := os.Lstat(files.Avatars); err != nil || !info.IsDir() {
		t.Fatalf("directory removed: %v", err)
	}
	if b, err := os.ReadFile(files.Brands); err != nil || string(b) != "{}" {
		t.Fatalf("changed unrelated snapshot: %q, %v", b, err)
	}
}

func TestImageFilesRejectLinks(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	if err := os.MkdirAll(filepath.Join(real, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(real, "nested", "wall-art.json")
	if err := os.WriteFile(target, []byte("safe"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked")
	files := ImageFiles{Avatars: filepath.Join(dir, "avatars.json"), Brands: filepath.Join(dir, "brands.json"), Wall: filepath.Join(link, "nested", "wall-art.json")}
	for name, dest := range map[string]string{files.Avatars: target, files.Brands: filepath.Join(dir, "missing"), link: real} {
		if err := os.Symlink(dest, name); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	got, err := files.Usage()
	if got != (ImageUsage{}) {
		t.Fatalf("followed link: %+v", got)
	}
	for _, e := range []error{err, files.Clear()} {
		for _, path := range []string{files.Avatars, files.Brands, files.Wall} {
			if !errors.Is(e, fs.ErrInvalid) || !strings.Contains(e.Error(), path) {
				t.Fatalf("missing rejection for %s: %v", path, e)
			}
		}
	}
	for _, path := range []string{files.Avatars, files.Brands, link} {
		if info, err := os.Lstat(path); err != nil || info.Mode()&fs.ModeSymlink == 0 {
			t.Errorf("changed link %s: %v", path, err)
		}
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "safe" {
		t.Fatalf("changed target: %q, %v", b, err)
	}
}
