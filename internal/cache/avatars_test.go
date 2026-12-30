package cache

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"livedoki/internal/avatar"
	"livedoki/locales"
)

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func TestAvatarCache(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	fill(img, img.Bounds(), color.RGBA{200, 40, 40, 255})
	path := filepath.Join(t.TempDir(), "avatars.json")
	want := avatar.Avatar{
		ArtistID: "a-1", URL: "https://img.example/a.png", Source: avatar.SourceConfig, Image: img,
		Color: color.RGBA{200, 40, 40, 255}, Share: 0.5, Manual: true,
		ETag: `"v1"`, LastModified: "yesterday", Hash: "abc", FetchedAt: time.Now().UTC().Truncate(time.Second),
	}
	if err := SaveAvatars(path, map[string]avatar.Avatar{"a-1": want}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadAvatars(path)
	if err != nil {
		t.Fatal(err)
	}
	a, ok := got["a-1"]
	if !ok {
		t.Fatal("avatar missing after load")
	}
	if a.URL != want.URL || a.Source != want.Source || a.Color != want.Color || !a.Manual || a.ETag != want.ETag || a.Hash != want.Hash {
		t.Errorf("avatar = %+v", a)
	}
	if a.Image == nil || a.Image.Bounds() != image.Rect(0, 0, 8, 8) {
		t.Errorf("image = %v", a.Image)
	}
	if !a.FetchedAt.Equal(want.FetchedAt) {
		t.Errorf("fetched at = %v, want %v", a.FetchedAt, want.FetchedAt)
	}
}

func TestAvatarCacheMissingAndCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "avatars.json")
	if m, err := LoadAvatars(path); err != nil || len(m) != 0 {
		t.Fatalf("missing cache: %v %v", m, err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAvatars(path); err == nil {
		t.Fatal("a corrupt cache was accepted")
	}
	if _, err := os.Stat(path + ".corrupt"); err != nil {
		t.Errorf("corrupt cache was not moved: %v", err)
	}
}

func TestAvatarCacheReadsLegacyPNGAndCompressesOnSave(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	fill(img, img.Bounds(), color.RGBA{40, 110, 190, 255})
	// Build a legacy PNG-only v2 payload.
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "avatars.json")
	legacy := avatarFile{
		Version: AvatarVersion,
		SavedAt: time.Now().UTC().Truncate(time.Second),
		Avatars: map[string]cachedAvatar{
			"a-legacy": {
				ArtistID: "a-legacy", URL: "https://img.example/l.png", Source: "QQ",
				Image: pngBuf.Bytes(), Color: color.RGBA{40, 110, 190, 255}, Share: 0.5,
				FetchedAt: time.Now().UTC().Truncate(time.Second),
			},
		},
	}
	if err := writeSnapshot(path, locales.CacheKindAvatars(), legacy); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAvatars(path)
	if err != nil {
		t.Fatalf("LoadAvatars legacy: %v", err)
	}
	a, ok := loaded["a-legacy"]
	if !ok || a.Image == nil {
		t.Fatalf("legacy avatar missing: %+v", loaded)
	}
	if a.ColorVersion != 0 {
		t.Fatalf("legacy ColorVersion = %d, want 0 to trigger migration", a.ColorVersion)
	}
	a.ColorVersion = avatar.CurrentColorVersion
	if err := SaveAvatars(path, map[string]avatar.Avatar{"a-legacy": a}); err != nil {
		t.Fatalf("SaveAvatars: %v", err)
	}
	reloaded, err := LoadAvatars(path)
	if err != nil {
		t.Fatalf("LoadAvatars reloaded: %v", err)
	}
	if reloaded["a-legacy"].ColorVersion != avatar.CurrentColorVersion {
		t.Fatalf("reloaded ColorVersion = %d, want %d", reloaded["a-legacy"].ColorVersion, avatar.CurrentColorVersion)
	}
}
