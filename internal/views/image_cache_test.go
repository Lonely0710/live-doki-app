package views

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"livedoki/internal/brand"
	"livedoki/internal/wallart"
)

func imageCacheFixture(t *testing.T) *App {
	t.Helper()
	a := newWallTestApp(t)
	dir := t.TempDir()
	for name, content := range map[string]string{
		"avatars.json": "abc", "brands.json": "efgh", "wall-art.json": "ij",
		"cache.json": "calendar", "prefs.json": "preferences",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.opt.AvatarCachePath = filepath.Join(dir, "avatars.json")
	a.opt.BrandCachePath = filepath.Join(dir, "brands.json")
	a.opt.WallCachePath = filepath.Join(dir, "wall-art.json")
	a.opt.CachePath = filepath.Join(dir, "cache.json")
	a.requestImageCacheStats()
	if s := a.imageCache; !s.Ready || s.Total() != 9 || s.Avatars != 3 || s.Brands != 4 || s.Wall != 2 {
		t.Fatalf("initial image usage %+v", s)
	}
	return a
}

func TestImageCacheClear(t *testing.T) {
	a := imageCacheFixture(t)
	a.opt.Brands.Restore(map[string]brand.Asset{"Amber": {HeroURL: "https://example.com/art.jpg"}})
	a.wallPool.source = map[string]wallart.Collection{"Amber": {}}
	a.wallLibrary["Amber"] = []wallArt{a.wallArt["Amber"]}
	a.cardBitmaps["Amber"] = a.wallArt["Amber"].bmp
	a.stageData()
	a.clearImageCache()
	if s := a.imageCache; !s.Ready || !s.Cleared || s.Failed || s.Busy || s.Total() != 0 {
		t.Fatalf("clear failed: %+v", s)
	}
	if len(a.opt.Avatars.Snapshot())+len(a.opt.Brands.Snapshot())+len(a.wallArt)+len(a.wallPool.source)+len(a.wallLibrary)+len(a.cardBitmaps) != 0 || a.cache.stage != nil {
		t.Fatal("stale image references after clear")
	}
	for name, want := range map[string]string{"cache.json": "calendar", "prefs.json": "preferences"} {
		if data, err := os.ReadFile(filepath.Join(filepath.Dir(a.opt.CachePath), name)); err != nil || string(data) != want {
			t.Fatalf("unrelated %s changed: %q, %v", name, data, err)
		}
	}
	a.images.start(a.opt.Go, func() { t.Fatal("late sync restarted image downloads") })
}

func TestImageCacheClearWaitsForLastWrite(t *testing.T) {
	a := imageCacheFixture(t)
	ui := make(chan func(), 3)
	a.opt.Post = func(f func()) { ui <- f }
	a.opt.Go = func(f func()) { go f() }
	entered, finish := make(chan struct{}), make(chan struct{})
	written := make(chan error, 1)
	a.images.start(a.opt.Go, func() {
		close(entered)
		<-a.images.ctx.Done()
		<-finish
		written <- os.WriteFile(a.opt.WallCachePath, []byte("last checkpoint"), 0600)
		a.imageCacheChanged()
	})
	<-entered
	a.clearImageCache()
	a.clearImageCache()
	close(finish)
	if !a.imageCache.Busy || a.images.ctx.Err() == nil {
		t.Fatal("clear did not notify the writer and return immediately")
	}
	for a.imageCache.Busy {
		select {
		case f := <-ui:
			f()
		case <-time.After(5 * time.Second):
			t.Fatal("clear never completed")
		}
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	usage, err := a.imageFiles().Usage()
	if err != nil || usage.Total() != 0 || !a.imageCache.Cleared {
		t.Fatalf("late write survived clear: %+v %v", usage, err)
	}
}

func TestImageCacheDiscardStaleRead(t *testing.T) {
	a := imageCacheFixture(t)
	var posts []func()
	a.opt.Post = func(f func()) { posts = append(posts, f) }
	a.imageCache.dirty = true
	a.requestImageCacheStats()
	a.requestImageCacheStats()
	if len(posts) != 1 {
		t.Fatal("queued duplicate reads")
	}
	a.clearImageCache()
	posts[1]()
	a.navigate("settings")
	posts[0]()
	if a.imageCache.Total() != 0 || a.imageCache.reading == nil {
		t.Fatal("a pre-clear result displaced a new read")
	}
	posts[2]()
	if a.imageCache.reading != nil || !a.imageCache.Cleared {
		t.Fatal("new read not applied")
	}
}

func TestImageCachePartialFailure(t *testing.T) {
	a := imageCacheFixture(t)
	a.opt.WallCachePath = a.opt.CachePath
	a.navigate("settings")
	if a.imageCache.Ready || !a.imageCache.Failed || a.imageCache.Total() != 7 {
		t.Fatalf("incomplete statistics %+v", a.imageCache)
	}
	a.clearImageCache()
	if !a.imageCache.Failed || a.imageCache.Cleared || a.imageCache.Total() != 0 {
		t.Fatalf("partial clear %+v", a.imageCache)
	}
	if _, err := os.Stat(a.opt.CachePath); err != nil {
		t.Fatal(err)
	}
}
