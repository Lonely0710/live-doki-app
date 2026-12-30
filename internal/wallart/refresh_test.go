package wallart

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

type artGetter func(context.Context, string) (*sources.Response, error)

func (g artGetter) Get(ctx context.Context, raw string) (*sources.Response, error) {
	return g(ctx, raw)
}

func testImage(t *testing.T, w, h int) []byte {
	t.Helper()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{R: 44, G: 55, B: 78, A: 255}), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, m); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestArtworkThumbnail(t *testing.T) {
	for _, tc := range []struct {
		w, h      int
		album, ok bool
	}{{80, 80, true, false}, {540, 540, true, true}, {420, 780, true, false}, {420, 780, false, true}, {890, 300, false, false}} {
		data := thumbnail(testImage(t, tc.w, tc.h), tc.album)
		img := Picture{Data: data}.Decode()
		if (img != nil) != tc.ok {
			t.Fatalf("unexpected result for %+v", tc)
		}
		if img != nil && max(img.Bounds().Dx(), img.Bounds().Dy()) != MaxSide {
			t.Fatalf("wrong dimensions: %v", img.Bounds())
		}
	}
	if (Picture{Data: testImage(t, MaxSide+1, MaxSide)}).Decode() != nil || thumbnail([]byte("error"), true) != nil {
		t.Fatal("accepted a damaged snapshot or an HTML error")
	}
}

func TestArtworkDownload(t *testing.T) {
	img := testImage(t, 480, 480)
	count := map[string]int{}
	get := Getter{artGetter(func(ctx context.Context, u string) (*sources.Response, error) {
		count[u]++
		if u == "https://art.test/error" {
			return nil, errors.New("offline")
		}
		return &sources.Response{Body: img}, nil
	})}
	old := Picture{Candidate: Candidate{URL: "https://art.test/old"}, Data: []byte("previous")}
	candidates := []Candidate{{URL: "https://art.test/1"}, {URL: "https://art.test/1"}, {URL: "https://art.test/2"}, {URL: "https://art.test/error"}, old.Candidate, {URL: "file:///local"}, {URL: "http://127.0.0.1/x"}, {URL: "https://name@host.test/art"}}
	got, err := download(t.Context(), get, candidates, []Picture{old}, MaxAlbums, true)
	if err == nil || len(got) != 2 || got[0].URL != candidates[0].URL || got[1].URL != old.URL || len(count) != 3 || count[candidates[0].URL] != 1 {
		t.Fatalf("artwork count %d, requests %+v, err %v", len(got), count, err)
	}
}

func TestArtworkDownloadComparesNewWithCachedArtwork(t *testing.T) {
	previous := Picture{Candidate: Candidate{URL: "https://art.test/old"}, Data: testImage(t, 200, 200)}
	next := Candidate{URL: "https://art.test/new"}
	raw := testImage(t, 480, 480)
	get := Getter{artGetter(func(ctx context.Context, url string) (*sources.Response, error) {
		if url != next.URL {
			t.Fatalf("fetched cached image %s", url)
		}
		return &sources.Response{Body: raw}, nil
	})}
	for _, candidates := range [][]Candidate{{previous.Candidate, next}, {next, previous.Candidate}} {
		got, err := download(t.Context(), get, candidates, []Picture{previous}, MaxAlbums, true)
		if err != nil || len(got) != 1 || got[0].URL != candidates[0].URL {
			t.Fatalf("same artwork at two sizes: got %d, error %v", len(got), err)
		}
	}
}

func TestArtworkRefreshRetentionAndRetry(t *testing.T) {
	now := time.Now()
	ar := domain.Artist{ID: "one", Name: "one", OfficialURL: "https://one.example.com/"}
	targets := []Target{{Artist: ar}}
	library := map[string]Collection{"one": {CheckedAt: now.Add(-48 * time.Hour), Albums: []Picture{{Candidate: Candidate{URL: "https://one.example.com/old"}}}}}
	var calls, updates int
	get := artGetter(func(ctx context.Context, raw string) (*sources.Response, error) {
		calls++
		return nil, errors.New("offline")
	})
	update := func(id string, err error) {
		updates++
		if id != "one" || err == nil {
			t.Fatalf("bad result %s: %v", id, err)
		}
	}
	Refresh(t.Context(), get, targets, library, now, update)
	if calls != 0 || updates != 0 {
		t.Fatal("fresh entry fetched")
	}
	Refresh(t.Context(), get, targets, library, now.Add(6*24*time.Hour), update)
	if !library["one"].Retry || len(library["one"].Albums) != 1 || updates != 1 {
		t.Fatal("a failed check dropped the cache")
	}
	Refresh(t.Context(), get, targets, library, now.Add(6*24*time.Hour+23*time.Hour), update)
	if updates != 1 {
		t.Fatal("retried too soon")
	}
	Refresh(t.Context(), get, targets, library, now.Add(7*24*time.Hour), update)
	if updates != 2 {
		t.Fatal("no retry")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	Refresh(ctx, get, targets, library, now.Add(12*24*time.Hour), update)
	if calls != 2 || updates != 2 {
		t.Fatal("cancelled work changed the library")
	}
}

func TestArtworkArchive(t *testing.T) {
	if AllowsTourArt("Mrs. GREEN APPLE") {
		t.Fatal("tour reuse restriction ignored")
	}
	for host, group := range tourArchive {
		if _, ok := discographies[host]; !ok {
			t.Fatalf("unmatched archive: %s", host)
		}
		for _, pic := range group {
			if posterURL(nil, pic.Page) == nil || posterURL(nil, pic.URL) == nil || pic.Title == "" {
				t.Fatalf("invalid public tour image: %s", pic.Page)
			}
		}
	}
	if !samePreview([]byte{2, 3, 4, 255}, []byte{3, 2, 4, 255}) || samePreview([]byte{2, 3, 4, 255}, []byte{50, 3, 4, 255}) {
		t.Fatal("preview comparison lost a meaningful change")
	}
}
