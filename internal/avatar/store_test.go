package avatar

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

type countingPictureGetter struct {
	calls int
	body  []byte
}

func (g *countingPictureGetter) Get(context.Context, string) (*sources.Response, error) {
	g.calls++
	return &sources.Response{Status: 200, Body: g.body}, nil
}

func TestStoreClearRetainsConfiguredColorAndAllowsRefetch(t *testing.T) {
	ar := domain.Artist{Name: "Alpha", AvatarURL: "https://img.example/alpha.png", Color: "#123456"}
	id := ArtistID(ar)
	s := NewStore()
	s.Restore(map[string]Avatar{
		id: {ArtistID: id, Image: image.NewRGBA(image.Rect(0, 0, 8, 8)), Manual: true},
	})
	s.unreachable = true
	version := s.Version()
	changes := 0
	s.OnChange = func(string) { changes++ }
	s.Clear()
	if _, ok := s.Get(id); ok || len(s.Snapshot()) != 0 || s.NeedsMigration() || s.Unreachable() {
		t.Fatal("Clear retained cached avatars or stale lookup state")
	}
	if s.Version() != version+1 || changes != 0 {
		t.Fatalf("Clear changed version %d to %d and fired %d callbacks", version, s.Version(), changes)
	}
	artists := []domain.Artist{ar}
	want := color.RGBA{0x12, 0x34, 0x56, 255}
	if got := s.Palette(artists)[id]; got != want {
		t.Fatalf("configured color after Clear = %v, want %v", got, want)
	}
	pic := &countingPictureGetter{body: pngBytes(t, color.RGBA{20, 120, 200, 255})}
	s.Fetch(t.Context(), Getters{Pictures: pic}, artists)
	got, ok := s.Get(id)
	if !ok || got.Image == nil || !got.Manual || got.Color != want || pic.calls != 1 || changes != 1 {
		t.Fatalf("refetch after Clear = %+v, requests %d, changes %d", got, pic.calls, changes)
	}
}

func TestRevalidateSkipsFreshWithinTTLAndIsolatesConfigChange(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	body := pngBytes(t, color.RGBA{20, 120, 200, 255})
	s := NewStore()
	s.Now = func() time.Time { return now }

	a1 := domain.Artist{Name: "Alpha", AvatarURL: "https://img.example/new-alpha.png"}
	a2 := domain.Artist{Name: "Beta", AvatarURL: "https://img.example/beta.png"}
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	fill(img, img.Bounds(), color.RGBA{20, 120, 200, 255})
	s.Restore(map[string]Avatar{
		ArtistID(a1): {
			ArtistID: ArtistID(a1), URL: "https://img.example/old-alpha.png", Source: "QQ",
			Image: img, Color: color.RGBA{20, 120, 200, 255}, Share: 0.9, ColorVersion: CurrentColorVersion,
			Hash: hashBytes(body), FetchedAt: now.Add(-24 * time.Hour),
		},
		ArtistID(a2): {
			ArtistID: ArtistID(a2), URL: "https://img.example/beta.png", Source: "QQ",
			Image: img, Color: color.RGBA{20, 120, 200, 255}, Share: 0.9, ColorVersion: CurrentColorVersion,
			Hash: hashBytes(body), FetchedAt: now.Add(-24 * time.Hour),
		},
	})

	pic := &countingPictureGetter{body: body}
	if !s.Revalidate(context.Background(), Getters{Pictures: pic}, []domain.Artist{a1, a2}) {
		t.Fatal("Revalidate did not run")
	}
	// a1's URL changed so it fetches once; a2 is within 7d TTL so it skips.
	if pic.calls != 1 {
		t.Fatalf("picture GET calls = %d, want 1", pic.calls)
	}
	gotA1, _ := s.Get(ArtistID(a1))
	if gotA1.URL != a1.AvatarURL {
		t.Fatalf("a1 URL = %s, want %s", gotA1.URL, a1.AvatarURL)
	}
	// Advance past 7d TTL: a2 must now be revalidated.
	now = now.Add(8 * 24 * time.Hour)
	if !s.Revalidate(context.Background(), Getters{Pictures: pic}, []domain.Artist{a1, a2}) {
		t.Fatal("second Revalidate did not run")
	}
	if pic.calls != 3 {
		t.Fatalf("picture GET calls after TTL = %d, want 3", pic.calls)
	}
}

func TestEncodeForCacheResizesAndPreservesAlpha(t *testing.T) {
	opaque := image.NewRGBA(image.Rect(0, 0, 1400, 1400))
	fill(opaque, opaque.Bounds(), color.RGBA{180, 90, 50, 255})
	jpgBytes, err := EncodeForCache(opaque)
	if err != nil {
		t.Fatalf("EncodeForCache(opaque): %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(jpgBytes)); err != nil {
		t.Fatalf("opaque avatar should encode as JPEG: %v", err)
	}
	decoded, err := DecodeFromCache(jpgBytes)
	if err != nil {
		t.Fatalf("DecodeFromCache: %v", err)
	}
	if decoded.Bounds().Dx() != CacheMaxDim || decoded.Bounds().Dy() != CacheMaxDim {
		t.Fatalf("decoded size = %v, want %dx%d", decoded.Bounds().Size(), CacheMaxDim, CacheMaxDim)
	}

	transparent := image.NewNRGBA(image.Rect(0, 0, 1400, 700))
	transparent.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 0})
	transparent.SetNRGBA(700, 350, color.NRGBA{20, 80, 200, 255})
	pBytes, err := EncodeForCache(transparent)
	if err != nil {
		t.Fatalf("EncodeForCache(alpha): %v", err)
	}
	pImg, err := png.Decode(bytes.NewReader(pBytes))
	if err != nil {
		t.Fatalf("alpha avatar should encode as PNG: %v", err)
	}
	if pImg.Bounds().Dx() != CacheMaxDim || pImg.Bounds().Dy() != CacheMaxDim/2 {
		t.Fatalf("alpha size = %v, want %dx%d", pImg.Bounds().Size(), CacheMaxDim, CacheMaxDim/2)
	}
}

type recordingPictureGetter struct {
	urls []string
	body []byte
	err  error
}

func (g *recordingPictureGetter) Get(_ context.Context, raw string) (*sources.Response, error) {
	g.urls = append(g.urls, raw)
	if g.err != nil {
		return nil, g.err
	}
	return &sources.Response{Status: 200, Body: g.body}, nil
}

func TestRevalidateAutoUpgradesLowResAvatar(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	small := image.NewRGBA(image.Rect(0, 0, 192, 192))
	fill(small, small.Bounds(), color.RGBA{40, 80, 160, 255})

	hdImg := image.NewRGBA(image.Rect(0, 0, 800, 800))
	fill(hdImg, hdImg.Bounds(), color.RGBA{40, 80, 160, 255})
	var hdBuf bytes.Buffer
	if err := jpeg.Encode(&hdBuf, hdImg, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}

	ar := domain.Artist{Name: "ZUTOMAYO"}
	id := ArtistID(ar)
	s := NewStore()
	s.Now = func() time.Time { return now }
	s.Restore(map[string]Avatar{
		id: {
			ArtistID:     id,
			URL:          "https://y.gtimg.cn/music/photo_new/T001R300x300M000003WYvpi1mbIln.jpg",
			Source:       SourceQQ,
			Image:        small,
			Color:        color.RGBA{40, 80, 160, 255},
			Share:        0.9,
			ColorVersion: CurrentColorVersion,
			ETag:         `"old"`,
			Hash:         "oldhash",
			FetchedAt:    now.Add(-1 * time.Hour), // well inside 7d TTL
		},
	})

	pic := &recordingPictureGetter{body: hdBuf.Bytes()}
	if !s.Revalidate(context.Background(), Getters{Pictures: pic}, []domain.Artist{ar}) {
		t.Fatal("Revalidate did not run")
	}
	wantURL := "https://y.gtimg.cn/music/photo_new/T001R1200x1200M000003WYvpi1mbIln.jpg"
	if len(pic.urls) != 1 || pic.urls[0] != wantURL {
		t.Fatalf("upgraded GET urls = %v, want [%s]", pic.urls, wantURL)
	}
	got, _ := s.Get(id)
	if got.URL != wantURL {
		t.Fatalf("saved URL = %s, want %s", got.URL, wantURL)
	}
	if got.Image.Bounds().Dx() != 800 || got.Image.Bounds().Dy() != 800 {
		t.Fatalf("saved image size = %v, want 800x800", got.Image.Bounds().Size())
	}
}

func TestRestoreSkipsExtractionWhenCurrentColorVersion(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	fill(img, img.Bounds(), color.RGBA{200, 40, 40, 255})
	sentinel := color.RGBA{12, 34, 56, 255}
	s := NewStore()
	s.Restore(map[string]Avatar{
		"a-1": {ArtistID: "a-1", Image: img, Color: sentinel, Share: 0.4, ColorVersion: CurrentColorVersion},
	})
	if s.NeedsMigration() {
		t.Fatal("current ColorVersion should not mark NeedsMigration")
	}
	got, _ := s.Get("a-1")
	if got.Color != sentinel {
		t.Fatalf("color = %v, want sentinel %v (extraction should be skipped)", got.Color, sentinel)
	}
	s.Restore(map[string]Avatar{
		"a-2": {ArtistID: "a-2", Image: img, Color: sentinel, Share: 0.4, ColorVersion: 0},
	})
	if !s.NeedsMigration() {
		t.Fatal("legacy ColorVersion 0 must mark NeedsMigration")
	}
	got2, _ := s.Get("a-2")
	if got2.ColorVersion != CurrentColorVersion || got2.Color == sentinel {
		t.Fatalf("legacy avatar should be re-extracted: %+v", got2)
	}
}
