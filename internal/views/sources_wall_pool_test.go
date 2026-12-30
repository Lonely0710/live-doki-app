package views

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/avatar"
	"livedoki/internal/wallart"
)

func TestWallBatchBoundedDiverseSelection(t *testing.T) {
	library := make(map[string]wallart.Collection)
	for i := range 21 {
		library[fmt.Sprint(i)] = wallart.Collection{
			Albums: make([]wallart.Picture, 5), Posters: make([]wallart.Picture, 3),
		}
	}
	for range 10 {
		seen := map[bool]map[string]bool{false: {}, true: {}}
		for _, pick := range wallPicks(library) {
			seen[pick.album][pick.id] = true
		}
		if len(seen[true]) != wallAlbumSlots || len(seen[false]) != wallPosterSlots {
			t.Fatalf("batch did not sample different artists within budget: %v", seen)
		}
	}
	noPosters := map[string]wallart.Collection{"one": {Albums: make([]wallart.Picture, 64)}}
	if len(wallPicks(noPosters)) != wallBatchLimit || len(wallPicks(nil)) != 0 {
		t.Fatal("failed to adapt to a sparse library")
	}
}

func wallBatchFixture(t *testing.T) *App {
	t.Helper()
	a := newWallTestApp(t)
	a.preloadCarousel = nil
	data, err := avatar.EncodeForCache(image.NewRGBA(image.Rect(0, 0, 144, 144)))
	if err != nil {
		t.Fatal(err)
	}
	pic := wallart.Picture{Candidate: wallart.Candidate{URL: "https://art.test/cover"}, Data: data}
	a.prepareWallArt(a.images.ctx, "Amber", wallart.Collection{Albums: []wallart.Picture{pic}})
	return a
}

func TestWallBatchHintExpires(t *testing.T) {
	a := wallBatchFixture(t)
	a.hintWallBatch(true)
	tt := ui.NewTester(func(c *ui.Context) {
		a.expireWallHint(c)
		a.hintWallBatch(true)
	}, 180, 100)
	if !a.wallPool.ready || len(a.wallLibrary) != 1 {
		t.Fatal("missing speculative batch")
	}
	tt.Advance(wallHintTTL + time.Millisecond)
	tt.Frame()
	if a.wallPool.ready || len(a.wallLibrary) != 0 {
		t.Fatal("stationary pointer kept artwork alive")
	}
	a.hintWallBatch(false)
	a.hintWallBatch(true)
	if !a.wallPool.ready {
		t.Fatal("a new hover should prepare a new batch")
	}
	a.navigate("sources")
	ui.NewTester(func(c *ui.Context) {
		a.prepareSourceWall(c, a.stageData().artists, 0)
	}, 180, 100)
	if a.srcWall == nil || len(a.srcWall.covers) != 5 || a.wallPool.ready || len(a.wallLibrary) != 0 {
		t.Fatal("selected artwork should belong to the current wall alone")
	}
	a.navigate("calendar")
	if a.srcWall != nil {
		t.Fatal("leaving the page should release the wall")
	}
}

func TestWallBatchColdDeadline(t *testing.T) {
	a := wallBatchFixture(t)
	var decode func()
	a.opt.Go = func(f func()) {
		if decode != nil {
			t.Fatal("duplicate batch during cold load")
		}
		decode = f
	}
	a.navigate("sources")
	tt := ui.NewTester(func(c *ui.Context) {
		if a.srcWall != nil {
			a.prepareSourceWall(c, a.stageData().artists, 0)
			a.showSourceWall(c)
		}
	}, 216, 176)
	if decode == nil || !a.wallPool.loading || a.srcWall == nil || len(a.srcWall.covers) != 0 {
		t.Fatal("direct entry should start a worker without blocking")
	}
	tt.Advance(wallColdBudget + time.Millisecond)
	if a.srcWall == nil || len(a.srcWall.covers) != 4 {
		t.Fatal("did not fall back to the available portraits")
	}
	lead := a.srcWall.covers[0]
	decode()
	tt.Advance(sourceWallDuration / 2)
	if a.srcWall == nil || len(a.srcWall.covers) != 4 || a.srcWall.covers[0].bmp != lead.bmp {
		t.Fatal("late worker replaced moving covers")
	}
	tt.Advance(sourceWallDuration)
	if a.srcWall != nil {
		t.Fatal("slow decode prolonged the entrance")
	}
}

func TestWallBatchCancelledPublication(t *testing.T) {
	a := wallBatchFixture(t)
	var publish func()
	a.opt.Post = func(f func()) { publish = f }
	a.requestWallBatch()
	if publish == nil || !a.wallPool.loading {
		t.Fatal("missing batch result")
	}
	a.images.stop()
	a.dropWallPool()
	publish()
	if a.wallPool.ready || len(a.wallLibrary) != 0 {
		t.Fatal("stale artwork published after clear")
	}
}
