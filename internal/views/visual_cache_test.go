package views

import (
	"context"
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"testing"

	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/cache"
	"livedoki/internal/wallart"
)

func TestWarmPortraitsPreservesOriginalAndRejectsStaleResults(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 640, 640))
	for y := range 640 {
		for x := range 640 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 65, A: 255})
		}
	}
	store := avatar.NewStore()
	photos := map[string]avatar.Avatar{"a": {ArtistID: "a", Image: img, ColorVersion: avatar.CurrentColorVersion}}
	store.Restore(photos)
	var publish func()
	app := New(Options{Avatars: store, Go: func(f func()) { f() }, Post: func(f func()) { publish = f }})
	ctx, cancel := context.WithCancel(t.Context())
	app.warmPortraits(ctx)
	cancel()
	publish()
	if _, ok := app.cardBitmaps["a"]; ok || app.bitmaps["a"] != nil {
		t.Fatal("cancelled batch was published")
	}
	app.warmPortraits(t.Context())
	store.Restore(photos)
	publish()
	if _, ok := app.cardBitmaps["a"]; ok || app.bitmaps["a"] != nil {
		t.Fatal("outdated batch was published")
	}
	app.warmPortraits(t.Context())
	publish()
	if got := app.bitmaps["a"]; got == nil {
		t.Fatal("missing warmed avatar")
	} else if w, h := got.Size(); w != 128 || h != 128 {
		t.Fatalf("thumbnail %d x %d", w, h)
	}
	if len(app.cardBitmaps) != 0 {
		t.Fatal("loading calendar thumbnails allocated HD cards")
	}
	ctx, cancel = context.WithCancel(t.Context())
	app.warmCards(ctx, []string{"a"})
	cancel()
	publish()
	if len(app.cardBitmaps) != 0 {
		t.Fatal("cancelled card batch was published")
	}
	app.warmCards(t.Context(), []string{"a"})
	store.Restore(photos)
	publish()
	if len(app.cardBitmaps) != 0 {
		t.Fatal("stale card batch was published")
	}
	app.warmCards(t.Context(), []string{"a"})
	publish()
	// Inspect the warmed entry directly: cardBitmap would construct a missing one.
	if got := app.cardBitmaps["a"]; got == nil || app.cardBitmap("a", nil) != got {
		t.Fatal("missing or unused full resolution card")
	} else if w, h := got.Size(); w != 640 || h != 640 {
		t.Fatalf("card %d x %d", w, h)
	}
}

func TestWarmSourceWallPreparesOnlyCurrentArtistLogos(t *testing.T) {
	app := newWallTestApp(t)
	tour := tourBrandKey("Amber Tour")
	logo := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 32"><rect width="120" height="32"/></svg>`)
	assets := map[string]brand.Asset{
		"Amber": {LogoSVG: logo, LogoIsMono: true},
		tour: {LogoSVG: logo, LogoIsMono: true, HeroURL: "https://example.com/tour.jpg",
			HeroImage: image.NewRGBA(image.Rect(0, 0, 512, 768))},
	}
	app.opt.Brands.Restore(assets)
	var posts []func()
	app.opt.Post = func(f func()) { posts = append(posts, f) }
	publish := func() {
		for _, f := range posts {
			f()
		}
		posts = nil
	}
	ctx, cancel := context.WithCancel(t.Context())
	app.warmSourceWall(ctx)
	app.preloadSourceCards(app.stageData().artists, 0)
	cancel()
	publish()
	if len(app.brandVis) != 0 || app.wallArt[tour].bmp != nil {
		t.Fatal("cancelled wall artwork was published")
	}
	app.warmSourceWall(t.Context())
	app.preloadSourceCards(app.stageData().artists, 0)
	app.opt.Brands.Restore(assets)
	publish()
	if len(app.brandVis) != 0 {
		t.Fatal("outdated logos were published")
	}
	app.warmSourceWall(t.Context())
	app.preloadSourceCards(app.stageData().artists, 0)
	publish()
	if bv := app.brandVis["Amber"]; bv == nil || bv.cardLogo == nil {
		t.Fatal("artist logo was not rasterized before the first carousel frame")
	}
	if app.wallArt[tour].bmp == nil || app.brandVis[tour] != nil {
		t.Fatal("tour should have a wall thumbnail but no eager brand visual")
	}
}

func TestRunWallLibraryPublishesOneCancellableSnapshot(t *testing.T) {
	app := newWallTestApp(t)
	app.opt.WallCachePath = filepath.Join(t.TempDir(), "wall-art.json")
	data, err := avatar.EncodeForCache(image.NewRGBA(image.Rect(0, 0, 200, 200)))
	if err != nil {
		t.Fatal(err)
	}
	library := make(map[string]wallart.Collection)
	for _, id := range []string{"Amber", "Blue"} {
		pic := wallart.Picture{Candidate: wallart.Candidate{URL: "https://art.test/" + id}, Data: data}
		library[id] = wallart.Collection{Albums: []wallart.Picture{pic}}
	}
	if err := cache.SaveWallArt(app.opt.WallCachePath, library); err != nil {
		t.Fatal(err)
	}
	load := func(ctx context.Context) func() {
		t.Helper()
		var posts []func()
		app.opt.Post = func(f func()) { posts = append(posts, f) }
		app.runWallLibrary(ctx)
		if len(posts) != 1 || len(app.wallLibrary) != 0 {
			t.Fatalf("expected one pending batch, got %d posts and %d published artists", len(posts), len(app.wallLibrary))
		}
		return posts[0]
	}
	ctx, cancel := context.WithCancel(t.Context())
	publish := load(ctx)
	cancel()
	publish()
	if len(app.wallLibrary) != 0 {
		t.Fatal("queued wall library was published after shutdown")
	}
	load(t.Context())()
	if len(app.wallLibrary) != 0 || len(app.wallPool.source) != len(library) {
		t.Fatal("only compressed entries should be restored")
	}
	app.opt.Post = func(f func()) { f() }
	app.requestWallBatch()
	for id, collection := range library {
		if art := app.firstSleeve(id); art.bmp == nil || art.url != collection.Albums[0].URL {
			t.Fatalf("missing or incorrect restored artwork for %s", id)
		}
	}
}

func TestBrandLookupOnlyLoadsMatchingVisual(t *testing.T) {
	store := brand.NewStore()
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	store.Restore(map[string]brand.Asset{
		"a": {OfficialURL: "https://www.a.example", IconImage: icon},
		"b": {OfficialURL: "https://b.example", IconImage: icon},
	})
	app := New(Options{Brands: store})
	if got := app.brandVisualByHost("https://a.example/live"); got == nil || got.iconBmp == nil || app.brandVis["b"] != nil {
		t.Fatal("expected only the matching visual to load")
	}
	store.Restore(map[string]brand.Asset{"b": {OfficialURL: "https://c.example", IconImage: icon}})
	if app.brandVisualByHost("https://b.example") != nil || app.brandVisualByHost("https://c.example") == nil {
		t.Fatal("host index survived a store update")
	}
}

func TestCarouselPreloadsNearestCardsOnce(t *testing.T) {
	app := newWallTestApp(t)
	var got []string
	app.preloadCarousel = func(ids []string) { got = append(got, ids...) }
	artists := []stageArtist{{artistID: "a"}, {artistID: "b"}, {artistID: "c"}, {artistID: "d"}, {artistID: "e"}}
	app.preloadSourceCards(nil, 0)
	app.preloadSourceCards(artists, 4)
	app.preloadSourceCards(artists, 0)
	if !slices.Equal(got, []string{"e", "a", "d", "b", "c"}) {
		t.Fatalf("unexpected prefetch order %v", got)
	}
}
