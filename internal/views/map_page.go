package views

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"livedoki/internal/geo"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// selectPref chooses a prefecture for the inspector ("" for all Japan).
func (a *App) selectPref(name string) {
	switch {
	case name != "" && a.mapPref == "":
		a.inspDir = 1
	case name == "" && a.mapPref != "":
		a.inspDir = -1
	default:
		a.inspDir = 0
	}
	a.mapPref = name
	a.entryID = ""
	a.filterOpen = false
	a.inspector = true
}

// stepPref chooses the next (dir 1) or previous prefecture with shows.
func (a *App) stepPref(st mapStats, dir int) {
	prefs := st.prefs()
	if len(prefs) == 0 {
		return
	}
	i := -1
	for j, p := range prefs {
		if p == a.mapPref {
			i = j
		}
	}
	switch {
	case i < 0 && dir < 0:
		i = len(prefs) - 1
	case i < 0:
		i = 0
	default:
		i = (i + dir + len(prefs)) % len(prefs)
	}
	a.selectPref(prefs[i])
}

func (a *App) mapPage(c *ui.Context) {
	st, gen := a.mapStatsWithGen()
	ui.Column(c).Grow(1).Shrink(1).FillWidth().Padding(14, theme.ContentPadding, 16, theme.ContentPadding).Gap(10).Children(func() {
		a.mapHeading(c, st)
		card(c).Grow(1).Shrink(1).MinHeight(0).Background(mapSea).Clip().Children(func() {
			a.mapCanvas(c, st, gen)
			a.mapLegend(c, st)
			a.mapControls(c)
		})
	})
}

var (
	mapSea      = theme.CloudWhite.Mix(theme.SurfaceMuted, 0.5)
	mapLand     = theme.SurfaceMuted.Mix(theme.MistGray, 0.55)
	mapLandHot  = theme.LiveCoral.Mix(theme.AccentTint, 0.25)
	mapBorder   = theme.CloudWhite
	mapInsetCol = theme.MistGray
)

// prefColor shades a prefecture by its count of shows: Warm Spotlight
// for one, toward Live Coral for the busiest.
func prefColor(n, most int) ui.Color {
	if n == 0 {
		return mapLand
	}
	t := float32(0.15)
	if most > 1 {
		t += 0.85 * float32(math.Log(float64(n))/math.Log(float64(most)))
	}
	return theme.AccentTint.Mix(mapLandHot, t)
}

// markerRadius grows with the count, gently.
func markerRadius(n int) float32 {
	return min(8+2.6*float32(math.Sqrt(float64(n))), 19)
}

// mapCanvas is the map itself: drag to move it, scroll (or ⌘ and the
// trackpad) to zoom, click a prefecture or its marker to list its shows.
// With the focus, ←/→ choose among the prefectures holding shows, + and −
// zoom, 0 shows the whole country and Esc goes back to it.
func (a *App) mapCanvas(c *ui.Context, st mapStats, statsGen uint64) {
	m := &a.mapCam
	jp := geo.Japan()
	box := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Focusable().Role(ui.RoleImage).
		Label(locales.MapControlTooltip())
	if m.pressed {
		box.Cursor(ui.CursorGrabbing)
	} else if m.hover >= 0 {
		box.Cursor(ui.CursorPointer)
	} else {
		box.Cursor(ui.CursorGrab)
	}
	box.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll {
			return false
		}
		if ev.Precise && ev.Mods&(ui.Cmd|ui.Ctrl) == 0 {
			// Two fingers on a trackpad move the map, as in Maps.
			m.pan(-ev.DX, -ev.DY)
			return true
		}
		m.stopSmoothZoom()
		m.zoomAt(float32(math.Pow(1.0025, float64(-ev.DY))), ev.X, ev.Y)
		return true
	})
	x, y, over := box.PointerPosition()
	if box.Pressed() {
		if !m.pressed {
			m.pressed, m.moved = true, 0
		}
	} else {
		m.pressed = false
	}
	if dx, dy, ok := box.Dragged(); ok && (dx != 0 || dy != 0) {
		m.moved += float32(math.Abs(float64(dx)) + math.Abs(float64(dy)))
		m.pan(dx, dy)
	}
	if box.DoubleClicked() {
		if over {
			m.zoomAtSmooth(2, x, y)
		}
	} else if box.Clicked() && m.moved < 4 {
		if !over { // Enter or Space with the focus: the next prefecture
			a.stepPref(st, 1)
		} else if i := m.hitPref(st, statsGen, x, y); i >= 0 {
			a.selectPref(jp.Prefectures[i].Name)
		} else {
			a.selectPref("")
		}
	}
	switch {
	case box.Shortcut(0, ui.KeyRight), box.Shortcut(0, ui.KeyDown):
		a.stepPref(st, 1)
	case box.Shortcut(0, ui.KeyLeft), box.Shortcut(0, ui.KeyUp):
		a.stepPref(st, -1)
	case box.Shortcut(0, ui.KeyEqual), box.Shortcut(ui.Shift, ui.KeyEqual):
		m.zoomAtSmooth(1.5, m.box.W/2, m.box.H/2)
	case box.Shortcut(0, ui.KeyMinus):
		m.zoomAtSmooth(1/1.5, m.box.W/2, m.box.H/2)
	case box.Shortcut(0, ui.Key0):
		m.resetSmooth()
	case box.Shortcut(0, ui.KeyEscape) && (a.mapPref != "" || a.entryID != ""):
		a.selectPref("")
	}
	// Ensure logical camera is initialized before driving smooth visual spring.
	m.camera(ui.Rect{W: m.box.W, H: m.box.H})
	if m.smoothCam {
		anim := ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.04}}
		m.visZoom = box.AnimateTo("map-zoom", m.zoom, anim)
		m.visCenter.X = box.AnimateTo("map-cx", m.center.X, anim)
		m.visCenter.Y = box.AnimateTo("map-cy", m.center.Y, anim)
		if math.Abs(float64(m.visZoom-m.zoom)) < 0.002 &&
			math.Abs(float64(m.visCenter.X-m.center.X)) < 0.25 &&
			math.Abs(float64(m.visCenter.Y-m.center.Y)) < 0.25 {
			m.visZoom = m.zoom
			m.visCenter = m.center
			m.smoothCam = false
		}
	} else {
		m.visZoom = box.Jump("map-zoom", m.zoom)
		m.visCenter.X = box.Jump("map-cx", m.center.X)
		m.visCenter.Y = box.Jump("map-cy", m.center.Y)
	}
	m.hover = -1
	if over {
		m.hover = m.hitPref(st, statsGen, x, y)
	}
	if m.hover >= 0 {
		m.lastHover = m.hover
	}
	tipAlpha := box.AnimateTo("map-tip-alpha", b2f(m.hover >= 0), ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	selected := a.mapHighlight()
	focus := box.FocusVisible()
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		m.box = r
		a.drawMap(p, r, st, statsGen, selected, tipAlpha)
		if focus {
			p.FocusRing(ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, [4]float32{theme.CardRadius, theme.CardRadius, theme.CardRadius, theme.CardRadius})
		}
	})
}

// mapHighlight is the prefecture the inspector shows: the chosen one, or
// the one of the chosen show.
func (a *App) mapHighlight() map[string]bool {
	out := map[string]bool{}
	if e, ok := a.snap.Entry(a.entryID); ok {
		for _, p := range a.entryPrefectures(e) {
			out[p] = true
		}
	}
	if a.mapPref != "" && a.mapPref != mapUnknown {
		out[a.mapPref] = true
	}
	return out
}

func (a *App) drawMap(p *ui.Painter, r ui.Rect, st mapStats, statsGen uint64, selected map[string]bool, tipAlpha float32) {
	m := &a.mapCam
	jp := geo.Japan()
	s, ox, oy := m.drawCamera(r)
	curZoom := m.zoom
	if m.visZoom > 0 {
		curZoom = m.visZoom
	}
	m.updateOutlines(r, s, ox, oy)

	// The enclosing card already clips the entire canvas to its rounded border.

	// The inset of the Nansei Islands.
	in := jp.Inset
	ir := ui.Rect{X: ox + in.X*s, Y: oy + in.Y*s, W: in.W * s, H: in.H * s}
	p.Fill(ir, theme.CloudWhite.Alpha(0.6), 8)
	p.StrokeDashed(ir, mapInsetCol, 8, 1)
	p.Text(ir.X+10, ir.Y+8, locales.MapInset(), theme.FontMicro, theme.TextSecondary)

	width := min(max(s*2.2, 0.6), 1.6)
	for i, pr := range jp.Prefectures {
		n := len(st.byPref[pr.Name])
		col := prefColor(n, st.max)
		if i == m.hover {
			col = col.Mix(theme.InkCharcoal, 0.08)
		}
		p.FillPath(m.paths[i], col)
		p.StrokePath(m.paths[i], width, mapBorder)
	}
	for i, pr := range jp.Prefectures {
		if selected[pr.Name] {
			p.StrokePath(m.paths[i], 2, theme.LiveCoral)
		} else if i == m.hover {
			p.StrokePath(m.paths[i], 1.2, theme.InkCharcoal.Alpha(0.35))
		}
	}
	// The markers, laid out so none covers another, the busiest last
	// so they draw on top. One pushed off its capital keeps a dot
	// there and a leader line to it.
	ms := m.cachedMarkers(st, statsGen, r)
	// The leaders belong to this draw, as the outlines do: a frame's
	// paint may run more than once, and a path reset under an earlier
	// run paints the later one's lines.
	lead := new(ui.Path)
	for _, mk := range ms {
		if mk.moved() {
			lead.MoveTo(mk.ax, mk.ay)
			lead.LineTo(mk.x, mk.y)
		}
	}
	p.StrokePath(lead, 1.2, theme.InkCharcoal.Alpha(0.45))
	for _, mk := range ms {
		if mk.moved() {
			p.Fill(ui.Rect{X: mk.ax - 3.5, Y: mk.ay - 3.5, W: 7, H: 7}, theme.CloudWhite, 3.5)
			p.Fill(ui.Rect{X: mk.ax - 2.5, Y: mk.ay - 2.5, W: 5, H: 5}, theme.LiveCoral, 2.5)
		}
	}
	for _, mk := range ms {
		i, n, cx, cy, rad := mk.pref, mk.n, mk.x, mk.y, mk.r
		// Leave room for the shadow and, on the right, a prefecture label.
		// Culling only here keeps the full collision layout and hit order.
		const shadowPad, labelPad = 12, 160
		if cx-rad-shadowPad > r.X+r.W || cx+rad+labelPad < r.X ||
			cy-rad-shadowPad > r.Y+r.H || cy+rad+shadowPad < r.Y {
			continue
		}
		pr := jp.Prefectures[i]
		ring := theme.CloudWhite
		if selected[pr.Name] {
			ring = theme.InkCharcoal
		}
		p.Shadow(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, rad, 0, 1, 4, 0, theme.InkCharcoal.Alpha(0.25))
		p.Fill(ui.Rect{X: cx - rad - 1.5, Y: cy - rad - 1.5, W: 2*rad + 3, H: 2*rad + 3}, ring, rad+1.5)
		fill := theme.LiveCoral
		if i == m.hover {
			fill = fill.Mix(theme.InkCharcoal, 0.15)
		}
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, fill, rad)
		markerSize := float32(theme.FontMicro)
		if rad >= 14 {
			markerSize = theme.FontCaption
		}
		label := ui.Span{Text: fmt.Sprint(n), Font: theme.FontMono, Size: markerSize, Weight: theme.WeightBold, Color: theme.CloudWhite}
		w, h := p.MeasureText(0, label)
		p.RichText(cx-w/2, cy-h/2, 0, label)
		// Names show once the map is large enough to fit them.
		if curZoom >= 2.2 || selected[pr.Name] {
			name := ui.Span{Text: prefLabel(pr.Name), Size: theme.FontMicro, Weight: theme.WeightSemi, Color: theme.InkCharcoal}
			nw, nh := p.MeasureText(0, name)
			lr := ui.Rect{X: cx + rad + 4, Y: cy - nh/2 - 2, W: nw + 10, H: nh + 4}
			if a.usesGlassVisual() {
				glass.Paint(p, lr, 6, theme.FloatingControlMaterial())
				p.Stroke(lr, theme.FloatingEdge, 6, 0.8)
			} else {
				p.Fill(lr, theme.CloudWhite.Alpha(0.9), 6)
			}
			p.RichText(lr.X+5, lr.Y+2, 0, name)
		}
	}
	// The prefecture under the pointer, named in the top-left corner with fade-out.
	tipIdx := m.hover
	if tipIdx < 0 && tipAlpha > 0.01 {
		tipIdx = m.lastHover
	}
	if tipIdx >= 0 && tipIdx < len(jp.Prefectures) && tipAlpha > 0.01 {
		pr := jp.Prefectures[tipIdx]
		text := prefLabel(pr.Name)
		if n := len(st.byPref[pr.Name]); n > 0 {
			text += locales.MapPrefShows(n)
		} else {
			text += locales.MapNoLive()
		}
		textCol := theme.CloudWhite.Alpha(tipAlpha)
		if a.usesGlassVisual() {
			textCol = theme.InkCharcoal.Alpha(tipAlpha)
		}
		span := ui.Span{Text: text, Size: theme.FontCaption, Weight: theme.WeightSemi, Color: textCol}
		w, h := p.MeasureText(0, span)
		tr := ui.Rect{X: r.X + 14, Y: r.Y + 14, W: w + 18, H: h + 10}
		rad := (h + 10) / 2
		if a.usesGlassVisual() {
			glass.Paint(p, tr, rad, glass.Glass{Style: glass.Regular})
			p.Stroke(tr, theme.FloatingEdge.Alpha(tipAlpha), rad, 0.8)
		} else {
			p.Fill(tr, theme.InkCharcoal.Alpha(0.85*tipAlpha), rad)
		}
		p.RichText(tr.X+9, tr.Y+5, 0, span)
	}
}

// mapLegend is the key at the bottom-left corner of the map, opposite the
// bottom-center zoom controls and clear of the floating inspector.
func (a *App) mapLegend(c *ui.Context, st mapStats) {
	leg := ui.Column(c).Absolute().Left(14).Bottom(14).Padding(10, 12).Gap(6).Radius(theme.CardRadius).
		Shadow(0, 4, 14, -2, theme.FloatingShadow).Clip()
	if a.usesGlassVisual() {
		leg.Material(theme.FloatingControlMaterial()).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
			Border(1, theme.FloatingEdge)
	} else {
		leg.Background(theme.CloudWhite).Border(1, theme.PaperRim)
	}
	leg.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			caption(c, locales.MapLegendLess())
			for _, t := range []int{1, 2, 4, 8} {
				most := max(st.max, 8)
				ui.Box(c).Size(18, 10).Radius(theme.RadiusXS).Background(prefColor(t*most/8, most))
			}
			caption(c, locales.MapLegendMore())
			ui.Box(c).Width(6)
			dot(c, theme.LiveCoral, 10)
			caption(c, locales.MapLegendCount())
		})
		if n := len(st.unknown); n > 0 {
			b := ui.ButtonBase(c).Row().Gap(6).AlignItems(ui.Center).Padding(2, 4).Radius(theme.RadiusXS).Label(locales.MapUnknownButton(n))
			switch {
			case b.Pressed():
				b.Background(theme.Pressed)
			case b.Hovered():
				b.Background(theme.Hover)
			}
			if b.Children(func() {
				caption(c, locales.MapUnknownCaption(n))
			}).Clicked() {
				a.selectPref(mapUnknown)
			}
		}
	})
}

// mapControls is the bottom-center horizontal floating zoom pill (Map B):
// zoom out, current zoom readout that resets to national view, and zoom in.
func (a *App) mapControls(c *ui.Context) {
	m := &a.mapCam
	const pillW = 112
	bar := ui.Row(c).Absolute().LeftPercent(50).Bottom(14).Width(pillW).Margin(0, 0, 0, -pillW/2).
		Padding(4).Gap(3).AlignItems(ui.Center).Justify(ui.Center).
		Radius(theme.RadiusFull).Shadow(0, 4, 14, -2, theme.FloatingShadow)
	if a.usesGlassVisual() {
		bar.Material(theme.FloatingControlMaterial()).Border(1, theme.FloatingEdge).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim)
	} else {
		bar.Background(theme.CloudWhite).Border(1, theme.PaperRim)
	}
	bar.Children(func() {
		if pillIconButton(c, icons.ZoomOut, locales.MapZoomOut(), btnGhost, btnMD, false, m.zoom <= mapMinZoom).Clicked() {
			m.zoomAtSmooth(1/1.5, m.box.W/2, m.box.H/2)
		}
		resetDisabled := m.zoom <= mapMinZoom
		reset := ui.ButtonBase(c).Height(28).Width(38).Padding(0, 4).Radius(theme.RadiusFull).Center().
			Label(locales.MapReset()).Tooltip(locales.MapReset()).Disabled(resetDisabled)
		if !resetDisabled {
			switch {
			case reset.Pressed():
				reset.Background(theme.GlassPressed)
			case reset.Hovered():
				reset.Background(theme.GlassHover)
			}
		} else {
			reset.Opacity(theme.DisabledOpacity)
		}
		if reset.Children(func() {
			ui.Text(c, mapZoomLabel(m.zoom)).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightSemi)
		}).Clicked() {
			m.resetSmooth()
		}
		if pillIconButton(c, icons.ZoomIn, locales.MapZoomIn(), btnGhost, btnMD, false, m.zoom >= mapMaxZoom).Clicked() {
			m.zoomAtSmooth(1.5, m.box.W/2, m.box.H/2)
		}
	})
}

func mapZoomLabel(z float32) string {
	rounded := math.Round(float64(z)*10) / 10
	if math.Abs(rounded-math.Round(rounded)) < 0.05 {
		return fmt.Sprintf("%.0f×", rounded)
	}
	return fmt.Sprintf("%.1f×", rounded)
}
