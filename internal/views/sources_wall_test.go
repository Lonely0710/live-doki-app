package views

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/domain"
	"livedoki/locales"
)

func newWallTestApp(t *testing.T) *App {
	t.Helper()
	var cfg config.Config
	photos := make(map[string]avatar.Avatar)
	for i, name := range []string{"Amber", "Blue", "Coral", "Denim"} {
		cfg.Artists = append(cfg.Artists, domain.Artist{ID: name, Name: name})
		cfg.Sources = append(cfg.Sources, domain.SourceConfig{ID: name, Artist: name, Enabled: true})
		pic := image.NewRGBA(image.Rect(0, 0, 48, 48))
		ink := color.RGBA{R: uint8(45 + i*50), G: 80, B: 140, A: 255}
		draw.Draw(pic, pic.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
		photos[name] = avatar.Avatar{
			ArtistID: name, URL: "https://example.com/" + name, Source: avatar.SourceQQ,
			Image: pic, Color: ink, ColorVersion: avatar.CurrentColorVersion,
		}
	}
	store := avatar.NewStore()
	store.Restore(photos)
	app := New(Options{Config: cfg, Avatars: store, Go: func(f func()) { f() }})
	app.warmSourceWall(t.Context())
	return app
}

func TestSourceWallCoverSelection(t *testing.T) {
	app := newWallTestApp(t)
	album, _ := app.opt.Avatars.Get("Blue")
	album.Source = avatar.SourceITunes
	app.wallArt["Blue"] = wallPortrait(album)
	app.wallArt["Denim"] = app.wallArt["Amber"]
	covers := app.wallCovers(app.stageData().artists, 2)
	if len(covers) != 3 || covers[0].name != "Coral" {
		t.Fatal("expected three unique images led by the selected artist")
	}
	for _, c := range covers {
		if c.album != (c.url == album.URL) {
			t.Fatalf("wrong album classification for %s", c.url)
		}
	}
}

func TestSourceWallTourArt(t *testing.T) {
	app := newWallTestApp(t)
	key := tourBrandKey("Blue Tour")
	asset := brand.Asset{HeroURL: "https://example.com/tour.jpg", HeroImage: image.NewRGBA(image.Rect(0, 0, 512, 768))}
	app.wallArt[key] = wallPoster(key, asset)
	artists := app.stageData().artists
	artists[0].shows = []domain.PublicEvent{{Tour: "Blue Tour"}, {Tour: "Blue Tour"}}
	covers := app.wallCovers(artists, 0)
	var posters int
	for _, c := range covers {
		if c.url == asset.HeroURL && c.name == "" && c.height(200) == 300 {
			posters++
		}
	}
	if len(covers) != 5 || posters != 1 {
		t.Fatal("expected one uncropped tour poster without additional lettering")
	}
	if wallPoster("Blue", asset).bmp != nil {
		t.Fatal("artist site previews are not tour art")
	}
	asset.HeroImage = image.NewRGBA(image.Rect(0, 0, 1024, 360))
	if wallPoster(key, asset).bmp != nil {
		t.Fatal("wide banners should not be included as posters")
	}
}

func TestSourceWallLifecycle(t *testing.T) {
	app := newWallTestApp(t)
	app.navigate("sources")
	// Run the real timer on a small canvas, without other animation clocks
	// that could mask a missing scheduled rebuild at the end.
	tt := ui.NewTester(func(c *ui.Context) {
		if app.srcWall != nil {
			app.prepareSourceWall(c, app.stageData().artists, 0)
			app.showSourceWall(c)
		}
	}, 216, 176)
	if app.srcWall == nil || app.srcWall.started.IsZero() {
		t.Fatal("entering Sources did not start the wall")
	}
	start := app.srcWall.started
	lead := app.srcWall.covers[0].bmp
	first := app.srcCarouselIdx
	artists := app.stageData().artists
	tt.Advance(sourceWallDuration / 3)
	// A photo refresh should become visible on the next visit only.
	for _, artist := range artists {
		app.opt.Avatars.OnChange(artist.artistID)
	}
	app.navigate("sources")
	tt.Frame()
	if app.srcWall == nil || !app.srcWall.started.Equal(start) || app.srcWall.covers[0].bmp != lead || app.srcCarouselIdx != first {
		t.Fatal("a rebuild or reselecting Sources interrupted the entrance")
	}
	// No manual frame here: the wall must dismiss itself even without input.
	tt.Advance(sourceWallDuration - tt.Now().Sub(start) + 20*time.Millisecond)
	if app.srcWall != nil {
		t.Fatal("wall still covers the page after its deadline")
	}
	app.navigate("calendar")
	tt.Frame()
	app.navigate("sources")
	tt.Frame()
	if app.srcWall == nil || !app.srcWall.started.After(start) {
		t.Fatal("returning to Sources did not start a new entrance")
	}
	next := app.srcCarouselIdx
	if next == first || app.srcWall.covers[0].bmp != app.wallArt[artists[next].artistID].bmp {
		t.Fatal("the next visit did not pick up the refreshed photo")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if app.srcWall != nil {
		t.Fatal("enabling reduced motion did not end the entrance")
	}
	app.navigate("calendar")
	app.navigate("sources")
	tt.Frame()
	if app.srcWall != nil || app.srcCarouselIdx == next {
		t.Fatal("reduced motion should skip the animation but still switch artists")
	}
}

func TestSourceWallDismissal(t *testing.T) {
	app := newWallTestApp(t)
	app.navigate("sources")
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	cta, ok := tt.Find(locales.SourcesStageOpenArtist())
	if !ok || app.srcWall == nil {
		t.Fatal("expected the wall over the carousel action")
	}
	x, y := cta.X+cta.W/2, cta.Y+cta.H/2
	start := app.srcCarouselIdx
	tt.ClickAt(x, y)
	if app.srcWall != nil || app.srcRoute != srcRouteIndex || app.srcCarouselIdx != start {
		t.Fatal("clicking the wall must dismiss it without acting on the hidden card")
	}
	tt.ClickAt(x, y)
	if app.srcRoute != srcRouteArtist || app.srcArtistKey != app.stageData().artists[start].key {
		t.Fatal("the uncovered card no longer opens on click")
	}
}

func TestSourceVisitWithoutArtwork(t *testing.T) {
	app := New(Options{Config: config.Config{Sources: []domain.SourceConfig{
		{ID: "one", Artist: "Amber", Enabled: true},
		{ID: "two", Artist: "Blue", Enabled: true},
	}}})
	app.navigate("sources")
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	revisit := func() {
		app.navigate("calendar")
		app.navigate("sources")
		tt.Frame()
	}
	artists := app.stageData().artists
	first := app.srcCarouselIdx
	app.openStageArtist(artists[first].key, srcArtistOverview)
	revisit()
	next := 1 - first
	if app.srcWall != nil || app.srcRoute != srcRouteIndex || app.srcCarouselIdx != next ||
		app.srcArtistKey != artists[next].key || app.srcCarouselPos != float32(next) {
		t.Fatal("without artwork, returning from an overview should still center the other artist immediately")
	}
	app.openStageArtist(artists[next].key, srcArtistSources)
	revisit()
	if app.srcRoute != srcRouteArtist || app.srcArtistTab != srcArtistSources || app.srcArtistKey != artists[next].key {
		t.Fatal("returning to source management changed its artist")
	}
	app.srcRoute, app.srcQuery = srcRouteIndex, "Blue"
	revisit()
	if app.srcQuery != "Blue" || app.srcCarouselIdx != next {
		t.Fatal("returning to search reset the query or selection")
	}
}

func TestSourceRosterRevealsEntryOnce(t *testing.T) {
	app := newWallTestApp(t)
	artists := make([]stageArtist, 20)
	for i := range artists {
		artists[i] = app.stageData().artists[0]
		artists[i].key = fmt.Sprintf("artist-%d", i)
		artists[i].artistName = fmt.Sprintf("Artist %d", i)
	}
	last := artists[len(artists)-1]
	app.srcEntranceKey = last.key
	app.srcWall = &sourceWall{}
	const height = 540
	tt := ui.NewTester(func(c *ui.Context) {
		if app.srcWall != nil && app.srcWall.started.IsZero() {
			app.srcWall.started = c.Now()
		}
		app.stageRoster(c, artists, last.key, true)
	}, 280, height)
	tt.SetScale(0.25)
	if _, ok := tt.Find(last.artistName); ok {
		t.Fatal("the last batch should not be built yet")
	}
	tt.Advance(900 * time.Millisecond)
	row, ok := tt.Find(last.artistName)
	if !ok || row.Y < 0 || row.Y+row.H > height {
		t.Fatalf("the selected row was not revealed after loading: %+v", row)
	}
	app.srcWall = nil
	tt.Scroll(row.X+row.W/2, row.Y+row.H/2, 0, -900)
	tt.Frame()
	first, ok := tt.Find(artists[0].artistName)
	if !ok || first.Y < 0 || first.Y+first.H > height {
		t.Fatalf("a rebuild overrode manual scrolling: %+v", first)
	}
}

func TestSourceWallScrollAndKeys(t *testing.T) {
	app := newWallTestApp(t)
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	artists := app.stageData().artists
	start := -1
	enter := func() {
		t.Helper()
		app.navigate("calendar")
		app.navigate("sources")
		tt.Frame()
		if app.srcWall == nil {
			t.Fatal("expected an active entrance")
		}
		if start == app.srcCarouselIdx || app.srcCarouselPos != float32(app.srcCarouselIdx) || app.srcCarouselTarget != app.srcCarouselPos {
			t.Fatal("returning should immediately center a different artist")
		}
		start = app.srcCarouselIdx
		if app.srcWall.covers[0].name != artists[start].artistName || app.srcArtistKey != artists[start].key {
			t.Fatal("the wall and carousel disagree on the selected artist")
		}
	}
	enter()
	tt.Scroll(580, 350, 0, -20)
	if app.srcWall != nil || app.srcCarouselIdx != start {
		t.Fatal("scrolling should dismiss the entrance without moving the carousel")
	}
	enter()
	tt.Key(0, ui.KeyEscape)
	if app.srcWall != nil {
		t.Fatal("Escape should dismiss the entrance without focus")
	}
	enter()
	tt.Key(0, ui.KeyRight)
	want := (start + 1) % len(artists)
	if app.srcWall != nil || app.srcCarouselIdx != want {
		t.Fatal("keyboard navigation should take over from the entrance")
	}
	tt.Key(0, ui.KeyEnter)
	if app.srcRoute != srcRouteArtist || app.srcArtistKey != artists[want].key {
		t.Fatal("Enter did not open the newly selected artist")
	}
}
