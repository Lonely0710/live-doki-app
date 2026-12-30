package views

import (
	"context"
	"log"
	"time"

	"livedoki/internal/cache"
)

// Start syncs due sources on launch and then on each source's interval,
// and looks up the artists' avatars in the background.
func (a *App) Start(ctx context.Context) {
	context.AfterFunc(ctx, a.images.stop)
	a.warmPortraits(a.images.ctx)
	a.warmSourceWall(a.images.ctx)
	a.requestImageCacheStats()
	if a.opt.WallCachePath != "" {
		a.wallPool.restoring = true
		a.images.start(func(f func()) { go f() }, func() { a.runWallLibrary(a.images.ctx) })
	}
	a.opt.Scheduler.Start(ctx)
	a.refreshAvatars(a.images.ctx, true)
	a.refreshBrands(a.images.ctx)
	// The cache restored before the first frame may already hold deadlines.
	a.notifyDeadlines()
	// Deadlines can enter the reminder window while the app is idle in the
	// menu bar, with no sync due: check again every half hour. Avatars of a
	// site that was down are retried on the same tick.
	go func() {
		t := time.NewTicker(30 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				a.opt.Post(a.notifyDeadlines)
				a.refreshAvatars(a.images.ctx, false)
			}
		}
	}()
}

// refreshAvatars checks the cached pictures (only when asked) and retries
// the ones that failed. Store.Fetch skips the ones already found, so a site
// that came back gets its pictures without a restart; the disk cache is
// written only when the store actually changed or legacy entries need migration.
func (a *App) refreshAvatars(ctx context.Context, revalidate bool) {
	g := a.opt.AvatarGetters
	if g.Pictures == nil {
		return
	}
	a.images.start(a.opt.Go, func() {
		ran := false
		if revalidate {
			ran = a.opt.Avatars.Revalidate(ctx, g, a.opt.Config.Artists)
		}
		if a.opt.Avatars.Fetch(ctx, g, a.opt.Config.Artists) {
			ran = true
		}
		if ran {
			a.saveAvatarsIfDirty()
		}
	})
}

// saveAvatarsIfDirty writes avatars.json only when Store.Version() moved
// since the last successful save or when legacy entries need one-time migration.
func (a *App) saveAvatarsIfDirty() {
	save := a.opt.SaveAvatars
	if save == nil {
		return
	}
	a.avatarMu.Lock()
	defer a.avatarMu.Unlock()
	ver := a.opt.Avatars.Version()
	if ver == a.avatarSavedVer && !a.opt.Avatars.NeedsMigration() {
		return
	}
	if err := save(a.opt.Avatars.Snapshot()); err != nil {
		log.Printf("avatars.json: %v", err)
		return
	}
	a.avatarSavedVer = ver
	a.opt.Avatars.ClearMigration()
	a.imageCacheChanged()
}

// refreshBrands fetches each artist's and tour/festival's public official-site
// logo, favicon, key visual, and theme color in the background, respecting
// robots.txt and the 7-day TTL.
func (a *App) refreshBrands(ctx context.Context) {
	if ctx.Err() != nil || a.opt.BrandGetter == nil || a.opt.Brands == nil {
		return
	}
	targets := a.collectTourBrandTargets()
	a.images.start(a.opt.Go, func() {
		if a.opt.Brands.FetchTargets(ctx, a.opt.BrandGetter, targets, false) {
			a.saveBrandsIfDirty()
		}
	})
}

func (a *App) saveBrandsIfDirty() {
	save := a.opt.SaveBrands
	if save == nil || a.opt.Brands == nil {
		return
	}
	a.brandMu.Lock()
	defer a.brandMu.Unlock()
	ver := a.opt.Brands.Version()
	if ver == a.brandsSavedVer {
		return
	}
	if err := save(a.opt.Brands.Snapshot()); err != nil {
		log.Printf("brands.json: %v", err)
		return
	}
	a.brandsSavedVer = ver
	a.imageCacheChanged()
}

// saveCache keeps the announcements of this sync for the next launch. It
// runs on the syncing goroutine, never on the UI thread.
func (a *App) saveCache() {
	if a.opt.CachePath == "" {
		return
	}
	a.cacheMu.Lock()
	defer a.cacheMu.Unlock()
	a.opt.Catalog.PruneSources(a.keepCachedSource)
	state := a.opt.Scheduler.RefreshState()
	if err := cache.SaveWithRefresh(a.opt.CachePath, a.opt.Version, a.opt.Catalog.Announcements(), state); err != nil {
		log.Printf("cache: %v", err)
	}
}

// keepCachedSource retains announcements for configured sources (even
// when temporarily disabled by the user), and drops deleted sources.
func (a *App) keepCachedSource(id string) bool {
	for _, st := range a.opt.Scheduler.Statuses() {
		if st.Config.ID == id {
			return true
		}
	}
	return false
}

// Refresh syncs the given sources (all enabled when none) in the
// background.
func (a *App) Refresh(ids ...string) {
	s := a.opt.Scheduler
	if len(ids) == 0 && s.Running() {
		return
	}
	a.opt.Go(func() {
		if len(ids) == 1 {
			s.RefreshSource(context.Background(), ids[0])
		} else {
			s.RunOnce(context.Background(), ids...)
		}
		a.opt.Post(func() {})
	})
}
