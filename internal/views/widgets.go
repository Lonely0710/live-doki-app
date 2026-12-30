package views

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// Unified pill button family (10-B).
type btnVariant int

const (
	btnPrimary btnVariant = iota
	btnSecondary
	btnGhost
	btnDestructive
	btnDestructiveSoft
)

type btnSize int

const (
	btnSM btnSize = 26
	btnMD btnSize = 30
	btnLG btnSize = 34
)

func sizeIcon(size btnSize) float32 {
	switch size {
	case btnSM:
		return theme.IconSM
	case btnLG:
		return theme.IconLG
	}
	return theme.IconMD
}

func sizePadX(size btnSize) float32 {
	switch size {
	case btnSM:
		return 10
	case btnLG:
		return 16
	}
	return 13
}

func sizeFont(size btnSize) float32 {
	if size == btnSM {
		return theme.FontCaption
	}
	return theme.FontBody
}

func stylePillVariant(b ui.Element, variant btnVariant, active, disabled bool) {
	switch variant {
	case btnPrimary:
		b.Background(theme.Action)
		if !disabled {
			switch {
			case b.Pressed():
				b.Background(theme.Action.Mix(theme.InkCharcoal, 0.16))
			case b.Hovered():
				b.Background(theme.Action.Mix(theme.InkCharcoal, 0.08))
			}
		}
	case btnDestructive:
		b.Background(theme.Destructive)
		if !disabled {
			switch {
			case b.Pressed():
				b.Background(theme.DestructivePressed)
			case b.Hovered():
				b.Background(theme.DestructiveHover)
			}
		}
	case btnDestructiveSoft:
		switch {
		case !disabled && b.Pressed():
			b.Background(theme.Destructive.Alpha(0.18))
		case !disabled && b.Hovered():
			b.Background(theme.DestructiveTint)
		}
	case btnSecondary:
		b.Background(theme.GlassFieldFill).Border(1, theme.PaperRim).
			InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim).
			Shadow(0, 1, 2, 0, theme.ShadowSubtle)
		if !disabled {
			switch {
			case active:
				b.Background(theme.GlassSelected).Border(1, theme.LiveCoral.Alpha(0.24))
			case b.Pressed():
				b.Background(theme.Pressed)
			case b.Hovered():
				b.Background(theme.CloudWhite).Border(1, theme.Hairline)
			}
		}
	default: // btnGhost
		switch {
		case active:
			b.Background(theme.GlassSelected)
		case !disabled && b.Pressed():
			b.Background(theme.GlassPressed)
		case !disabled && b.Hovered():
			b.Background(theme.GlassHover)
		}
	}
	if disabled {
		b.Opacity(theme.DisabledOpacity)
	}
}

func pillButton(c *ui.Context, label string, variant btnVariant, size btnSize, icon icons.Name, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Height(float32(size)).Padding(0, sizePadX(size)).Gap(6).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Label(label).Disabled(disabled).Shrink(0)
	stylePillVariant(b, variant, false, disabled)
	hot := !disabled && (b.Hovered() || b.FocusVisible())
	fg := theme.InkCharcoal
	icFg := fg
	bold := false
	switch variant {
	case btnPrimary, btnDestructive:
		fg = theme.CloudWhite
		icFg = fg
		bold = true
	case btnDestructiveSoft:
		fg = theme.DestructiveText
		icFg = fg
	default:
		if hot {
			icFg = theme.CoralText
		}
	}
	return b.Children(func() {
		if icon != "" {
			icons.DrawHot(c, icon, sizeIcon(size), icFg, hot)
		}
		t := ui.Text(c, label).FontSize(sizeFont(size)).TextColor(fg).SingleLine()
		if bold {
			t.FontWeight(theme.WeightMedium)
		}
	})
}

func pillIconButton(c *ui.Context, name icons.Name, label string, variant btnVariant, size btnSize, active, disabled bool) ui.Element {
	h := float32(size)
	b := ui.ButtonBase(c).Size(h, h).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Disabled(disabled).Shrink(0)
	stylePillVariant(b, variant, active, disabled)
	hot := !disabled && (b.Hovered() || b.FocusVisible())
	fg := theme.InkCharcoal
	switch {
	case variant == btnPrimary || variant == btnDestructive:
		fg = theme.CloudWhite
	case variant == btnDestructiveSoft && (b.Hovered() || b.Pressed()):
		fg = theme.DestructiveText
	case variant == btnDestructiveSoft:
		fg = theme.TextSecondary
	case name == icons.Broom && !disabled:
		fg = theme.CoralText
	case active || hot:
		fg = theme.CoralText
	}
	return b.Children(func() {
		icons.DrawHot(c, name, sizeIcon(size), fg, hot)
	})
}

func pillIconButtonRotating(c *ui.Context, name icons.Name, label string, variant btnVariant, size btnSize, rotating, disabled bool) ui.Element {
	h := float32(size)
	b := ui.ButtonBase(c).Size(h, h).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Disabled(disabled).Shrink(0)
	stylePillVariant(b, variant, false, disabled && !rotating)
	hot := !disabled && (b.Hovered() || b.FocusVisible())
	fg := theme.InkCharcoal
	if rotating {
		fg = theme.StatusInfo
	} else if hot {
		fg = theme.CoralText
	}
	return b.Children(func() {
		img := icons.SyncView(c, name, sizeIcon(size), fg, hot, rotating)
		if rotating && name != icons.Sync && !c.Preferences().ReduceMotion {
			img.Rotate(img.Loop("spin:"+label, time.Second, ui.Linear) * 360)
		}
		if disabled && !rotating {
			img.Opacity(theme.DisabledOpacity)
		}
	})
}

// In-place copy micro-feedback (09-A): morphs to a green checkmark without Toast.
type copyFlash struct {
	until time.Time
}

const copyFlashDuration = 1600 * time.Millisecond

func copyButton(c *ui.Context, key, label, text string, size btnSize) ui.Element {
	h := float32(size)
	iconSz := sizeIcon(size)
	b := ui.ButtonBase(c.Key(key)).Size(h, h).Radius(theme.RadiusFull).Center().
		Label(label).Tooltip(label).Shrink(0)
	flash := ui.Local(b, "copy-flash", func() copyFlash { return copyFlash{} })
	now := c.Now()
	if b.Clicked() {
		c.WriteClipboard(text)
		flash.until = now.Add(copyFlashDuration)
	}
	copied := !flash.until.IsZero() && now.Before(flash.until)
	if copied {
		c.After(flash.until.Sub(now))
		b.Background(theme.StatusSuccess.Alpha(0.14)).
			Label(locales.InspectorCopiedShort()).Tooltip(locales.InspectorCopiedShort())
	} else {
		switch {
		case b.Pressed():
			b.Background(theme.GlassPressed)
		case b.Hovered():
			b.Background(theme.GlassHover)
		}
	}
	hot := b.Hovered() || b.FocusVisible()
	return b.Children(func() {
		if copied {
			icons.DrawHot(c, icons.Checked, iconSz, theme.StatusSuccess, hot)
		} else {
			fg := theme.TextSecondary
			if hot {
				fg = theme.CoralText
			}
			icons.DrawHot(c, icons.Copy, iconSz, fg, hot)
		}
	})
}

// scrollFadeContainer applies a soft alpha edge mask so scrolling content
// glides cleanly beneath floating drawer headers without painting a milky haze.
func scrollFadeContainer(c *ui.Context, glass bool, body func()) ui.Element {
	_ = glass
	return scrollEdgeFade(ui.Box(c).Grow(1).Shrink(1).MinHeight(0), false).Children(body)
}

type scrollReveal struct {
	initialized  bool
	lastX, lastY float32
	until        time.Time
}

const scrollRevealDuration = 900 * time.Millisecond

// scrollOnMove hides overlay scrollbars at rest and on pointer hover,
// revealing them only while the scroll offset actually changes and hiding
// them shortly after scrolling stops.
func scrollOnMove(c *ui.Context, el ui.Element, track *ui.ScrollState) ui.Element {
	el.TrackScroll(track)
	st := ui.Local(el, "scroll-reveal", func() scrollReveal { return scrollReveal{} })
	now := c.Now()
	if !st.initialized {
		st.initialized = true
		st.lastX, st.lastY = track.X, track.Y
	} else if track.X != st.lastX || track.Y != st.lastY {
		st.lastX, st.lastY = track.X, track.Y
		st.until = now.Add(scrollRevealDuration)
	}
	show := !st.until.IsZero() && now.Before(st.until)
	if show && el.Pressed() {
		st.until = now.Add(scrollRevealDuration)
	}
	if show {
		c.After(st.until.Sub(now))
	}
	return el.Scrollbars(show).KeepScrollbars(show)
}

// pillDisclosure styles a compact inline pill trigger for progressive disclosure (09-A).
func pillDisclosure(c *ui.Context, tr ui.Element, progress float32, icon icons.Name, label string, open bool) ui.Element {
	return pillDisclosureChevron(c, tr, progress, icon, icons.Fold, label, open)
}

func pillDisclosureChevron(c *ui.Context, tr ui.Element, progress float32, icon, chevron icons.Name, label string, open bool) ui.Element {
	tr.Height(24).Padding(0, 10).Gap(4).Radius(theme.RadiusFull).
		AlignItems(ui.Center).Shrink(0).Label(label)
	switch {
	case tr.Pressed():
		tr.Background(theme.Pressed)
	case open:
		tr.Background(theme.LiveCoral.Alpha(0.11))
	case tr.Hovered():
		tr.Background(theme.Hover)
	default:
		tr.Background(theme.SurfaceMuted)
	}
	hot := tr.Hovered() || tr.FocusVisible()
	return tr.Children(func() {
		col := theme.TextSecondary
		if open || hot {
			col = theme.CoralText
		}
		if icon != "" {
			icons.DrawHot(c, icon, theme.IconXS, col, hot)
		}
		t := ui.Text(c, label).FontSize(theme.FontMicro).TextColor(col).SingleLine()
		if open {
			t.FontWeight(theme.WeightMedium)
		}
		icons.DrawHot(c, chevron, theme.IconXS, col, hot).Opacity(0.8).Rotate(90 * progress)
	})
}

// keycapCaption lets the translation position a shortcut between text runs.
// The row supplies spacing on both sides of the inline keycaps.
func keycapCaption(c *ui.Context, format func(string) string, keys string) {
	const slot = "\uFFFC"
	before, after, found := strings.Cut(format(slot), slot)
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		if text := strings.TrimSpace(before); text != "" {
			caption(c, text).SingleLine()
		}
		if found {
			keycapRow(c, keys)
		}
		if text := strings.TrimSpace(after); text != "" {
			caption(c, text).SingleLine()
		}
	})
}

// keycapRow renders tactile 3D keycaps for keyboard shortcuts (09).
func keycapRow(c *ui.Context, keys string) {
	parts := strings.Fields(strings.ReplaceAll(keys, "+", " "))
	ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, k := range parts {
			if k == "/" || k == "–" {
				ui.Text(c, k).FontSize(theme.FontCaption).TextColor(theme.TextSecondary)
				continue
			}
			ui.Box(c).Height(20).Padding(0, 6).Radius(theme.RadiusXS).Background(theme.CloudWhite).
				Border(1, theme.ControlBorder).
				Shadow(0, 1.5, 0, 0, theme.ControlBorder).
				Shadow(0, 1, 2, 0, theme.ShadowSubtle).
				Center().Children(func() {
				ui.Text(c, k).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.InkCharcoal).SingleLine()
			})
		}
	})
}

// Backwards-compatible thin wrappers delegating to the unified pill button family.
func iconButton(c *ui.Context, name icons.Name, label string, active, disabled bool) ui.Element {
	return pillIconButton(c, name, label, btnGhost, btnMD, active, disabled)
}

func iconButtonRotating(c *ui.Context, name icons.Name, label string, rotating, disabled bool) ui.Element {
	return pillIconButtonRotating(c, name, label, btnGhost, btnMD, rotating, disabled)
}

func iconTextButton(c *ui.Context, name icons.Name, text string) ui.Element {
	return pillButton(c, text, btnSecondary, btnMD, name, false)
}

// sourceKindIcon is the icon of a kind of source.
func sourceKindIcon(k domain.SourceKind) icons.Name {
	switch k {
	case domain.SourceOfficialSite:
		return icons.SourceSite
	case domain.SourceAPI:
		return icons.API
	case domain.SourceDemo:
		return icons.Announcement
	}
	return icons.RSS
}

// themeLeftFade builds a left-to-right (90°) linear gradient from deep theme
// pigment on the left edge fading smoothly to transparent on the right.
func themeLeftFade(col ui.Color, leftA, midA, rightA float32) ui.LinearGradient {
	return ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: col.Alpha(leftA), At: 0},
			{Color: col.Alpha(midA), At: 0.48},
			{Color: col.Alpha(rightA), At: 1},
		},
	}
}

// dot is a small round marker.
func dot(c *ui.Context, col ui.Color, size float32) ui.Element {
	return ui.Box(c).Size(size, size).Radius(size / 2).Background(col)
}

// caption is secondary text.
func caption(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).FontSize(theme.FontCaption).TextColor(theme.TextSecondary)
}

// countLabel is the figure a row puts on its right, next to a Spacer ("36
// shows", "締切 10/31 (土)"). It keeps to one line whatever the row is
// squeezed to: the name on the left gives way, the count never breaks into
// "36 / shows".
func countLabel(c *ui.Context, s string) ui.Element {
	return caption(c, s).SingleLine().Shrink(0)
}

// dateScopeChoice is the 全部日期 / 今天起 / 已过去 choice using the unified
// elevated white-thumb pill segmented control (11-B).
func dateScopeChoice(c *ui.Context, sel *int, labels []string, aria string) ui.Element {
	return segmentedChoice(c, sel, labels, aria, nil)
}

func segmentedChoice(c *ui.Context, sel *int, labels []string, aria string, shortcut func(int) string) ui.Element {
	seg := ui.SegmentedBase(c.Key(aria), sel, len(labels))
	seg.Track.Height(theme.ControlH).Padding(2).Gap(2).Radius(theme.RadiusFull).AlignItems(ui.Center).
		Background(theme.GlassTrackFill).Shrink(0).Label(aria).Children(func() {
		for i, text := range labels {
			selected := *sel == i
			s := seg.Segment(i).Height(theme.ControlH-4).Padding(0, 12).Radius(theme.RadiusFull).AlignItems(ui.Center).Label(text)
			if shortcut != nil {
				s.Label(shortcut(i)).Tooltip(shortcut(i))
			}
			if selected {
				s.Background(theme.CloudWhite).
					InsetShadow(0, 0, 0, 0.7, theme.GlassInnerRim).
					Shadow(0, 1, 3, 0, theme.ShadowSubtle)
			} else {
				targetBG := ui.Transparent
				switch {
				case s.Pressed():
					targetBG = theme.GlassPressed
				case s.Hovered():
					targetBG = theme.GlassHover
				}
				s.Background(s.AnimateColor("seg-bg", targetBG, colorAnimFast()))
			}
			targetFg := theme.TextSecondary
			if selected {
				targetFg = theme.CoralText
			}
			fg := s.AnimateColor("seg-fg", targetFg, colorAnimFast())
			s.Children(func() {
				ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
			})
		}
	})
	return seg.Track
}

// segmentedChoiceFill expands the unified pill segmented control to full
// width with equal-sized segments (used by the prefecture dual-view toggle).
func segmentedChoiceFill(c *ui.Context, sel *int, labels []string, aria string) ui.Element {
	seg := ui.SegmentedBase(c.Key(aria), sel, len(labels))
	seg.Track.FillWidth().Height(theme.ControlH).Padding(2).Gap(2).Radius(theme.RadiusFull).AlignItems(ui.Center).
		Background(theme.GlassTrackFill).Label(aria).Children(func() {
		for i, text := range labels {
			selected := *sel == i
			s := seg.Segment(i).Grow(1).Height(theme.ControlH-4).Padding(0, 12).Radius(theme.RadiusFull).
				Justify(ui.Center).AlignItems(ui.Center).Label(text)
			if selected {
				s.Background(theme.CloudWhite).
					InsetShadow(0, 0, 0, 0.7, theme.GlassInnerRim).
					Shadow(0, 1, 3, 0, theme.ShadowSubtle)
			} else {
				targetBG := ui.Transparent
				switch {
				case s.Pressed():
					targetBG = theme.GlassPressed
				case s.Hovered():
					targetBG = theme.GlassHover
				}
				s.Background(s.AnimateColor("seg-bg", targetBG, colorAnimFast()))
			}
			targetFg := theme.TextSecondary
			if selected {
				targetFg = theme.CoralText
			}
			fg := s.AnimateColor("seg-fg", targetFg, colorAnimFast())
			s.Children(func() {
				ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
			})
		}
	})
	return seg.Track
}

// pillTagSM is the compact full-pill status/metadata badge (12-B: 18pt / 11px, no hard border).
func pillTagSM(c *ui.Context, s string, col ui.Color) ui.Element {
	return ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).
		Background(col.Alpha(0.12)).Center().Shrink(0).Children(func() {
		ui.Text(c, s).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(col.Mix(theme.InkCharcoal, 0.35)).SingleLine()
	})
}

// pillTagMD is the medium full-pill status badge (12-B: 24pt / 12px, no hard border).
func pillTagMD(c *ui.Context, s string, col ui.Color, icon icons.Name, showDot bool) ui.Element {
	fg := col.Mix(theme.InkCharcoal, 0.35)
	return ui.Row(c).Height(24).Padding(0, 10).Gap(5).Radius(theme.RadiusFull).
		Background(col.Alpha(0.12)).AlignItems(ui.Center).Shrink(0).Children(func() {
		if icon != "" {
			icons.Draw(c, icon, theme.IconXS, fg)
		} else if showDot {
			dot(c, col, 6).Shrink(0)
		}
		ui.Text(c, s).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

// softCard is the unified floating warm-white card (13-C): whisper-thin 4.5%
// rim with soft dual-layer neutral charcoal shadow, no harsh borders.
func softCard(c *ui.Context) ui.Element {
	return ui.Column(c).Background(theme.CloudWhite).
		Border(1, theme.PaperRim).
		Shadow(0, 1, 2, 0, theme.ShadowSubtle).
		Shadow(0, 4, 14, -2, theme.GlassShadowSoft).
		Radius(theme.CardRadius)
}

// sectionGroup is a frameless titled group (13-C).
func sectionGroup(c *ui.Context, title string, aside, content func()) ui.Element {
	return ui.Column(c).FillWidth().Gap(8).Children(func() {
		if title != "" || aside != nil {
			ui.Row(c).Gap(10).MinHeight(20).Padding(0, 4).AlignItems(ui.Center).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary).SingleLine()
				}
				if aside != nil {
					ui.Spacer(c)
					aside()
				}
			})
		}
		content()
	})
}

// card delegates to softCard.
func card(c *ui.Context) ui.Element {
	return softCard(c)
}

// pageHeader is the heading of secondary sections.
func pageHeader(c *ui.Context, title string) ui.Element {
	return ui.Text(c, title).FontSize(theme.FontTitleMd).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
}

// optionSelect is a localized drop-down: it binds a stable ID while showing
// the label of the language the app shows, which ui.Select cannot, as it
// binds the string it shows.
func (a *App) optionSelect(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, width float32) ui.Element {
	return optionSelectIconGlass(c, selected, ids, label, aria, width, icons.Down, a.usesGlassVisual())
}

func optionSelect(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, width float32) ui.Element {
	return optionSelectIconGlass(c, selected, ids, label, aria, width, icons.Down, !c.Preferences().ReduceTransparency)
}

func optionSelectIcon(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, width float32, chevron icons.Name) ui.Element {
	return optionSelectIconGlass(c, selected, ids, label, aria, width, chevron, !c.Preferences().ReduceTransparency)
}

func optionSelectIconGlass(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, width float32, chevron icons.Name, glass bool) ui.Element {
	sel := ui.SelectBase(c.Key(aria), selected)
	tr := fieldStyle(sel.Trigger, sel.Open()).Gap(6).AlignItems(ui.Center).Label(aria)
	if width > 0 {
		tr.Width(width).MaxWidthPercent(100)
	} else {
		tr.FillWidth()
	}
	sel.Trigger.Children(func() {
		ui.Text(c, label(*selected)).FontSize(theme.FontBody).Grow(1).Shrink(1).SingleLine()
		icons.Draw(c, chevron, 12, theme.InkCharcoal).Opacity(0.6)
	})
	sel.Popup(func(panel ui.Element) {
		panelSurfaceGlass(panel, glass).Padding(5).Gap(1).Margin(5, 0, 0, 0).Transition(popoverTransition())
		for _, id := range ids {
			item := sel.Item(id)
			on := id == *selected
			optionRow(item, on, item.Highlighted()).Label(label(id)).Children(func() {
				optionText(c, label(id), on)
			})
		}
	})
	return sel.Trigger
}

// pillSelectIcon is the Liquid Glass pill dropdown trigger used across Settings
// to match segmentedChoice and macOS Tahoe pop-up controls.
func (a *App) pillSelectIcon(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, minWidth float32, chevron icons.Name) ui.Element {
	return pillSelectIconGlass(c, selected, ids, label, aria, minWidth, chevron, a.usesGlassVisual())
}

func pillSelectIcon(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, minWidth float32, chevron icons.Name) ui.Element {
	return pillSelectIconGlass(c, selected, ids, label, aria, minWidth, chevron, !c.Preferences().ReduceTransparency)
}

func pillSelectIconGlass(c *ui.Context, selected *string, ids []string, label func(string) string, aria string, minWidth float32, chevron icons.Name, glass bool) ui.Element {
	sel := ui.SelectBase(c.Key(aria), selected)
	tr := sel.Trigger.Height(theme.ControlH).Padding(0, 12, 0, 14).Gap(7).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).Label(aria)
	if minWidth > 0 {
		tr.MinWidth(minWidth)
	}
	switch {
	case sel.Open():
		tr.Background(theme.CloudWhite).InsetShadow(0, 0, 0, 1, theme.LiveCoral.Alpha(0.32)).
			Shadow(0, 1, 4, 0, theme.ShadowSubtle)
	case tr.Hovered():
		tr.Background(theme.CloudWhite).InsetShadow(0, 0, 0, 1, theme.Hairline).
			Shadow(0, 1, 3, 0, theme.ShadowSubtle)
	default:
		tr.Background(theme.GlassTrackFill).
			InsetShadow(0, 0, 0, 0.7, theme.GlassInnerRim).
			Shadow(0, 1, 2, 0, theme.ShadowSubtle)
	}
	tr.Children(func() {
		ui.Text(c, label(*selected)).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
			TextColor(theme.InkCharcoal).Grow(1).Shrink(1).SingleLine()
		icons.Draw(c, chevron, 12, theme.TextSecondary)
	})
	sel.Popup(func(panel ui.Element) {
		panelSurfaceGlass(panel, glass).Padding(5).Gap(2).Margin(6, 0, 0, 0).Transition(popoverTransition())
		for _, id := range ids {
			item := sel.Item(id)
			on := id == *selected
			optionRow(item, on, item.Highlighted()).Label(label(id)).Children(func() {
				optionText(c, label(id), on)
			})
		}
	})
	return sel.Trigger
}
