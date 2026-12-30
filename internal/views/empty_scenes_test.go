package views

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func TestEmptyScenes(t *testing.T) {
	scenes := []emptyScene{sceneSearch, sceneShows, sceneDay, sceneArtists, sceneJapan, sceneRegion}
	titles := []string{locales.CalendarNoResults(), locales.CalendarEmptyTitle(), locales.InspectorEmptyTitle(), locales.ArtistsEmptyTitle(), locales.MapEmptyTitle(), locales.MapPrefEmptyTitle()}
	for _, name := range scenes {
		moves := false
		for _, layer := range sceneLayers()[name] {
			if layer.image == nil || layer.W <= 0 || layer.H <= 0 || len(layer.Frames) != 0 && len(layer.Frames) != sceneFrames {
				t.Fatalf("invalid layer in %s", name)
			}
			if len(layer.Frames) > 0 && layer.Frames[0] != layer.Frames[sceneFrames/4] {
				moves = true
			}
		}
		if !moves {
			t.Fatalf("no motion in %s", name)
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(theme.CloudWhite).Center().Children(func() {
			for i := 0; i < 6; i += 3 {
				ui.Row(c).Children(func() {
					for j := i; j < i+3; j++ {
						ui.Column(c).Size(300, 232).Center().Children(func() {
							emptyState(c, scenes[j], titles[j], "")
						})
					}
				})
			}
		})
	}, 900, 464)
	tt.Frame()
	snapshot(t, tt, "six-states.png")
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(1350 * time.Millisecond)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("no animation after advancing the native clock")
	}
	snapshot(t, tt, "six-states-motion.png")
}

func TestSingerPortrait(t *testing.T) {
	app := mapApp(t)
	ids := []string{"a", "b", "c", "d"}
	app.colors = map[string]ui.Color{
		"a": theme.LiveCoral,
		"b": ui.Hex("#268C94"),
		"c": ui.Hex("#B8446A"),
		"d": ui.Hex("#D88A24"),
	}
	seen := map[int]int{}
	for colIdx, id := range ids {
		pose := app.defaultAvatarIndex(id)
		if _, ok := seen[pose]; !ok {
			seen[pose] = colIdx
		}
	}
	if len(seen) != defaultAvatarPoseCount {
		t.Fatalf("expected all %d avatar poses in preview, got %d", defaultAvatarPoseCount, len(seen))
	}
	const (
		padX   = 18
		gapX   = 18
		colW   = 224
		width  = 2*padX + 4*colW + 3*gapX
		height = 386
	)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Center().Padding(18, padX).Gap(gapX).Background(theme.CloudWhite).Children(func() {
			for _, id := range ids {
				ui.Column(c).Width(colW).Center().Gap(14).Children(func() {
					app.avatarView(c, id, id, 224)
					app.avatarView(c, id, id, 64)
					app.avatarView(c, id, id, 34)
				})
			}
		})
	}, width, height)
	tt.Frame()
	if len(app.avatarSVGs) != len(ids) {
		t.Fatalf("expected %d cached avatar palettes, got %d", len(ids), len(app.avatarSVGs))
	}
	snapshot(t, tt, "singers.png")
	beforeImg := tt.Image()
	before := bytes.Clone(beforeImg.Pix)
	stride := beforeImg.Stride
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	after := tt.Image().Pix
	if bytes.Equal(before, after) {
		t.Fatal("no avatar animation after advancing the native clock")
	}
	for pose, colIdx := range seen {
		x0 := padX + colIdx*(colW+gapX)
		x1 := x0 + colW
		changed := false
		for y := 0; y < height && !changed; y++ {
			off0 := y*stride + x0*4
			off1 := y*stride + x1*4
			if !bytes.Equal(before[off0:off1], after[off0:off1]) {
				changed = true
			}
		}
		if !changed {
			t.Fatalf("pose %d (col %d) did not animate after 900ms", pose, colIdx)
		}
	}
	snapshot(t, tt, "singers-motion.png")

	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	still := bytes.Clone(tt.Image().Pix)
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if !bytes.Equal(still, tt.Image().Pix) {
		t.Fatal("avatar animated despite ReduceMotion=true")
	}
}

func TestNativeEmptyPages(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.View, 1100, 680)
	check := func(name, title string) {
		t.Helper()
		tt.Frame()
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
		if !tt.HasText(title) {
			t.Errorf("%s missing %q", name, title)
		}
		snapshot(t, tt, name+".png")
	}
	app.mode = int(ModeAgenda)
	check("empty-list", locales.CalendarEmptyTitle())
	app.query = "nobody"
	check("empty-search", locales.CalendarNoResults())
	if err := tt.Click(locales.SearchClear()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.query != "" {
		t.Fatal("broom did not clear the search")
	}
	app.mode = int(ModeMonth)
	app.inspector = true
	check("empty-day", locales.InspectorEmptyTitle())
	app.section = SectionMap
	check("empty-japan", locales.MapEmptyTitle())
	app.mapPref = "東京"
	check("empty-region", locales.MapPrefEmptyTitle())
	app.section = SectionArtists
	app.inspector = false
	check("empty-artists", locales.ArtistsEmptyTitle())
}

func TestNativeArtistAndTicketPages(t *testing.T) {
	app := mapApp(t)
	app.section = SectionArtists
	tt := ui.NewTester(app.View, 1100, 680)
	tt.Frame()
	snapshot(t, tt, "artists-without-photos.png")
	poses := map[int]bool{}
	for _, ar := range app.snap.Artists {
		pose := app.defaultAvatarIndex(ar.ID)
		poses[pose] = true
		app.pins[ar.ID] = true
		tt.Frame()
		if pose != app.defaultAvatarIndex(ar.ID) {
			t.Fatal("pinning changed portrait")
		}
	}
	if len(poses) != min(len(app.snap.Artists), defaultAvatarPoseCount) {
		t.Fatal("repeated pose before exhausting variants")
	}
	app.section = SectionCalendar
	for _, entry := range app.snap.Entries {
		if entry.Kind == domain.EntryLotteryClose {
			app.showEntry(entry.ID)
			tt.Frame()
			tt.Advance(320 * time.Millisecond)
			tt.Frame()
			if !tt.HasText(locales.EntryKindLotteryOpen()) || !tt.HasText(locales.EntryKindLotteryClose()) {
				t.Fatal("ticket timeline not visible")
			}
			snapshot(t, tt, "tickets.png")
			return
		}
	}
	t.Fatal("missing demo lottery")
}

func TestEmptyScenesMascotSizeConsistency(t *testing.T) {
	scenes := []emptyScene{sceneShows, sceneSearch, sceneDay, sceneArtists, sceneJapan, sceneRegion}
	for _, s := range scenes {
		w := emptySceneWidth(s)
		if w <= 0 || w > 280 {
			t.Fatalf("%s display width %.1f out of inspector-safe bounds (0, 280]", s, w)
		}
		effQuills := w * emptySceneQuillsRatio(s)
		if math.Abs(float64(effQuills-emptyMascotQuillsW)) > float64(emptyMascotQuillsW)*0.02 {
			t.Fatalf("%s effective quills width %.2f exceeds 2%% tolerance from canonical %.2f", s, effQuills, emptyMascotQuillsW)
		}
	}
}
