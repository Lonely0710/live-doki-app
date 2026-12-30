package views

import (
	"context"
	"log"
	"slices"
	"time"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/cache"
	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/wallart"
)

// A single worker owns the compressed library. Its lifetime is independent
// of Sources navigation: page visits never enqueue downloads or read files.
func (a *App) runWallLibrary(ctx context.Context) {
	library, err := cache.LoadWallArt(a.opt.WallCachePath)
	if err != nil {
		log.Printf("wall-art.json: %v", err)
		library = make(map[string]wallart.Collection)
	}
	restored := make(map[string]wallart.Collection)
	for _, ar := range a.opt.Config.Artists {
		id := avatar.ArtistID(ar)
		if c, ok := library[id]; ok {
			if ctx.Err() != nil {
				return
			}
			c = checkWallArt(c)
			if !wallart.AllowsTourArt(ar.Name) {
				c.Posters = nil
			}
			library[id] = c
			if len(c.Albums)+len(c.Posters) > 0 {
				restored[id] = c
			}
		}
	}
	// Publish the disk snapshot once. A running wall owns its selected
	// covers until the handoff and never reshuffles during restoration.
	if ctx.Err() == nil {
		a.opt.Post(func() {
			if ctx.Err() != nil {
				return
			}
			a.wallPool.restoring = false
			a.wallPool.source = restored
		})
	}
	if a.opt.Config.Avatars == config.AvatarsOff || a.opt.BrandGetter == nil {
		return
	}
	for {
		a.syncWallArt(ctx, library)
		select {
		case <-ctx.Done():
			return
		case <-time.After(12 * time.Hour):
		}
	}
}

func (a *App) syncWallArt(ctx context.Context, library map[string]wallart.Collection) {
	pending := 0
	save := func() {
		if pending == 0 || ctx.Err() != nil {
			return
		}
		if err := cache.SaveWallArt(a.opt.WallCachePath, library); err != nil {
			log.Printf("wall-art.json: %v", err)
			return
		}
		pending = 0
		a.imageCacheChanged()
	}
	targets := a.wallTargets()
	active := make(map[string]bool, len(targets))
	for _, t := range targets {
		active[avatar.ArtistID(t.Artist)] = true
	}
	for id := range library {
		if !active[id] {
			delete(library, id)
			pending++
		}
	}
	wallart.Refresh(ctx, a.opt.BrandGetter, targets, library, a.opt.Now(), func(id string, err error) {
		if err != nil {
			log.Printf("wall-art.json [%s]: %v", id, err)
		}
		library[id] = a.prepareWallArt(ctx, id, library[id])
		pending++
		if pending >= 4 {
			save()
		}
	})
	save()
}

// The official live lists and the same announcement-backed tour pages used
// for artist branding are the only starting points for poster discovery.
func (a *App) wallTargets() []wallart.Target {
	snap := a.opt.Catalog.Snapshot()
	pages := make(map[string][]string)
	add := func(key, raw string) {
		if raw != "" && !slices.Contains(pages[key], raw) {
			pages[key] = append(pages[key], raw)
		}
	}
	for _, st := range a.opt.Scheduler.Statuses() {
		s := st.Config
		if (s.Kind == domain.SourceOfficialSite || s.Kind == domain.SourceAPI) && s.Enabled && s.Layer == domain.LayerLive && s.Artist != "" {
			add(normalize.Key(s.Artist), s.URL)
		}
	}
	for _, sum := range snap.ArtistSummaries(a.today()) {
		for _, tour := range sum.Tours {
			if tour.Name != "" && !isFestivalTour(tour) {
				add(normalize.Key(sum.Artist.Name), tourOfficialURL(snap, sum.Artist.OfficialURL, tour))
			}
		}
	}
	out := make([]wallart.Target, 0, len(a.opt.Config.Artists))
	for _, ar := range a.opt.Config.Artists {
		out = append(out, wallart.Target{Artist: ar, Pages: pages[normalize.Key(ar.Name)]})
	}
	return out
}

// Verify image headers at load time. Full pixel decoding stays demand-driven.
func checkWallArt(c wallart.Collection) wallart.Collection {
	filter := func(group []wallart.Picture, limit int) []wallart.Picture {
		valid := make([]wallart.Picture, 0, min(len(group), limit))
		for _, pic := range group {
			if len(valid) == limit {
				break
			}
			if pic.URL == "" || !pic.ValidHeader() {
				c.CheckedAt = time.Time{}
				continue
			}
			valid = append(valid, pic)
		}
		return valid
	}
	c.Albums = filter(c.Albums, wallart.MaxAlbums)
	c.Posters = filter(c.Posters, wallart.MaxPosters)
	return c
}

func (a *App) prepareWallArt(ctx context.Context, id string, c wallart.Collection) wallart.Collection {
	c = checkWallArt(c)
	a.opt.Post(func() {
		if ctx.Err() != nil {
			return
		}
		if a.wallPool.source == nil {
			a.wallPool.source = make(map[string]wallart.Collection)
		}
		a.wallPool.source[id] = c
	})
	return c
}
