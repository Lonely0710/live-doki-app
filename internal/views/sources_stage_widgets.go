package views

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
)

type stageHubPillMatch struct{}
type stageViewPillMatch struct{}
type stageArtistTabMatch struct{}

// stageThemeCard wraps content in the artist's signature floating card (.lx-card / .lh-c).
func stageThemeCard(c *ui.Context, t artistTheme, clickable bool, label string, onClick func(), body func()) {
	pt, pr, pb, pl := cardContentPadding(t)
	if clickable {
		b := ui.ButtonBase(c).Column().FillWidth().FillHeight().Padding(pt, pr, pb, pl).Gap(6).
			AlignItems(ui.Start).Justify(ui.Start).Label(label)
		hov := b.Hovered()
		pose := ui.Pose{Scale: 1}
		if hov {
			pose = ui.Pose{Y: -2, Scale: 1.008}
		}
		b.AnimatePose(pose, ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08}})
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			drawThemeCardChrome(p, r, t, hov)
		})
		if b.Children(body).Clicked() && onClick != nil {
			onClick()
		}
		return
	}
	box := ui.Column(c).FillWidth().Padding(pt, pr, pb, pl).Gap(8)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		drawThemeCardChrome(p, r, t, false)
	})
	box.Children(body)
}

func stageDot(c *ui.Context, col ui.Color, size float32, glow bool) ui.Element {
	return ui.Box(c).Size(size, size).Radius(size / 2).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		if glow {
			p.Shadow(r, size/2, 0, 0, 8, 0, col.Alpha(0.75))
		}
		p.Fill(r, col, size/2)
	})
}

func stageStatusColor(st crawler.SourceStatus) ui.Color {
	switch {
	case !st.Config.Enabled:
		return theme.StageSubtle
	case st.State == domain.SyncRunning:
		return theme.StatusInfo
	case st.State == domain.SyncFailed:
		return theme.StatusError
	case st.State == domain.SyncSucceeded && len(st.Warnings) > 0:
		return theme.StageWarn
	case st.State == domain.SyncSucceeded:
		return theme.StatusSuccess
	default:
		return theme.StageSubtle
	}
}

func stageStatusColorForTheme(st crawler.SourceStatus, t artistTheme) ui.Color {
	switch {
	case !st.Config.Enabled:
		return t.cardMuted.Alpha(0.55)
	case st.State == domain.SyncRunning:
		return theme.StatusInfo
	case st.State == domain.SyncFailed:
		return t.errFg
	case st.State == domain.SyncSucceeded && len(st.Warnings) > 0:
		return t.warnFg
	case st.State == domain.SyncSucceeded:
		return t.okCol
	default:
		return t.cardMuted
	}
}

func stageSemanticForTheme(col ui.Color, t artistTheme) (fg, bg ui.Color) {
	switch col {
	case theme.StatusError:
		return t.errFg, t.errBg
	case theme.StatusWarning:
		return t.warnFg, t.warnBg
	case theme.StatusSuccess:
		return t.okCol, t.okCol.Alpha(0.14)
	case theme.TextSecondary:
		return t.cardMuted, t.cardMuted.Alpha(0.14)
	default:
		return col, col.Alpha(0.14)
	}
}

func stageTag(c *ui.Context, s string, fg, bg ui.Color) {
	ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).
		Background(bg).Center().Shrink(0).Children(func() {
		ui.Text(c, s).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func stageStatePill(c *ui.Context, s string, fg, bg ui.Color, icon icons.Name) {
	ui.Row(c).Height(22).Padding(0, 9).Gap(4).Radius(theme.RadiusFull).
		Background(bg).AlignItems(ui.Center).Shrink(0).Children(func() {
		if icon != "" {
			icons.Draw(c, icon, theme.IconXS, fg)
		}
		ui.Text(c, s).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func stageThemedTab(c *ui.Context, label string, count int, active bool, t artistTheme, onClick func()) {
	b := ui.ButtonBase(c).Row().Height(36).Padding(0, 12).Gap(5).AlignItems(ui.Center).Label(label)
	targetFg := t.headerMuted
	if active || b.Hovered() {
		targetFg = t.headerFg
	}
	fg := b.AnimateColor("tab-fg", targetFg, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	if b.Children(func() {
		txt := ui.Text(c, label).FontSize(theme.FontBody).TextColor(fg).SingleLine()
		if active {
			txt.FontWeight(theme.WeightMedium)
		}
		if count >= 0 {
			ui.Text(c, fmt.Sprint(count)).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.headerMuted).SingleLine()
		}
		if active {
			ui.Box(c.Key("artist-tab-ind")).Absolute().Left(10).Right(10).Bottom(0).Height(2.5).
				Radius(2).Background(t.headerAccent).
				Transition(ui.ElementTransition{
					Match:     stageArtistTabMatch{},
					Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.08}},
				})
		}
	}).Clicked() {
		onClick()
	}
}

func stageHeaderStepBtn(c *ui.Context, icon icons.Name, label string, t artistTheme) ui.Element {
	b := ui.ButtonBase(c).Size(24, 24).Radius(12).Center().
		Label(label).Tooltip(label)
	hov := b.Hovered()
	targetBG := t.headerFg.Alpha(0.10)
	targetFg := t.headerMuted
	if hov {
		targetBG = t.headerFg.Alpha(0.18)
		targetFg = t.headerFg
	}
	bg := b.AnimateColor("bg", targetBG, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	fg := b.AnimateColor("fg", targetFg, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	b.Background(bg).Border(1, t.headerFg.Alpha(0.22))
	isPrev := icon == icons.Previous
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
		if isPrev {
			p.StrokePolyline([][2]float32{{cx + 2, cy - 4}, {cx - 2, cy}, {cx + 2, cy + 4}}, 1.6, fg)
		} else {
			p.StrokePolyline([][2]float32{{cx - 2, cy - 4}, {cx + 2, cy}, {cx - 2, cy + 4}}, 1.6, fg)
		}
	})
}

func stageHeaderLogBtn(c *ui.Context, label string, t artistTheme) ui.Element {
	b := ui.ButtonBase(c).Row().Height(28).Padding(0, 11).Gap(5).Radius(theme.RadiusFull).
		AlignItems(ui.Center).Shrink(0).Label(label)
	targetBG := t.headerFg.Alpha(0.10)
	if b.Hovered() {
		targetBG = t.headerFg.Alpha(0.20)
	}
	bg := b.AnimateColor("bg", targetBG, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	b.Background(bg).Border(1, t.headerFg.Alpha(0.22))
	fg := t.headerFg
	return b.Children(func() {
		icons.Draw(c, icons.ExpandLog, theme.IconSM, fg)
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func stageThemedPillBtn(c *ui.Context, label string, icon icons.Name, t artistTheme) ui.Element {
	b := ui.ButtonBase(c).Row().Height(32).Padding(0, 14).Gap(6).Radius(theme.RadiusFull).
		AlignItems(ui.Center).Shrink(0).Label(label)
	targetBG := t.cardBg
	targetBD := t.cardBorder
	targetFg := t.cardInk
	if b.Hovered() {
		targetBG = t.accent
		targetBD = t.accent
		targetFg = t.accentFg
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true}
	bg := b.AnimateColor("bg", targetBG, anim)
	bd := b.AnimateColor("bd", targetBD, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(bg).Border(1.5, bd)
	return b.Children(func() {
		if icon != "" {
			icons.Draw(c, icon, theme.IconSM, fg)
		}
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func stageHubPill(c *ui.Context, label string, count int, alert, active bool, onClick func()) {
	b := ui.ButtonBase(c).Row().Height(26).Padding(0, 11).Gap(5).Radius(theme.RadiusFull).
		AlignItems(ui.Center).Label(label)
	targetFg := theme.StageMuted
	targetCntFg := theme.StageMuted
	if alert {
		targetCntFg = theme.StageError
	}
	if active {
		targetFg = ui.Hex("#FFFFFF")
		targetCntFg = ui.RGBA(255, 255, 255, 0.88)
	} else if b.Hovered() {
		targetFg = ui.RGBA(255, 255, 255, 0.90)
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, NonMotion: true}
	fg := b.AnimateColor("fg", targetFg, anim)
	cntFg := b.AnimateColor("cnt-fg", targetCntFg, anim)
	if b.Children(func() {
		if active {
			ui.Box(c.Key("hub-pill-ind")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Radius(theme.RadiusFull).
				Background(ui.RGBA(255, 255, 255, 0.19)).
				Border(1, ui.RGBA(255, 255, 255, 0.30)).
				InsetShadow(0, 0.9, 0, 0, ui.RGBA(255, 255, 255, 0.42)).
				Shadow(0, 2, 8, -2, ui.RGBA(0, 0, 0, 0.38)).
				ZIndex(-1).
				Transition(ui.ElementTransition{
					Match:     stageHubPillMatch{},
					Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.08}},
				})
		}
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
		if count >= 0 {
			ui.Text(c, fmt.Sprint(count)).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(cntFg).SingleLine()
		}
	}).Clicked() {
		onClick()
	}
}

func stageIconBtn(c *ui.Context, icon icons.Name, label string, fg, hoverFg ui.Color, active, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Size(26, 26).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Disabled(disabled).Shrink(0)
	if !disabled && b.Hovered() {
		b.Background(hoverFg.Alpha(0.12))
		fg = hoverFg
	} else if active {
		fg = hoverFg
	}
	if disabled {
		b.Opacity(0.4)
	}
	return b.Children(func() {
		icons.Draw(c, icon, theme.IconSM, fg)
	})
}

func stageIconBtnRotating(c *ui.Context, icon icons.Name, label string, fg, hoverFg ui.Color, rotating, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Size(26, 26).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Disabled(disabled).Shrink(0)
	if rotating {
		fg = theme.StatusInfo
	} else if !disabled && b.Hovered() {
		b.Background(hoverFg.Alpha(0.12))
		fg = hoverFg
	}
	if disabled && !rotating {
		b.Opacity(0.4)
	}
	return b.Children(func() {
		icons.SyncView(c, icon, theme.IconSM, fg, !disabled && b.Hovered(), rotating)
	})
}

func stageThemedCopyButton(c *ui.Context, key, label, text string, t artistTheme) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(26, 26).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Shrink(0)
	flash := ui.Local(b, "stage-copy-flash", func() copyFlash { return copyFlash{} })
	now := c.Now()
	if b.Clicked() {
		c.WriteClipboard(text)
		flash.until = now.Add(copyFlashDuration)
	}
	copied := !flash.until.IsZero() && now.Before(flash.until)
	if copied {
		c.After(flash.until.Sub(now))
		b.Background(t.okCol.Alpha(0.16))
	} else if b.Hovered() {
		b.Background(t.cardInk.Alpha(0.10))
	}
	return b.Children(func() {
		if copied {
			icons.Draw(c, icons.Checked, theme.IconSM, t.okCol)
		} else {
			fg := t.cardMuted
			if b.Hovered() {
				fg = t.cardInk
			}
			icons.Draw(c, icons.Copy, theme.IconSM, fg)
		}
	})
}

func stageMiniRetry(c *ui.Context, label string, fg ui.Color) ui.Element {
	b := ui.ButtonBase(c).Height(20).Padding(0, 8).Radius(theme.RadiusFull).
		Background(fg.Alpha(0.16)).Center().Shrink(0).Label(label)
	if b.Hovered() {
		b.Background(fg.Alpha(0.28))
	}
	return b.Children(func() {
		ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func (a *App) stageThemedSwitch(c *ui.Context, id, label string, enabled bool, t artistTheme) {
	on := a.srcOn[id]
	if on == nil {
		on = new(bool)
		a.srcOn[id] = on
	}
	*on = enabled
	offBG := t.cardInk.Alpha(0.10)
	if t.isDark {
		offBG = ui.RGBA(255, 255, 255, 0.11)
	}
	liquidSwitchControl(c, "stage-enable:"+id, on, label, t.accent, offBG, t.cardBorder, t.isDark)
	if *on != enabled {
		a.opt.Scheduler.SetEnabled(id, *on)
		if *on {
			a.Refresh(id)
		}
	}
}
