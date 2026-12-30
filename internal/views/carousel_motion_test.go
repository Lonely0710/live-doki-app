package views

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/locales"
)

// Follow the displayed card, not the selected index: changing the index alone
// must not make these checks pass while the old card is still on screen.
func carouselCardX(t *testing.T, tt *ui.Tester, artist string) float64 {
	t.Helper()
	r, ok := tt.Find(artist)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing carousel card for %q, got %+v", artist, r)
	}
	return float64(r.X + r.W/2)
}

func TestCarouselWrapAfterWall(t *testing.T) {
	app := newWallTestApp(t)
	app.navigate("sources")
	app.srcWall.pickArtist = false // Exercise the exact first-to-last wrap after the wall.
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	if app.srcWall == nil {
		t.Fatal("expected the entrance over the carousel")
	}
	tt.Advance(sourceWallDuration + 20*time.Millisecond)
	if app.srcWall != nil {
		t.Fatal("the wall still covers the carousel before the first input")
	}
	artists := app.stageData().artists
	first, last := artists[0], artists[len(artists)-1]
	center := carouselCardX(t, tt, first.artistName)
	left := carouselCardX(t, tt, last.artistName)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(80 * time.Millisecond)
	if x := carouselCardX(t, tt, last.artistName); !(left < x && x < center) {
		t.Fatalf("last card should enter from the left: start %.1f, now %.1f, center %.1f", left, x, center)
	}
	tt.Advance(time.Second)
	if x := carouselCardX(t, tt, last.artistName); math.Abs(x-center) > 1 {
		t.Fatalf("wrapped card settled at %.1f, want center %.1f", x, center)
	}
	if err := tt.Click(locales.SourcesStageOpenArtist()); err != nil {
		t.Fatal(err)
	}
	if app.srcRoute != srcRouteArtist || app.srcArtistKey != last.key {
		t.Fatalf("expected to open %q after wrap, got route %d, artist %q", last.key, app.srcRoute, app.srcArtistKey)
	}
}

func TestCarouselReverseInFlight(t *testing.T) {
	app := newWallTestApp(t)
	app.section = SectionSources
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	artists := app.stageData().artists
	first, next := artists[0], artists[1]
	center := carouselCardX(t, tt, first.artistName)
	right := carouselCardX(t, tt, next.artistName)
	tt.Key(0, ui.KeyRight)
	tt.Advance(80 * time.Millisecond)
	tt.Frame() // Sample the same virtual instant on either side of the reversal.
	before := carouselCardX(t, tt, next.artistName)
	if !(center < before && before < right) {
		t.Fatalf("expected partial movement toward center %.1f from %.1f, got %.1f", center, right, before)
	}
	tt.Key(0, ui.KeyLeft)
	if after := carouselCardX(t, tt, next.artistName); math.Abs(after-before) > 1 {
		t.Fatalf("reversing jumped from %.1f to %.1f without advancing the clock", before, after)
	}
	tt.Advance(40 * time.Millisecond)
	if x := carouselCardX(t, tt, next.artistName); !(center < x && x < right) {
		t.Fatalf("card should still be moving after reversal, got %.1f outside (%.1f, %.1f)", x, center, right)
	}
	tt.Advance(time.Second)
	if x := carouselCardX(t, tt, first.artistName); math.Abs(x-center) > 1 {
		t.Fatalf("original card settled at %.1f after reversal, want %.1f", x, center)
	}
	tt.Key(0, ui.KeyEnter)
	if app.srcRoute != srcRouteArtist || app.srcArtistKey != first.key {
		t.Fatalf("Enter after reversal should open %q, got route %d, artist %q", first.key, app.srcRoute, app.srcArtistKey)
	}
}

func TestCarouselRapidNavigation(t *testing.T) {
	app := newWallTestApp(t)
	app.section = SectionSources
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	artists := app.stageData().artists
	center := carouselCardX(t, tt, artists[0].artistName)
	// Cross the seam in both directions before the cards have time to settle.
	idx := 0
	for i, step := range []int{1, 1, 1, 1, 1, -1, -1, -1} {
		key := ui.KeyRight
		if step < 0 {
			key = ui.KeyLeft
		}
		tt.Key(0, key)
		tt.Advance(35 * time.Millisecond)
		idx = (idx + step + len(artists)) % len(artists)
		if app.srcCarouselIdx != idx {
			t.Fatalf("input %d selected %d, want %d", i+1, app.srcCarouselIdx, idx)
		}
	}
	tt.Advance(time.Second)
	want := artists[idx]
	if x := carouselCardX(t, tt, want.artistName); math.Abs(x-center) > 1 {
		t.Fatalf("%s settled at %.1f, want %.1f", want.artistName, x, center)
	}
	tt.Key(0, ui.KeyEnter)
	if app.srcRoute != srcRouteArtist || app.srcArtistKey != want.key {
		t.Fatalf("Enter after rapid navigation opened %q, want %q", app.srcArtistKey, want.key)
	}
}

func TestCarouselWheelAndTrackpad(t *testing.T) {
	app := newWallTestApp(t)
	app.section = SectionSources
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(0.25)
	card, ok := tt.Find(app.stageData().artists[0].artistName)
	if !ok {
		t.Fatal("missing center card")
	}
	x, y := card.X+card.W/2, card.Y+card.H/2
	for _, d := range []float32{33, 40} {
		tt.Wheel(x, y, 0, d)
		if app.srcCarouselIdx != 1 {
			t.Fatalf("one %.0f DIP notch should select the next artist", d)
		}
		tt.Wheel(x, y, 0, -d)
		if app.srcCarouselIdx != 0 {
			t.Fatal("reversing the wheel should step back immediately")
		}
	}
	tt.Scroll(x, y, 4, 52)
	tt.Scroll(x, y, 32, 0)
	tt.Advance(250 * time.Millisecond)
	tt.Scroll(x, y, 20, 0)
	if app.srcCarouselIdx != 0 {
		t.Fatal("vertical movement and separate gestures must not change cards")
	}
	tt.Scroll(x, y, -24, 0)
	tt.Scroll(x, y, -24, 0)
	if app.srcCarouselIdx != len(app.stageData().artists)-1 {
		t.Fatal("reversing a swipe must start a fresh gesture")
	}
}

func TestCarouselIgnoresMomentum(t *testing.T) {
	app := newWallTestApp(t)
	ev := ui.InputEvent{Kind: ui.InputScroll, DX: 37, Precise: true}
	app.scrollCarousel(ev)
	ev.Momentum = true
	ev.DX = 100
	if !app.scrollCarousel(ev) || app.srcCarouselIdx != 0 || app.srcScrollAcc != 0 {
		t.Fatal("inertia must consume the horizontal gesture without stepping")
	}
	ev.DX, ev.DY = 0, 65
	if app.scrollCarousel(ev) {
		t.Fatal("vertical trackpad movement belongs to the page")
	}
}

func TestCarouselArtworkReuse(t *testing.T) {
	var art carouselArtwork
	var tex *ui.Bitmap
	box := ui.Rect{W: 64, H: 84}
	style := stageIndexTheme()
	var photo *ui.Bitmap
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, _ ui.Rect) {
			tex = art.texture(p, box, style, photo)
			p.Image(tex, box, ui.Contain)
		})
	}, 160, 120)
	original := tex
	box.X += 15.25
	tt.Frame()
	if original == nil || tex != original {
		t.Fatal("motion repainted static artwork")
	}
	check := func(reason string) {
		t.Helper()
		tt.Frame()
		if tex == original {
			t.Fatalf("stale artwork after changing %s", reason)
		}
		original = tex
	}
	style.dotColor = ui.RGB(42, 76, 95)
	check("palette")
	photo = ui.NewCanvas(24, 24).Bitmap()
	check("photo")
	box.W += 12
	check("size")
	tt.SetScale(1.5)
	check("display scale")
}

func TestCarouselDragAcrossCard(t *testing.T) {
	app := newWallTestApp(t)
	app.section = SectionSources
	tt := ui.NewTester(app.View, 1040, 680)
	tt.SetScale(.25)
	artists := app.stageData().artists
	r, ok := tt.Find(artists[0].artistName)
	if !ok {
		t.Fatal("missing spotlight card")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	tt.Move(x-80, y)
	tt.Release(x-80, y)
	tt.Advance(time.Second)
	if app.srcRoute != srcRouteIndex || app.srcCarouselIdx != 1 || math.Abs(carouselCardX(t, tt, artists[1].artistName)-float64(x)) > 1 {
		t.Fatal("dragging a card should settle on its neighbor without opening a detail page")
	}
}
