package views

import (
	"context"
	"maps"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/wallart"
)

// The compressed snapshot shares immutable byte slices with the disk worker.
// Only a navigation hint or an actual visit can admit a batch for decoding.
type wallPool struct {
	source                    map[string]wallart.Collection
	restoring, loading, ready bool
	hinted                    bool
	expires                   time.Time
}

const (
	wallAlbumSlots  = 18
	wallPosterSlots = 12
	wallBatchLimit  = wallAlbumSlots + wallPosterSlots
	wallHintTTL     = 10 * time.Second
	wallColdBudget  = 65 * time.Millisecond
)

func (a *App) dropWallPool() {
	a.wallPool = wallPool{}
	clear(a.wallLibrary)
}

type wallPick struct {
	id    string
	pic   wallart.Picture
	album bool
}

// Deal one picture per artist before going around again. Select from
// metadata alone and never disturb a collection being saved by the worker.
func wallPicks(library map[string]wallart.Collection) []wallPick {
	var albums, posters []wallPick
	for id, c := range library {
		for _, pic := range c.Albums {
			albums = append(albums, wallPick{id, pic, true})
		}
		for _, pic := range c.Posters {
			posters = append(posters, wallPick{id, pic, false})
		}
	}
	for _, group := range [][]wallPick{albums, posters} {
		rand.Shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		seen := make(map[string]bool)
		first := 0
		for i, p := range group {
			if !seen[p.id] {
				seen[p.id] = true
				group[first], group[i] = group[i], group[first]
				first++
			}
		}
	}
	n := min(len(albums), max(wallAlbumSlots, wallBatchLimit-len(posters)))
	m := min(len(posters), wallBatchLimit-n)
	return append(albums[:n:n], posters[:m]...)
}

func decodeWallBatch(ctx context.Context, picks []wallPick) map[string][]wallArt {
	// Two bounded workers leave headroom for the carousel and renderer.
	out := make([]wallArt, len(picks))
	var wg sync.WaitGroup
	for worker := range min(2, len(picks)) {
		wg.Go(func() {
			for i := worker; i < len(picks) && ctx.Err() == nil; i += 2 {
				p := picks[i]
				if img := p.pic.Decode(); img != nil {
					out[i] = wallArt{bmp: wallThumbnail(img), url: p.pic.URL, album: p.album}
				}
			}
		})
	}
	wg.Wait()
	byID := make(map[string][]wallArt)
	for i, art := range out {
		if art.bmp != nil {
			id := picks[i].id
			byID[id] = append(byID[id], art)
		}
	}
	return byID
}

// A stationary pointer must not start another decode when the hint expires.
func (a *App) hintWallBatch(hot bool) {
	p := &a.wallPool
	if hot && !p.hinted {
		a.requestWallBatch()
	}
	p.hinted = hot && (p.hinted || p.loading || p.ready)
}

func (a *App) requestWallBatch() {
	p := &a.wallPool
	if p.loading || p.ready || len(p.source) == 0 || a.images.ctx.Err() != nil {
		return
	}
	p.loading = true
	library := maps.Clone(p.source)
	a.opt.Go(func() {
		ctx := a.images.ctx
		if ctx.Err() != nil {
			return
		}
		ready := decodeWallBatch(ctx, wallPicks(library))
		a.opt.Post(func() {
			if ctx.Err() != nil {
				return
			}
			p.loading, p.ready = false, true
			a.wallLibrary = ready
		})
	})
}

// Expire a speculative hover without running a permanent ticker. A consumed
// batch is owned only by the entrance and released on dismissal/navigation.
func (a *App) expireWallHint(c *ui.Context) {
	p := &a.wallPool
	if !p.ready {
		return
	}
	if p.expires.IsZero() {
		p.expires = c.Now().Add(wallHintTTL)
	}
	if remaining := p.expires.Sub(c.Now()); remaining > 0 {
		c.After(remaining)
	} else {
		p.ready = false
		p.expires = time.Time{}
		clear(a.wallLibrary)
	}
}

func (a *App) consumeWallBatch() {
	if !a.wallPool.ready {
		return
	}
	a.wallPool.ready = false
	a.wallPool.expires = time.Time{}
	// Preserve a single card fallback only for an artist without a portrait.
	for id := range a.wallLibrary {
		if a.wallArt[id].bmp == nil {
			if sleeve := a.firstSleeve(id); sleeve.bmp != nil {
				a.wallLibrary[id] = []wallArt{sleeve}
				continue
			}
		}
		delete(a.wallLibrary, id)
	}
}
