package views

import (
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
)

// enterSlideTransition slides a newly entered view cleanly into place at full
// opacity with no exiting ghost copy behind it, avoiding text double-exposure.
func enterSlideTransition(dir int, dist float32) ui.ElementTransition {
	if dir == 0 {
		return ui.ElementTransition{Duration: -1}
	}
	x := dist
	if dir < 0 {
		x = -dist
	}
	return ui.ElementTransition{
		Position: true,
		Duration: 160 * time.Millisecond,
		Ease:     ui.EaseOut,
		Enter:    &ui.Motion{X: x, Opacity: 1},
	}
}

// pageTransition only moves the incoming content. Keeping the sheet, scroll
// viewport and glass at their final size avoids relayout and scaled clip masks.
func pageTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Position: true,
		Duration: 150 * time.Millisecond,
		Ease:     ui.EaseOut,
		Enter:    &ui.Motion{Y: 8, Opacity: 1},
	}
}

func drawerTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Animation:    &ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.04}},
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{X: 18, Opacity: 0},
		Exit:         &ui.Motion{X: 14, Opacity: 0},
	}
}

func scrimTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     180 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

func popoverTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Animation:    &ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.06}},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Y: -6, Scale: 0.96, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: -4, Scale: 0.97, Opacity: 0, Flip: true},
	}
}

func dialogTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Animation:    &ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.06}},
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Y: 12, Scale: 0.96, Opacity: 0},
		Exit:         &ui.Motion{Y: 8, Scale: 0.97, Opacity: 0},
	}
}

func collapseTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     200 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Collapse: true, Opacity: 0},
		Exit:         &ui.Motion{Collapse: true, Opacity: 0},
	}
}

func toastTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Animation:    &ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.06}},
		ExitDuration: 140 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Y: 14, Scale: 0.94, Opacity: 0},
		Exit:         &ui.Motion{Y: 10, Scale: 0.96, Opacity: 0},
	}
}

// scrollEdgeFade applies a linear alpha mask to scroll content so it fades
// cleanly directly into Liquid Glass or paper surfaces without painting a
// milky white haze strip over the backdrop.
func scrollEdgeFade(el ui.Element, bottomFade bool) ui.Element {
	opaque := ui.RGB(0, 0, 0)
	stops := []ui.GradientStop{
		{Color: ui.Transparent, At: 0},
		{Color: opaque, At: 0.035},
	}
	if bottomFade {
		stops = append(stops,
			ui.GradientStop{Color: opaque, At: 0.95},
			ui.GradientStop{Color: ui.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
	}
	return el.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: stops})
}

// paintLiquidSwitch paints the unified macOS Tahoe Liquid Glass switch track
// and elongated press-stretching glass lens thumb shared across the app.
func paintLiquidSwitch(p *ui.Painter, r ui.Rect, pos, press, hov float32, offBG, onBG, borderCol ui.Color, onDark bool) {
	tr := r.H / 2
	if pos > 0.01 {
		p.Shadow(r, tr, 0, 1, 10, -2, onBG.Alpha(0.38*pos))
	}
	p.Fill(r, offBG.Mix(onBG.Alpha(0.92), pos), tr)
	if pos > 0.01 {
		p.Clip(r, tr, func() {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.RGBA(255, 255, 255, 0.22*pos), At: 0},
					{Color: ui.Transparent, At: 0.52},
					{Color: ui.RGBA(0, 0, 0, 0.10*pos), At: 1},
				},
			}, 0)
		})
	}
	rimCol := borderCol.Alpha(0.22).Mix(ui.RGBA(255, 255, 255, 0.36), pos)
	if onDark {
		rimCol = ui.RGBA(255, 255, 255, 0.18+0.16*pos+0.08*hov)
	}
	p.Stroke(r, rimCol, tr, 1)

	const pad = float32(2)
	kh := r.H - 2*pad
	kw := kh * (1.36 + 0.16*press)
	kx := r.X + pad + pos*(r.W-2*pad-kw)
	knob := ui.Rect{X: kx, Y: r.Y + pad, W: kw, H: kh}
	kr := kh / 2
	p.Shadow(knob, kr, 0, 1.5, 5, -1, ui.RGBA(0, 0, 0, 0.28+0.08*press))
	topCol := ui.RGBA(255, 255, 255, 0.96).Mix(ui.RGBA(255, 255, 255, 0.44), press)
	botCol := ui.RGBA(236, 240, 248, 0.90).Mix(ui.RGBA(255, 255, 255, 0.28), press)
	p.Clip(knob, kr, func() {
		p.FillGradient(knob, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: topCol, At: 0},
				{Color: botCol, At: 1},
			},
		}, 0)
	})
	p.Stroke(knob, ui.RGBA(255, 255, 255, 0.88-0.12*press), kr, 0.9)
}

func liquidSwitchControl(c *ui.Context, key string, on *bool, label string, accent, offBG, borderCol ui.Color, onDark bool) ui.Element {
	sw := ui.SwitchBase(c.Key(key), on).Size(42, 22).Radius(11).Shrink(0).Label(label)
	pos := sw.AnimateTo("knob", b2f(*on), ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.14}})
	press := sw.AnimateTo("press", b2f(sw.Pressed()), ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut})
	hov := sw.AnimateTo("hov", b2f(sw.Hovered()), ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
	return sw.Draw(func(p *ui.Painter, r ui.Rect) {
		paintLiquidSwitch(p, r, pos, press, hov, offBG, accent, borderCol, onDark)
	})
}

func colorAnimFast() ui.Animation {
	return ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true}
}

func (a *App) styleElevatedSelectedPill(p ui.Element) ui.Element {
	if a.usesGlassVisual() {
		return p.Background(theme.SidebarSelectedGlass).
			InsetShadow(0, 0, 0, 0.6, theme.SidebarSelectedRim).
			Shadow(0, 1, 3, 0, theme.SidebarSelectedShadow)
	}
	return p.Background(theme.CloudWhite).
		InsetShadow(0, 0, 0, 1, theme.PaperRim).
		Shadow(0, 1, 3, 0, theme.ShadowSubtle)
}
