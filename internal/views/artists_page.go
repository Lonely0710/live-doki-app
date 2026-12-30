package views

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/catalog"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/normalize"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func artistNextDate(d domain.Date) string {
	return fmt.Sprintf("%d.%d.%d", d.Year, int(d.Month), d.Day)
}

// displayArtistAliases deduplicates aliases (case/width/punctuation folded)
// and drops any alias equivalent to the artist's primary display name.
func displayArtistAliases(ar domain.Artist) []string {
	if len(ar.Aliases) == 0 {
		return nil
	}
	seen := map[string]bool{normalize.Key(ar.Name): true}
	var out []string
	for _, raw := range ar.Aliases {
		alias := strings.TrimSpace(raw)
		if alias == "" {
			continue
		}
		k := normalize.Key(alias)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, alias)
	}
	return out
}

func page(c *ui.Context, fn func()) {
	ui.Scroll(c).Grow(1).Shrink(1).Children(func() {
		ui.Column(c).FillWidth().Padding(22, theme.ContentPadding+4).Gap(16).Children(fn)
	})
}

// Artists.

// artistSummaries lists the pinned artists first, keeping the catalog's order
// among each group.
func (a *App) artistSummaries() []catalog.ArtistSummary {
	return a.cache.artistSummaries(a.snap, a.today(), a.pinsVer, a.pins)
}

func (a *App) rawArtistSummaries() []catalog.ArtistSummary {
	return a.cache.rawArtistSummaries(a.snap, a.today())
}

func (a *App) selectedArtist(sums []catalog.ArtistSummary) *catalog.ArtistSummary {
	if len(sums) == 0 {
		return nil
	}
	for i := range sums {
		if sums[i].Artist.ID == a.artistID {
			return &sums[i]
		}
	}
	return &sums[0]
}

// togglePin puts an artist at the top of the list or back with the others,
// and saves the choice locally.
func (a *App) togglePin(c *ui.Context, id string) {
	if a.pins[id] {
		delete(a.pins, id)
	} else {
		a.pins[id] = true
	}
	a.pinsVer++
	if a.opt.SavePins == nil {
		return
	}
	ids := make([]string, 0, len(a.pins))
	for p := range a.pins {
		ids = append(ids, p)
	}
	sort.Strings(ids)
	if err := a.opt.SavePins(ids); err != nil {
		c.Toast(locales.ArtistPinSaveFailed(err.Error()))
	}
}

// pinButton is the pin at the right of an artist's row: outlined when the
// artist is among the others, coral when pinned.
func (a *App) pinButton(c *ui.Context, id, name string) ui.Element {
	on := a.pins[id]
	label, icon := locales.ArtistPin(name), icons.Pin
	if on {
		label, icon = locales.ArtistUnpin(name), icons.PinActive
	}
	b := ui.ButtonBase(c).Size(26, 26).Shrink(0).Center().Radius(theme.RadiusFull).Label(label).Tooltip(label)
	switch {
	case b.Pressed():
		b.Background(theme.Pressed)
	case b.Hovered():
		b.Background(theme.Hover)
	}
	hot := b.Hovered() || b.FocusVisible()
	if b.Children(func() {
		col := theme.TextDisabled
		switch {
		case on:
			col = theme.Action
		case hot:
			col = theme.CoralText
		}
		icons.DrawHot(c, icon, theme.IconMD, col, hot)
	}).Clicked() {
		a.togglePin(c, id)
	}
	return b
}

// artistsPage renders directly on the panoramic frosted Liquid Glass curtain
// (01-B): the left artist list has no nested card box and is separated from
// the right detail pane by a single subtle vertical hairline.
func (a *App) artistsPage(c *ui.Context) {
	sums := a.artistSummaries()
	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Children(func() {
		ui.Box(c).FillWidth().Padding(12, 14, 10, 14).Children(func() {
			a.artistsHeading(c, sums)
		})
		if len(sums) == 0 {
			ui.Column(c).Grow(1).Shrink(1).FillWidth().Padding(24).Children(func() {
				emptyState(c, sceneArtists, locales.ArtistsEmptyTitle(), locales.ArtistsEmptyBody())
			})
			return
		}
		sel := a.selectedArtist(sums)
		glass := a.usesGlassVisual()
		ui.Row(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
			listPane := ui.Column(c).Width(272).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(theme.Hairline)
			if glass {
				listPane.Background(ui.RGBA(255, 254, 251, 0.24))
			}
			listPane.Children(func() {
				scrollOnMove(c, ui.Scroll(c.Key("artists-list")).Fill().
					ScrollbarInsets(12, 4, 12).Label(locales.ArtistsListLabel()), &a.artistsListScroll).Children(func() {
					ui.Column(c).FillWidth().Padding(10, 8).Gap(2).Children(func() {
						for _, s := range sums {
							c.Key(s.Artist.ID)
							selected := s.Artist.ID == sel.Artist.ID
							row := ui.Row(c).FillWidth().Padding(4, 6).Gap(4).Radius(theme.RadiusMD).AlignItems(ui.Center)
							if selected {
								a.styleElevatedSelectedPill(row)
							} else {
								targetBG := ui.Transparent
								switch {
								case row.Hovered() && glass:
									targetBG = theme.GlassSheenHover
									row.InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
								case row.Hovered():
									targetBG = theme.Hover
								}
								row.Background(row.AnimateColor("artist-row-bg", targetBG, colorAnimFast()))
							}
							row.Children(func() {
								b := ui.ButtonBase(c).Row().Grow(1).Shrink(1).AlignItems(ui.Center).Gap(10).Padding(4, 4).
									Radius(theme.RadiusSM).Justify(ui.Start).Label(s.Artist.Name)
								if b.Pressed() {
									b.Background(theme.Pressed)
								}
								if b.Children(func() {
									a.avatarCircleView(c, s.Artist.ID, s.Artist.Name, 34)
									ui.Column(c).Shrink(1).Gap(2).Children(func() {
										t := ui.Text(c, s.Artist.Name).Lang("ja").FontSize(theme.FontBody).Bold().SingleLine()
										if selected {
											t.TextColor(theme.CoralText)
										}
										if s.Next != nil {
											metaCol := theme.TextSecondary
											if selected {
												metaCol = theme.CoralText.Alpha(0.78)
											}
											pref := ""
											if s.Next.Prefecture != "" {
												pref = prefLabel(s.Next.Prefecture)
											}
											tip := locales.ArtistNext(a.nextDay(s.Next.StartDate))
											if pref != "" {
												tip += "  " + pref
											}
											ui.Row(c).Gap(6).AlignItems(ui.Center).Tooltip(tip).Children(func() {
												ui.Row(c).Gap(4).Shrink(0).AlignItems(ui.Center).Children(func() {
													icons.Draw(c, icons.NextShow, theme.IconXS, metaCol).Shrink(0)
													ui.Text(c, artistNextDate(s.Next.StartDate)).Font(theme.FontMono).
														FontSize(theme.FontMicro).TextColor(metaCol).SingleLine()
												})
												if pref != "" {
													pt := ui.Text(c, pref).FontSize(theme.FontMicro).
														TextColor(metaCol).SingleLine().Shrink(1)
													if lang() != "en" {
														pt.Lang("ja")
													}
												}
											})
										}
									})
								}).Clicked() {
									if a.artistID != s.Artist.ID {
										a.artistDetailScroll = ui.ScrollState{}
									}
									a.artistID = s.Artist.ID
									a.tourPickOpen = false
								}
								a.pinButton(c, s.Artist.ID, s.Artist.Name)
							})
						}
					})
				})
			})
			ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Draw(func(p *ui.Painter, r ui.Rect) {
				artistCol := a.artistColor(sel.Artist.ID, sel.Artist.Name)
				base := stageThemeFor(sel.Artist.Name, artistCol)
				st := base
				for _, t := range sel.Tours {
					if t.Name != "" && !isFestivalTour(t) && !a.endedTour(t) {
						if special, ok := specialTourThemeFor(t.Name, base); ok {
							st = special
						}
						break
					}
				}
				if st.bgKind != bgHoneycomb && st.bgKind != bgTealHoneycomb {
					return
				}
				p.Clip(r, 0, func() {
					drawThemeBackground(p, r, st)
					veil := ui.RGBA(255, 254, 251, 0.72)
					if st.isDark {
						veil = ui.RGBA(14, 16, 22, 0.88)
					}
					p.Fill(r, veil, 0)
				})
			}).Children(func() {
				scrollOnMove(c, ui.Scroll(c.Key("artist-detail:"+sel.Artist.ID)).Fill().
					ScrollbarInsets(12, 4, 12).Label(locales.ArtistDetailLabel()), &a.artistDetailScroll).Children(func() {
					ui.Column(c).FillWidth().Padding(16, 20, 22, 20).Gap(12).Children(func() { a.artistDetail(c, *sel) })
				})
			})
		})
	})
}

func (a *App) artistDetail(c *ui.Context, s catalog.ArtistSummary) {
	pal := theme.Artist(a.artistColor(s.Artist.ID, s.Artist.Name))
	active := make([]catalog.Tour, 0, len(s.Tours))
	ended := 0
	for _, t := range s.Tours {
		if a.endedTour(t) {
			ended++
			continue
		}
		active = append(active, t)
	}
	tours := s.Tours
	if a.hideEnded {
		tours = active
		if pick := a.tourPick[s.Artist.ID]; pick != "" && !hasTour(tours, pick) {
			delete(a.tourPick, s.Artist.ID)
		}
	}
	drawerTours := tours
	if pick := a.tourPick[s.Artist.ID]; pick != "" && len(tours) > 0 {
		var only []catalog.Tour
		for _, t := range tours {
			if tourKey(t.Name) == pick {
				only = append(only, t)
			}
		}
		if len(only) > 0 {
			tours = only
		} else {
			delete(a.tourPick, s.Artist.ID)
		}
	}
	var months []artistMonthBucket
	totalLives, totalTickets := 0, 0
	if len(s.Tours) > 0 && len(tours) > 0 {
		months = buildArtistMonths(tours)
		for _, m := range months {
			totalLives += m.LiveCount
			totalTickets += m.TicketCount
		}
	}

	hero := ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Padding(12, 14).Radius(theme.RadiusLG).
		Gradient(pal.Tint, ui.RGBA(255, 254, 251, 0.45), 110)
	if a.usesGlassVisual() {
		hero.InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim)
	}
	hero.Children(func() {
		a.featheredAvatarView(c, s.Artist.ID, s.Artist.Name, 76, 54, -8, -2, -8, -4)
		ui.Column(c).Gap(6).Shrink(1).MinWidth(0).Children(func() {
			ui.Text(c, s.Artist.Name).Lang("ja").FontSize(theme.FontTitleMd).Bold().TextColor(pal.Text)
			if aliases := displayArtistAliases(s.Artist); len(aliases) > 0 {
				aliasBG := pal.Accent.Alpha(0.10)
				if a.usesGlassVisual() {
					aliasBG = ui.RGBA(255, 255, 255, 0.56)
				}
				ui.Row(c).Gap(5).Wrap().AlignItems(ui.Center).Children(func() {
					for _, alias := range aliases {
						ui.Box(c).Height(20).Padding(0, 8).Radius(theme.RadiusFull).
							Background(aliasBG).Center().Shrink(0).Children(func() {
							ui.Text(c, alias).Lang("ja").FontSize(theme.FontMicro).
								FontWeight(theme.WeightMedium).TextColor(pal.Text.Alpha(0.78)).SingleLine()
						})
					}
				})
			}
		})
		ui.Spacer(c)
		ui.Row(c).Gap(12).Shrink(0).AlignItems(ui.Center).Children(func() {
			if totalLives > 0 || totalTickets > 0 {
				ui.Row(c).Gap(10).Shrink(0).AlignItems(ui.Center).Children(func() {
					if totalLives > 0 {
						stat(c, fmt.Sprint(totalLives), locales.StatShows(totalLives))
					}
					if totalTickets > 0 {
						stat(c, fmt.Sprint(totalTickets), locales.StatTickets(totalTickets))
					}
				})
			}
			if len(s.Tours) > 1 {
				a.tourFilter(c, s, drawerTours)
			}
		})
	})
	if len(s.Tours) == 0 {
		a.artistGlassEmpty(c, sceneDay, locales.ArtistEmptyBody(), "")
		return
	}
	if len(tours) == 0 {
		caption(c, locales.ArtistHiddenEnded(ended))
		return
	}

	detailW := a.sheetWidth(c) - 272 - 40
	if detailW < 320 {
		detailW = 320
	}
	twoCols := detailW >= 480

	// 03-B: 4-color legend + frosted white-jade glass mini-calendars.
	activeMonth := a.artistMonth[s.Artist.ID]
	if activeMonth != 0 && !hasMonthBucket(months, activeMonth) {
		activeMonth = 0
		delete(a.artistMonth, s.Artist.ID)
	}
	hasMonthsToggle := false
	if len(months) > 0 {
		a.artistLegendBar(c, s.Artist.ID, pal, months, activeMonth)
		hasMonthsToggle = a.artistMiniCalendarStrip(c, s.Artist.ID, pal, months, activeMonth, detailW)
	}

	// Control bar (fig 5 slot): optional history-months pill on left, 巡演 / 抽选 switch on right.
	a.artistModeBar(c, s.Artist.ID, len(months), hasMonthsToggle)

	ui.Column(c.Key("artist-tab-pane:" + fmt.Sprint(a.artistTab))).FillWidth().Gap(12).Children(func() {
		if a.artistTab == 1 {
			a.artistLotteriesView(c, s, tours, activeMonth)
			return
		}
		a.artistToursView(c, s, tours, pal, activeMonth, twoCols)
	})
}

func (a *App) artistModeBar(c *ui.Context, artistID string, totalMonths int, hasMonthsToggle bool) {
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		if hasMonthsToggle {
			showAll := a.artistMonthsAll[artistID]
			label := locales.ArtistMonthsMore(totalMonths)
			if showAll {
				label = locales.ArtistMonthsLess()
			}
			b := ui.ButtonBase(c.Key("mcal-toggle-all")).Row().Height(26).Padding(0, 11).Gap(4).
				Radius(theme.RadiusFull).AlignItems(ui.Center).Label(label)
			if a.usesGlassVisual() {
				b.Background(theme.GlassFieldFill).
					Border(1, ui.RGBA(255, 255, 255, 0.75)).
					InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim)
			} else {
				b.Background(theme.CloudWhite).Border(1, theme.PaperRim)
			}
			if b.Hovered() {
				b.Background(theme.CloudWhite)
			}
			if b.Children(func() {
				ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.TextSecondary).SingleLine()
			}).Clicked() {
				a.artistMonthsAll[artistID] = !showAll
			}
		}
		ui.Spacer(c)
		segmentedChoice(c, &a.artistTab, []string{locales.ArtistTabTours(), locales.ArtistTabLotteries()}, locales.ArtistTabSwitchLabel(), nil)
	})
}

// artistToursView (02-B + remark): only the active primary non-festival tour
// wears the artist's flagship honeycomb world. Secondary tours and festivals
// resolve official fetched colors/favicons or curated non-honeycomb themes.
// Solo shows without a tour sit frameless on the glass curtain using LiveFill.
func (a *App) artistToursView(c *ui.Context, s catalog.ArtistSummary, tours []catalog.Tour, pal theme.ArtistPalette, activeMonth int, twoCols bool) {
	artistCol := a.artistColor(s.Artist.ID, s.Artist.Name)
	base := stageThemeFor(s.Artist.Name, artistCol)
	artistBV := a.brandVisual(s.Artist.ID)

	primaryIdx := -1
	for i, t := range tours {
		if t.Name != "" && !isFestivalTour(t) && !a.endedTour(t) {
			primaryIdx = i
			break
		}
	}

	shownAny := false
	for i, t := range tours {
		shows := t.Events
		if t.Name == "" {
			today := a.today()
			shows = append([]domain.PublicEvent(nil), t.Events...)
			sort.SliceStable(shows, func(i, j int) bool {
				ui := !shows[i].StartDate.Before(today)
				uj := !shows[j].StartDate.Before(today)
				if ui != uj {
					return ui
				}
				if ui {
					return shows[i].StartDate.Before(shows[j].StartDate)
				}
				return shows[j].StartDate.Before(shows[i].StartDate)
			})
		}
		if activeMonth != 0 {
			var filtered []domain.PublicEvent
			for _, ev := range shows {
				if monthKey(ev.StartDate) == activeMonth {
					filtered = append(filtered, ev)
				}
			}
			if len(filtered) == 0 {
				continue
			}
			shows = filtered
		}
		if len(shows) == 0 {
			continue
		}
		shownAny = true
		c.Key("tour:" + t.Name)
		if t.Name != "" {
			tourBV := a.brandVisual(tourBrandKey(t.Name))
			st, isFest := resolveTourTheme(s.Artist.Name, artistCol, base, t, i == primaryIdx, tourBV)
			a.artistStageTourBlock(c, s.Artist.ID, t, shows, st, activeMonth, twoCols, tourBV, artistBV, isFest)
		} else {
			a.artistSoloBlock(c, s.Artist.ID, t, shows, pal, activeMonth, twoCols)
		}
	}
	if !shownAny {
		a.artistGlassEmpty(c, sceneDay, locales.ArtistMonthEmptyTitle(), locales.ArtistMonthEmptyBody())
	}
}

func (a *App) artistStageTourBlock(c *ui.Context, artistID string, t catalog.Tour, shows []domain.PublicEvent, st artistTheme, activeMonth int, twoCols bool, tourBV, artistBV *stageBrandVisual, isFest bool) {
	name := tourLabel(t.Name)
	ended := a.endedTour(t)
	open := a.tourShown(artistID, t.Name, ended)
	expanded := *open || activeMonth != 0
	span := tourDateSpan(t.Events)
	innerRad := float32(theme.RadiusLG - 1)

	ui.Column(c).FillWidth().Radius(theme.RadiusLG).Border(1, st.line).Clip().
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, theme.RadiusLG, func() {
				drawThemeBackground(p, r, st)
			})
		}).Children(func() {
		tr := ui.ToggleBase(c.Key("tour-toggle"), open).Row().FillWidth().
			Padding(12, 14, 15, 14).Gap(10).AlignItems(ui.Center).Justify(ui.Start).
			Expanded(expanded).Label(locales.ArtistToggle(name)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				drawTourBannerBg(p, r, st, innerRad, !expanded)
			})
		prog := tr.Animate("chev", b2f(expanded), 180*time.Millisecond)
		tr.Children(func() {
			drawTourBannerNameplate(c, tourBV, artistBV, name, st, isFest, expanded)
			drawTourBannerTitle(c, name, span, st)
			ui.Row(c).Gap(6).Shrink(0).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Height(20).Padding(0, 8).Radius(theme.RadiusFull).
					Background(st.headerFg.Alpha(0.14)).Center().Children(func() {
					ui.Text(c, locales.ShowsCount(len(shows))).FontSize(theme.FontMicro).
						FontWeight(theme.WeightMedium).TextColor(st.headerFg).SingleLine()
				})
				ui.Box(c).Size(20, 20).Radius(theme.RadiusFull).Background(st.headerFg.Alpha(0.14)).Center().Children(func() {
					icons.Draw(c, icons.Fold, theme.IconXS, st.headerFg).Opacity(0.92).Rotate(90 * prog)
				})
			})
		})
		if !expanded {
			return
		}
		var siteBg *ui.Bitmap
		if tourBV != nil && tourBV.bgBmp != nil {
			siteBg = tourBV.bgBmp
		}
		onSiteBg := siteBg != nil
		body := ui.Column(c.Key("tour-body:" + t.Name)).FillWidth().Clip().Transition(collapseTransition())
		if onSiteBg {
			body.Draw(func(p *ui.Painter, r ui.Rect) {
				drawTourSiteBg(p, r, siteBg, st)
			})
		}
		crossYear := showsCrossYear(t.Events)
		var endedShows, upcomingShows []domain.PublicEvent
		for _, ev := range shows {
			if a.endedEvent(ev) {
				endedShows = append(endedShows, ev)
			} else {
				upcomingShows = append(upcomingShows, ev)
			}
		}
		sort.SliceStable(endedShows, func(i, j int) bool {
			return endedShows[j].StartDate.Before(endedShows[i].StartDate)
		})
		renderShows := func(list []domain.PublicEvent, topPad, botPad float32) {
			if twoCols {
				ui.Grid(c).ColumnTracks(ui.Fr(1), ui.Fr(1)).Gap(8).Padding(topPad, 14, botPad, 14).Children(func() {
					for _, ev := range list {
						c.Key(ev.ID)
						a.artistThemedShowCard(c, ev, st, onSiteBg, crossYear)
					}
				})
			} else {
				ui.Column(c).FillWidth().Gap(7).Padding(topPad, 14, botPad, 14).Children(func() {
					for _, ev := range list {
						c.Key(ev.ID)
						a.artistThemedShowCard(c, ev, st, onSiteBg, crossYear)
					}
				})
			}
		}
		body.Children(func() {
			if len(upcomingShows) > 0 && len(endedShows) > 0 {
				renderShows(upcomingShows, 12, 8)
				artistEndedDivider(c, st, len(endedShows))
				renderShows(endedShows, 8, 14)
			} else {
				renderShows(shows, 12, 14)
			}
		})
	})
}

// drawTourSiteBg paints a genuine official microsite CSS background image
// strictly underneath show cards (via body.Draw) with clean tiling for small
// square textures and a uniform paper wash so there is no stretched seam.
func drawTourSiteBg(p *ui.Painter, r ui.Rect, bmp *ui.Bitmap, st artistTheme) {
	if bmp == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	p.Clip(r, 0, func() {
		bw, bh := bmp.Size()
		if bw > 0 && bh > 0 && bw <= 640 && bh <= 640 {
			aspect := float32(bw) / float32(bh)
			if aspect >= 0.6 && aspect <= 1.7 {
				tileW := min(float32(bw), 300)
				tileH := tileW / aspect
				cols := min(int(r.W/tileW)+1, 12)
				rows := min(int(r.H/tileH)+1, 24)
				for row := 0; row < rows; row++ {
					y := r.Y + float32(row)*tileH
					for col := 0; col < cols; col++ {
						x := r.X + float32(col)*tileW
						p.Image(bmp, ui.Rect{X: x, Y: y, W: tileW, H: tileH}, ui.Cover)
					}
				}
			} else {
				p.Image(bmp, r, ui.Cover)
			}
		} else {
			p.Image(bmp, r, ui.Cover)
		}
		wash := st.paper.Alpha(0.82)
		if st.isDark {
			wash = st.paper.Alpha(0.76)
		}
		p.Fill(r, wash, 0)
	})
}

func artistEndedDivider(c *ui.Context, st artistTheme, endedCount int) {
	ui.Row(c).FillWidth().Padding(2, 14).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Height(1).Grow(1).Background(st.line)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Text(c, locales.ArtistTourEnded()).FontSize(theme.FontMicro).TextColor(st.subtle).SingleLine()
			ui.Text(c, locales.ShowsCount(endedCount)).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(st.subtle).SingleLine()
		})
		ui.Box(c).Height(1).Grow(1).Background(st.line)
	})
}

// soldOutStamp renders a tilted double-framed vintage rubber stamp for sold-out shows.
func soldOutStamp(c *ui.Context, onDark, muted bool) {
	stampCol := ui.Hex("#C62828")
	if onDark {
		stampCol = ui.Hex("#F87171")
	}
	box := ui.Box(c).Height(18).Padding(0, 6).Center().Shrink(0).Rotate(-7).
		Label(locales.StatusSoldOut()).Tooltip(locales.StatusSoldOut()).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, stampCol.Alpha(0.06), 2.5)
			p.Stroke(r, stampCol.Alpha(0.86), 2.5, 1.35)
			if r.W > 6 && r.H > 6 {
				p.Stroke(ui.Rect{X: r.X + 2.2, Y: r.Y + 2.2, W: r.W - 4.4, H: r.H - 4.4}, stampCol.Alpha(0.42), 1, 0.7)
			}
		})
	if muted {
		box.Opacity(0.55)
	}
	box.Children(func() {
		ui.Text(c, "SOLD OUT").Font(theme.FontMono).FontSize(8.5).Bold().LetterSpacing(0.8). // i18n:ignore rubber stamp
													TextColor(stampCol.Alpha(0.92)).SingleLine()
	})
}

func (a *App) artistThemedShowCard(c *ui.Context, ev domain.PublicEvent, st artistTheme, onSiteBg, crossYear bool) {
	ended := a.endedEvent(ev)
	soldOut := ev.Status == domain.StatusSoldOut
	off := ev.Status == domain.StatusPostponed || ev.Status == domain.StatusCancelled
	barCol := st.accent
	if off {
		barCol = st.errFg
	} else if ended {
		barCol = st.subtle.Alpha(0.45)
	}
	tintSrc := st.accent2
	if tintSrc.A == 0 {
		tintSrc = st.accent
	}
	base := st.cardBg
	if st.isDark {
		base = st.paperAlt
		tintSrc = st.accent
	}
	start := tintSrc.Alpha(0.20).Over(base)
	end := st.cardBg.Alpha(0.92)
	if onSiteBg {
		if st.isDark {
			start = tintSrc.Alpha(0.20).Over(base).Alpha(0.90)
			end = st.cardBg.Alpha(0.88)
		} else {
			start = tintSrc.Alpha(0.18).Over(base).Alpha(0.94)
			end = st.cardBg.Alpha(0.92)
		}
	}
	when := a.showDateLabel(ev.StartDate, crossYear)
	timeText := locales.CalendarTimeTba()
	if ev.StartAt != nil {
		timeText = ev.StartAt.String()
	}
	venue := ev.VenueName
	if venue == "" {
		venue = locales.CalendarVenueTba()
	}
	tip := when + " " + timeText + "\n" + venue
	if ev.Prefecture != "" {
		tip += " " + prefLabel(ev.Prefecture)
	}
	dateCol, venueCol, metaCol := st.cardInk, st.cardMuted, st.cardMuted
	if ended {
		dateCol = st.subtle
		venueCol = st.subtle.Alpha(0.84)
		metaCol = st.subtle.Alpha(0.76)
	}
	b := ui.ButtonBase(c).Row().FillWidth().Padding(8, 11, 8, 8).Gap(9).Radius(theme.RadiusSM).
		AlignItems(ui.Stretch).Justify(ui.Start).Label(when + " " + venue).Tooltip(tip)
	switch {
	case ended && b.Pressed():
		if st.isDark {
			b.Background(st.paperAlt.Alpha(0.88))
		} else {
			b.Background(st.paperAlt.Mix(st.line, 0.25))
		}
	case ended && b.Hovered():
		if st.isDark {
			b.Background(st.paperAlt.Alpha(0.82))
		} else {
			b.Background(st.paperAlt)
		}
	case ended:
		if st.isDark {
			b.Background(st.paperAlt.Alpha(0.68))
		} else {
			b.Background(st.paperAlt.Mix(st.cardBg, 0.45))
		}
	case b.Pressed():
		b.Background(tintSrc.Alpha(0.40).Over(base))
	case b.Hovered():
		b.Background(tintSrc.Alpha(0.30).Over(base))
	default:
		b.Gradient(start, end, 90)
	}
	if onSiteBg && !ended {
		if st.isDark {
			b.InsetShadow(0, 0, 0, 0.75, ui.RGBA(255, 255, 255, 0.14))
		} else {
			b.InsetShadow(0, 0, 0, 0.75, ui.RGBA(255, 255, 255, 0.55))
		}
	}
	if b.Children(func() {
		ui.Box(c).Width(4).Radius(2).Background(barCol).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				dt := ui.Text(c, when).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(dateCol).SingleLine().Shrink(0)
				if ended {
					dt.Strikethrough()
				}
				ui.Spacer(c)
				if soldOut {
					soldOutStamp(c, st.isDark, ended)
				}
				if off {
					ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).Background(st.errBg).Center().Shrink(0).Children(func() {
						ui.Text(c, ev.Status.Label(lang())).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(st.errFg).SingleLine()
					})
				}
				if ev.NeedsReview {
					ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).Background(st.warnBg).Center().Shrink(0).Children(func() {
						ui.Text(c, locales.CalendarNeedsReview()).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(st.warnFg).SingleLine()
					})
				}
			})
			vt := ui.Text(c, venue).Lang("ja").FontSize(theme.FontMicro).TextColor(venueCol).SingleLine()
			if ended {
				vt.Strikethrough()
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				if ev.Prefecture != "" {
					ui.Text(c, prefLabel(ev.Prefecture)).FontSize(theme.FontMicro).TextColor(metaCol).SingleLine().Shrink(1)
				}
				ui.Spacer(c)
				ui.Text(c, timeText).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(metaCol).SingleLine().Shrink(0)
			})
		})
	}).Clicked() {
		a.openEvent(ev)
	}
}

func (a *App) artistSoloBlock(c *ui.Context, artistID string, t catalog.Tour, shows []domain.PublicEvent, pal theme.ArtistPalette, activeMonth int, twoCols bool) {
	name := tourLabel(t.Name)
	ended := a.endedTour(t)
	open := a.tourShown(artistID, t.Name, ended)
	expanded := *open || activeMonth != 0
	span := tourDateSpan(t.Events)

	ui.Column(c).FillWidth().Gap(8).Padding(4, 0, 0).Children(func() {
		tr := ui.ToggleBase(c.Key("tour-toggle"), open).Row().FillWidth().
			Padding(4, 2).Gap(8).AlignItems(ui.Center).Justify(ui.Start).
			Radius(theme.RadiusSM).Expanded(expanded).Label(locales.ArtistToggle(name))
		if tr.Hovered() {
			tr.Background(theme.GlassSheenHover)
		}
		prog := tr.Animate("chev", b2f(expanded), 180*time.Millisecond)
		tr.Children(func() {
			icons.Draw(c, icons.Calendar, theme.IconSM, pal.Accent).Shrink(0)
			ui.Text(c, name).FontSize(theme.FontTitleSm).Bold().TextColor(pal.Text).SingleLine().Shrink(1)
			if span != "" {
				ui.Text(c, span).FontSize(theme.FontMicro).TextColor(pal.Detail()).SingleLine().Shrink(0)
			}
			ui.Spacer(c)
			pillTagSM(c, locales.ShowsCount(len(shows)), pal.Accent)
			icons.Draw(c, icons.Fold, theme.IconXS, pal.Detail()).Opacity(0.8).Rotate(90 * prog)
		})
		if !expanded {
			return
		}
		crossYear := showsCrossYear(t.Events)
		ui.Column(c.Key("solo-body:" + t.Name)).FillWidth().Transition(collapseTransition()).Children(func() {
			if twoCols {
				ui.Grid(c).ColumnTracks(ui.Fr(1), ui.Fr(1)).Gap(8).Children(func() {
					for _, ev := range shows {
						c.Key(ev.ID)
						a.artistLiveFillCard(c, ev, pal, true, crossYear)
					}
				})
			} else {
				ui.Column(c).FillWidth().Gap(7).Children(func() {
					for _, ev := range shows {
						c.Key(ev.ID)
						a.artistLiveFillCard(c, ev, pal, true, crossYear)
					}
				})
			}
		})
	})
}

// artistLiveFillCard matches Map inspector's borderless LiveFill gradient card
// (fig 3): zero outer gray border and zero gray prefecture box.
func (a *App) artistLiveFillCard(c *ui.Context, ev domain.PublicEvent, pal theme.ArtistPalette, withTitle, crossYear bool) {
	ended := a.endedEvent(ev)
	soldOut := ev.Status == domain.StatusSoldOut
	off := ev.Status == domain.StatusPostponed || ev.Status == domain.StatusCancelled
	barCol := pal.Accent
	if off {
		barCol = theme.StatusError
	} else if ended {
		barCol = theme.TextDisabled.Alpha(0.55)
	}
	when := a.showDateLabel(ev.StartDate, crossYear)
	timeText := locales.CalendarTimeTba()
	if ev.StartAt != nil {
		timeText = ev.StartAt.String()
	}
	primary := ev.VenueName
	if primary == "" {
		primary = locales.CalendarVenueTba()
	}
	secondary := ""
	if withTitle && ev.Title != "" {
		primary = ev.Title
		if ev.VenueName != "" {
			secondary = ev.VenueName
		}
	}
	tip := when + " " + timeText + "\n" + primary
	if secondary != "" {
		tip += "\n" + secondary
	}
	if ev.Prefecture != "" {
		tip += " " + prefLabel(ev.Prefecture)
	}
	start, end := pal.LiveFill(pal.Tint)
	info := pal.Detail()
	textCol := pal.Text
	if ended {
		textCol = theme.TextDisabled
		info = theme.TextDisabled
	}
	b := ui.ButtonBase(c).Row().FillWidth().Padding(8, 11, 8, 8).Gap(9).Radius(theme.RadiusSM).
		AlignItems(ui.Stretch).Justify(ui.Start).Label(when + " " + primary).Tooltip(tip)
	switch {
	case ended && b.Pressed():
		b.Background(theme.SurfaceMuted)
	case ended && b.Hovered():
		b.Background(theme.SurfaceMuted)
	case ended:
		b.Background(theme.SurfaceMuted.Alpha(0.78))
	case b.Pressed():
		b.Background(pal.Strong)
	case b.Hovered():
		b.Background(pal.Hover)
	default:
		b.Gradient(start, end, 90)
	}
	if b.Children(func() {
		ui.Box(c).Width(4).Radius(2).Background(barCol).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				dt := ui.Text(c, when).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(textCol).SingleLine().Shrink(0)
				if ended {
					dt.Strikethrough()
				}
				ui.Spacer(c)
				if soldOut {
					soldOutStamp(c, false, ended)
				}
				if off {
					pillTagSM(c, ev.Status.Label(lang()), theme.StatusError)
				}
				if ev.NeedsReview {
					pillTagSM(c, locales.CalendarNeedsReview(), theme.StatusWarning)
				}
			})
			pt := ui.Text(c, primary).Lang("ja").FontSize(theme.FontMicro).TextColor(textCol).SingleLine()
			if ended {
				pt.Strikethrough()
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				meta := secondary
				if ev.Prefecture != "" {
					if meta != "" {
						meta = prefLabel(ev.Prefecture) + "  " + meta
					} else {
						meta = prefLabel(ev.Prefecture)
					}
				}
				if meta != "" {
					ui.Text(c, meta).Lang("ja").FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(1)
				}
				ui.Spacer(c)
				ui.Text(c, timeText).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(0)
			})
		})
	}).Clicked() {
		a.openEvent(ev)
	}
}

type artistRoundState uint8

const (
	roundStateOpen artistRoundState = iota
	roundStateUpcoming
	roundStateEnded
)

// classifyArtistRound groups ticket rounds along a single clear time-state axis
// (Open / Upcoming / Ended). Stale open-only lottery announcements (>14 days
// old with no stated close/result) and past sales belonging to ended tours are
// treated as ended so they don't clutter active rows.
func classifyArtistRound(r domain.PublicTicketRound, tourEnded bool, today domain.Date, endedByClock bool) artistRoundState {
	if endedByClock {
		return roundStateEnded
	}
	if r.Lottery && r.ClosesAt == nil && r.ResultAt == nil && r.OpensAt != nil && r.OpensAt.Date.DaysUntil(today) > 14 {
		return roundStateEnded
	}
	if tourEnded && r.OpensAt != nil && r.OpensAt.Date.Before(today) {
		return roundStateEnded
	}
	if r.OpensAt != nil && today.Before(r.OpensAt.Date) {
		return roundStateUpcoming
	}
	return roundStateOpen
}

type artistRoundItem struct {
	round    domain.PublicTicketRound
	tourName string
	ms       []artistMilestone
	ended    bool
	anchor   domain.Date
}

// artistLotteriesView (04-B + remark): single time-state axis (进行中 / 即将开始
// / 已结束) with quiet inline kind tags (抽选 / 先着), zero left vertical bars,
// and zero rainbow pill soup.
func (a *App) artistLotteriesView(c *ui.Context, s catalog.ArtistSummary, tours []catalog.Tour, activeMonth int) {
	today := a.today()
	var openRounds, upcomingRounds, endedRounds []artistRoundItem
	multiTour := len(tours) > 1
	total := 0
	for _, t := range tours {
		tEnded := a.endedTour(t)
		for _, r := range t.Rounds {
			allMs := roundMilestones(r)
			ms := allMs
			if activeMonth != 0 {
				var matched []artistMilestone
				for _, m := range allMs {
					if monthKey(m.Date) == activeMonth {
						matched = append(matched, m)
					}
				}
				if len(matched) == 0 {
					continue
				}
				ms = matched
			}
			total++
			state := classifyArtistRound(r, tEnded, today, a.endedRound(r))
			ended := state == roundStateEnded
			var anchor domain.Date
			for _, m := range allMs {
				if !ended && !m.Date.Before(today) {
					anchor = m.Date
					break
				}
				anchor = m.Date
			}
			item := artistRoundItem{round: r, tourName: t.Name, ms: ms, ended: ended, anchor: anchor}
			switch state {
			case roundStateEnded:
				endedRounds = append(endedRounds, item)
			case roundStateUpcoming:
				upcomingRounds = append(upcomingRounds, item)
			default:
				openRounds = append(openRounds, item)
			}
		}
	}
	if total == 0 {
		a.artistGlassEmpty(c, sceneDay, locales.ArtistTicketsEmptyTitle(), locales.ArtistTicketsEmptyBody())
		return
	}
	sortUpcoming := func(items []artistRoundItem) {
		sort.SliceStable(items, func(i, j int) bool {
			ai, aj := items[i].anchor.Year != 0, items[j].anchor.Year != 0
			if ai != aj {
				return ai
			}
			return items[i].anchor.Before(items[j].anchor)
		})
	}
	sortUpcoming(openRounds)
	sortUpcoming(upcomingRounds)
	sort.SliceStable(endedRounds, func(i, j int) bool {
		return endedRounds[j].anchor.Before(endedRounds[i].anchor)
	})

	if len(openRounds) > 0 {
		a.artistRoundGroup(c, locales.ArtistLotteriesActive(), openRounds, multiTour, today, false)
	}
	if len(upcomingRounds) > 0 {
		a.artistRoundGroup(c, locales.ArtistLotteriesUpcoming(), upcomingRounds, multiTour, today, false)
	}
	if len(endedRounds) > 0 {
		open := a.artistEndedRoundsOpen[s.Artist.ID]
		label := locales.ArtistLotteriesEndedToggle(len(endedRounds))
		tr := ui.ToggleBase(c.Key("ended-rounds-toggle"), &open).Row().Height(28).Padding(0, 12).Gap(5).
			Radius(theme.RadiusFull).AlignItems(ui.Center).AlignSelf(ui.Start).
			Expanded(open).Label(label)
		if a.usesGlassVisual() {
			tr.Background(theme.GlassFieldFill).
				Border(1, ui.RGBA(255, 255, 255, 0.72)).
				InsetShadow(0, 0, 0, 0.7, theme.GlassInnerRim)
		} else {
			tr.Background(theme.CloudWhite).Border(1, theme.PaperRim)
		}
		if tr.Hovered() {
			tr.Background(theme.CloudWhite)
		}
		prog := tr.Animate("chev", b2f(open), 180*time.Millisecond)
		if tr.Children(func() {
			ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.TextSecondary).SingleLine()
			icons.Draw(c, icons.Fold, theme.IconXS, theme.TextSecondary).Opacity(0.8).Rotate(90 * prog)
		}).Clicked() {
			a.artistEndedRoundsOpen[s.Artist.ID] = !a.artistEndedRoundsOpen[s.Artist.ID]
			open = a.artistEndedRoundsOpen[s.Artist.ID]
		}
		if open {
			ui.Column(c.Key("ended-rounds-body:" + s.Artist.ID)).FillWidth().Transition(collapseTransition()).Children(func() {
				a.artistRoundGroup(c, "", endedRounds, multiTour, today, true)
			})
		}
	}
}

func (a *App) artistRoundGroup(c *ui.Context, title string, items []artistRoundItem, multiTour bool, today domain.Date, muted bool) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if title != "" {
			ui.Row(c).Gap(8).Padding(2, 4, 0, 4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary).SingleLine()
				countLabel(c, locales.SourcesStageRoundsCount(len(items)))
			})
		}
		list := ui.Column(c).FillWidth().Radius(theme.CardRadius).Clip()
		if a.usesGlassVisual() {
			list.Background(ui.RGBA(255, 254, 251, 0.72)).
				Border(1, ui.RGBA(255, 255, 255, 0.78)).
				InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim)
		} else {
			list.Background(theme.CloudWhite).Border(1, theme.PaperRim)
		}
		if muted {
			list.Opacity(0.62)
		}
		list.Children(func() {
			for i, item := range items {
				if i > 0 {
					ui.Box(c).FillWidth().Height(1).Margin(0, 14).Background(theme.Hairline)
				}
				c.Key("round:" + item.round.ID)
				a.artistQuietRoundRow(c, item, multiTour, today)
			}
		})
	})
}

// artistQuietRoundRow renders a low-noise ticket row: one subtle 6pt status
// dot on the left (no vertical bar) and plain typographic milestone dates on
// the right (no colored pill boxes).
func (a *App) artistQuietRoundRow(c *ui.Context, item artistRoundItem, multiTour bool, today domain.Date) {
	r := item.round
	nextIdx := -1
	for i, m := range item.ms {
		if !m.Date.Before(today) {
			nextIdx = i
			break
		}
	}
	dotCol := theme.SoftAsh
	if !item.ended {
		switch {
		case !r.Lottery:
			dotCol = theme.StatusSuccess
		case nextIdx >= 0 && item.ms[nextIdx].Kind == domain.EntryResult:
			dotCol = theme.StatusInfo
		default:
			dotCol = theme.StatusWarning
		}
	}
	row := ui.ButtonBase(c).Row().FillWidth().Padding(11, 14).Gap(12).
		AlignItems(ui.Center).Justify(ui.Start).Label(r.Name)
	switch {
	case row.Pressed():
		row.Background(theme.Pressed)
	case row.Hovered() && a.usesGlassVisual():
		row.Background(theme.GlassSheenHover)
	case row.Hovered():
		row.Background(theme.Hover)
	}
	if row.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				dot(c, dotCol, 6).Shrink(0)
				ui.Text(c, r.Name).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightMedium).
					TextColor(theme.InkCharcoal).SingleLine().Shrink(1)
				kindLabel := locales.ArtistRoundFcfs()
				if r.Lottery {
					kindLabel = locales.ArtistRoundLottery()
				}
				ui.Box(c).Height(18).Padding(0, 6).Radius(theme.RadiusFull).
					Background(theme.Hairline).Center().Shrink(0).Children(func() {
					ui.Text(c, kindLabel).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).
						TextColor(theme.TextSecondary).SingleLine()
				})
			})
			if multiTour && item.tourName != "" {
				ui.Text(c, item.tourName).Lang("ja").FontSize(theme.FontMicro).
					TextColor(theme.TextSecondary).Padding(0, 0, 0, 14).SingleLine()
			}
		})
		if len(item.ms) == 0 {
			countLabel(c, locales.CommonTba())
		} else {
			ui.Row(c).Gap(14).Shrink(0).AlignItems(ui.Center).Children(func() {
				for i, m := range item.ms {
					text := a.nextDay(m.Date)
					if s := m.Kind.Short(lang()); s != "" {
						text += " " + s
					}
					t := ui.Text(c, text).Font(theme.FontMono).FontSize(theme.FontMicro).SingleLine()
					switch {
					case m.Date.Before(today):
						t.TextColor(theme.TextDisabled)
					case i == nextIdx:
						col := theme.InkCharcoal
						if m.Kind == domain.EntryLotteryClose && today.DaysUntil(m.Date) <= 3 {
							col = theme.CoralText
						}
						t.Bold().TextColor(col)
					default:
						t.TextColor(theme.TextSecondary)
					}
				}
			})
		}
	}).Clicked() {
		a.openRound(r)
	}
}

func (a *App) artistGlassEmpty(c *ui.Context, scene emptyScene, title, body string) {
	box := ui.Column(c).FillWidth().MinHeight(260).Radius(theme.RadiusLG).Padding(16, 20)
	if a.usesGlassVisual() {
		box.Background(ui.RGBA(255, 254, 251, 0.56)).
			Border(1, ui.RGBA(255, 255, 255, 0.78)).
			InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim)
	} else {
		box.Background(theme.CloudWhite).Border(1, theme.PaperRim)
	}
	box.Children(func() {
		emptyState(c, scene, title, body)
	})
}

// endedTour reports whether every show of a tour is over. A tour without
// shows is not treated as over, since there is nothing on the calendar to
// hide.
func (a *App) endedTour(t catalog.Tour) bool {
	if len(t.Events) == 0 {
		return false
	}
	for _, ev := range t.Events {
		if !a.endedEvent(ev) {
			return false
		}
	}
	return true
}

func hasTour(tours []catalog.Tour, key string) bool {
	for _, t := range tours {
		if tourKey(t.Name) == key {
			return true
		}
	}
	return false
}

// tourFilter triggers the right-docked Liquid Glass tour filter drawer.
func (a *App) tourFilter(c *ui.Context, s catalog.ArtistSummary, tours []catalog.Tour) {
	pick := a.tourPick[s.Artist.ID]
	label := locales.ArtistAllTours()
	if pick != "" {
		for _, t := range tours {
			if tourKey(t.Name) == pick {
				label = tourLabel(t.Name)
				break
			}
		}
	}
	active := a.tourPickOpen || pick != ""
	b := ui.ButtonBase(c.Key("tour-filter")).Row().Height(theme.ControlH).Padding(0, 11).Gap(6).
		Radius(theme.RadiusFull).AlignItems(ui.Center).MaxWidth(240).
		Label(locales.ArtistTourFilter(label)).Tooltip(locales.ArtistTourFilterTooltip()).Expanded(a.tourPickOpen)
	switch {
	case active:
		b.Background(theme.GlassSelected).Border(1, theme.LiveCoral.Alpha(0.24))
	case b.Pressed():
		b.Background(theme.Pressed).Border(1, theme.PaperRim)
	case b.Hovered():
		b.Background(theme.CloudWhite).Border(1, theme.Hairline)
	default:
		b.Background(theme.GlassFieldFill).Border(1, theme.PaperRim)
	}
	hot := b.Hovered() || b.FocusVisible() || active
	filterCol := theme.TextSecondary
	if hot {
		filterCol = theme.CoralText
	}
	if b.Children(func() {
		icons.DrawHot(c, icons.Filter, theme.IconSM, filterCol, hot)
		t := ui.Text(c, label).FontSize(theme.FontBody).Shrink(1).SingleLine()
		if active {
			t.FontWeight(theme.WeightMedium).TextColor(theme.CoralText)
		}
		icons.Draw(c, icons.Down, theme.IconXS, theme.TextSecondary).Opacity(0.6)
	}).Clicked() {
		a.artistID = s.Artist.ID
		a.tourPickOpen = !a.tourPickOpen
	}
}

// tourFilterDrawer is the body of the right-docked Liquid Glass tour filter
// floating sheet, matching the Calendar/Map filter drawer contract.
func (a *App) tourFilterDrawer(c *ui.Context) {
	sums := a.artistSummaries()
	sel := a.selectedArtist(sums)
	if sel == nil {
		return
	}
	s := *sel
	pick := a.tourPick[s.Artist.ID]
	endedCount := 0
	for _, t := range s.Tours {
		if a.endedTour(t) {
			endedCount++
		}
	}
	canReset := pick != "" || a.hideEnded
	visibleShows := 0
	for _, t := range s.Tours {
		if a.hideEnded && a.endedTour(t) {
			continue
		}
		if pick != "" && tourKey(t.Name) != pick {
			continue
		}
		visibleShows += len(t.Events)
	}

	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Children(func() {
		ui.Row(c).Padding(14, 12, 4, 14).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			if actionButton(c, locales.FilterReset(), false, "", !canReset).Clicked() {
				delete(a.tourPick, s.Artist.ID)
				a.hideEnded = false
			}
			ui.Spacer(c)
			if iconButton(c, icons.Clear, locales.CommonClose(), false, false).Clicked() {
				a.tourPickOpen = false
			}
		})
		scrollFadeContainer(c, a.usesGlassVisual(), func() {
			ui.Scroll(c).Fill().Label(locales.ArtistTourTitle()).Children(func() {
				ui.Column(c).FillWidth().Padding(6, 14, 12).Gap(3).Children(func() {
					filterHeading(c, locales.ArtistTourTitle())
					a.tourDrawerRow(c, s, "", locales.ArtistAllTours(), s.Shows, len(s.Tours), false, pick == "")
					for _, t := range s.Tours {
						key := tourKey(t.Name)
						a.tourDrawerRow(c, s, key, tourLabel(t.Name), len(t.Events), len(t.Rounds), a.endedTour(t), pick == key)
					}
					if endedCount > 0 {
						ui.Box(c).Height(1).FillWidth().Margin(6, 4).Background(theme.Hairline)
						filterCheckbox(c, "artist-hide-ended", &a.hideEnded, locales.ArtistHideEnded(), ui.Transparent).OnClick(func() {
							if a.hideEnded && a.tourPick[s.Artist.ID] != "" {
								for _, t := range s.Tours {
									if tourKey(t.Name) == a.tourPick[s.Artist.ID] && a.endedTour(t) {
										delete(a.tourPick, s.Artist.ID)
										break
									}
								}
							}
						})
					}
				})
			})
		})
		ui.Row(c).Padding(10, 16, 14).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
			caption(c, locales.FilterMatches(visibleShows)).SingleLine()
			ui.Spacer(c)
			if primaryButton(c, locales.FilterDone()).Clicked() {
				a.tourPickOpen = false
			}
		})
	})
}

func (a *App) tourDrawerRow(c *ui.Context, s catalog.ArtistSummary, key, label string, shows, rounds int, ended, on bool) {
	row := ui.ButtonBase(c.Key("tour:"+key)).Row().FillWidth().MinHeight(34).Padding(6, 9).Gap(8).
		Radius(theme.RadiusSM).AlignItems(ui.Center).Justify(ui.Start).
		Label(locales.ArtistOnly(label)).Selected(on)
	switch {
	case row.Pressed():
		row.Background(theme.Pressed)
	case on:
		row.Background(theme.SelectedBg)
	case row.Hovered():
		row.Background(theme.Hover)
	}
	if row.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
			t := ui.Text(c, label).FontSize(theme.FontBody).SingleLine()
			if key != "" {
				t.Lang("ja")
			}
			if on {
				t.Bold().TextColor(theme.CoralText)
			}
			if ended {
				caption(c, locales.ArtistTourEnded()).FontSize(theme.FontMicro).TextColor(theme.TextDisabled)
			}
		})
		ui.Row(c).Gap(4).Shrink(0).AlignItems(ui.Center).Children(func() {
			if shows > 0 {
				pillTagSM(c, locales.ShowsCount(shows), theme.TextSecondary)
			}
			if key != "" && rounds > 0 {
				pillTagSM(c, locales.SourcesStageRoundsCount(rounds), theme.StatusWarning)
			}
			if on {
				icons.Draw(c, icons.Checked, theme.IconSM, theme.CoralText).Shrink(0)
			}
		})
	}).Clicked() {
		a.artistID = s.Artist.ID
		if key == "" {
			delete(a.tourPick, s.Artist.ID)
		} else {
			a.tourPick[s.Artist.ID] = key
			for _, t := range s.Tours {
				if tourKey(t.Name) == key {
					if a.endedTour(t) && a.hideEnded {
						a.hideEnded = false
					}
					*a.tourShown(s.Artist.ID, t.Name, a.endedTour(t)) = true
					break
				}
			}
		}
		a.tourPickOpen = false
	}
}

// tourKey identifies a tour in the artist page's filter; the unnamed
// "single shows" tour is valid, so 全部巡演 is the empty key.
func tourKey(name string) string { return "\x00" + name }

func tourLabel(name string) string {
	if name == "" {
		return locales.ArtistSolo()
	}
	return name
}

// tourShown is a tour card's open state on the artist page: unfinished tours
// start expanded while ended tours start collapsed.
func (a *App) tourShown(artistID, tour string, ended bool) *bool {
	key := artistID + "\x00" + tour
	open := a.tourOpen[key]
	if open == nil {
		open = new(bool)
		*open = !ended
		a.tourOpen[key] = open
	}
	return open
}

func monthKey(d domain.Date) int { return d.Year*100 + int(d.Month) }
