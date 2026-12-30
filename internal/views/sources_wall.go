package views

import (
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
)

const (
	wallCornerFraction = 0.067
	wallMaskSize       = 192
	sourceWallDuration = 1520 * time.Millisecond
)

// The wall only changes the tint and opacity of these soft gradients.
// Reuse small coverage maps instead of shading each screen pixel several
// times on every frame. Crop the radial maps to preserve a circular falloff.
func wallMask(coverage func(x, y float64) float64) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		const size = wallMaskSize
		img := image.NewRGBA(image.Rect(0, 0, size, size))
		for y := range size {
			for x := range size {
				a := uint8(255*min(1, max(0, coverage((float64(x)+.5)/size, (float64(y)+.5)/size))) + .5)
				img.SetRGBA(x, y, color.RGBA{R: a, G: a, B: a, A: a})
			}
		}
		return ui.NewBitmap(img)
	})
}

var wallGlow = wallMask(func(x, y float64) float64 {
	return 1 - math.Hypot(x-.5, y-.5)/.57
})
var wallEdges = wallMask(func(x, y float64) float64 {
	d := math.Hypot(x-.5, y-.5) / .64
	if d < .58 {
		return .2 * (d - .2) / .38
	}
	return .2 + .72*min(1, (d-.58)/.42)
})
var wallFade = wallMask(func(x, y float64) float64 {
	return 1 - min(y, 1-y)/.22
})
var wallCaption = wallMask(func(x, y float64) float64 {
	const corner = wallCornerFraction
	edge := math.Hypot(max(0, corner-min(x, 1-x)), max(0, y-1+corner))
	return (y - .58) / .42 * min(1, max(0, (corner-edge)*wallMaskSize+.5))
})

type sourceWall struct {
	pickArtist bool
	started    time.Time
	covers     []wallCover
	target     ui.Handle
	sleeve     *ui.Canvas
}

func (a *App) prepareSourceWall(c *ui.Context, artists []stageArtist, artistIdx int) {
	w := a.srcWall
	// Pick from the first live snapshot, even without artwork or animation.
	if w.pickArtist && len(artists) > 0 {
		a.pickSourceArtist(artists)
		w.pickArtist = false
		if a.srcViewMode == srcViewCarousel && !c.Preferences().ReduceMotion {
			a.preloadSourceCards(artists, a.srcCarouselIdx)
		}
	}
	if c.Preferences().ReduceMotion || a.sourceForm.open || len(artists) == 0 || a.opt.ConfigErr != nil {
		a.srcWall = nil
		return
	}
	if w.started.IsZero() {
		w.started = c.Now()
	}
	if w.covers == nil {
		// A direct shortcut may have no hover lead time. Show the opening
		// glow while the worker runs, then freeze one composition. Never
		// wait on a channel or replace artwork in a moving column.
		if left := wallColdBudget - c.Now().Sub(w.started); left > 0 {
			a.requestWallBatch()
			if a.wallPool.loading || a.wallPool.restoring {
				c.After(left)
				return
			}
		}
		focus := a.srcCarouselIdx
		if a.srcRoute == srcRouteArtist {
			focus = artistIdx
		}
		w.covers = a.wallCovers(artists, focus)
		a.consumeWallBatch()
	}
	if len(w.covers) < 3 || c.Now().Sub(w.started) >= sourceWallDuration {
		a.srcWall = nil
	}
}

// Spread font shaping and image uploads over the opaque part of the
// entrance. Dismissing the wall makes every control available immediately.
func (a *App) stageReady(c *ui.Context, delay time.Duration) bool {
	if a.srcWall == nil {
		return true
	}
	if wait := delay - c.Now().Sub(a.srcWall.started); wait > 0 {
		c.After(wait)
		return false
	}
	return true
}

func (a *App) showSourceWall(c *ui.Context) {
	w := a.srcWall
	if w == nil {
		return
	}
	elapsed := c.Now().Sub(w.started)
	// Read the settled carousel card before handing the cover over to it.
	// Only the painter runs at display rate, even over a long source list.
	const settle = 850 * time.Millisecond
	if elapsed < settle {
		c.After(settle - elapsed)
	} else {
		c.After(sourceWallDuration - elapsed)
	}
	target := w.target.Bounds(c)
	top := stageIndexHeaderHeight
	artistPage := a.srcRoute == srcRouteArtist
	if artistPage {
		top = stageArtistHeaderHeight
	}
	c.Root().ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputText, ui.InputPointerDown:
			a.srcWall = nil
		}
	})
	// Keep navigation, search and the toolbar live. A press on the wall
	// itself dismisses it without activating a hidden source action.
	ui.Box(c.Key("sources-music-wall")).Absolute().Top(top).Left(0).Right(0).Bottom(0).
		HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputScroll {
				a.srcWall = nil
				return true
			}
			return false
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			t := float32(p.Now().Sub(w.started)) / float32(sourceWallDuration)
			if t >= 1 || r.W <= 0 || r.H <= 0 {
				return
			}
			if len(w.covers) == 0 {
				p.Fill(r, theme.StageBg, 0)
				p.ImageRegion(wallGlow(), ui.Rect{}, r, ui.ImageOptions{Tint: a.srcHoverAccent.Alpha(0.32 * wallEase(t, 0, 0.04))})
			} else if artistPage {
				p.Clip(r, 0, func() { w.paint(p, r, target, t) })
			} else {
				w.paint(p, r, target, t)
			}
			// Follow display refresh during the short entrance. Software
			// renderers keep the 60 Hz budget even on high-refresh screens.
			if p.Accelerated() {
				p.AnimationFrame()
			} else {
				p.AnimationFrameRate(60)
			}
		})
}

func wallEase(t, start, end float32) float32 {
	x := min(1, max(0, (t-start)/(end-start)))
	return x * x * (3 - 2*x)
}

// Each column has its own travel, in sleeve widths. The center column
// rolls up to the selected artist, while its neighbors run in reverse.
func wallOffset(t float32, col int) float32 {
	depth := float32(math.Abs(float64(col)))
	dir := float32(1)
	if col%2 != 0 {
		dir = -1
	}
	remaining := max(0, 1-t/(0.71+0.025*depth))
	return dir * ((2.24+0.26*depth)*remaining*remaining - 0.34*float32(col%2) - 1.3*wallEase(t, 0.69, 1))
}

func (w *sourceWall) paint(p *ui.Painter, r, target ui.Rect, t float32) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	alpha := 1 - wallEase(t, 0.80, 0.95)
	flanks := 1 - wallEase(t, 0.67, 0.85)
	lift := wallEase(t, 0.61, 0.93)
	glow := w.covers[0].accent
	p.Fill(r, theme.StageBg.Alpha(alpha), 0)
	sideLength := max(r.W, r.H)
	mask := ui.Rect{W: wallMaskSize * r.W / sideLength, H: wallMaskSize * r.H / sideLength}
	mask.X, mask.Y = (wallMaskSize-mask.W)/2, (wallMaskSize-mask.H)/2
	if alpha > 0 {
		p.ImageRegion(wallGlow(), mask, r, ui.ImageOptions{Tint: glow.Alpha(0.42 * alpha)})
	}

	half := min(3, (len(w.covers)-1)/2)
	if r.W < 960 {
		half = min(2, half)
	}
	cols := 2*half + 1
	stride := cols
	if len(w.covers) < 3*cols {
		stride--
	}
	pitch := max(r.W/(float32(cols)-0.82), r.H/4.35)
	pitch *= 1 + 0.19*(1-wallEase(t, 0, 0.62))
	side := pitch * 0.942
	gap := pitch - side
	angle := (-10 + 5*wallEase(t, 0, 0.58)) * (1 - lift)
	// Offset the columns along a diagonal. Keeping the scrolling sleeves
	// upright lets their images and text use the fast axis-aligned path.
	slope := angle * (math.Pi / 180)
	stage := wallStage{p: p, cx: cx, t: t, wall: w, bounds: r}
	// Place the neighbors in pairs on either side of the lead sleeve.
	for slot := range cols {
		col := (slot + 1) / 2
		if slot%2 != 0 {
			col = -col
		}
		depth := float32(math.Abs(float64(col)))
		x := cx + float32(col)*pitch*(1+0.24*(1-wallEase(t, 0, 0.32)))
		opacity := flanks * (1 - 0.06*depth) * wallEase(t+0.08-0.018*depth, 0, 0.22)
		if opacity < 0.005 {
			continue
		}
		y := cy + pitch*wallOffset(t, col) + (x-cx)*slope
		cover := w.covers[slot]
		h := cover.height(side)
		if slot != 0 {
			stage.draw(cover, x, y, side, h, opacity)
		}
		for _, direction := range []int{-1, 1} {
			d := float32(direction)
			edge := y + d*h/2
			for row := 1; (edge-cy)*d < r.H/2+r.W*0.12; row++ {
				idx := wrapIdx(slot+row*stride*direction, len(w.covers))
				tile := w.covers[idx]
				th := tile.height(side)
				ty := edge + d*(gap+th/2)
				edge = ty + d*th/2
				if (ty-cy)*d+th/2 < -r.H/2-r.W*0.12 {
					continue
				}
				stage.draw(tile, x, ty, side, th, opacity)
			}
		}
	}
	if alpha > 0 {
		p.ImageRegion(wallEdges(), mask, r, ui.ImageOptions{Tint: theme.StageBg.Alpha(alpha)})
		for _, f := range []float32{0, .77} {
			band := ui.Rect{X: r.X, Y: r.Y + r.H*f, W: r.W, H: r.H * .23}
			p.ImageRegion(wallFade(), ui.Rect{Y: f * wallMaskSize, W: wallMaskSize, H: .23 * wallMaskSize}, band, ui.ImageOptions{Tint: theme.StageBg.Alpha(.92 * alpha)})
		}
	}

	lead := w.covers[0]
	x := cx
	y := cy + pitch*wallOffset(min(t, 0.69), 0)
	width, height := side, lead.height(side)
	if target.W > 0 && target.H > 0 && lead.focused {
		x += (target.X + target.W/2 - x) * lift
		y += (target.Y + target.H/2 - y) * lift
		width += (target.W - width) * lift
		height += (target.H - height) * lift
	}
	opacity := (1 - wallEase(t, 0.88, 1)) * wallEase(t+0.08, 0, 0.22)
	if lift > 0 {
		box := ui.Rect{X: x - width/2, Y: y - height/2, W: width, H: height}
		p.Shadow(box, 20, 0, 8, 44, -5, glow.Alpha(0.58*opacity*lift))
	}
	// Only the lead tilts into the carousel. Pivot about its own center
	// so the rotation does not move it into a neighboring column.
	stage.turn = ui.Rotation(0.6 * angle)
	stage.draw(lead, x, y, width, height, opacity)
}

func (s wallCover) height(side float32) float32 {
	w, h := s.bmp.Size()
	return side * float32(h) / float32(w)
}

type wallStage struct {
	bounds ui.Rect
	wall   *sourceWall
	p      *ui.Painter
	turn   ui.Transform
	cx, t  float32
}

func (stage wallStage) draw(s wallCover, x, y, width, height, alpha float32) {
	if alpha < 0.005 {
		return
	}
	p := stage.p
	r := ui.Rect{X: x - width/2, Y: y - height/2, W: width, H: height}
	// The side columns never rotate. Reject their off-screen rows
	// before shaping captions or touching album textures.
	if stage.turn == (ui.Transform{}) && (r.X+r.W < stage.bounds.X || r.Y+r.H < stage.bounds.Y ||
		r.X > stage.bounds.X+stage.bounds.W || r.Y > stage.bounds.Y+stage.bounds.H) {
		return
	}
	rad := width * wallCornerFraction
	p.Transform(stage.turn, x, y, func() {
		w, h := s.bmp.Size()
		sw, sh := float32(w), float32(h)
		opts := ui.ImageOptions{Tint: theme.CloudWhite.Alpha(alpha)}
		if float32(math.Abs(float64(height-width*sh/sw))) > 0.01 {
			// Only the lead sleeve changes aspect ratio during handoff.
			rad = min(20, rad)
			scale := min(sw/width, sh/height)
			src := ui.Rect{X: (sw - width*scale) / 2, Y: (sh - height*scale) / 2, W: width * scale, H: height * scale}
			// Rasterize in the sleeve's local space. The outer rotation
			// then samples a texture instead of generating a new clip mask.
			cv := stage.wall.sleeve
			if cv == nil {
				cv = ui.NewCanvas(w, h)
				stage.wall.sleeve = cv
			}
			part := ui.Rect{W: src.W, H: src.H}
			cv.Draw(p, func(cp *ui.Painter) {
				cp.Clip(part, rad*scale, func() { cp.ImageRegion(s.bmp, src, part, ui.ImageOptions{}) })
			})
			p.ImageRegion(cv.Bitmap(), part, r, opts)
		} else {
			p.ImageRegion(s.bmp, ui.Rect{}, r, opts)
		}
		// One reflection crosses the lacquered sleeves as the wall settles.
		shine := (stage.t-0.49)*17 - (x-stage.cx)/width
		if shine > -1 && shine < 1 {
			k := (shine + 1) * 0.5
			p.FillGradient(r, ui.LinearGradient{Angle: 115, Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: max(0, k-0.38)},
				{Color: theme.CloudWhite.Alpha(0.16 * alpha * (1 - shine*shine)), At: k},
				{Color: ui.Transparent, At: min(1, k+0.23)},
			}}, rad)
		}
		// Let the first frame upload the sleeves before shaping their
		// captions. The short fade follows the same entrance curve.
		ink := alpha * wallEase(stage.t, 0, .05) * (1 - wallEase(stage.t, 0.65, 0.80))
		if s.name != "" && ink > 0 {
			caption := ui.Rect{X: r.X, Y: r.Y + .57*r.H, W: r.W, H: .43 * r.H}
			p.ImageRegion(wallCaption(), ui.Rect{Y: .57 * wallMaskSize, W: wallMaskSize, H: .43 * wallMaskSize}, caption, ui.ImageOptions{Tint: theme.StageBg.Alpha(.82 * ink)})
			label := ui.Span{Text: s.name, Lang: "ja", Size: theme.FontTitleMd, Weight: theme.WeightBold, Color: theme.CloudWhite.Alpha(ink)}
			tw, th := p.MeasureText(0, label)
			if s.album {
				tw += 26
			}
			k := min(1, width*0.85/max(tw, 1), width/195)
			tx, ty := r.X+width*0.075, r.Y+r.H-th*k-width*0.06
			if s.album {
				d := 21 * k
				disc := ui.Rect{X: tx, Y: ty + (th*k-d)/2, W: d, H: d}
				p.Fill(disc, theme.StageBg.Alpha(ink), d/2)
				p.Stroke(disc, theme.CloudWhite.Alpha(0.6*ink), d/2, 1)
				p.Fill(ui.Rect{X: disc.X + d*0.3, Y: disc.Y + d*0.3, W: d * 0.4, H: d * 0.4}, s.accent.Alpha(ink), d/5)
				tx += d + 5*k
			}
			p.Transform(ui.Scaling(k, k), tx, ty, func() { p.RichText(tx, ty, 0, label) })
		}
		p.Stroke(r, theme.CloudWhite.Alpha(0.17*alpha), rad, 1)
	})
}
