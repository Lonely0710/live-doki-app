package views

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func (a *App) stageShowsTab(c *ui.Context, sa stageArtist, sheetW float32) {
	t := sa.theme
	twoCol := sheetW >= 780
	if len(sa.rounds) > 0 {
		a.stageSectionHead(c, locales.SourcesStageTicketsHeading(), locales.SourcesStageRoundsCount(len(sa.rounds)), t)
		stageGrid(c, twoCol, func(idx int) {
			r := sa.rounds[idx]
			c.Key("round:" + r.ID)
			b := ui.ButtonBase(c).Row().FillWidth().Padding(10, 8).Margin(0, -8).Gap(10).AlignItems(ui.Center).
				Radius(theme.RadiusXS).BorderWidth(0, 0, 1, 0).BorderColor(t.line).Label(r.Name)
			targetBG := ui.Transparent
			if b.Hovered() {
				targetBG = t.accent.Alpha(0.10)
			}
			b.Background(b.AnimateColor("row-bg", targetBG, ui.Animation{Duration: 140 * time.Millisecond, NonMotion: true}))
			when := locales.CommonTba()
			if r.ClosesAt != nil {
				when = compactMoment(r.ClosesAt)
			} else if r.OpensAt != nil {
				when = compactMoment(r.OpensAt)
			}
			if b.Children(func() {
				ui.Box(c).Width(6).Height(6).Radius(3).Background(t.accent).Shrink(0)
				ui.Text(c, r.Name).Lang("ja").FontSize(theme.FontBody).TextColor(t.ink).
					Grow(1).Shrink(1).SingleLine()
				ui.Text(c, when).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.muted).SingleLine().Shrink(0)
			}).Clicked() {
				a.openRound(r)
			}
		}, len(sa.rounds))
	}
	heading := locales.SourcesStageUpcomingShows()
	if sa.upcoming == 0 {
		heading = locales.SourcesStageRecentShows()
	}
	a.stageSectionHead(c, heading, locales.ShowsCount(len(sa.shows)), t)
	if len(sa.shows) == 0 {
		ui.Text(c, locales.SourcesStageNoShows()).FontSize(theme.FontBody).TextColor(t.muted).Padding(12, 0)
		return
	}
	a.stageShowsGrid(c, sa.shows, t, twoCol)
}

func (a *App) stageShowsGrid(c *ui.Context, shows []domain.PublicEvent, t artistTheme, twoCol bool) {
	today := a.today()
	stageGrid(c, twoCol, func(i int) {
		ev := shows[i]
		c.Key("ev:" + ev.ID)
		past := ev.StartDate.Before(today)
		pref := locales.CommonTba()
		if ev.Prefecture != "" {
			pref = prefLabel(ev.Prefecture)
		}
		venue := stageVenueText(ev)
		wd := ev.StartDate.Time(theme.DisplayZone).Weekday()
		wknd := wd == time.Saturday || wd == time.Sunday
		wdShort := weekdayShortAt(wd)
		timeText := locales.CalendarTimeTba()
		if ev.StartAt != nil {
			timeText = ev.StartAt.String()
		}
		b := ui.ButtonBase(c).Row().FillWidth().Padding(9, 8).Margin(0, -8).Gap(12).AlignItems(ui.Center).
			Radius(theme.RadiusXS).BorderWidth(0, 0, 1, 0).BorderColor(t.line).Label(venue)
		if past {
			if t.isDark {
				b.Opacity(0.72)
			} else {
				b.Opacity(0.62)
			}
		}
		targetBG := ui.Transparent
		if b.Hovered() {
			targetBG = t.accent.Alpha(0.11)
		}
		b.Background(b.AnimateColor("row-bg", targetBG, ui.Animation{Duration: 140 * time.Millisecond, NonMotion: true}))
		if b.Children(func() {
			ui.Text(c, pref).Lang("ja").FontSize(theme.FontCaption).TextColor(t.muted).
				Width(64).Shrink(0).SingleLine()
			ui.Text(c, venue).Lang("ja").FontSize(theme.FontBody).TextColor(t.ink).
				Grow(1).Shrink(1).SingleLine().Tooltip(ev.Title + "\n" + venue)
			ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, compactDate(ev.StartDate)).Font(t.monoFont).FontSize(theme.FontCaption).
					TextColor(t.muted).SingleLine()
				wdCol := t.muted
				if wknd && !past {
					if t.id == "vaundy" {
						wdCol = t.ink
					} else {
						wdCol = t.accent
					}
				}
				ui.Text(c, wdShort).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(wdCol).SingleLine()
				ui.Text(c, timeText).Font(t.monoFont).FontSize(theme.FontCaption).
					TextColor(t.muted).SingleLine()
			})
		}).Clicked() {
			a.openEvent(ev)
		}
	}, len(shows))
}

func stageGrid(c *ui.Context, twoCol bool, item func(int), n int) {
	if !twoCol {
		ui.Column(c).FillWidth().Children(func() {
			for i := 0; i < n; i++ {
				item(i)
			}
		})
		return
	}
	ui.Column(c).FillWidth().Children(func() {
		for i := 0; i < n; i += 2 {
			ui.Row(c).FillWidth().Gap(32).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() { item(i) })
				if i+1 < n {
					ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() { item(i + 1) })
				} else {
					ui.Box(c).Grow(1).Shrink(1).MinWidth(0)
				}
			})
		}
	})
}

func (a *App) stageSectionHead(c *ui.Context, title, count string, t artistTheme) {
	ui.Row(c).FillWidth().Margin(22, 0, 8).Padding(0, 0, 8).Gap(10).
		AlignItems(ui.End).BorderWidth(0, 0, 2, 0).BorderColor(t.lineStrong).Children(func() {
		headEl := ui.Text(c, title).Lang("ja").TextColor(t.ink).Grow(1).Shrink(1).SingleLine()
		applyArtistTextStyle(headEl, t, theme.FontTitleMd, t.displayWeight, t.displayTrack*0.4, false)
		ui.Text(c, count).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.muted).SingleLine().Shrink(0)
	})
}

// stageSourcesTab renders the bespoke themed source management cards for one artist.
func (a *App) stageSourcesTab(c *ui.Context, sa stageArtist) {
	t := sa.theme
	ui.Column(c).FillWidth().Margin(18, 0, 0).Gap(16).Children(func() {
		for _, st := range sa.statuses {
			c.Key("src-card:" + st.Config.ID)
			a.stageSourceCard(c, sa, st, t)
		}
		ui.Row(c).Padding(4, 0, 0).Children(func() {
			if stageThemedPillBtn(c.Key("add-for-artist:"+sa.key), locales.SourcesStageAddFor(sa.artistName), icons.Add, t).Clicked() {
				a.sourceForm.artist = sa.artistName
				a.sourceForm.err = ""
				a.sourceForm.open = true
			}
		})
	})
}

func (a *App) stageSourceCard(c *ui.Context, sa stageArtist, st crawler.SourceStatus, t artistTheme) {
	src := st.Config
	name := src.DisplayName(lang())
	shortName := stageSourceShortName(name, sa.artistName, sa.aliases)
	note := src.DisplayNote(lang())
	anns := a.snap.PerSource[src.ID]
	stageThemeCard(c.Key("src-theme-card:"+src.ID), t, false, name, nil, func() {
		// Header row
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			stageDot(c, stageStatusColorForTheme(st, t), 8, src.Enabled && t.isDark)
			a.stageSourceOriginIcon(c, src, sa.artistID, sa.artistName, 22, t.isDark)
			ui.Text(c, shortName).FontSize(theme.FontTitleSm).FontWeight(theme.WeightSemi).TextColor(t.cardInk).
				SingleLine().Shrink(1)
			if layer := layerName(src); layer != "" {
				stageTag(c, layer, t.cardMuted, t.cardMuted.Alpha(0.14))
			}
			ui.Spacer(c)
			label, col, sicon := stateLabel(st)
			fg, bg := stageSemanticForTheme(col, t)
			stageStatePill(c, label, fg, bg, sicon)
			a.stageThemedSwitch(c, src.ID, locales.SourcesEnable(name), src.Enabled, t)
		})
		// Alerts
		if st.State == domain.SyncFailed && st.LastRun.Err != "" {
			a.stageInlineAlert(c, src.ID, st.LastRun.Err, true, src.Enabled && st.State != domain.SyncRunning, t)
		}
		for i, w := range st.Warnings {
			if i == 3 {
				ui.Text(c, locales.SourcesMoreWarnings(len(st.Warnings)-3)).FontSize(theme.FontMicro).TextColor(t.warnFg)
				break
			}
			a.stageInlineAlert(c, src.ID+"-w-"+fmt.Sprint(i), w, false, false, t)
		}
		// Meta row
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Text(c, kindLabel(src.Kind)).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			tip := locales.SourcesManual()
			if src.Interval > 0 {
				tip = locales.SourcesEveryAuto(shortDuration(src.Interval))
			}
			ui.Text(c, everyLabel(src)).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine().Tooltip(tip)
			if st.LastRun.FinishedAt.IsZero() {
				ui.Text(c, locales.SyncNever()).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			} else {
				ui.Text(c, locales.SourcesLastSync(stamp(st.LastRun.FinishedAt))).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			}
			if anns > 0 {
				ui.Text(c, locales.SourcesStageAnnsShort(anns)).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			}
			if st.State == domain.SyncSucceeded && st.Health.Candidates > 0 {
				ui.Text(c, locales.SourcesChecked(st.Health.Candidates)).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			}
			if st.LastRun.New > 0 {
				ui.Text(c, locales.SourcesNewItems(st.LastRun.New)).FontSize(theme.FontCaption).TextColor(t.okCol).SingleLine()
			}
			if st.LastRun.Updated > 0 {
				ui.Text(c, locales.SourcesUpdatedItems(st.LastRun.Updated)).FontSize(theme.FontCaption).TextColor(theme.StatusInfo).SingleLine()
			}
		})
		// URL & action row
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			if src.URL != "" {
				ui.Text(c, src.URL).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.cardMuted).
					Grow(1).Shrink(1).SingleLine().Tooltip(src.URL)
				stageThemedCopyButton(c, "copy-url:"+src.ID, locales.SourcesStageCopyUrl(), src.URL, t)
				if stageIconBtn(c.Key("open:"+src.ID), icons.StageOpen, locales.InspectorOpenSource(), t.cardMuted, t.cardInk, false, false).
					Tooltip(src.URL).Clicked() {
					c.OpenURL(src.URL)
				}
			} else {
				ui.Spacer(c)
			}
			running := st.State == domain.SyncRunning
			syncBtn := stageIconBtnRotating(c.Key("sync:"+src.ID), icons.StageSync, locales.SourcesSync(name), t.cardMuted, t.cardInk, running, !src.Enabled || running)
			if syncBtn.Clicked() {
				a.Refresh(src.ID)
			}
			if src.Kind != domain.SourceDemo {
				del := a.deleteOpen[src.ID]
				if del == nil {
					del = new(bool)
					a.deleteOpen[src.ID] = del
				}
				if stageIconBtn(c.Key("del:"+src.ID), icons.StageDelete, locales.SourcesDelete(name), t.cardMuted, t.errFg, false, running).Clicked() {
					*del = true
				}
				if a.confirmRemoval(c, del, name) {
					a.removeSource(c, src)
				}
			}
		})
		if note != "" {
			ui.Text(c, note).FontSize(theme.FontCaption).TextColor(t.cardMuted).Padding(2, 0, 0)
		}
		a.stageRulesDisclosure(c, src, t)
	})
}

func (a *App) stageRulesDisclosure(c *ui.Context, src domain.SourceConfig, t artistTheme) {
	open := a.srcRulesOpen[src.ID]
	if open == nil {
		open = new(bool)
		a.srcRulesOpen[src.ID] = open
	}
	label := joinMeta(locales.SourcesStageRules(), stageStrategyLabel(src))
	tr := ui.ToggleBase(c.Key("rules-toggle:"+src.ID), open).Expanded(*open).
		Row().Height(24).Padding(0, 8).Gap(5).Radius(theme.RadiusFull).AlignItems(ui.Center).AlignSelf(ui.Start).Label(label)
	fg := t.cardMuted
	if *open || tr.Hovered() {
		fg = t.cardInk
		tr.Background(t.cardInk.Alpha(0.08))
	}
	prog := tr.Animate("chev", b2f(*open), 160*time.Millisecond)
	tr.Children(func() {
		icons.Draw(c, icons.Fold, theme.IconXS, fg).Rotate(90 * prog)
		ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
	if *open {
		type ruleItem struct {
			k string
			v []string
		}
		var items []ruleItem
		if src.Follow != "" {
			items = append(items, ruleItem{"follow", []string{src.Follow}})
		}
		if src.Feature != "" {
			items = append(items, ruleItem{"feature", []string{src.Feature}})
		}
		if src.Article.Item != "" {
			items = append(items, ruleItem{"item", []string{src.Article.Item}})
		}
		if src.Article.ItemTitle != "" {
			items = append(items, ruleItem{"item_title", []string{src.Article.ItemTitle}})
		}
		if len(src.Article.Keywords) > 0 {
			items = append(items, ruleItem{"keywords", src.Article.Keywords})
		}
		if len(src.Article.Exclude) > 0 {
			items = append(items, ruleItem{"exclude", src.Article.Exclude})
		}
		if src.Article.Delay > 0 {
			items = append(items, ruleItem{"delay", []string{src.Article.Delay.String()}})
		}
		ui.Column(c.Key("rules-body:"+src.ID)).FillWidth().Padding(10, 12).Gap(6).Radius(theme.RadiusSM).
			Background(t.cardInk.Alpha(0.05)).Border(1, t.cardBorder.Alpha(0.22)).
			Transition(ui.ElementTransition{
				Duration:     200 * time.Millisecond,
				Ease:         ui.EaseOut,
				ExitDuration: 140 * time.Millisecond,
				Enter:        &ui.Motion{Collapse: true, Opacity: 0},
				Exit:         &ui.Motion{Collapse: true, Opacity: 0},
			}).Children(func() {
			if len(items) == 0 {
				ui.Text(c, locales.SourcesStageRulesDefault()).FontSize(theme.FontCaption).TextColor(t.cardMuted)
				return
			}
			for _, it := range items {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
					ui.Text(c, it.k).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.cardMuted).Width(78).Shrink(0)
					ui.Row(c).Grow(1).Shrink(1).Gap(4).Wrap().Children(func() {
						for _, val := range it.v {
							ui.Box(c).Padding(1, 6).Radius(theme.RadiusXS).
								Background(t.cardBg).Border(1, t.cardBorder.Alpha(0.25)).Children(func() {
								ui.Text(c, val).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.cardInk)
							})
						}
					})
				})
			}
		})
	}
}

func stageStrategyLabel(src domain.SourceConfig) string {
	switch src.Kind {
	case domain.SourceAPI:
		return locales.SourcesStageRulesApi()
	case domain.SourceDemo:
		return locales.SourcesStageRulesDemo()
	case domain.SourceRSS:
		return locales.SourcesKindRss()
	}
	switch {
	case src.Article.Item != "":
		return locales.SourcesStageRulesInline()
	case src.Feature != "":
		return locales.SourcesStageRulesFeature()
	case src.Follow != "":
		return locales.SourcesStageRulesFollow()
	default:
		return locales.SourcesStageRulesSingle()
	}
}
