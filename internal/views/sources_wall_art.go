package views

import (
	"context"
	"image"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/theme"
	"livedoki/internal/wallart"
)

type wallArt struct {
	bmp   *ui.Bitmap
	url   string
	album bool
}

// Build small textures off the UI thread. The cache also holds 1000px
// originals, which would cost several times as much to upload on entry.
func wallThumbnail(src image.Image) *ui.Bitmap {
	b := src.Bounds()
	side := max(384, b.Dx(), b.Dy())
	w, h := max(1, b.Dx()*384/side), max(1, b.Dy()*384/side)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if side > 384 {
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	} else {
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	}
	// Bake the alpha into the four corners once. Rotating a separate
	// rounded clip for every moving cover otherwise rasterizes a new
	// full-size mask on each frame.
	r := min(float64(w)*wallCornerFraction, float64(min(w, h))/2)
	for y := 0; y < int(math.Ceil(r)); y++ {
		for x := 0; x < int(math.Ceil(r)); x++ {
			coverage := r + 0.5 - math.Hypot(r-float64(x)-0.5, r-float64(y)-0.5)
			if coverage >= 1 {
				continue
			}
			for _, u := range [...]int{x, w - 1 - x} {
				for _, v := range [...]int{y, h - 1 - y} {
					off := dst.PixOffset(u, v)
					for j := range 4 {
						dst.Pix[off+j] = uint8(float64(dst.Pix[off+j])*max(0, coverage) + 0.5)
					}
				}
			}
		}
	}
	return ui.NewBitmap(dst)
}

func wallPortrait(av avatar.Avatar) wallArt {
	if av.Image == nil || av.Image.Bounds().Empty() {
		return wallArt{}
	}
	return wallArt{bmp: wallThumbnail(av.Image), url: av.URL, album: av.Source == avatar.SourceITunes}
}

func wallPoster(id string, asset brand.Asset) wallArt {
	if !strings.HasPrefix(id, "tour:") || asset.HeroURL == "" ||
		brand.IsGenericShareImage(asset.HeroURL) || !brand.IsUsableHero(asset.HeroImage) {
		return wallArt{}
	}
	// Leave wide site previews and banners out of the poster columns.
	b := asset.HeroImage.Bounds()
	if b.Dx()*4 > b.Dy()*5 || b.Dy() > 2*b.Dx() {
		return wallArt{}
	}
	return wallArt{bmp: wallThumbnail(asset.HeroImage), url: asset.HeroURL}
}

const warmArtistLimit = 24

func (a *App) warmSourceWall(ctx context.Context) {
	// Lighting and small wall thumbnails are needed immediately. Defer
	// HD copies until the first visit tells us which cards are nearby.
	a.preloadCarousel = func(ids []string) { a.opt.Go(func() { a.warmCards(ctx, ids) }) }
	a.opt.Go(func() {
		if ctx.Err() != nil {
			return
		}
		wallGlow()
		wallEdges()
		wallFade()
		wallCaption()
		stageGlowMask()
		art := make(map[string]wallArt)
		for id, av := range a.opt.Avatars.Snapshot() {
			if ctx.Err() != nil {
				return
			}
			if img := wallPortrait(av); img.bmp != nil {
				art[id] = img
			}
		}
		for id, asset := range a.opt.Brands.Snapshot() {
			if ctx.Err() != nil {
				return
			}
			if img := wallPoster(id, asset); img.bmp != nil {
				art[id] = img
			}
		}
		if len(art) > 0 {
			a.opt.Post(func() {
				if ctx.Err() != nil {
					return
				}
				for id, img := range art {
					// A newer OnChange, even a removal, wins over this batch.
					if _, updated := a.wallArt[id]; !updated {
						a.wallArt[id] = img
					}
				}
			})
		}
		// Resolve the artist-specific faces on this worker. Font.Metrics
		// uses the same font store as layout without building a view.
		for i, ar := range a.opt.Config.Artists {
			if i >= warmArtistLimit || ctx.Err() != nil {
				break
			}
			t := stageThemeFor(ar.Name, theme.LiveCoral)
			face := ui.Font{Family: t.displayFont, Size: theme.FontCaption, Weight: t.displayWeight, Italic: t.displayItalic}
			face.Metrics()
			face.Size = carouselNameSize(ar.Name)
			face.Metrics()
			ui.Font{Family: t.monoFont, Size: theme.FontMicro}.Metrics()
			ui.Font{Family: t.monoFont, Size: theme.FontMicro, Weight: theme.WeightMedium}.Metrics()
			ui.Font{Family: t.monoFont, Size: theme.FontCaption, Weight: theme.WeightSemi}.Metrics()
		}
	})
}

// Start at the lead sleeve, then alternate sides. Never make the UI wait
// for a batch: a dismissal or a jump can still fill any entry on demand.
func (a *App) preloadSourceCards(artists []stageArtist, focus int) {
	if a.preloadCarousel == nil || len(artists) == 0 {
		return
	}
	ids := make([]string, 0, min(warmArtistLimit, len(artists)))
	for i := range cap(ids) {
		offset := (i + 1) / 2
		if i%2 == 0 {
			offset = -offset
		}
		ids = append(ids, artists[wrapIdx(focus+offset, len(artists))].artistID)
	}
	a.preloadCarousel(ids)
	a.preloadCarousel = nil
}

func (a *App) warmCards(ctx context.Context, ids []string) {
	photos, brands := a.opt.Avatars, a.opt.Brands
	pv, bv := photos.Version(), brands.Version()
	// Bound speculative HD allocation even with a large custom catalogue.
	remainingPixels := 20 << 20
	// Publish the visible cards first. The rest cover a quick reversal
	// or a run of consecutive advances on either side.
	visible := min(5, len(ids))
	for _, batch := range [][]string{ids[:visible], ids[visible:]} {
		n := len(batch)
		cards := make(map[string]*ui.Bitmap, n)
		visuals := make(map[string]*stageBrandVisual, n)
		for _, id := range batch {
			if ctx.Err() != nil {
				return
			}
			if av, ok := photos.Get(id); ok && av.Image != nil {
				b := av.Image.Bounds()
				if pixels := b.Dx() * b.Dy(); pixels <= remainingPixels {
					cards[id] = cardBackdrop(av.Image)
					if cards[id] != nil {
						remainingPixels -= pixels
					}
				}
			}
			if asset, ok := brands.Get(id); ok {
				visual := prepareBrandVisual(asset)
				visual.prepareCardLogo()
				visuals[id] = visual
			}
		}
		if len(cards)+len(visuals) == 0 {
			continue
		}
		a.opt.Post(func() {
			if ctx.Err() != nil {
				return
			}
			if photos.Version() == pv {
				for id, bmp := range cards {
					if _, exists := a.cardBitmaps[id]; !exists {
						a.cardBitmaps[id] = bmp
					}
				}
			}
			if brands.Version() == bv {
				for id, visual := range visuals {
					if a.brandVis[id] == nil {
						a.brandVis[id] = visual
					}
				}
			}
		})
	}
}

type wallCover struct {
	wallArt
	artist  string
	name    string
	accent  ui.Color
	focused bool
}

// Freeze the selection for a single entrance. A sync can change the next
// wall, but must not shuffle covers under a moving column.
func (a *App) wallCovers(artists []stageArtist, focus int) []wallCover {
	var covers, portraits, albums, posters []wallCover
	seen := make(map[string]bool)
	for i := range artists {
		sa := &artists[wrapIdx(focus+i, len(artists))]
		add := func(art wallArt, poster, lead bool) {
			if art.bmp == nil || (art.url != "" && seen[art.url]) {
				return
			}
			seen[art.url] = true
			c := wallCover{wallArt: art, artist: sa.artistID, name: sa.artistName, accent: sa.accent, focused: lead}
			switch {
			case poster:
				// Posters carry their own lettering.
				c.name = ""
				posters = append(posters, c)
			case lead:
				covers = append(covers, c)
			case art.album:
				albums = append(albums, c)
			default:
				portraits = append(portraits, c)
			}
		}
		portrait := a.wallArt[sa.artistID]
		if portrait.bmp == nil && i == 0 {
			portrait = a.firstSleeve(sa.artistID)
		}
		add(portrait, false, i == 0)
		allowPosters := wallart.AllowsTourArt(sa.artistName)
		for _, art := range a.wallLibrary[sa.artistID] {
			if art.album || allowPosters {
				add(art, !art.album, false)
			}
		}
		if !allowPosters {
			continue
		}
		last := ""
		for _, show := range sa.shows {
			if show.Tour != "" && show.Tour != last {
				last = show.Tour
				add(a.wallArt[tourBrandKey(show.Tour)], true, false)
			}
		}
	}

	// Each column sees a mix, even if there are many more albums than
	// artists. Sampling without replacement also works for a small library.
	for _, group := range [][]wallCover{albums, portraits, posters} {
		rand.Shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		// Deal one random sleeve per artist before any artist gets a
		// second slot in this category, regardless of catalogue size.
		used := make(map[string]bool)
		next := 0
		for i, c := range group {
			if !used[c.artist] {
				used[c.artist] = true
				group[i], group[next] = group[next], group[i]
				next++
			}
		}
	}
	capacity := min(7*6, len(covers)+len(portraits)+len(albums)+len(posters))
	for len(covers) < capacity {
		pools := []*[]wallCover{&albums, &portraits, &posters, &albums, &portraits, &albums, &posters}
		// Rotate the mix so seven-column windows do not get entire columns
		// of the same artwork type.
		start := rand.IntN(len(pools))
		for offset := range pools {
			pool := pools[(start+offset)%len(pools)]
			if len(*pool) == 0 || len(covers) == capacity {
				continue
			}
			items := *pool
			j := nextWallCover(items, covers, capacity)
			items[0], items[j] = items[j], items[0]
			covers = append(covers, items[0])
			*pool = items[1:]
		}
	}
	return covers
}

// A row spans up to seven slots. Leave an extra pair for the staggered
// columns and check both sides of the loop, including the hero at slot 0.
// Fall back to the widest available gap when the library is small.
func nextWallCover(items, placed []wallCover, size int) int {
	const gap = 10
	best, widest := 0, 0
	for i, item := range items {
		distance := gap
		for j, other := range placed {
			d := len(placed) - j
			if (d < distance || size-d < distance) && item.artist == other.artist {
				distance = min(d, size-d)
			}
		}
		if distance == gap {
			return i
		}
		if distance > widest {
			best, widest = i, distance
		}
	}
	return best
}

// Use the same fallback for a missing portrait on the wall and in the carousel.
func (a *App) firstSleeve(id string) wallArt {
	for _, art := range a.wallLibrary[id] {
		if art.album {
			return art
		}
	}
	return wallArt{}
}
