package views

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// stageArtistMasthead renders the monumental editorial artist title in the
// artist's signature display font beside a borderless radially feathered portrait.
func (a *App) stageArtistMasthead(c *ui.Context, sa stageArtist) {
	t := sa.theme
	runes := utf8.RuneCountInString(sa.artistName)
	titleSize := float32(theme.FontStageLg)
	if runes > 12 {
		titleSize = theme.FontStageSm
	}
	ui.Column(c).FillWidth().Gap(8).Padding(0, 0, 6).Children(func() {
		if sa.failed > 0 {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				stageTag(c, locales.SourcesStageFailedShort(sa.failed), t.errFg, t.errBg)
			})
		} else if sa.check > 0 {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				stageTag(c, locales.SourcesStageCheckShort(), t.warnFg, t.warnBg)
			})
		}
		ui.Row(c).FillWidth().Gap(20).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
				nameEl := ui.Text(c, sa.artistName).Lang("ja").TextColor(t.ink).SingleLine()
				applyArtistTextStyle(nameEl, t, titleSize, t.displayWeight, t.displayTrack, t.displayGlow.A > 0)
				if len(sa.aliases) > 0 {
					ui.Text(c, strings.Join(sa.aliases, " / ")).Lang("ja").FontSize(theme.FontCaption).
						TextColor(t.muted).SingleLine()
				}
			})
			a.stageMastheadPortrait(c, sa)
		})
	})
}

func (a *App) stageMastheadPortrait(c *ui.Context, sa stageArtist) {
	if bmp := a.featheredBitmap(sa.artistID); bmp != nil {
		const size = float32(104)
		ui.Image(c, bmp).Fit(ui.Cover).Size(size, size).Margin(-8, 0, -8, 0).Shrink(0).
			Role(ui.RoleImage).Label(locales.ArtistAvatarRole(sa.artistName))
		return
	}
	const fallbackSize = float32(76)
	col := a.artistColor(sa.artistID, sa.artistName)
	art := a.defaultAvatar(sa.artistID, col)
	box := ui.Box(c).Size(fallbackSize, fallbackSize).Shrink(0).
		Role(ui.RoleImage).Label(locales.ArtistAvatarRole(sa.artistName))
	animate := !c.Preferences().ReduceMotion
	phase := avatarPhaseOffset(sa.artistID)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		art.draw(p, r, phase, animate, 0)
	})
}

func (a *App) stageCardSyncBtn(c *ui.Context, sa stageArtist) {
	t := sa.theme
	var enabledIDs []string
	for _, st := range sa.statuses {
		if st.Config.Enabled {
			enabledIDs = append(enabledIDs, st.Config.ID)
		}
	}
	disabled := len(enabledIDs) == 0 || sa.syncing
	label := locales.CommonSyncNow()
	if sa.syncing {
		label = locales.SourcesStageSyncing()
	}
	b := ui.ButtonBase(c.Key("card-sync:"+sa.key)).Row().Height(26).Padding(0, 10).Gap(5).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Disabled(disabled).Label(label)
	hov := !disabled && b.Hovered()
	targetBG := ui.Transparent
	targetBD := t.cardBorder.Alpha(0.28)
	targetFg := t.cardInk
	if hov {
		targetBG = t.cardInk.Alpha(0.06)
		targetBD = t.accent
		targetFg = t.accent
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true}
	bg := b.AnimateColor("bg", targetBG, anim)
	bd := b.AnimateColor("bd", targetBD, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(bg).Border(1, bd)
	if disabled {
		b.Opacity(0.45)
	}
	if b.Children(func() {
		icons.SyncView(c, icons.StageSync, theme.IconSM, fg, hov, sa.syncing)
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	}).Clicked() {
		a.Refresh(enabledIDs...)
	}
}

// stageOverviewTab mirrors jpopfans.vercel.app's live record pages:
// immediate tour heading + 2-col schedule, then bespoke floating signature cards (.lx-card).
func (a *App) stageOverviewTab(c *ui.Context, sa stageArtist, sheetW float32) {
	t := sa.theme
	// 1. Tour heading + 2-column schedule immediately beneath the artist masthead.
	if len(sa.shows) > 0 {
		heading := sa.primaryTour
		if heading == "" {
			if sa.upcoming > 0 {
				heading = locales.SourcesStageUpcomingShows()
			} else {
				heading = locales.SourcesStageRecentShows()
			}
		}
		count := sa.upcoming
		if count == 0 {
			count = len(sa.shows)
		}
		a.stageSectionHead(c, heading, locales.ShowsCount(count), t)
		limit := min(len(sa.shows), 12)
		a.stageShowsGrid(c, sa.shows[:limit], t, sheetW >= 780)
		if len(sa.shows) > 12 {
			more := ui.ButtonBase(c.Key("grid-more-shows")).Row().Padding(10, 0, 0).AlignItems(ui.Center).
				AlignSelf(ui.Start).Justify(ui.Start).Label(locales.SourcesStageViewAllShows(count))
			col := t.muted
			if more.Hovered() {
				col = t.ink
			}
			if more.Children(func() {
				ui.Text(c, formatLinkAction(locales.SourcesStageViewAllShows(count))).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(col).SingleLine()
			}).Clicked() {
				a.srcArtistTab = srcArtistShows
			}
		}
	}

	// 2. Signature floating cards row (.lh-count): giant countdown + shows/posts metric.
	stack := sheetW < 760
	if stack {
		ui.Column(c).FillWidth().Margin(26, 0, 0).Gap(18).Children(func() {
			a.stageCountdownCard(c, sa)
			a.stageStatsCard(c, sa)
		})
	} else {
		ui.Row(c).FillWidth().Margin(26, 0, 0).Gap(20).AlignItems(ui.Stretch).Children(func() {
			ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() { a.stageCountdownCard(c, sa) })
			ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() { a.stageStatsCard(c, sa) })
		})
	}

	// 3. Full-width bespoke floating Official Sources card.
	ui.Box(c).FillWidth().Margin(20, 0, 0).Children(func() {
		a.stageSourcesSummaryCard(c, sa)
	})
}

func (a *App) stageCountdownCard(c *ui.Context, sa stageArtist) {
	t := sa.theme
	switch {
	case len(sa.rounds) > 0:
		r := sa.rounds[0]
		var m *domain.Moment
		var sub string
		if r.ClosesAt != nil {
			m = r.ClosesAt
			sub = locales.ArtistCloses(momentLabel(m))
		} else if r.OpensAt != nil {
			m = r.OpensAt
			sub = locales.ArtistOpens(momentLabel(m))
		} else {
			sub = locales.CommonTba()
		}
		var big string
		if m == nil {
			big = "—"
		} else {
			days := a.today().DaysUntil(m.Date)
			switch {
			case days <= 0:
				big = locales.CommonToday()
			default:
				big = fmt.Sprintf("D-%d", days)
			}
		}
		stageThemeCard(c.Key("card-countdown:"+r.ID), t, true, r.Name, func() {
			a.openRound(r)
		}, func() {
			ui.Text(c, locales.SourcesStageNextTicket()).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.cardMuted)
			ui.Text(c, big).Font(t.displayFont).FontSize(theme.FontStageSm).FontWeight(t.displayWeight).
				TextColor(t.accent).SingleLine()
			ui.Text(c, r.Name).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(t.cardInk).SingleLine()
			ui.Text(c, sub).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
		})
	case sa.upcoming > 0:
		ev := sa.shows[0]
		days := a.today().DaysUntil(ev.StartDate)
		big := locales.CommonToday()
		if days > 0 {
			big = fmt.Sprintf("D-%d", days)
		}
		stageThemeCard(c.Key("card-countdown:"+ev.ID), t, true, stageVenueText(ev), func() {
			a.openEvent(ev)
		}, func() {
			ui.Text(c, locales.SourcesStageNextShow()).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.cardMuted)
			ui.Text(c, big).Font(t.displayFont).FontSize(theme.FontStageSm).FontWeight(t.displayWeight).
				TextColor(t.accent).SingleLine()
			ui.Text(c, stageVenueText(ev)).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(t.cardInk).SingleLine()
			timeText := locales.CalendarTimeTba()
			if ev.StartAt != nil {
				timeText = ev.StartAt.String()
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, compactDate(ev.StartDate)).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
				ui.Text(c, weekdayShortAt(ev.StartDate.Time(theme.DisplayZone).Weekday())).FontSize(theme.FontMicro).TextColor(t.cardMuted).SingleLine()
				ui.Text(c, timeText).Font(t.monoFont).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
			})
		})
	default:
		stageThemeCard(c.Key("card-countdown-empty"), t, false, locales.ArtistNoUpcoming(), nil, func() {
			ui.Text(c, locales.SourcesStageNextShow()).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.cardMuted)
			ui.Text(c, "—").Font(t.displayFont).FontSize(theme.FontStageSm).FontWeight(t.displayWeight).
				TextColor(t.cardMuted).SingleLine()
			ui.Text(c, locales.ArtistNoUpcoming()).FontSize(theme.FontBody).TextColor(t.cardMuted).SingleLine()
		})
	}
}

func (a *App) stageStatsCard(c *ui.Context, sa stageArtist) {
	t := sa.theme
	showVal := sa.upcoming
	showLbl := locales.SourcesStageUpcomingCount()
	if showVal == 0 && len(sa.shows) > 0 {
		showVal = len(sa.shows)
		showLbl = locales.SourcesStageTotalShows()
	}
	stageThemeCard(c.Key("card-stats:"+sa.key), t, len(sa.shows) > 0, showLbl, func() {
		a.srcArtistTab = srcArtistShows
	}, func() {
		ui.Text(c, showLbl).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.cardMuted)
		ui.Row(c).Gap(22).AlignItems(ui.End).Children(func() {
			ui.Text(c, fmt.Sprint(showVal)).Font(t.displayFont).FontSize(theme.FontStageSm).FontWeight(t.displayWeight).
				TextColor(t.cardInk).SingleLine()
			ui.Column(c).Gap(1).Padding(0, 0, 6).Children(func() {
				ui.Text(c, fmt.Sprint(sa.anns)).Font(t.monoFont).FontSize(theme.FontTitleMd).FontWeight(theme.WeightBold).TextColor(t.cardInk).SingleLine()
				ui.Text(c, locales.SourcesStageAnnsCount()).FontSize(theme.FontMicro).TextColor(t.cardMuted).SingleLine()
			})
		})
		if len(sa.rounds) > 0 {
			ui.Text(c, locales.SourcesStageRoundsCount(len(sa.rounds))).FontSize(theme.FontCaption).TextColor(t.cardMuted).SingleLine()
		}
	})
}

func (a *App) stageSourcesSummaryCard(c *ui.Context, sa stageArtist) {
	t := sa.theme
	stageThemeCard(c.Key("card-sources:"+sa.key), t, false, locales.SourcesStageOfficialSources(), nil, func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.SourcesStageOfficialSources()).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(t.cardMuted)
			ui.Spacer(c)
			a.stageCardSyncBtn(c, sa)
			manage := ui.ButtonBase(c.Key("now-manage-sources")).Row().Padding(2, 0).AlignItems(ui.Center).
				Label(locales.SourcesStageManageSources())
			fg := t.cardMuted
			if manage.Hovered() {
				fg = t.accent
			}
			if manage.Children(func() {
				ui.Text(c, formatLinkAction(locales.SourcesStageManageSources())).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
			}).Clicked() {
				a.srcArtistTab = srcArtistSources
			}
		})
		for i, st := range sa.statuses {
			src := st.Config
			name := src.DisplayName(lang())
			shortName := stageSourceShortName(name, sa.artistName, sa.aliases)
			c.Key("now-src:" + src.ID)
			row := ui.Column(c).FillWidth().Gap(6).Padding(8, 0, 2)
			if i > 0 {
				row.BorderWidth(1, 0, 0, 0).BorderColor(t.cardBorder.Alpha(0.16))
			}
			row.Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
					b := ui.ButtonBase(c.Key("now-src-open:"+src.ID)).Row().Grow(1).Shrink(1).MinWidth(0).
						Gap(8).Padding(2, 0).AlignItems(ui.Center).Justify(ui.Start).Label(name).Tooltip(src.URL)
					fg := t.cardInk
					if b.Hovered() {
						fg = t.accent
					}
					if b.Children(func() {
						stageDot(c, stageStatusColorForTheme(st, t), 8, st.Config.Enabled && t.isDark)
						ui.Text(c, shortName).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(fg).SingleLine().Shrink(1)
						if src.URL != "" {
							icons.Draw(c, icons.StageOpen, theme.IconXS, t.cardMuted)
						}
					}).Clicked() && src.URL != "" {
						c.OpenURL(src.URL)
					}
					ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
						if anns := a.snap.PerSource[src.ID]; anns > 0 {
							ui.Text(c, locales.SourcesStageAnnsShort(anns)).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.cardMuted).SingleLine()
						}
						ui.Text(c, everyLabel(src)).Font(t.monoFont).FontSize(theme.FontMicro).TextColor(t.cardMuted).SingleLine()
					})
					a.stageThemedSwitch(c, src.ID, locales.SourcesEnable(name), src.Enabled, t)
				})
				if st.State == domain.SyncFailed && st.LastRun.Err != "" {
					a.stageInlineAlert(c, src.ID, st.LastRun.Err, true, st.Config.Enabled && st.State != domain.SyncRunning, t)
				} else if len(st.Warnings) > 0 {
					a.stageInlineAlert(c, src.ID, st.Warnings[0], false, st.Config.Enabled && st.State != domain.SyncRunning, t)
				}
			})
		}
	})
}

func (a *App) stageInlineAlert(c *ui.Context, id, msg string, isErr, canRetry bool, t artistTheme) {
	bg, fg := t.warnBg, t.warnFg
	if isErr {
		bg, fg = t.errBg, t.errFg
	}
	ui.Row(c).FillWidth().Padding(6, 10).Gap(8).Radius(theme.RadiusSM).Background(bg).AlignItems(ui.Center).Children(func() {
		ui.Text(c, msg).FontSize(theme.FontMicro).TextColor(fg).Grow(1).Shrink(1).SingleLine().Tooltip(msg)
		if canRetry {
			if stageMiniRetry(c.Key("retry:"+id), locales.SourcesStageRetry(), fg).Clicked() {
				a.Refresh(id)
			}
		}
	})
}

func (a *App) stageArtistPager(c *ui.Context, artists []stageArtist, idx int) {
	if len(artists) == 0 {
		return
	}
	t := artists[idx].theme
	prev := artists[(idx-1+len(artists))%len(artists)]
	next := artists[(idx+1)%len(artists)]
	ui.Row(c).FillWidth().Margin(34, 0, 0).Padding(18, 0, 0).Gap(12).
		AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(t.line).Children(func() {
		if len(artists) > 1 {
			if stageThemedPagerBtn(c.Key("pager-prev"), "‹ "+prev.artistName, true, t).Clicked() {
				a.openStageArtistDir(prev.key, a.srcArtistTab, -1)
			}
		}
		ui.Spacer(c)
		if stageThemedPagerBtn(c.Key("pager-back"), "← "+locales.SourcesStageBackArtists(), false, t).Clicked() {
			a.srcRoute = srcRouteIndex
			a.srcArtistDir = 0
		}
		ui.Spacer(c)
		if len(artists) > 1 {
			if stageThemedPagerBtn(c.Key("pager-next"), next.artistName+" ›", true, t).Clicked() {
				a.openStageArtistDir(next.key, a.srcArtistTab, 1)
			}
		}
	})
}

func stageThemedPagerBtn(c *ui.Context, text string, ja bool, t artistTheme) ui.Element {
	b := ui.ButtonBase(c).Row().Height(34).Padding(0, 14).Radius(max(min(t.cardRadius, 12), 4)).
		Background(t.cardBg).AlignItems(ui.Center).Label(text)
	targetBD := t.cardBorder.Alpha(0.75)
	if b.Hovered() {
		targetBD = t.accent
	}
	bd := b.AnimateColor("bd", targetBD, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})
	b.Border(1.2, bd)
	return b.Children(func() {
		txt := ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.cardInk).SingleLine()
		if ja {
			txt.Lang("ja")
		}
	})
}
