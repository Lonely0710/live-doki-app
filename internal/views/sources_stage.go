package views

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/catalog"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/normalize"
	"livedoki/internal/theme"
	"livedoki/locales"
)

const (
	srcRouteIndex  = iota // Level 1: #harha-style dark-masked artist namecard directory, all sources, issues, logs
	srcRouteArtist        // Level 2: bespoke artist official-site graphic world
)

const (
	srcArtistOverview = iota
	srcArtistShows
	srcArtistSources
)

const (
	srcHubArtists = iota
	srcHubSources
	srcHubIssues
	srcHubLogs
)

const (
	srcViewCarousel = iota // Default: #harha-style 3D spotlight cover-flow carousel
	srcViewGrid            // Full dark-masked artist namecard grid
)

const (
	stageIndexHeaderHeight  float32 = 46
	stageArtistHeaderHeight float32 = 52
)

type stageArtist struct {
	key         string
	artistID    string
	artistName  string
	aliases     []string
	theme       artistTheme
	accent      ui.Color // high-contrast dot color for obsidian #records
	rawColor    ui.Color
	hasPhoto    bool
	statuses    []crawler.SourceStatus
	primaryTour string
	shows       []domain.PublicEvent // upcoming ascending, then recent past descending
	upcoming    int
	rounds      []domain.PublicTicketRound // upcoming/open rounds sorted by soonest moment
	anns        int
	ok          int
	failed      int
	check       int
	off         int
	syncing     bool
}

type stageSnapshot struct {
	snap     *catalog.Snapshot
	today    domain.Date
	revision uint64
	locale   string
	statuses []crawler.SourceStatus
	artists  []stageArtist
	others   []crawler.SourceStatus
}

// stageData shares one read-only directory between the sheet, route and
// carousel. Avatar changes invalidate it when the UI receives the new palette.
func (a *App) stageData() *stageSnapshot {
	today := a.today()
	rev := a.opt.Scheduler.Summary().Revision
	if s := a.cache.stage; s != nil && s.snap == a.snap && s.today == today && s.revision == rev && s.locale == a.lang {
		return s
	}
	s := &stageSnapshot{snap: a.snap, today: today, revision: rev, locale: a.lang}
	s.statuses = a.opt.Scheduler.Statuses()
	s.artists, s.others = a.collectStageArtists(s.statuses)
	a.cache.stage = s
	return s
}

func (a *App) sourcesSheetBG() ui.Color {
	if a.srcRoute != srcRouteArtist {
		return theme.StageBg
	}
	artists := a.stageData().artists
	if idx := a.defaultStageArtistIndex(artists); idx >= 0 {
		return artists[idx].theme.paper
	}
	return theme.StageBg
}

func (a *App) collectStageArtists(sts []crawler.SourceStatus) ([]stageArtist, []crawler.SourceStatus) {
	groups := a.sourceGroups(sts)
	sums := a.rawArtistSummaries()
	byID := make(map[string]catalog.ArtistSummary, len(sums))
	byName := make(map[string]catalog.ArtistSummary, len(sums))
	for _, s := range sums {
		byID[s.Artist.ID] = s
		byName[normalize.Key(s.Artist.Name)] = s
		for _, al := range s.Artist.Aliases {
			byName[normalize.Key(al)] = s
		}
	}
	cfgAliases := make(map[string][]string, len(a.opt.Config.Artists))
	for _, ar := range a.opt.Config.Artists {
		if len(ar.Aliases) > 0 {
			cfgAliases[normalize.Key(ar.Name)] = ar.Aliases
		}
	}
	today := a.today()
	var artists []stageArtist
	var others []crawler.SourceStatus
	for _, g := range groups {
		if g.key == "other" {
			others = append(others, g.statuses...)
			continue
		}
		rawCol := a.artistColor(g.artistID, g.artistName)
		at := stageThemeFor(g.artistName, rawCol)
		av, _ := a.opt.Avatars.Get(g.artistID)
		sa := stageArtist{
			key:        g.key,
			artistID:   g.artistID,
			artistName: g.artistName,
			theme:      at,
			rawColor:   rawCol,
			accent:     at.dotColor,
			hasPhoto:   av.Image != nil,
			statuses:   g.statuses,
		}
		sa.ok, sa.failed, sa.off, sa.check = groupCounts(g.statuses)
		for _, st := range g.statuses {
			sa.anns += a.snap.PerSource[st.Config.ID]
			if st.State == domain.SyncRunning {
				sa.syncing = true
			}
		}
		sum, ok := byID[g.artistID]
		if !ok {
			sum, ok = byName[normalize.Key(g.artistName)]
		}
		if ok {
			sa.aliases = sum.Artist.Aliases
		}
		if len(sa.aliases) == 0 {
			sa.aliases = cfgAliases[normalize.Key(g.artistName)]
		}
		if ok {
			var upEvents, pastEvents []domain.PublicEvent
			tourCounts := map[string]int{}
			for _, t := range sum.Tours {
				for _, ev := range t.Events {
					if !ev.StartDate.Before(today) {
						upEvents = append(upEvents, ev)
						if t.Name != "" {
							tourCounts[t.Name]++
						}
					} else {
						pastEvents = append(pastEvents, ev)
					}
				}
				for _, r := range t.Rounds {
					if r.ClosesAt != nil && r.ClosesAt.Date.Before(today) {
						continue
					}
					if r.ClosesAt == nil && r.OpensAt != nil && r.OpensAt.Date.Before(today) {
						continue
					}
					sa.rounds = append(sa.rounds, r)
				}
			}
			sort.SliceStable(upEvents, func(i, j int) bool {
				return upEvents[i].StartDate.Before(upEvents[j].StartDate)
			})
			sort.SliceStable(pastEvents, func(i, j int) bool {
				return pastEvents[j].StartDate.Before(pastEvents[i].StartDate)
			})
			sa.upcoming = len(upEvents)
			sa.shows = append(upEvents, pastEvents...)
			// Pick the most prominent upcoming tour name; fall back to latest named tour.
			bestTour, bestN := "", 0
			for name, n := range tourCounts {
				if n > bestN || (n == bestN && name < bestTour) {
					bestTour, bestN = name, n
				}
			}
			if bestTour == "" {
				for _, ev := range pastEvents {
					if ev.Tour != "" {
						bestTour = ev.Tour
						break
					}
				}
			}
			sa.primaryTour = bestTour
			sort.SliceStable(sa.rounds, func(i, j int) bool {
				return stageRoundTime(sa.rounds[i]).Before(stageRoundTime(sa.rounds[j]))
			})
		}
		artists = append(artists, sa)
	}
	return artists, others
}

func stageRoundTime(r domain.PublicTicketRound) time.Time {
	for _, m := range []*domain.Moment{r.ClosesAt, r.OpensAt, r.ResultAt} {
		if m != nil {
			return m.Time(theme.DisplayZone)
		}
	}
	return time.Date(9999, 1, 1, 0, 0, 0, 0, theme.DisplayZone)
}

func (a *App) defaultStageArtistIndex(artists []stageArtist) int {
	if len(artists) == 0 {
		return -1
	}
	if a.srcArtistKey != "" {
		for i, sa := range artists {
			if sa.key == a.srcArtistKey {
				return i
			}
		}
	}
	score := func(sa stageArtist) int {
		s := 0
		if a.pins[sa.artistID] {
			s += 10000
		}
		if sa.hasPhoto {
			s += 2000
		}
		if sa.upcoming > 0 {
			s += 500 + sa.upcoming
		}
		if len(sa.shows) > 0 {
			s += 100
		}
		return s
	}
	best := 0
	bestScore := score(artists[0])
	for i := 1; i < len(artists); i++ {
		if sc := score(artists[i]); sc > bestScore {
			best, bestScore = i, sc
		}
	}
	return best
}

// Returning from an artist overview starts at the directory again. Preserve
// an explicit search, form, show list or source management task in progress.
func (a *App) beginSourceVisit() {
	a.srcWall = &sourceWall{}
	if a.sourceForm.open || a.srcQuery != "" || a.srcHubTab != srcHubArtists ||
		(a.srcRoute == srcRouteArtist && a.srcArtistTab != srcArtistOverview) {
		return
	}
	a.srcRoute = srcRouteIndex
	a.srcWall.pickArtist = true
}

func (a *App) pickSourceArtist(artists []stageArtist) {
	n := len(artists)
	i := rand.IntN(n)
	// If the previous artist won, draw a uniform nonzero offset instead.
	// Compare stable keys because the source list can change between visits.
	if n > 1 && artists[i].key == a.srcEntranceKey {
		i = (i + 1 + rand.IntN(n-1)) % n
	}
	a.srcEntranceKey = artists[i].key
	a.srcArtistKey = a.srcEntranceKey
	a.srcCarouselIdx = i
	a.srcCarouselTarget, a.srcCarouselPos = float32(i), float32(i)
	a.srcDragActive, a.srcDragMoved = false, false
	a.srcDragDelta, a.srcScrollAcc = 0, 0
	a.srcHoverAccent = artists[i].theme.dotColor
}

func (a *App) stepStageArtist(delta int) {
	a.srcWall = nil
	artists := a.stageData().artists
	if len(artists) == 0 {
		return
	}
	idx := a.defaultStageArtistIndex(artists)
	next := (idx + delta + len(artists)) % len(artists)
	a.srcArtistDir = delta
	a.srcArtistKey = artists[next].key
}

func wrapIdx(i, n int) int {
	if n <= 0 {
		return 0
	}
	return ((i % n) + n) % n
}

// setCarouselIndex moves srcCarouselTarget along the shortest circular path to targetIdx.
func (a *App) setCarouselIndex(targetIdx, n int) {
	if n <= 0 {
		return
	}
	targetIdx = wrapIdx(targetIdx, n)
	curMod := wrapIdx(int(math.Round(float64(a.srcCarouselTarget))), n)
	diff := targetIdx - curMod
	if diff > n/2 {
		diff -= n
	} else if diff < -n/2 {
		diff += n
	}
	a.srcCarouselTarget += float32(diff)
	a.srcCarouselIdx = targetIdx
}

func (a *App) stepCarousel(delta int) {
	a.srcWall = nil
	artists := a.stageData().artists
	if len(artists) < 2 {
		return
	}
	n := len(artists)
	if wrapIdx(int(math.Round(float64(a.srcCarouselTarget))), n) != wrapIdx(a.srcCarouselIdx, n) {
		a.srcCarouselTarget = float32(wrapIdx(a.srcCarouselIdx, n))
	}
	a.srcCarouselTarget += float32(delta)
	a.srcCarouselIdx = wrapIdx(int(math.Round(float64(a.srcCarouselTarget))), n)
}

func (a *App) openStageArtist(key string, tab int) {
	a.openStageArtistDir(key, tab, 0)
}

func (a *App) openStageArtistDir(key string, tab, dir int) {
	a.srcWall = nil
	a.srcRoute = srcRouteArtist
	a.srcArtistKey = key
	a.srcArtistTab = tab
	a.srcArtistDir = dir
}

func (a *App) sourcesPage(c *ui.Context) {
	data := a.stageData()
	sts, artists, others := data.statuses, data.artists, data.others
	if len(artists) == 0 {
		a.srcRoute = srcRouteIndex
		if a.srcHubTab == srcHubArtists {
			a.srcHubTab = srcHubSources
		}
	}
	idx := a.defaultStageArtistIndex(artists)
	onArtist := a.srcRoute == srcRouteArtist && idx >= 0
	if a.srcWall != nil {
		a.prepareSourceWall(c, artists, idx)
	}
	targetBg := theme.StageBg
	if onArtist {
		targetBg = artists[idx].theme.paper
	}
	root := ui.Box(c.Key("sources-stage-root")).Fill()
	rootBG := root.AnimateColor("stage-bg", targetBg, ui.Animation{
		Duration:  280 * time.Millisecond,
		Oklab:     true,
		NonMotion: true,
	})
	root.Background(rootBG).Children(func() {
		if onArtist {
			a.srcArtistKey = artists[idx].key
			sa := artists[idx]
			var enter *ui.Motion
			switch {
			case a.srcArtistDir > 0:
				enter = &ui.Motion{X: 24, Opacity: 1}
			case a.srcArtistDir < 0:
				enter = &ui.Motion{X: -24, Opacity: 1}
			default:
				enter = &ui.Motion{Y: 10, Opacity: 1}
			}
			ui.Box(c.Key("stage-route-artist:" + sa.key)).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Background(sa.theme.paper).Clip().
				Transition(ui.ElementTransition{
					Position: true,
					Duration: 180 * time.Millisecond,
					Ease:     ui.EaseOut,
					Enter:    enter,
				}).
				Draw(func(p *ui.Painter, r ui.Rect) {
					drawThemeBackground(p, r, sa.theme)
				}).Children(func() {
				ui.Column(c).Fill().Children(func() {
					a.stageArtistHeader(c, artists, idx)
					ui.Scroll(c.Key("stage-artist-scroll:" + sa.key)).Grow(1).Shrink(1).MinHeight(0).Children(func() {
						a.stageArtistBody(c, artists, idx)
					})
				})
			})
		} else {
			targetGlow := a.srcHoverAccent
			carousel := a.srcHubTab == srcHubArtists && a.srcViewMode == srcViewCarousel && a.srcQuery == "" && len(artists) > 0
			if targetGlow.A == 0 && len(artists) > 0 {
				targetGlow = artists[0].theme.dotColor
			}
			// A fresh carousel spring starts at its first target, even if the
			// sidebar switched away and back within the same display frame.
			idxLayer := ui.Box(c.Key("stage-route-index:" + a.srcEntranceKey)).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Transition(a.stageEntryTransition())
			var hoverGlow ui.Color
			if !carousel {
				hoverGlow = idxLayer.AnimateColor("stage-glow", targetGlow, ui.Animation{Duration: 340 * time.Millisecond, Oklab: true, NonMotion: true})
			}
			// The wall repaints independently of the view. Schedule the glow
			// before the wall fades out, even if no other input rebuilds it.
			showGlow := a.stageReady(c, sourceWallDuration*3/4)
			idxLayer.Draw(func(p *ui.Painter, r ui.Rect) {
				if !showGlow || r.W <= 0 || r.H <= 0 {
					return
				}
				glow := hoverGlow
				if carousel {
					pos := a.srcCarouselPos
					i := int(math.Floor(float64(pos)))
					glow = artists[wrapIdx(i, len(artists))].theme.dotColor.Mix(artists[wrapIdx(i+1, len(artists))].theme.dotColor, pos-float32(i))
				}
				if glow.A > 0 {
					size := max(r.W, r.H)
					src := ui.Rect{W: wallMaskSize * r.W / size, H: wallMaskSize * r.H / size}
					src.X, src.Y = .40*(wallMaskSize-src.W), .36*(wallMaskSize-src.H)
					p.ImageRegion(stageGlowMask(), src, r, ui.ImageOptions{Tint: glow.Alpha(.24)})
				}
			}).Children(func() {
				ui.Column(c).Fill().Children(func() {
					a.stageIndexHeader(c, artists, sts)
					ui.Scroll(c.Key("stage-index-scroll:" + fmt.Sprint(a.srcHubTab))).Grow(1).Shrink(1).MinHeight(0).Children(func() {
						a.stageIndexBody(c, artists, others, sts)
					})
					// Place the wall between the scroll content and its opaque
					// header so the sheet can supply the only rounded clip.
					a.showSourceWall(c)
				})
			})
		}
		if onArtist {
			a.showSourceWall(c)
		}
		if a.sourceForm.open {
			a.sourceFormModal(c)
		}
	})
}

func (a *App) sourceFormModal(c *ui.Context) {
	ui.Box(c.Key("source-form-backdrop")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(ui.RGBA(0, 0, 0, 0.56)).
		Transition(ui.ElementTransition{
			Duration:     180 * time.Millisecond,
			Ease:         ui.EaseOut,
			ExitDuration: 140 * time.Millisecond,
			Enter:        &ui.Motion{Opacity: 0},
			Exit:         &ui.Motion{Opacity: 0},
		}).
		HandleInput(func(ev ui.InputEvent) bool {
			return ev.Kind == ui.InputPointerDown
		})
	ui.Box(c.Key("source-form-layer")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Center().Padding(24).Children(func() {
		card := ui.Scroll(c.Key("source-form-card")).MaxWidth(760).MaxHeightPercent(92).FillWidth().Radius(theme.FloatingRadius).
			Shadow(0, 20, 48, -6, ui.RGBA(0, 0, 0, 0.55)).Clip().
			Transition(ui.ElementTransition{
				Animation:    &ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.06}},
				ExitDuration: 140 * time.Millisecond,
				ExitEase:     ui.EaseIn,
				Enter:        &ui.Motion{Y: 16, Scale: 0.96, Opacity: 0},
				Exit:         &ui.Motion{Y: 10, Scale: 0.97, Opacity: 0},
			})
		if a.usesGlassVisual() {
			card.Material(theme.FloatingPanelMaterial()).
				InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
				Border(1, theme.FloatingEdge)
		} else {
			card.Background(theme.CardSurface).Border(1, theme.PaperRim)
		}
		card.Children(func() {
			ui.Column(c).FillWidth().Padding(18, 22, 20).Children(func() {
				a.sourceFormView(c)
			})
		})
	})
}

// stageArtistHeader is the bespoke themed header bar for each artist world.
func (a *App) stageArtistHeader(c *ui.Context, artists []stageArtist, idx int) {
	sa := artists[idx]
	t := sa.theme
	ui.Row(c).Height(stageArtistHeaderHeight).Shrink(0).Padding(0, 24).Gap(10).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawThemeHeaderBg(p, r, t)
		}).Children(func() {
		// Left: back dot + artist wordmark in artist font + prev/next buttons
		ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			back := ui.ButtonBase(c.Key("stage-back")).Row().Height(28).Padding(0, 8, 0, 6).Gap(7).
				Radius(theme.RadiusFull).AlignItems(ui.Center).Label(locales.SourcesStageAllArtists())
			if back.Hovered() {
				back.Background(t.headerFg.Alpha(0.12))
			}
			if back.Children(func() {
				stageDot(c, t.headerAccent, 8, t.isDark)
				ui.Text(c, locales.SourcesStageAllArtists()).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(t.headerMuted).SingleLine()
			}).Clicked() {
				a.srcRoute = srcRouteIndex
				a.srcArtistDir = 0
			}
			ui.Text(c, "/").FontSize(theme.FontCaption).TextColor(t.headerMuted.Alpha(0.65))
			bv := a.brandVisual(sa.artistID)
			headerOnDark := theme.Luminance(t.headerBg) < 0.45
			headerName := sa.artistName
			if t.headerUpper {
				headerName = strings.ToUpper(headerName)
			}
			// Prefer the artist's real fetched official website logo when available for this header polarity.
			if bv != nil && bv.hasLogoFor(headerOnDark) {
				if t.headerKind == hdrChannelTV {
					ui.Box(c).Height(20).Padding(0, 6).Radius(4).Background(t.headerAccent).Center().Shrink(0).Children(func() {
						ui.Text(c, "CH").Font(t.monoFont).FontSize(theme.FontMicro).FontWeight(theme.WeightBold).TextColor(ui.Hex("#1E2A1E")).SingleLine() // i18n:ignore decorative TV badge
					})
					drawOfficialLogo(c, bv, headerOnDark, t.headerFg, 190, 22, sa.artistName)
				} else {
					drawOfficialLogo(c, bv, headerOnDark, t.headerFg, 190, 28, sa.artistName)
				}
			} else {
				switch {
				case t.headerKind == hdrChannelTV:
					ui.Box(c).Height(20).Padding(0, 6).Radius(4).Background(t.headerAccent).Center().Shrink(0).Children(func() {
						ui.Text(c, "CH").Font(t.monoFont).FontSize(theme.FontMicro).FontWeight(theme.WeightBold).TextColor(ui.Hex("#1E2A1E")).SingleLine() // i18n:ignore decorative TV badge
					})
					txt := ui.Text(c, headerName).Lang("ja").TextColor(t.headerFg).SingleLine().MaxWidth(200)
					applyArtistTextStyle(txt, t, theme.FontTitleSm, t.headerWeight, t.headerTrack, t.displayGlow.A > 0)
				default:
					drawOfficialIcon(c, bv, 18, 5, sa.artistName)
					txt := ui.Text(c, headerName).Lang("ja").TextColor(t.headerFg).SingleLine().MaxWidth(210)
					applyArtistTextStyle(txt, t, theme.FontTitleSm, t.headerWeight, t.headerTrack, t.displayGlow.A > 0)
				}
			}
			if len(artists) > 1 {
				ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
					if stageHeaderStepBtn(c.Key("stage-prev"), icons.Previous, locales.SourcesStagePrevArtist(), t).Clicked() {
						a.stepStageArtist(-1)
					}
					if stageHeaderStepBtn(c.Key("stage-next"), icons.Next, locales.SourcesStageNextArtist(), t).Clicked() {
						a.stepStageArtist(1)
					}
				})
			}
		})
		ui.Spacer(c)
		// Center: artist-themed underlined tabs
		showN := sa.upcoming
		if showN == 0 {
			showN = len(sa.shows)
		}
		ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
			stageThemedTab(c.Key("stage-tab-overview"), locales.SourcesStageOverviewTab(), -1, a.srcArtistTab == srcArtistOverview, t, func() {
				a.srcArtistTab = srcArtistOverview
			})
			stageThemedTab(c.Key("stage-tab-shows"), locales.SourcesStageShowsTab(), showN, a.srcArtistTab == srcArtistShows, t, func() {
				a.srcArtistTab = srcArtistShows
			})
			stageThemedTab(c.Key("stage-tab-sources"), locales.SourcesStageSourcesTab(), len(sa.statuses), a.srcArtistTab == srcArtistSources, t, func() {
				a.srcArtistTab = srcArtistSources
			})
		})
		ui.Spacer(c)
		// Right: themed log jump button
		if stageHeaderLogBtn(c.Key("stage-open-logs"), locales.SourcesStageLogsTab(), t).Clicked() {
			a.srcRoute = srcRouteIndex
			a.srcHubTab = srcHubLogs
		}
	})
}

// stageIndexHeader is the Level 1 #records header with inverted pill switcher and dark search.
func (a *App) stageIndexHeader(c *ui.Context, artists []stageArtist, sts []crawler.SourceStatus) {
	_, failed, _, check := groupCounts(sts)
	issues := failed + check
	ui.Row(c).Height(stageIndexHeaderHeight).ZIndex(1).Cache().Shrink(0).Padding(0, 20).Gap(10).AlignItems(ui.Center).
		Background(theme.StageBg).BorderWidth(0, 0, 1, 0).BorderColor(theme.StageLine).Children(func() {
		ui.Box(c).Width(188).Shrink(0)
		ui.Spacer(c)
		ui.Row(c).Padding(2).Gap(2).Radius(theme.RadiusFull).
			Background(ui.RGBA(255, 255, 255, 0.065)).Border(1, ui.RGBA(255, 255, 255, 0.14)).
			InsetShadow(0, 0.8, 0, 0, ui.RGBA(255, 255, 255, 0.16)).
			Shadow(0, 4, 14, -4, ui.RGBA(0, 0, 0, 0.45)).
			AlignItems(ui.Center).Shrink(0).Children(func() {
			if len(artists) > 0 {
				stageHubPill(c.Key("hub-artists"), locales.SourcesStageArtistsTab(), -1, false, a.srcHubTab == srcHubArtists, func() {
					a.srcHubTab = srcHubArtists
				})
			}
			stageHubPill(c.Key("hub-sources"), locales.SourcesStageAllSourcesTab(), len(sts), false, a.srcHubTab == srcHubSources, func() {
				a.srcHubTab = srcHubSources
			})
			stageHubPill(c.Key("hub-issues"), locales.SourcesStageIssuesTab(), issues, issues > 0, a.srcHubTab == srcHubIssues, func() {
				a.srcHubTab = srcHubIssues
			})
			stageHubPill(c.Key("hub-logs"), locales.SourcesStageLogsTab(), -1, false, a.srcHubTab == srcHubLogs, func() {
				a.srcHubTab = srcHubLogs
			})
		})
		ui.Spacer(c)
		if a.srcHubTab != srcHubLogs {
			a.stageSearchBox(c)
		} else {
			ui.Box(c).Width(188).Shrink(0)
		}
	})
}

func (a *App) stageSearchBox(c *ui.Context) {
	padR := float32(10)
	if a.srcQuery != "" {
		padR = 5
	}
	box := ui.Row(c.Key("stage-search-box")).Width(188).Height(28).Padding(0, padR, 0, 0).Gap(4).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).Cursor(ui.CursorText)
	var focused bool
	box.Children(func() {
		// Magnifying glass sibling focuses the input on click without intercepting
		// pointer events inside TextInputBase (caret placement, drag selection).
		ui.Box(c).Height(28).Padding(0, 2, 0, 10).Center().Shrink(0).Cursor(ui.CursorText).
			HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
					a.stageSearchHandle.Focus(c)
					return true
				}
				return false
			}).Children(func() {
			icons.Draw(c, icons.Search, theme.IconSM, theme.StageMuted)
		})
		in := ui.TextInputBase(c.Key("stage-search-input"), &a.srcQuery).
			Bind(&a.stageSearchHandle).
			Grow(1).Shrink(1).MinWidth(0).FillHeight().
			FontSize(theme.FontCaption).
			TextColor(theme.StageInk).
			Placeholder(locales.SourcesStageSearchPlaceholder()).
			PlaceholderColor(theme.StageSubtle).
			CaretColor(theme.StageInk).
			SelectionColor(theme.LiveCoral.Alpha(0.35)).
			Label(locales.SourcesStageSearchPlaceholder())
		in.OnShortcut(0, ui.KeyEscape, func() { a.srcQuery = "" })
		focused = in.Focused()
		if a.srcQuery != "" {
			clr := ui.ButtonBase(c.Key("stage-search-clear")).Size(18, 18).Radius(theme.RadiusFull).Center().
				Label(locales.SourcesStageClearSearch()).Tooltip(locales.SourcesStageClearSearch())
			if clr.Hovered() {
				clr.Background(theme.StagePanelHover)
			}
			if clr.Children(func() {
				icons.Draw(c, icons.Clear, theme.IconXS, theme.StageMuted)
			}).Clicked() {
				a.srcQuery = ""
				a.stageSearchHandle.Focus(c)
			}
		}
	})
	targetBG := theme.StagePanel
	targetBorder := theme.StageLine
	switch {
	case focused:
		targetBG = theme.StagePanelSoft
		targetBorder = ui.RGBA(255, 255, 255, 0.34)
	case box.Hovered():
		targetBorder = ui.RGBA(255, 255, 255, 0.20)
	}
	box.Background(box.AnimateColor("search-bg", targetBG, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true})).
		Border(1, box.AnimateColor("search-bd", targetBorder, ui.Animation{Duration: 150 * time.Millisecond, NonMotion: true}))
}

// stageArtistBody renders the artist's bespoke editorial layout locked to one 1120pt spine.
func (a *App) stageArtistBody(c *ui.Context, artists []stageArtist, idx int) {
	sa := artists[idx]
	t := sa.theme
	w := a.sheetWidth(c)
	ui.Column(c).FillWidth().MaxWidth(1120).AlignSelf(ui.Center).Padding(26, 36, 36).Gap(0).Children(func() {
		if a.opt.ConfigErr != nil {
			a.stageConfigBanner(c, t)
		}
		a.stageArtistMasthead(c, sa)
		ui.Column(c.Key("artist-tab-body:" + fmt.Sprint(a.srcArtistTab))).FillWidth().
			Transition(pageTransition()).Children(func() {
			switch a.srcArtistTab {
			case srcArtistShows:
				a.stageShowsTab(c, sa, w)
			case srcArtistSources:
				a.stageSourcesTab(c, sa)
			default:
				a.stageOverviewTab(c, sa, w)
			}
		})
		a.stageArtistPager(c, artists, idx)
	})
}

func (a *App) stageConfigBanner(c *ui.Context, t artistTheme) {
	ui.Row(c).FillWidth().Margin(0, 0, 14).Padding(8, 14).Gap(8).Radius(theme.RadiusSM).
		AlignItems(ui.Center).Background(t.warnBg).Border(1, t.warnFg.Alpha(0.35)).Children(func() {
		icons.Draw(c, icons.ParseError, theme.IconSM, t.warnFg)
		ui.Text(c, locales.SourcesConfigError(a.opt.ConfigErr.Error())).FontSize(theme.FontCaption).
			TextColor(t.warnFg).Shrink(1)
	})
}

var stageGlowMask = wallMask(func(x, y float64) float64 {
	d := math.Hypot(x-.40, y-.36) / .52
	if d < .52 {
		return 1 - .75*d/.52
	}
	return .25 * (1 - d) / .48
})

// The wall already supplies the entrance. A second slide underneath
// moves the landing target and invalidates the cached cards.
func (a *App) stageEntryTransition() ui.ElementTransition {
	if a.srcWall != nil {
		return ui.ElementTransition{Duration: -1}
	}
	return pageTransition()
}
