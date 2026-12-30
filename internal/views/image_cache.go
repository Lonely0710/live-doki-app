package views

import (
	"context"
	"log"
	"sync"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/cache"
)

// The UI owns imageCacheState. A worker reads all three sizes together, so
// rendering settings never touches the file system.
type imageCacheState struct {
	Avatars, Brands, Wall        int64
	Ready, Busy, Cleared, Failed bool
	dirty                        bool
	reading                      *cache.ImageFiles // identity rejects results from before a clear
}

func (s imageCacheState) Total() int64 { return s.Avatars + s.Brands + s.Wall }

// Register jobs before dispatch. Stopping the group closes admission before
// Wait, including refreshes queued by a calendar sync or its retry timer.
type imageJobs struct {
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	wg     sync.WaitGroup
}

func (j *imageJobs) start(dispatch func(func()), fn func()) {
	j.mu.Lock()
	if j.ctx.Err() != nil {
		j.mu.Unlock()
		return
	}
	j.wg.Add(1)
	j.mu.Unlock()
	dispatch(func() {
		defer j.wg.Done()
		if j.ctx.Err() == nil {
			fn()
		}
	})
}

func (j *imageJobs) stop() {
	j.mu.Lock()
	j.cancel()
	j.mu.Unlock()
}

func (a *App) imageFiles() cache.ImageFiles {
	return cache.ImageFiles{Avatars: a.opt.AvatarCachePath, Brands: a.opt.BrandCachePath, Wall: a.opt.WallCachePath}
}

func (a *App) requestImageCacheStats() {
	s := &a.imageCache
	if s.Busy || s.reading != nil || (s.Ready || s.Failed) && !s.dirty {
		return
	}
	files := a.imageFiles()
	s.reading, s.dirty = &files, false
	if files == (cache.ImageFiles{}) {
		*s = imageCacheState{Ready: true}
		return
	}
	a.opt.Go(func() {
		usage, err := files.Usage()
		if err != nil {
			log.Printf("image cache: %v", err)
		}
		a.opt.Post(func() {
			if s.reading != &files {
				return
			}
			s.reading = nil
			s.Avatars, s.Brands, s.Wall = usage.Avatars, usage.Brands, usage.Wall
			s.Ready, s.Failed = err == nil, err != nil
			s.Cleared = s.Cleared && err == nil && usage.Total() == 0
			if s.dirty {
				a.requestImageCacheStats()
			}
		})
	})
}

// Background downloads and atomic replacements can change the totals while
// settings is open. Coalesce writes instead of statting each frame.
func (a *App) imageCacheChanged() {
	a.opt.Post(func() {
		if a.images.ctx.Err() != nil {
			return
		}
		a.imageCache.dirty = true
		if a.section == SectionSettings {
			a.requestImageCacheStats()
		}
	})
}

func (a *App) clearImageCache() {
	s := &a.imageCache
	if s.Busy || s.Total() == 0 {
		return
	}
	s.Busy, s.reading, s.Failed = true, nil, false
	a.images.stop()
	files := a.imageFiles()
	a.opt.Go(func() {
		// A last checkpoint can finish while cancellation propagates. Delete
		// only after all three writers have returned, never on the UI thread.
		a.images.wg.Wait()
		err := files.Clear()
		if err != nil {
			log.Printf("clear image cache: %v", err)
		}
		after, statErr := files.Usage()
		if statErr != nil {
			log.Printf("image cache: %v", statErr)
		}
		failed := err != nil || statErr != nil || after.Total() != 0
		a.opt.Post(func() {
			a.opt.Avatars.Clear()
			a.opt.Brands.Clear()
			a.colors = a.artistColors()
			clear(a.bitmaps)
			clear(a.cardBitmaps)
			clear(a.featheredBitmaps)
			clear(a.brandVis)
			a.brandByHost = nil
			a.brandHostVer = -1
			a.cache.stage = nil
			a.srcWall = nil
			a.preloadCarousel = nil
			clear(a.wallArt)
			a.dropWallPool()
			*s = imageCacheState{Avatars: after.Avatars, Brands: after.Brands, Wall: after.Wall, Ready: true, Failed: failed, Cleared: !failed}
		})
	})
}

func (a *App) artistColors() map[string]ui.Color {
	resolved := a.opt.Avatars.Palette(a.opt.Config.Artists)
	colors := make(map[string]ui.Color, len(resolved))
	for id, c := range resolved {
		colors[id] = ui.RGB(c.R, c.G, c.B)
	}
	return colors
}
