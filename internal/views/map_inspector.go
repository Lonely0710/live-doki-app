package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// mapInspector is the inspector on the map page: all Japan by region (05-A),
// a prefecture's shows with date/venue dual view (06-B + C), or the shows
// without a known prefecture.
func (a *App) mapInspector(c *ui.Context) {
	st := a.mapStats()
	scope := scopeLabel(a.mapScope)
	switch a.mapPref {
	case "":
		a.inspectorSummaryHeader(c, "", nil, locales.MapNational(), func() {
			caption(c, locales.MapNationalSummary(scope, st.total, len(st.prefs())))
		})
		if st.total == 0 {
			emptyState(c, sceneJapan, locales.MapEmptyTitle(), locales.MapEmptyBody())
			return
		}
		scrollFadeContainer(c, a.usesGlassVisual(), func() {
			ui.Scroll(c.Key("map-nat-scroll")).Fill().Label(locales.MapRegionsLabel()).Children(func() {
				ui.Column(c).Padding(4, 12, 16).Gap(4).Children(func() {
					a.mapTopChips(c, st)
					firstReg := true
					for _, r := range japanRegions {
						n := 0
						for _, p := range r.prefectures {
							n += len(st.byPref[p])
						}
						if n == 0 {
							continue
						}
						c.Key("region:" + r.id)
						padTop := float32(14)
						if firstReg {
							padTop = 6
							firstReg = false
						}
						ui.Row(c).Padding(padTop, 6, 4).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Text(c, regionLabel(r.id)).FontSize(theme.FontMicro).FontWeight(theme.WeightSemi).
								LetterSpacing(0.6).TextColor(theme.TextSecondary)
							ui.Spacer(c)
							ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).
								Background(theme.GlassTrackFill).Center().Shrink(0).Children(func() {
								ui.Text(c, locales.ShowsCount(n)).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
							})
						})
						for _, p := range r.prefectures {
							if k := len(st.byPref[p]); k > 0 {
								a.prefRow(c, p, prefLabel(p), k, st.max)
							}
						}
					}
					if n := len(st.unknown); n > 0 {
						ui.Box(c).Padding(10, 0, 0).Children(func() {
							a.mapUnknownRow(c, n)
						})
					}
				})
			})
		})
	default:
		title, evs := locales.MapUnknown(), st.unknown
		if a.mapPref != mapUnknown {
			title, evs = prefLabel(a.mapPref), st.byPref[a.mapPref]
		}
		a.inspectorSummaryHeader(c, locales.InspectorBackNational(), func() { a.inspDir = -1; a.mapPref = "" }, title, func() {
			if a.mapPref == mapUnknown {
				caption(c, locales.MapUnknownBody())
				return
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				if r, ok := regionOf(a.mapPref); ok && regionLabel(r.id) != title {
					caption(c, regionLabel(r.id)).SingleLine()
				}
				caption(c, locales.MapPrefSummary(scope, len(evs))).SingleLine()
				if venues := venueCount(evs); venues > 1 {
					ui.Spacer(c)
					caption(c, locales.MapVenues(venues)).SingleLine()
				}
			})
		})
		if len(evs) == 0 {
			emptyState(c, sceneRegion, locales.MapPrefEmptyTitle(), locales.MapPrefEmptyBody())
			return
		}
		showToggle := a.mapPref != mapUnknown && len(evs) > 1
		if showToggle {
			ui.Box(c).Padding(2, 14, 6).Shrink(0).Children(func() {
				segmentedChoiceFill(c, &a.mapPrefView, []string{locales.MapViewByDate(), locales.MapViewByVenue()}, locales.MapPrefViewMode())
			})
		}
		scrollFadeContainer(c, a.usesGlassVisual(), func() {
			viewKey := fmt.Sprintf("map-pref-scroll:%s:%d", a.mapPref, a.mapPrefView)
			ui.Scroll(c.Key(viewKey)).Fill().Label(locales.MapPrefLives(title)).Children(func() {
				ui.Column(c.Key("map-pref-body:"+viewKey)).Padding(6, 14, 16).Gap(6).Children(func() {
					if showToggle && a.mapPrefView == 1 {
						a.mapPrefByVenue(c, evs, a.mapPref)
						return
					}
					a.mapPrefByDate(c, evs, a.mapPref)
				})
			})
		})
	}
}

// mapTopChips renders Liquid Glass quick-jump chips for the busiest 3 prefectures.
func (a *App) mapTopChips(c *ui.Context, st mapStats) {
	prefs := st.prefs()
	if len(prefs) < 2 {
		return
	}
	ranked := make([]string, len(prefs))
	copy(ranked, prefs)
	sort.SliceStable(ranked, func(i, j int) bool {
		return len(st.byPref[ranked[i]]) > len(st.byPref[ranked[j]])
	})
	if len(ranked) > 3 {
		ranked = ranked[:3]
	}
	ui.Grid(c).Columns(len(ranked)).Gap(6).Padding(2, 2, 4).Label(locales.MapTopRegions()).Children(func() {
		for _, p := range ranked {
			c.Key("top:" + p)
			n := len(st.byPref[p])
			label := prefLabel(p)
			b := ui.ButtonBase(c).Column().FillWidth().Padding(8, 9).Gap(3).
				Radius(theme.RadiusMD).Justify(ui.Start).AlignItems(ui.Start).
				Label(locales.MapPrefTooltip(label, n))
			if a.usesGlassVisual() {
				switch {
				case b.Pressed():
					b.Background(theme.GlassSheenPressed)
				case b.Hovered():
					b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.7, theme.GlassSheenRim)
				default:
					b.Background(theme.CapsuleGlassFill).
						InsetShadow(0, 0, 0, 0.7, theme.GlassInnerRim).
						Shadow(0, 1, 4, 0, theme.GlassShadowTight)
				}
			} else {
				switch {
				case b.Pressed():
					b.Background(theme.Pressed)
				case b.Hovered():
					b.Background(theme.Hover)
				default:
					b.Background(theme.CardSurface).InsetShadow(0, 0, 0, 1, theme.PaperRim)
				}
			}
			if b.Children(func() {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(7, 7).Radius(2).Background(prefColor(n, st.max)).Shrink(0)
					ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal).SingleLine().Shrink(1)
				})
				ui.Text(c, locales.ShowsCount(n)).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.CoralText).SingleLine()
			}).Clicked() {
				a.selectPref(p)
			}
		}
	})
}

func (a *App) mapUnknownRow(c *ui.Context, n int) {
	b := ui.ButtonBase(c.Key("pref:"+mapUnknown)).FillWidth().Padding(7, 10).Gap(8).
		Radius(theme.RadiusSM).Justify(ui.Start).AlignItems(ui.Center).
		Label(locales.MapPrefTooltip(locales.MapUnknown(), n))
	if a.usesGlassVisual() {
		switch {
		case b.Pressed():
			b.Background(theme.GlassSheenPressed)
		case b.Hovered():
			b.Background(theme.GlassSheenHover).InsetShadow(0, 0, 0, 0.5, theme.GlassSheenRim)
		default:
			b.Background(theme.CapsuleGlassFill).InsetShadow(0, 0, 0, 0.5, theme.GlassInnerRim)
		}
	} else {
		switch {
		case b.Pressed():
			b.Background(theme.GlassPressed)
		case b.Hovered():
			b.Background(theme.GlassHover)
		default:
			b.Background(theme.CardSurface).InsetShadow(0, 0, 0, 1, theme.PaperRim)
		}
	}
	if b.Children(func() {
		ui.Text(c, locales.MapUnknown()).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).Grow(1).Shrink(1).SingleLine()
		ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).
			Background(theme.GlassTrackFill).Center().Shrink(0).Children(func() {
			ui.Text(c, locales.ShowsCount(n)).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
		icons.Draw(c, icons.Next, theme.IconXS, theme.TextDisabled)
	}).Clicked() {
		a.selectPref(mapUnknown)
	}
}

func (a *App) mapPrefByDate(c *ui.Context, evs []domain.Entry, pref string) {
	var cur domain.Date
	for _, e := range evs {
		if e.Date != cur {
			cur = e.Date
			c.Key(cur)
			label := dayAndWeekday(cur)
			if cur.Year != a.today().Year {
				label = dayTitle(cur)
			}
			ui.Row(c).Gap(6).Padding(6, 2, 1).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary).SingleLine()
				if cur == a.today() {
					ui.Text(c, locales.CommonToday()).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.CoralText).SingleLine()
				}
			})
		}
		c.Key(e.ID)
		a.mapShowCard(c, e, pref, false)
	}
}

func (a *App) mapPrefByVenue(c *ui.Context, evs []domain.Entry, pref string) {
	type venueGroup struct {
		venue string
		items []domain.Entry
	}
	byVenue := map[string][]domain.Entry{}
	var order []string
	for _, e := range evs {
		v := stripPrefFromDetail(e.Detail, pref)
		if v == "" {
			v = locales.CalendarVenueTba()
		}
		if _, seen := byVenue[v]; !seen {
			order = append(order, v)
		}
		byVenue[v] = append(byVenue[v], e)
	}
	groups := make([]venueGroup, len(order))
	for i, v := range order {
		groups[i] = venueGroup{venue: v, items: byVenue[v]}
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if len(groups[i].items) != len(groups[j].items) {
			return len(groups[i].items) > len(groups[j].items)
		}
		return groups[i].items[0].Date.Before(groups[j].items[0].Date)
	})
	for gi, g := range groups {
		c.Key("venue:" + g.venue)
		padTop := float32(10)
		if gi == 0 {
			padTop = 2
		}
		ui.Row(c).Padding(padTop, 2, 2).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, g.venue).Lang("ja").FontSize(theme.FontMicro).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary).SingleLine().Shrink(1)
			ui.Spacer(c)
			ui.Box(c).Height(18).Padding(0, 7).Radius(theme.RadiusFull).
				Background(theme.GlassTrackFill).Center().Shrink(0).Children(func() {
				ui.Text(c, locales.ShowsCount(len(g.items))).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
			})
		})
		for _, e := range g.items {
			c.Key(e.ID)
			a.mapShowCard(c, e, pref, true)
		}
	}
}

// mapShowCard keeps the artist-tinted card surface inside prefecture views
// (never white), strips redundant prefecture prefixes, and uses spacing instead
// of middots (06-B + C).
func (a *App) mapShowCard(c *ui.Context, e domain.Entry, pref string, showDate bool) {
	pal := a.entryPalette(e)
	_, artist := a.entryArtist(e)
	name := artist
	if name == "" {
		name = e.Title
	}
	off := e.Status == domain.StatusPostponed || e.Status == domain.StatusCancelled
	b := ui.ButtonBase(c).FillWidth().Gap(7).Radius(theme.RadiusSM).Padding(7, 9, 7, 3).
		Justify(ui.Start).AlignItems(ui.Stretch).Label(chipLabel(e)).Clip()
	fill := pal.Tint
	switch {
	case a.entryID == e.ID:
		fill = pal.Strong
		b.InsetShadow(0, 0, 0, 1.5, pal.Accent)
	case b.Pressed():
		fill = pal.Strong
	case b.Hovered():
		fill = pal.Hover
	}
	if off || e.Date.Before(a.today()) {
		b.Background(fill)
	} else {
		start, end := pal.LiveFill(fill)
		b.Gradient(start, end, 90)
	}
	info := pal.Detail()
	where := stripPrefFromDetail(e.Detail, pref)
	if where == "" {
		where = locales.CalendarVenueTba()
	}
	if b.Children(func() {
		ui.Box(c).Width(4).Radius(2).Shrink(0).Background(pal.Accent)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				t := ui.Text(c, name).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(pal.Text).SingleLine().Shrink(1)
				if e.Status == domain.StatusCancelled {
					t.Strikethrough()
				}
				ui.Spacer(c)
				if off {
					tag(c, e.Status.Label(lang()), theme.StatusError)
				} else if e.Changed {
					tag(c, locales.CalendarUpdateTag(), theme.StatusInfo)
				}
				if e.NeedsReview {
					tag(c, locales.CalendarNeedsReview(), theme.StatusWarning)
				}
			})
			if artist != "" && e.Title != artist {
				ui.Text(c, e.Title).Lang("ja").FontSize(theme.FontMicro).TextColor(pal.Text).SingleLine()
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Children(func() {
				if showDate {
					dateTxt := dayAndWeekday(e.Date)
					if e.Date.Year != a.today().Year {
						dateTxt = dateOf(e.Date, "yMMMd")
					}
					ui.Text(c, dateTxt).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(1)
				} else {
					ui.Text(c, where).Lang("ja").FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(1)
				}
				ui.Text(c, liveTime(e)).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(0)
			})
		})
	}).Clicked() {
		a.selectEntry(e)
	}
}

// stripPrefFromDetail removes the redundant prefecture prefix when viewing
// shows already scoped to that prefecture.
func stripPrefFromDetail(detail, pref string) string {
	s := strings.TrimSpace(strings.ReplaceAll(detail, " \u00b7 ", " "))
	if pref == "" || pref == mapUnknown {
		return s
	}
	for _, p := range []string{prefLabel(pref), pref} {
		if p == "" {
			continue
		}
		if strings.HasPrefix(s, p) {
			rest := strings.TrimLeft(strings.TrimPrefix(s, p), " \u3000")
			if rest != "" {
				return rest
			}
		}
	}
	return s
}

// venueCount is how many venues the shows are at.
func venueCount(evs []domain.Entry) int {
	seen := map[string]bool{}
	for _, e := range evs {
		if e.Detail != "" {
			seen[e.Detail] = true
		}
	}
	return len(seen)
}

// prefRow is a prefecture row with a proportional density micro-bar (05-A).
func (a *App) prefRow(c *ui.Context, key, label string, n, most int) {
	c.Key("pref:" + key)
	b := ui.ButtonBase(c).FillWidth().Padding(6, 8).Gap(8).Radius(theme.RadiusSM).Justify(ui.Start).
		AlignItems(ui.Center).Label(locales.MapPrefTooltip(label, n))
	switch {
	case b.Pressed():
		b.Background(theme.GlassPressed)
	case b.Hovered():
		b.Background(theme.GlassHover)
	}
	if b.Children(func() {
		col := theme.SoftAsh
		pct := float32(0)
		if most > 0 {
			col = prefColor(n, most)
			pct = float32(n) / float32(most)
			if pct < 0.12 {
				pct = 0.12
			}
		}
		ui.Box(c).Size(10, 10).Radius(3).Background(col).Shrink(0)
		ui.Text(c, label).FontSize(theme.FontBody).Grow(1).Shrink(1).SingleLine()
		if most > 0 {
			ui.Row(c).Width(44).Height(4).Radius(theme.RadiusFull).Background(theme.GlassTrackFill).
				AlignItems(ui.Center).Justify(ui.Start).Shrink(0).Children(func() {
				ui.Box(c).Width(44 * pct).Height(4).Radius(theme.RadiusFull).Background(col)
			})
		}
		ui.Text(c, fmt.Sprint(n)).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal).
			Width(22).TextAlign(ui.End).Shrink(0)
		icons.Draw(c, icons.Next, theme.IconXS, theme.TextDisabled)
	}).Clicked() {
		a.selectPref(key)
	}
}
