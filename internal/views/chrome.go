package views

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/buildinfo"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

type navItem struct {
	id      string        // the item's ID in the ui.Sidebar
	label   func() string // in the language the app shows
	section Section
}

var navItems = []navItem{
	{"calendar", locales.NavCalendar, SectionCalendar},
	{"map", locales.NavMap, SectionMap},
	{"artists", locales.NavArtists, SectionArtists},
	{"sources", locales.NavSources, SectionSources},
}

var settingsItem = navItem{"settings", locales.NavSettings, SectionSettings}

// footerItems are the items at the bottom of the expanded sidebar.
var footerItems = []navItem{settingsItem}

// navID is the ID of the navigation item matching the current page.
func (a *App) navID() string {
	switch a.section {
	case SectionCalendar:
		return "calendar"
	case SectionArtists:
		return "artists"
	case SectionSources:
		return "sources"
	case SectionMap:
		return "map"
	}
	return "settings"
}

// navigate goes to the page of the navigation item id.
func (a *App) navigate(id string) {
	for _, it := range append(navItems, settingsItem) {
		if it.id != id {
			continue
		}
		if it.section == SectionMap && a.section != SectionMap {
			// The calendar's chosen show stays with the calendar: the map's
			// inspector opens on the prefecture chosen last.
			a.entryID = ""
		}
		if it.section != a.section {
			a.srcWall = nil
			if a.section == SectionSources && !a.wallPool.ready {
				clear(a.wallLibrary)
			}
			if it.section == SectionSettings {
				a.imageCache.dirty = true
				a.requestImageCacheStats()
			}
			if it.section == SectionSources {
				a.beginSourceVisit()
			}
		}
		a.section = it.section
		a.filterOpen = false
		a.tourPickOpen = false
		a.deadlinesOpen = false
	}
}

// navList is a ui.Sidebar of items, the source list of MyGo: the arrows
// choose among them while it has the focus.
func (a *App) navList(c *ui.Context, items []navItem, title string) {
	sel := a.navID()
	var rowItems []ui.Element
	var rowNav []navItem
	sb := ui.Sidebar(c, &sel, func() {
		for _, it := range items {
			// The icon is painted below rather than handed to MyGo,
			// keeping exact spacing and Jelly hover motion.
			item := ui.SidebarItem(c, it.id, nil, it.label()).Height(theme.NavRowH).
				Padding(6, 10, 6, theme.NavTextLeft).Radius(11).
				FontSize(theme.NavFontSize).FontWeight(theme.WeightSemi)
			rowItems = append(rowItems, item)
			rowNav = append(rowNav, it)
			if it.id == settingsItem.id {
				item.Tooltip(it.label() + "  " + settingsShortcut)
			}
			if b := a.badge(it); b != "" {
				item.Children(func() {
					ui.Badge(c, b).Background(theme.StatusError).TextColor(theme.CloudWhite)
				})
			}
		}
	}).Background(ui.Transparent).Padding(0, theme.NavInset).Gap(6).Label(title)
	for i, item := range rowItems {
		it := rowNav[i]
		chosen := it.id == sel
		hot := item.Hovered() || item.FocusVisible()
		if it.section == SectionSources {
			a.hintWallBatch(!chosen && hot && !c.Preferences().ReduceMotion)
		}
		icCol := ui.Hex("#59606D")
		if chosen || hot {
			icCol = theme.LiveCoral
		}
		if chosen {
			item.TextColor(theme.NavSelectedText)
			a.styleElevatedSelectedPill(item)
		} else {
			targetBG := ui.Transparent
			switch {
			case item.Pressed() && a.usesGlassVisual():
				targetBG = theme.GlassSheenPressed
			case item.Pressed():
				targetBG = theme.GlassPressed
			case item.Hovered() && a.usesGlassVisual():
				targetBG = theme.GlassSheenHover
				item.InsetShadow(0, 0, 0, 0.6, theme.GlassSheenRim)
			case item.Hovered():
				targetBG = theme.GlassHover
			}
			item.Background(item.AnimateColor("nav-bg", targetBG, colorAnimFast()))
		}
		size := float32(theme.NavIcon)
		x := float32(10)
		y := (theme.NavRowH - size) / 2
		item.Children(func() {
			icons.NavView(c, item, it.id, size, icCol, chosen).Absolute().Left(x).Top(y)
		})
		sbFocus := chosen && sb.FocusVisible()
		item.DrawOver(func(p *ui.Painter, box ui.Rect) {
			if sbFocus {
				const rad = float32(11)
				p.FocusRing(box, [4]float32{rad, rad, rad, rad})
			}
		})
	}
	if sel != a.navID() {
		a.navigate(sel)
	}
}

// sidebar is the lowered, divider-free glass sidebar pane flush with the
// content sheet top. Its collapse button sits on the right of the brand row.
func (a *App) sidebar(c *ui.Context, bar ui.TitleBar) {
	_ = bar
	ui.Row(c).Padding(18, 10, 18, 14).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
		brand := ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).AlignItems(ui.Center).DragWindow()
		if s := a.launch; s != nil && s.style == launchWink && s.holdTarget {
			brand.Opacity(0)
		}
		brand.Children(func() {
			icon := ui.Image(c, a.iconThumb(a.appIcon)).Size(24, 24).Shrink(0)
			if a.launch != nil && a.launch.style == launchWink && !a.sideHide {
				icon.Bind(&a.launch.target)
			}
			brandWordmark(c)
		})
		a.sidebarToggle(c)
	})
	a.navList(c, navItems, locales.NavBrowse())
	ui.Box(c).MinHeight(24).MaxHeight(52).Grow(1).DragWindow()
	ui.Column(c).Padding(0, 10, 4).Gap(8).Children(func() {
		ui.Row(c).Padding(2, 9, 4, 9).Gap(5).AlignItems(ui.Center).Children(func() {
			icons.Draw(c, icons.Time, theme.IconSM, theme.StatusWarning.Mix(theme.InkCharcoal, 0.16)).Shrink(0)
			ui.Text(c, locales.NavRecentDeadlines()).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
				TextColor(theme.TextSecondary).SingleLine()
		})
		a.deadlines(c)
	})
	ui.Spacer(c).DragWindow()
	ui.Box(c).Padding(0, 0, 4).Children(func() {
		a.navList(c, footerItems, "")
	})
	a.syncFooter(c)
}

// brandWordmark renders the app name with "Doki" accented in LiveCoral,
// matching the website's <h1>Live<i>Doki</i></h1> masthead.
func brandWordmark(c *ui.Context) ui.Element {
	return brandWordmarkSized(c, 21, -0.9)
}

func brandWordmarkSized(c *ui.Context, size, track float32) ui.Element {
	prefix, suffix, ok := strings.Cut(buildinfo.Name, "Doki")
	if !ok {
		return ui.Text(c, buildinfo.Name).Font(theme.FontBrand).FontSize(size).LetterSpacing(track).SingleLine()
	}
	spans := make([]ui.Span, 0, 3)
	if prefix != "" {
		spans = append(spans, ui.Span{Text: prefix})
	}
	spans = append(spans, ui.Span{Text: "Doki", Color: theme.LiveCoral})
	if suffix != "" {
		spans = append(spans, ui.Span{Text: suffix})
	}
	return ui.RichText(c, spans...).Font(theme.FontBrand).FontSize(size).LetterSpacing(track).SingleLine()
}

func (a *App) badge(it navItem) string {
	if it.section == SectionSources {
		if failed := a.opt.Scheduler.Summary().Failed; failed > 0 {
			return fmt.Sprint(failed)
		}
	}
	return ""
}

// upcomingDeadlines returns lottery-close entries within the next 30 days
// matching active filters; limit <= 0 returns all matches.
func (a *App) upcomingDeadlines(limit int) []domain.Entry {
	today := a.today()
	key := rangeCacheKey{snap: a.snap, first: today, last: today.AddDays(30), fkey: a.filterKey()}
	key.fkey.query = "" // Deadlines respect filters, not the search field.
	list, _, _ := a.cache.deadlines.entries(key, func() []domain.Entry {
		var out []domain.Entry
		for _, e := range a.snap.Between(key.first, key.last) {
			if e.Kind == domain.EntryLotteryClose && a.match(e, nil) {
				out = append(out, e)
			}
		}
		return out
	})
	if limit > 0 && limit < len(list) {
		return list[:limit:limit]
	}
	return list
}

func deadlineCountdown(c *ui.Context, e domain.Entry, today domain.Date) {
	left := today.DaysUntil(e.Date)
	if left == 0 {
		count := locales.DeadlineToday()
		if e.At != nil {
			count += " " + e.At.String()
		}
		ui.Text(c, count).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
			TextColor(theme.CoralText).Shrink(0).SingleLine()
		return
	}
	ui.Row(c).Gap(3).AlignItems(ui.Center).Shrink(0).Children(func() {
		if prefix := locales.DeadlineInPrefix(); prefix != "" {
			ui.Text(c, prefix).FontSize(theme.FontCaption).FontWeight(theme.WeightRegular).
				TextColor(theme.TextSecondary).Shrink(0).SingleLine()
		}
		ui.Text(c, strconv.Itoa(left)).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
			TextColor(theme.CoralText).Shrink(0).SingleLine()
		suffix := locales.DeadlineInSuffix()
		if left == 1 {
			suffix = locales.DeadlineInSuffixOne()
		}
		ui.Text(c, suffix).FontSize(theme.FontCaption).FontWeight(theme.WeightRegular).
			TextColor(theme.TextSecondary).Shrink(0).SingleLine()
	})
}

// deadlines lists the next ticket deadlines in the expanded sidebar.
func (a *App) deadlines(c *ui.Context) {
	_, winH := c.Size()
	limit := 3
	if winH >= 850 {
		limit = 5
	} else if winH >= 760 {
		limit = 4
	}
	dls := a.upcomingDeadlines(limit)
	for _, e := range dls {
		c.Key("dl:" + e.ID)
		b := ui.ButtonBase(c).FillWidth().Padding(8, 10).Gap(8).Radius(10).Justify(ui.Start).AlignItems(ui.Start).
			Label(locales.DeadlineItemLabel(e.Title))
		switch {
		case b.Pressed() && a.usesGlassVisual():
			b.Background(theme.GlassSheenPressed)
		case b.Pressed():
			b.Background(theme.GlassPressed)
		case b.Hovered() && a.usesGlassVisual():
			b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
		case b.Hovered():
			b.Background(theme.GlassHover)
		}
		if b.Children(func() {
			dot(c, theme.StatusWarning, 7.5).Margin(5, 0, 0, 0).Shrink(0)
			ui.Column(c).Shrink(1).Gap(4).Children(func() {
				ui.Text(c, e.Title).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightSemi).SingleLine()
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, shortDay(e.Date)).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightRegular).
						TextColor(theme.TextSecondary).Shrink(1).SingleLine()
					deadlineCountdown(c, e, a.today())
				})
			})
		}).Clicked() {
			a.showEntry(e.ID)
		}
	}
	if len(dls) == 0 {
		caption(c, locales.NoDeadlines()).Padding(0, 10)
	}
}

// syncSummary describes the sync state and its semantic icon color for the
// footer and toolbar.
func (a *App) syncSummary() (icon icons.Name, text string, col ui.Color, last time.Time) {
	sum := a.opt.Scheduler.Summary()
	last = sum.LastFinished
	switch {
	case sum.Running:
		return icons.Sync, locales.SyncRunning(), theme.StatusInfo, last
	case sum.Enabled == 0:
		return icons.FooterSuspended, locales.SyncNoSources(), theme.TextSecondary, last
	case last.IsZero():
		return icons.Sync, locales.SyncNever(), theme.InkCharcoal, last
	case sum.Failed > 0:
		return icons.SyncFailed, locales.SyncUpdatedFailed(clockOf(last), sum.Failed), theme.StatusError, last
	}
	return icons.Synced, locales.SyncUpdated(clockOf(last)), theme.StatusSuccess.Mix(theme.InkCharcoal, 0.14), last
}

// toolSyncSummary mirrors syncSummary with the distinct Kubai icons assigned
// to the top toolbar sync button (095–099).
func (a *App) toolSyncSummary() (icon icons.Name, text string, col ui.Color, last time.Time) {
	icon, text, col, last = a.syncSummary()
	switch icon {
	case icons.FooterSuspended:
		icon = icons.Suspended
	case icons.SyncFailed:
		icon = icons.ToolSyncFailed
	case icons.Synced:
		icon = icons.ToolSynced
	}
	return icon, text, col, last
}

func clockOf(t time.Time) string { return t.In(theme.DisplayZone).Format("15:04") }

func (a *App) syncFooter(c *ui.Context) {
	ui.Row(c).Padding(8, 16, 14, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		icon, text, col, _ := a.syncSummary()
		a.syncGlyph(c, icon, theme.IconMD, col, false)
		caption(c, text).SingleLine().Shrink(1)
		ui.Spacer(c)
		zone(c)
	})
}

// syncGlyph draws the sync symbol in its semantic color; while running,
// CloudSync pulses its inner-arrow rotation without spinning the whole cloud.
func (a *App) syncGlyph(c *ui.Context, name icons.Name, size float32, col ui.Color, hot bool) ui.Element {
	return icons.SyncView(c, name, size, col, hot, name == icons.Sync && a.opt.Scheduler.Running())
}

const (
	toolbarSearchMin       = 116
	toolbarSearchPreferred = 216
	// Reserve room for Japanese labels and both count badges before the
	// toolbar would move the inspector and search into its overflow menu.
	toolbarCompactBelow = 1040
)

// toolbar sits flush above the content sheet (Toolbar A): independent glass
// pills for collapsed navigation, deadlines, search, and actions.
func (a *App) toolbar(c *ui.Context, bar ui.TitleBar, colLeft float32) {
	// The sidebar starts below the toolbar. Use that space immediately on
	// collapse so actions don't disappear into overflow during the spring.
	left := colLeft
	if a.sideHide {
		left = theme.PaneInset
	}
	padL, padR := toolbarLeftPad(bar.Left, left), 4+bar.Right
	w, _ := c.Size()
	available := w - theme.PaneInset - left - padL - padR
	ui.Row(c).Height(theme.CapsuleH).Shrink(0).Margin(0, 0, theme.PaneGap, left-colLeft).
		Padding(0, padR, 0, padL).
		AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Toolbar(c, func() { a.toolbarItems(c, available) }).Grow(1).Shrink(1).Padding(0).Gap(8).Label(locales.ToolbarLabel())
	})
}

// tabBrandingSlot renders the Sources topbar branding when the sidebar is
// expanded; other sections render bespoke interactive Tab Headings inside their sheets.
func (a *App) tabBrandingSlot(c *ui.Context) {
	if a.section != SectionSources {
		return
	}
	id := a.navID()
	row := ui.Row(c.Key("tab-branding-"+id)).Gap(8).AlignItems(ui.Center).Padding(0, 4, 0, 2).Shrink(0)
	row.Children(func() {
		icons.NavView(c, row, id, theme.NavIcon, theme.LiveCoral, true).Shrink(0)
		ui.Text(c, locales.NavSources()).FontSize(theme.FontTitleMd).FontWeight(theme.WeightBold).LetterSpacing(-0.3).SingleLine()
	})
}

// toolbarNav renders the unified divider-free collapsed T2 navigation capsule:
// clicking the AppIcon expands the sidebar.
func (a *App) toolbarNav(c *ui.Context, compact bool) {
	a.navBuilt = true
	pad, gap := float32(10), float32(6)
	if compact {
		pad, gap = 6, 4
	}
	a.capsule(c.Key("toolbar-nav")).Bind(&a.glassNav).Padding(3, 4).Gap(2).Children(func() {
		expand := ui.ButtonBase(c.Key("topbar-expand")).Size(29, 29).Margin(0, 4, 0, 0).
			Radius(8.5).Center().Shrink(0).
			Label(locales.SidebarShow(sidebarShortcut)).Tooltip(locales.SidebarShow(sidebarShortcut))
		hot := expand.Hovered() || expand.FocusVisible()
		pressed := expand.Pressed()
		targetScale := float32(1)
		switch {
		case pressed:
			targetScale = 0.92
		case hot:
			targetScale = 1.07
		}
		scale := targetScale
		if !c.Preferences().ReduceMotion {
			scale = expand.Animate("expand-scale", targetScale, 140*time.Millisecond)
		}
		switch {
		case pressed && a.usesGlassVisual():
			expand.Background(theme.LiveCoral.Alpha(0.16)).
				Border(1, theme.LiveCoral.Alpha(0.42))
		case pressed:
			expand.Background(theme.Pressed).
				Border(1, theme.LiveCoral.Alpha(0.42))
		case hot && a.usesNativeGlass():
			expand.Background(theme.SidebarSelectedGlass).
				InsetShadow(0, 0, 0, 0.8, theme.SidebarSelectedRim).
				Border(1, theme.LiveCoral.Alpha(0.30)).
				Shadow(0, 1, 4, 0, theme.SidebarSelectedShadow)
		case hot:
			expand.Background(theme.CloudWhite).
				Border(1, theme.LiveCoral.Alpha(0.30)).
				Shadow(0, 1, 3, 0, theme.ShadowSubtle)
		}
		expandFocused := expand.FocusVisible()
		expand.DrawOver(func(p *ui.Painter, box ui.Rect) {
			if expandFocused {
				p.FocusRing(box, [4]float32{8.5, 8.5, 8.5, 8.5})
			}
		})
		if expand.Children(func() {
			img := ui.Image(c, a.iconThumb(a.appIcon)).Size(21, 21).Scale(scale, scale)
			if a.launch != nil && a.launch.style == launchWink && a.sideHide {
				img.Bind(&a.launch.target)
				if a.launch.holdTarget {
					img.Opacity(0)
				}
			} else if pressed {
				img.Opacity(0.92)
			}
		}).Clicked() {
			a.sideHide = false
			a.deadlinesOpen = false
		}
		sel := a.navID()
		for _, it := range navItems {
			c.Key("tbnav:" + it.id)
			chosen := it.id == sel
			b := ui.ButtonBase(c).Height(29).Padding(0, pad).Gap(gap).Radius(theme.RadiusFull).
				AlignItems(ui.Center).Shrink(0).Label(it.label()).Tooltip(it.label())
			hot := b.Hovered() || b.FocusVisible()
			if it.section == SectionSources {
				a.hintWallBatch(!chosen && hot && !c.Preferences().ReduceMotion)
			}
			icCol := ui.Hex("#59606D")
			txtCol := theme.InkCharcoal
			if chosen || hot {
				icCol = theme.LiveCoral
			}
			if chosen {
				txtCol = theme.NavSelectedText
			}
			a.styleTopbarNavItem(b, chosen)
			if b.Children(func() {
				icons.NavView(c, b, it.id, 17, icCol, chosen).Shrink(0)
				ui.Text(c, it.label()).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(txtCol).SingleLine()
				if badge := a.badge(it); badge != "" {
					ui.Badge(c, badge).Background(theme.StatusError).TextColor(theme.CloudWhite).
						Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightBold)
				}
			}).Clicked() {
				a.navigate(it.id)
			}
		}
		sChosen := sel == settingsItem.id
		sb := ui.ButtonBase(c.Key("tbnav:"+settingsItem.id)).Size(29, 29).Margin(0, 0, 0, 2).
			Radius(theme.RadiusFull).Center().Shrink(0).
			Label(settingsItem.label()).Tooltip(settingsItem.label() + "  " + settingsShortcut)
		sHot := sb.Hovered() || sb.FocusVisible()
		sCol := ui.Hex("#59606D")
		if sChosen || sHot {
			sCol = theme.LiveCoral
		}
		a.styleTopbarNavItem(sb, sChosen)
		if sb.Children(func() {
			icons.NavView(c, sb, settingsItem.id, 17, sCol, sChosen)
		}).Clicked() {
			a.navigate(settingsItem.id)
		}
	})
}

func (a *App) styleTopbarNavItem(b ui.Element, chosen bool) {
	if chosen {
		a.styleElevatedSelectedPill(b)
		return
	}
	targetBG := ui.Transparent
	switch {
	case b.Pressed() && a.usesGlassVisual():
		targetBG = theme.GlassSheenPressed
	case b.Pressed():
		targetBG = theme.GlassPressed
	case b.Hovered() && a.usesGlassVisual():
		targetBG = theme.GlassSheenHover
		b.InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
	case b.Hovered():
		targetBG = theme.GlassHover
	}
	b.Background(b.AnimateColor("nav-bg", targetBG, colorAnimFast()))
}

// toolbarDeadlines renders the collapsed T2 deadlines pill and its Liquid
// Glass floating bubble matching the Details drawer.
func (a *App) toolbarDeadlines(c *ui.Context) {
	a.deadlinesPillBuilt = true
	dls := a.upcomingDeadlines(0)
	amber := theme.StatusWarning.Mix(theme.InkCharcoal, 0.16)
	pill := a.capsule(c.Key("toolbar-deadlines")).Bind(&a.glassDeadlines).Padding(0)
	if a.deadlinesOpen {
		pill.InsetShadow(0, 0, 0, 1.2, theme.LiveCoral.Alpha(0.45))
	}
	var anchor ui.Element
	pill.Children(func() {
		anchor = ui.ButtonBase(c.Key("deadlines-trigger")).Height(theme.CapsuleH).Padding(0, 11).Gap(6).
			Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).
			Label(locales.NavRecentDeadlines()).Tooltip(locales.NavRecentDeadlines())
		switch {
		case anchor.Pressed() && a.usesGlassVisual():
			anchor.Background(theme.GlassSheenPressed)
		case anchor.Pressed():
			anchor.Background(theme.GlassPressed)
		case anchor.Hovered() && a.usesGlassVisual():
			anchor.Background(theme.GlassSheenHover)
		case anchor.Hovered():
			anchor.Background(theme.GlassHover)
		}
		hot := anchor.Hovered() || anchor.FocusVisible()
		icCol := amber
		txtCol := theme.InkCharcoal
		if a.deadlinesOpen || hot {
			icCol = theme.LiveCoral
		}
		if a.deadlinesOpen {
			txtCol = theme.CoralText
		}
		if anchor.Children(func() {
			icons.DrawHot(c, icons.Time, 17, icCol, hot).Shrink(0)
			ui.Text(c, locales.NavRecentDeadlines()).FontSize(theme.FontBody).
				FontWeight(theme.WeightSemi).TextColor(txtCol).SingleLine()
			if len(dls) > 0 {
				ui.Box(c).Height(19).Padding(0, 6).Radius(theme.RadiusFull).
					Background(theme.LiveCoral.Alpha(0.12)).Center().Shrink(0).Children(func() {
					ui.Text(c, strconv.Itoa(len(dls))).Font(theme.FontMono).FontSize(theme.FontMicro).
						FontWeight(theme.WeightBold).TextColor(theme.CoralText).SingleLine()
				})
			}
		}).Clicked() {
			a.deadlinesOpen = !a.deadlinesOpen
			if a.deadlinesOpen {
				a.filterOpen = false
			}
		}
	})
	ui.PopoverBase(c.Key("deadlines-popover"), anchor, &a.deadlinesOpen, func(panel ui.Element) {
		panel.Margin(8, 0, 0, 0).Width(324).MaxHeight(460).Radius(theme.FloatingRadius).
			Shadow(0, 14, 36, -4, theme.PanelShadow).
			Shadow(0, 2, 8, 0, theme.GlassShadowTight).Clip().
			Transition(popoverTransition())
		if a.usesGlassVisual() {
			panel.Material(theme.FloatingPanelMaterial()).
				InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
				Border(1, theme.FloatingEdge)
		} else {
			panel.Background(theme.CloudWhite).Border(1, theme.PaperRim)
		}
		ui.Column(c).FillWidth().Gap(0).Children(func() {
			ui.Row(c).FillWidth().Padding(14, 14, 6, 16).Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						icons.Draw(c, icons.Time, theme.IconLG, amber).Shrink(0)
						ui.Text(c, locales.NavRecentDeadlines()).FontSize(18).
							FontWeight(theme.WeightBold).LineHeight(theme.LineTight).SingleLine()
					})
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						caption(c, locales.DeadlinesWindow30d()).SingleLine()
						ui.Spacer(c)
						ui.Text(c, locales.DeadlinesCount(len(dls))).Font(theme.FontMono).
							FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
					})
				})
				if iconButton(c, icons.Clear, locales.CommonClose(), false, false).Clicked() {
					a.deadlinesOpen = false
				}
			})
			if len(dls) == 0 {
				ui.Box(c).FillWidth().Padding(4, 14, 14, 14).Children(func() {
					softCard(c).FillWidth().Padding(14, 12).Children(func() {
						caption(c, locales.NoDeadlines())
					})
				})
				return
			}
			type dlGroup struct {
				date  domain.Date
				items []domain.Entry
			}
			var groups []dlGroup
			for _, e := range dls {
				if n := len(groups); n > 0 && groups[n-1].date == e.Date {
					groups[n-1].items = append(groups[n-1].items, e)
				} else {
					groups = append(groups, dlGroup{date: e.Date, items: []domain.Entry{e}})
				}
			}
			today := a.today()
			groupBG := theme.CloudWhite
			if a.usesGlassVisual() {
				groupBG = theme.CloudWhite.Alpha(0.88)
			}
			scrollOnMove(c, scrollEdgeFade(ui.Scroll(c.Key("deadlines-scroll")).FillWidth().MaxHeight(360), true), &a.deadlinesScroll).Children(func() {
				ui.Column(c).FillWidth().Padding(10, 14, 16, 14).Gap(12).Children(func() {
					for _, g := range groups {
						c.Key("dlgrp:" + g.date.String())
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Row(c).FillWidth().Padding(0, 4).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, shortDay(g.date)).Font(theme.FontMono).FontSize(theme.FontCaption).
									FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal).SingleLine()
								caption(c, weekdayName(g.date.Weekday())).SingleLine()
								ui.Spacer(c)
								headEntry := g.items[0]
								headEntry.At = nil
								deadlineCountdown(c, headEntry, today)
							})
							ui.Column(c).FillWidth().Background(groupBG).
								Border(1, theme.InkCharcoal.Alpha(0.03)).
								Shadow(0, 1, 2, 0, theme.ShadowSubtle).
								Shadow(0, 4, 14, -2, theme.GlassShadowSoft).
								Radius(theme.CardRadius).Clip().Children(func() {
								for i, e := range g.items {
									if i > 0 {
										ui.Box(c).FillWidth().Height(1).Margin(0, 14, 0, 52).
											Background(theme.InkCharcoal.Alpha(0.035))
									}
									c.Key("dlpop:" + e.ID)
									artistID, artistName := a.entryArtist(e)
									accentBase := theme.StatusWarning
									if artistID != "" {
										accentBase = a.artistColor(artistID, artistName)
									}
									pal := theme.Artist(accentBase)
									sub := e.Kind.Label(lang())
									if r, ok := a.snap.Round(e.RoundID); ok {
										if r.Name != "" && r.Name != e.Title {
											sub = r.Name
										} else {
											sub = lotteryLabel(r)
										}
									}
									row := ui.ButtonBase(c).FillWidth().Padding(10, 12).Gap(10).
										Justify(ui.Start).AlignItems(ui.Center).
										Label(locales.DeadlineItemLabel(e.Title))
									switch {
									case row.Pressed():
										row.LinearGradient(themeLeftFade(pal.Accent, 0.46, 0.22, 0.06))
									case row.Hovered():
										row.LinearGradient(themeLeftFade(pal.Accent, 0.38, 0.16, 0.03))
									default:
										row.LinearGradient(themeLeftFade(pal.Accent, 0.28, 0.10, 0))
									}
									if row.Children(func() {
										if artistID != "" {
											a.avatarView(c, artistID, artistName, 30).Shrink(0)
										} else {
											ui.Box(c).Size(30, 30).Center().Shrink(0).Children(func() {
												dot(c, theme.StatusWarning, 8)
											})
										}
										ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
											ui.Text(c, e.Title).Lang("ja").FontSize(theme.FontBody).
												FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal).SingleLine()
											ui.Text(c, sub).Lang("ja").FontSize(theme.FontCaption).
												TextColor(theme.TextSecondary).SingleLine()
										})
										ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
											if e.At != nil {
												ui.Text(c, e.At.String()).Font(theme.FontMono).FontSize(theme.FontCaption).
													TextColor(theme.TextSecondary).SingleLine()
											}
											icons.Draw(c, icons.Next, theme.IconXS, theme.InkCharcoal.Alpha(0.38)).Shrink(0)
										})
									}).Clicked() {
										a.deadlinesOpen = false
										a.showEntry(e.ID)
									}
								}
							})
						})
					}
				})
			})
		})
	})
}

func (a *App) toolbarItems(c *ui.Context, available float32) {
	compact := a.sideHide && a.hasInspector() && available < toolbarCompactBelow
	if a.sideHide {
		a.toolbarNav(c, compact)
		a.toolbarDeadlines(c)
	} else {
		a.tabBrandingSlot(c)
	}
	ui.Spacer(c).DragWindow()
	if !a.hasInspector() {
		a.actionsBuilt = true
		a.capsule(c.Key("toolbar-actions")).Bind(&a.glassActions).Padding(3, 4).Gap(2).Children(func() {
			a.syncAction(c, false)
			if a.section == SectionSources {
				if a.barIcon(c, icons.Add, locales.SourcesAdd(), a.sourceForm.open).Clicked() {
					a.sourceForm.open = !a.sourceForm.open
					if a.sourceForm.open {
						a.sourceForm.err = ""
					}
				}
			}
		})
		return
	}
	a.searchBox(c)
	a.actionsBuilt = true
	a.capsule(c.Key("toolbar-actions")).Bind(&a.glassActions).Padding(3, 4).Gap(2).Children(func() {
		f := a.barIcon(c, icons.Filter, locales.ToolbarFilter(), a.filterOpen || a.filtersActive())
		if f.Clicked() {
			a.filterOpen = !a.filterOpen
			if a.filterOpen {
				a.inspector = false
				a.deadlinesOpen = false
			}
		}
		a.syncAction(c, compact)
		label := locales.ToolbarInspectorShow(inspectorShortcut)
		if a.inspector {
			label = locales.ToolbarInspectorHide(inspectorShortcut)
		}
		prevInsp := a.inspector
		info := icons.Info
		if a.inspector {
			info = icons.InfoActive
		}
		a.barToggle(c, info, label, &a.inspector)
		if a.inspector && !prevInsp {
			a.filterOpen = false
			a.deadlinesOpen = false
		}
	})
}

func (a *App) syncAction(c *ui.Context, compact bool) {
	icon, status, col, last := a.toolSyncSummary()
	sum := a.opt.Scheduler.Summary()
	running := sum.Running
	tip := locales.ToolbarSync(syncShortcut, status)
	if !a.sideHide || compact {
		r := a.barGlyph(c, tip, running, func(hot bool) {
			fg := col
			if icon == icons.Sync && !running && hot {
				fg = theme.CoralText
			}
			a.syncGlyph(c, icon, theme.IconLG, fg, hot)
		})
		if r.Clicked() {
			a.Refresh()
		}
		return
	}
	var label string
	var labelCol ui.Color
	showZone := false
	if a.hasInspector() {
		switch {
		case running:
			label, labelCol = locales.SourcesStageSyncing(), theme.StatusInfo
		case sum.Failed > 0:
			label, labelCol = locales.SyncFailedShort(sum.Failed), theme.StatusError
		case !last.IsZero():
			label, labelCol = clockOf(last), theme.TextSecondary
		}
	} else {
		label = status
		switch {
		case running:
			labelCol = theme.StatusInfo
		case sum.Failed > 0:
			labelCol = theme.StatusError
		default:
			labelCol = theme.TextSecondary
			showZone = !last.IsZero()
		}
	}
	padR := float32(8)
	if label == "" {
		padR = 6
	}
	b := ui.ButtonBase(c.Key("toolbar-sync-status")).Height(theme.ControlH).Padding(0, padR, 0, 6).
		Gap(5).Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).Label(tip).Tooltip(tip)
	switch {
	case sum.Failed > 0 && !running:
		b.Background(theme.StatusError.Alpha(0.09))
	case running:
		b.Background(theme.GlassSelected)
	case b.Pressed() && a.usesGlassVisual():
		b.Background(theme.GlassSheenPressed)
	case b.Pressed():
		b.Background(theme.GlassPressed)
	case b.Hovered() && a.usesGlassVisual():
		b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
	case b.Hovered():
		b.Background(theme.GlassHover)
	}
	hot := b.Hovered() || b.FocusVisible()
	fg := col
	if icon == icons.Sync && !running && hot {
		fg = theme.CoralText
	}
	if b.Children(func() {
		a.syncGlyph(c, icon, theme.IconMD, fg, hot).Shrink(0)
		if label != "" {
			ui.Text(c, label).Font(theme.FontMono).FontSize(theme.FontMicro).
				FontWeight(theme.WeightSemi).TextColor(labelCol).SingleLine()
		}
		if showZone {
			zone(c)
		}
	}).Clicked() {
		a.Refresh()
	}
}

// sidebarToggle hides the expanded sidebar, sitting on the right of the brand row.
func (a *App) sidebarToggle(c *ui.Context) {
	label := locales.SidebarHide(sidebarShortcut)
	if a.sideHide {
		label = locales.SidebarShow(sidebarShortcut)
	}
	shown := !a.sideHide
	b := ui.ToggleBase(c.Key("sidebar-toggle"), &shown).Size(theme.ToggleButton+2, theme.ToggleButton).Shrink(0).
		Radius(theme.RadiusFull).Label(label).Tooltip(label)
	switch {
	case b.Pressed() && a.usesGlassVisual():
		b.Background(theme.GlassSheenPressed)
	case b.Pressed():
		b.Background(theme.GlassPressed)
	case b.Hovered() && a.usesGlassVisual():
		b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
	case b.Hovered():
		b.Background(theme.GlassHover)
	}
	hot := b.Hovered() || b.FocusVisible()
	fg := theme.InkCharcoal
	if hot {
		fg = theme.CoralText
	}
	b.Children(func() { icons.DrawHot(c, icons.SidebarLeft, theme.IconSize, fg, hot) })
	a.sideHide = !shown
	if a.sideHide {
		a.deadlinesOpen = false
	}
}

// searchBox is the toolbar's standalone search capsule, carrying native
// glass on macOS 26+, shader glass elsewhere, and a soft paper pill in paper mode.
func (a *App) searchBox(c *ui.Context) {
	a.searchBuilt = true
	padR := float32(12)
	if a.query != "" {
		padR = 5
	}
	// Toolbar checks intrinsic widths before flex layout. Advertise a usable
	// minimum to that check, then let flex start at the preferred width.
	box := a.capsule(c.Key("toolbar-search")).Bind(&a.glassSearch).
		Width(toolbarSearchMin).MinWidth(toolbarSearchMin).Basis(toolbarSearchPreferred).Shrink(1).
		Padding(0, padR, 0, 12).Gap(7).
		Tooltip(locales.SearchTooltip())
	var focused bool
	box.Children(func() {
		icons.Draw(c, icons.Search, theme.IconMD, theme.InkCharcoal.Alpha(0.65))
		in := ui.TextInputBase(c.Key("search-input"), &a.query).Bind(&a.searchHandle).Grow(1).Shrink(1).MinWidth(0).FontSize(theme.FontBody).
			Placeholder(locales.SearchPlaceholder()).Label(locales.SearchLabel())
		in.OnShortcut(0, ui.KeyEscape, func() { a.query = "" })
		focused = in.Focused()
		if a.query != "" {
			if a.barIcon(c, icons.Broom, locales.SearchClear(), false).Size(24, 24).Clicked() {
				a.query = ""
			}
		}
	})
	targetRim := theme.FloatingEdge
	switch {
	case focused:
		targetRim = theme.LiveCoral.Alpha(0.45)
	case box.Hovered():
		targetRim = theme.ControlBorder
	}
	box.Border(1, box.AnimateColor("search-bd", targetRim, colorAnimFast()))
}

// capsule is a pill container in the toolbar: luminous frosted white sheen
// over its untinted native NSGlassEffectView on macOS 26+, shader glass on
// other platforms, or soft Cloud White with whisper-thin rim in warm paper mode.
func (a *App) capsule(c *ui.Context) ui.Element {
	e := ui.Row(c).Height(theme.CapsuleH).Padding(3, 4).Gap(2).AlignItems(ui.Center).
		Radius(theme.RadiusFull).Shrink(0)
	switch {
	case a.usesNativeGlass():
		e.Background(theme.CapsuleGlassFill).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
			Shadow(0, 2, 6, 0, theme.GlassShadowTight).
			Shadow(0, 4, 15, 0, theme.GlassShadowSoft)
	case a.usesGlassVisual():
		e.Material(theme.FloatingControlMaterial()).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
			Border(1, theme.FloatingEdge).
			Shadow(0, 2, 6, 0, theme.GlassShadowTight).
			Shadow(0, 4, 15, 0, theme.GlassShadowSoft)
	default:
		e.Background(theme.CloudWhite).Border(1, theme.PaperRim).
			Shadow(0, 1, 2, 0, theme.ShadowSubtle).
			Shadow(0, 4, 12, -2, theme.GlassShadowSoft)
	}
	return e
}

func (a *App) barIcon(c *ui.Context, name icons.Name, label string, active bool) ui.Element {
	return a.barGlyph(c, label, active, func(hot bool) {
		fg := theme.InkCharcoal
		if name == icons.Broom || active || hot {
			fg = theme.CoralText
		}
		icons.DrawHot(c, name, theme.IconLG, fg, hot)
	})
}

func (a *App) barGlyph(c *ui.Context, label string, active bool, draw func(hot bool)) ui.Element {
	s := float32(theme.ControlH)
	b := ui.ButtonBase(c).Size(s, s).Radius(theme.RadiusFull).Center().Label(label).Tooltip(label)
	switch {
	case active:
		b.Background(theme.GlassSelected).TextColor(theme.CoralText)
	case b.Pressed() && a.usesGlassVisual():
		b.Background(theme.GlassSheenPressed)
	case b.Pressed():
		b.Background(theme.GlassPressed)
	case b.Hovered() && a.usesGlassVisual():
		b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
	case b.Hovered():
		b.Background(theme.GlassHover)
	}
	hot := b.Hovered() || b.FocusVisible()
	return b.Children(func() { draw(hot) })
}

func (a *App) barToggle(c *ui.Context, name icons.Name, label string, on *bool) ui.Element {
	s := float32(theme.ControlH)
	b := ui.ToggleBase(c, on).Size(s, s).Radius(theme.RadiusFull).Label(label).Tooltip(label)
	switch {
	case *on:
		b.Background(theme.GlassSelected).TextColor(theme.CoralText)
	case b.Pressed() && a.usesGlassVisual():
		b.Background(theme.GlassSheenPressed)
	case b.Pressed():
		b.Background(theme.GlassPressed)
	case b.Hovered() && a.usesGlassVisual():
		b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
	case b.Hovered():
		b.Background(theme.GlassHover)
	}
	hot := b.Hovered() || b.FocusVisible()
	fg := theme.InkCharcoal
	if *on || hot {
		fg = theme.CoralText
	}
	return b.Children(func() { icons.DrawHot(c, name, theme.IconLG, fg, hot) })
}

// capsuleIcon is a round icon button for inspector headers.
func capsuleIcon(c *ui.Context, name icons.Name, label string, active bool) ui.Element {
	return pillIconButton(c, name, label, btnGhost, btnMD, active, false)
}

// filterDrawer is Filter B: a right-docked opaque side drawer for continuous
// filtering. The date range belongs to the current page; source, place and
// status filters are shared across calendar and map.
func (a *App) filterDrawer(c *ui.Context) {
	scope, label := &a.scope, locales.FilterDateRange()
	if a.section == SectionMap {
		scope, label = &a.mapScope, locales.MapDateRange()
	}
	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Children(func() {
		ui.Row(c).Padding(14, 12, 4, 14).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			if actionButton(c, locales.FilterReset(), false, "", !a.filtersActive()).Clicked() {
				a.resetFilters()
			}
			ui.Spacer(c)
			if iconButton(c, icons.Clear, locales.CommonClose(), false, false).Clicked() {
				a.filterOpen = false
			}
		})
		scrollEdgeFade(ui.Scroll(c.Key("filter-scroll")).Grow(1).Shrink(1).Label(locales.NavSources()), false).Children(func() {
			ui.Column(c).FillWidth().Padding(6, 16, 12).Gap(2).Children(func() {
				filterHeading(c, locales.FilterKinds())
				for i, k := range domain.Kinds {
					if a.section == SectionMap && k != domain.EntryLive {
						continue
					}
					filterCheckbox(c, "kind:"+string(k), &a.kindOn[i], k.Label(lang()), theme.KindColor(k, ""))
				}
				ui.Box(c).Height(4)
				filterCheckbox(c, "changed", &a.onlyChanged, locales.FilterChanged(), ui.Transparent)
				filterCheckbox(c, "review", &a.onlyReview, locales.FilterReview(), ui.Transparent)
				filterHeading(c, label)
				dateScopeChoice(c, scope, scopeLabels(), label).AlignSelf(ui.Start)
				filterHeading(c, locales.FilterRegion())
				a.optionSelect(c, &a.region, regionIDs(), regionLabel, locales.FilterRegion(), 0)
				filterHeading(c, locales.FilterCity())
				cities := cityIDs(a.region)
				if !hasString(cities, a.city) {
					a.city = allCities
				}
				a.optionSelect(c, &a.city, cities, cityLabel, locales.FilterCityLabel(), 0)
				sts := a.opt.Scheduler.Statuses()
				on := 0
				for _, st := range sts {
					if off := a.sourceOff[st.Config.ID]; off == nil || !*off {
						on++
					}
				}
				filterHeading(c, locales.FilterSources(on, len(sts))).Padding(6, 0, 2, 0)
				for _, st := range sts {
					id := st.Config.ID
					off := a.sourceOff[id]
					if off == nil {
						off = new(bool)
						a.sourceOff[id] = off
					}
					visible := !*off
					filterCheckbox(c, "src:"+id, &visible, st.Config.DisplayName(lang()), ui.Transparent).OnClick(func() { *off = !visible })
				}
			})
		})
		ui.Row(c).Padding(10, 16, 14).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
			caption(c, locales.FilterMatches(a.filterMatchCount())).SingleLine()
			ui.Spacer(c)
			if primaryButton(c, locales.FilterDone()).Clicked() {
				a.filterOpen = false
			}
		})
	})
}

func (a *App) filterMatchCount() int {
	if a.section == SectionMap {
		return a.mapStats().total
	}
	first, last := a.visibleRange()
	return len(a.entries(first, last))
}

func filterHeading(c *ui.Context, label string) ui.Element {
	return caption(c, label).FontWeight(theme.WeightSemi).Padding(4, 0, 2, 0)
}

func filterCheckbox(c *ui.Context, key string, on *bool, label string, marker ui.Color) ui.Element {
	row := ui.CheckboxBase(c.Key(key), on).Label(label).Tooltip(label)
	hot := row.Hovered() || row.FocusVisible()
	return optionRow(row, false, false).Children(func() {
		if *on {
			icons.DrawHot(c, icons.Checked, theme.IconMD, theme.Action, hot).Shrink(0)
		} else {
			ui.Box(c).Size(14, 14).Margin(0, 1.5).Border(1.4, theme.TextSecondary).Radius(4).Shrink(0)
		}
		if marker.A > 0 {
			dot(c, marker, 6).Shrink(0)
		}
		optionText(c, label, false)
	})
}

func (a *App) stepLabel(dir int) string {
	prev := map[Mode]string{
		ModeMonth:  locales.StepPrevMonth(),
		ModeWeek:   locales.StepPrevWeek(),
		ModeDay:    locales.StepPrevDay(),
		ModeAgenda: locales.StepPrevPage(),
	}[Mode(a.mode)]
	next := map[Mode]string{
		ModeMonth:  locales.StepNextMonth(),
		ModeWeek:   locales.StepNextWeek(),
		ModeDay:    locales.StepNextDay(),
		ModeAgenda: locales.StepNextPage(),
	}[Mode(a.mode)]
	if dir < 0 {
		return prev
	}
	return next
}
