package views

import (
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/avatar"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/brands"
)

func stageIndexTheme() artistTheme {
	t := stageThemeFor("", ui.Hex("#1A1A22"))
	t.accent = theme.LiveCoral
	t.accentFg = ui.RGB(255, 255, 255)
	return t
}

// stageIndexBody renders Level 1 (#records artists grid + roster, all sources, issues, logs).
func (a *App) stageIndexBody(c *ui.Context, artists []stageArtist, others []crawler.SourceStatus, sts []crawler.SourceStatus) {
	w := a.sheetWidth(c)
	if a.srcHubTab == srcHubArtists {
		ui.Column(c.Key("hub-content:artists")).FillWidth().Padding(18, 20, 24).Gap(16).
			Transition(a.stageEntryTransition()).Children(func() {
			if a.opt.ConfigErr != nil {
				ui.Box(c).FillWidth().MaxWidth(1120).AlignSelf(ui.Center).Children(func() {
					a.stageConfigBanner(c, stageIndexTheme())
				})
			}
			a.stageArtistsDirectory(c, artists, others, w)
		})
		return
	}
	col := ui.Column(c).FillWidth().MaxWidth(1120).AlignSelf(ui.Center).Padding(22, 32, 28).Gap(16)
	bodyMinH := max(0, a.sheetHeight(c)-50)
	col.Children(func() {
		if a.opt.ConfigErr != nil {
			a.stageConfigBanner(c, stageIndexTheme())
		}
		switch a.srcHubTab {
		case srcHubLogs:
			ui.Column(c.Key("hub-content:logs")).FillWidth().MinHeight(bodyMinH).
				Justify(ui.Center).AlignItems(ui.Center).Gap(16).
				Transition(a.stageEntryTransition()).Children(func() { a.stageLogsView(c) })
		case srcHubSources:
			ui.Column(c.Key("hub-content:sources")).FillWidth().Gap(16).
				Transition(a.stageEntryTransition()).Children(func() { a.stageFlatSourcesView(c, artists, sts, false) })
		case srcHubIssues:
			ui.Column(c.Key("hub-content:issues")).FillWidth().MinHeight(bodyMinH).
				Justify(ui.Center).AlignItems(ui.Center).Gap(16).
				Transition(a.stageEntryTransition()).Children(func() { a.stageFlatSourcesView(c, artists, sts, true) })
		}
	})
}

func stageCenteredEmpty(c *ui.Context, minH float32, icon icons.Name, iconFg, badgeBg, badgeBorder ui.Color, msg string) {
	ui.Column(c).FillWidth().MinHeight(minH).Center().Gap(12).Children(func() {
		ui.Box(c).Size(44, 44).Radius(22).Background(badgeBg).Border(1, badgeBorder).Center().Shrink(0).Children(func() {
			icons.Draw(c, icon, 20, iconFg)
		})
		ui.Text(c, msg).FontSize(theme.FontBody).FontWeight(theme.WeightMedium).
			TextColor(ui.RGBA(255, 255, 255, 0.78)).SingleLine()
	})
}

func (a *App) stageArtistsDirectory(c *ui.Context, artists []stageArtist, others []crawler.SourceStatus, sheetW float32) {
	q := strings.ToLower(strings.TrimSpace(a.srcQuery))
	filtered, filteredOthers := artists, others
	if q != "" {
		filtered, filteredOthers = nil, nil
		for _, sa := range artists {
			var parts []string
			parts = append(parts, sa.artistName, strings.Join(sa.aliases, " "), sa.primaryTour)
			for _, st := range sa.statuses {
				parts = append(parts, st.Config.DisplayName(lang()), st.Config.Name, st.Config.URL, kindLabel(st.Config.Kind))
			}
			hay := strings.ToLower(strings.Join(parts, " "))
			if strings.Contains(hay, q) {
				filtered = append(filtered, sa)
			}
		}
		for _, st := range others {
			hay := strings.ToLower(st.Config.DisplayName(lang()) + " " + st.Config.Name + " " + st.Config.Artist + " " + st.Config.URL + " " + st.Config.ID + " " + kindLabel(st.Config.Kind))
			if strings.Contains(hay, q) {
				filteredOthers = append(filteredOthers, st)
			}
		}
	}
	carouselActive := a.srcViewMode == srcViewCarousel && q == "" && len(filtered) > 0
	var upcoming []stageArtist
	if !carouselActive && sheetW >= 860 {
		for _, sa := range artists {
			if sa.upcoming > 0 {
				upcoming = append(upcoming, sa)
			}
		}
	}
	showRoster := len(upcoming) > 0
	cols := 3
	if showRoster {
		if sheetW < 1160 {
			cols = 2
		}
	} else {
		switch {
		case sheetW < 540:
			cols = 1
		case sheetW < 820:
			cols = 2
		default:
			cols = 3
		}
	}
	// Full-width pinned sub-header aligned directly with the top header bar edges.
	counter := fmt.Sprintf("%02d / %d", len(filtered), len(artists))
	if carouselActive {
		ci := ((a.srcCarouselIdx % len(filtered)) + len(filtered)) % len(filtered)
		counter = fmt.Sprintf("%02d / %02d", ci+1, len(filtered))
	}
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Text(c, counter).Font(theme.FontMono).
			FontSize(theme.FontCaption).TextColor(theme.StageMuted).SingleLine().
			ContentTransition(ui.ContentTransition{Numeric: true})
		ui.Text(c, locales.SourcesStageArtistsTab()).FontSize(theme.FontTitleMd).FontWeight(theme.WeightBold).
			TextColor(theme.StageInk).SingleLine()
		ui.Spacer(c)
		totalUp := 0
		for _, sa := range artists {
			totalUp += sa.upcoming
		}
		ui.Text(c, locales.SourcesStageUpcomingShort(totalUp)).FontSize(theme.FontCaption).
			TextColor(theme.StageMuted).SingleLine()
		if q == "" && len(filtered) > 0 {
			ui.Row(c).Padding(2).Gap(2).Radius(theme.RadiusFull).
				Background(ui.RGBA(255, 255, 255, 0.065)).Border(1, ui.RGBA(255, 255, 255, 0.14)).
				InsetShadow(0, 0.8, 0, 0, ui.RGBA(255, 255, 255, 0.16)).
				Shadow(0, 4, 14, -4, ui.RGBA(0, 0, 0, 0.45)).
				AlignItems(ui.Center).Shrink(0).Children(func() {
				stageViewToggleBtn(c.Key("view-carousel"), locales.SourcesStageViewCarousel(), a.srcViewMode == srcViewCarousel, func() {
					a.srcViewMode = srcViewCarousel
				})
				stageViewToggleBtn(c.Key("view-grid"), locales.SourcesStageViewGrid(), a.srcViewMode == srcViewGrid, func() {
					a.srcViewMode = srcViewGrid
				})
			})
		}
	})
	if carouselActive {
		ui.Column(c.Key("dir-mode:carousel")).FillWidth().MaxWidth(1120).AlignSelf(ui.Center).
			MinHeight(max(0, a.sheetHeight(c)-92)).Justify(ui.Center).Padding(0, 12, 8).
			Transition(a.stageEntryTransition()).Children(func() {
			a.stageArtistCarousel(c, filtered, artists, others, sheetW)
		})
		return
	}
	if len(filtered) == 0 && len(filteredOthers) == 0 {
		stageCenteredEmpty(c, max(0, a.sheetHeight(c)-110), icons.Search, theme.StageMuted,
			ui.RGBA(255, 255, 255, 0.055), ui.RGBA(255, 255, 255, 0.12), locales.SourcesStageNoMatches())
		return
	}
	ui.Row(c.Key("dir-mode:grid")).FillWidth().MaxWidth(1120).AlignSelf(ui.Center).
		Padding(4, 12, 4).Gap(22).AlignItems(ui.Start).
		Transition(a.stageEntryTransition()).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(20).Children(func() {
			if len(filtered) > 0 {
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					for i := 0; i < len(filtered); i += cols {
						ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Stretch).Children(func() {
							for j := 0; j < cols; j++ {
								if i+j >= len(filtered) {
									ui.Box(c).Grow(1).Shrink(1).MinWidth(0)
									continue
								}
								idx := i + j
								sa := filtered[idx]
								c.Key("dir-card:" + sa.key)
								a.stageArtistGridCard(c, sa, idx)
							}
						})
					}
				})
			}
			if len(filteredOthers) > 0 {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, locales.SourcesOther()).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.StageMuted)
					a.stageFlatRows(c, filteredOthers, artists)
				})
			}
		})
		if showRoster {
			a.stageRoster(c, upcoming, "", false)
		}
	})
}

func stageViewToggleBtn(c *ui.Context, label string, active bool, onClick func()) {
	b := ui.ButtonBase(c).Row().Height(24).Padding(0, 10).Radius(theme.RadiusFull).
		AlignItems(ui.Center).Label(label)
	targetFg := theme.StageMuted
	if active {
		targetFg = ui.Hex("#FFFFFF")
	} else if b.Hovered() {
		targetFg = ui.RGBA(255, 255, 255, 0.90)
	}
	fg := b.AnimateColor("fg", targetFg, ui.Animation{Duration: 160 * time.Millisecond, NonMotion: true})
	if b.Children(func() {
		if active {
			ui.Box(c.Key("view-pill-ind")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Radius(theme.RadiusFull).
				Background(ui.RGBA(255, 255, 255, 0.19)).
				Border(1, ui.RGBA(255, 255, 255, 0.30)).
				InsetShadow(0, 0.9, 0, 0, ui.RGBA(255, 255, 255, 0.42)).
				Shadow(0, 2, 8, -2, ui.RGBA(0, 0, 0, 0.38)).
				ZIndex(-1).
				Transition(ui.ElementTransition{
					Match:     stageViewPillMatch{},
					Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.08}},
				})
		}
		ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	}).Clicked() {
		onClick()
	}
}

// Treat a wheel notch as one step, regardless of the platform's DIP
// conversion. Only intentional horizontal gestures own the trackpad.
func (a *App) scrollCarousel(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputScroll {
		return false
	}
	horizontal := math.Abs(float64(ev.DX)) > math.Abs(float64(ev.DY))
	delta := ev.DX
	if !horizontal {
		a.srcScrollAcc = 0
		if ev.Precise || ev.DY == 0 {
			return false
		}
		delta = ev.DY
	}
	if ev.Momentum {
		a.srcScrollAcc = 0
		return true
	}
	if ev.Precise {
		if ev.Time.Sub(a.srcScrollAt) > 180*time.Millisecond || a.srcScrollAcc*delta < 0 {
			a.srcScrollAcc = 0
		}
		a.srcScrollAt = ev.Time
		a.srcScrollAcc += delta
		if math.Abs(float64(a.srcScrollAcc)) < 48 {
			return true
		}
	}
	a.srcScrollAcc = 0
	if delta > 0 {
		a.stepCarousel(1)
	} else {
		a.stepCarousel(-1)
	}
	return true
}

func (a *App) processCarouselDrag(el ui.Element, cw float32, anyActive *bool) (swallowClick bool) {
	if dx, _, held := el.Dragged(); held {
		*anyActive = true
		if !a.srcDragActive {
			a.srcDragActive = true
			a.srcDragBase = a.srcCarouselPos
			a.srcDragDelta = 0
			a.srcDragMoved = false
		}
		if dx != 0 {
			limit := cw * 0.85
			a.srcDragDelta = max(-limit, min(limit, a.srcDragDelta+dx))
			if math.Abs(float64(a.srcDragDelta)) >= 6 {
				a.srcDragMoved = true
			}
		}
		return false
	}
	if el.PressCanceled() {
		a.srcDragActive = false
		a.srcDragMoved = false
		a.srcDragDelta = 0
		return false
	}
	if vx, _, ended := el.DragEnded(); ended {
		moved := a.srcDragMoved
		delta := a.srcDragDelta
		a.srcDragActive = false
		a.srcDragMoved = false
		a.srcDragDelta = 0
		if delta <= -44 || (moved && vx <= -320) {
			a.stepCarousel(1)
		} else if delta >= 44 || (moved && vx >= 320) {
			a.stepCarousel(-1)
		}
		return moved
	}
	return false
}

func carouselNameSize(name string) float32 {
	if utf8.RuneCountInString(name) > 10 {
		return 24
	}
	return 30
}

const carouselHoverLift = 4

func (a *App) stageArtistCarousel(c *ui.Context, filtered, allArtists []stageArtist, others []crawler.SourceStatus, sheetW float32) {
	n := len(filtered)
	center := wrapIdx(a.srcCarouselIdx, n)
	a.srcCarouselIdx = center
	if wrapIdx(int(math.Round(float64(a.srcCarouselTarget))), n) != center {
		a.srcCarouselTarget = float32(center)
		a.srcCarouselPos = float32(center)
	}
	showRoster := sheetW >= 860
	rosterW := float32(0)
	if showRoster {
		rosterW = 264 + 22
	}
	stageW := max(420, min(1056, sheetW-64)-rosterW)
	cw := max(246, min(320, stageW*0.39))
	ch := max(326, min(416, cw*1.30))
	arenaH := ch + 44

	ui.Row(c).FillWidth().Gap(22).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(16).Children(func() {
			// 3D Cover-Flow Arena with continuous spring animation and hover-only nav arrows.
			// A local layer avoids a window-sized mask for tilted cards. Give
			// it an explicit origin so MyGo rebases the children's transforms
			// into the layer. Offset the margin by the same amount to keep
			// the rendered cards and their hit boxes in the original place.
			arena := ui.Box(c.Key("carousel-arena")).FillWidth().Height(arenaH).
				Margin(carouselHoverLift, 0, -carouselHoverLift).Transform(ui.Translation(0, -carouselHoverLift)).
				Cache().Clip().
				HandleInput(func(ev ui.InputEvent) bool {
					return n > 1 && a.scrollCarousel(ev)
				})
			anyDragActive := false
			if n > 1 {
				a.processCarouselDrag(arena, cw, &anyDragActive)
			}
			var pos float32
			if a.srcDragMoved {
				pos = arena.Jump("car-pos", a.srcDragBase-a.srcDragDelta/max(cw, 1))
			} else {
				pos = arena.AnimateTo("car-pos", a.srcCarouselTarget, ui.Animation{
					Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.06},
				})
			}
			a.srcCarouselPos = pos
			navAlpha := arena.AnimateTo("car-nav-vis", b2f(arena.Hovered()), ui.Animation{
				Duration:  180 * time.Millisecond,
				NonMotion: true,
			})
			arena.Children(func() {
				centerX := stageW * 0.5
				centerY := arenaH * 0.5
				maxOff := float32(2.55)
				fadeStart := float32(1.85)
				if stageW < 620 {
					maxOff = 1.60
					fadeStart = 0.95
				}
				type carItem struct {
					idx    int
					off    float32
					absOff float32
				}
				fn := float32(n)
				var vis []carItem
				for i := 0; i < n; i++ {
					rel := float32(math.Mod(float64(float32(i)-pos), float64(fn)))
					if rel > fn*0.5 {
						rel -= fn
					} else if rel < -fn*0.5 {
						rel += fn
					}
					absRel := float32(math.Abs(float64(rel)))
					if absRel <= maxOff {
						vis = append(vis, carItem{idx: i, off: rel, absOff: absRel})
					}
				}
				sort.Slice(vis, func(i, j int) bool {
					return vis[i].absOff > vis[j].absOff
				})
				for i, it := range vis {
					// Prepare the center first, with its labels at 26 ms and
					// artwork at 50 ms. A quick input can interrupt the wall
					// without paying for the entire stack in that frame.
					delay := time.Duration(len(vis)-1-i) * 62 * time.Millisecond
					if !a.stageReady(c, delay) {
						continue
					}
					sa := filtered[it.idx]
					off := it.off
					absOff := it.absOff
					sgn := float32(1)
					if off < 0 {
						sgn = -1
					}
					var dx, sc, rotY, dim float32
					if absOff <= 1 {
						dx = off * cw * 0.62
						sc = 1.00 - 0.13*absOff
						rotY = -off * 14
						dim = 0.34 * absOff
					} else {
						extra := absOff - 1
						dx = sgn * cw * (0.62 + extra*0.50)
						sc = max(0.66, 0.87-extra*0.13)
						rotY = -sgn * min(28, 14+extra*10)
						dim = min(0.76, 0.34+extra*0.28)
					}
					edgeAlpha := float32(1)
					if absOff > fadeStart {
						edgeAlpha = max(0, min(1, 1-(absOff-fadeStart)/(maxOff-fadeStart)))
					}
					ctaAlpha := max(0, min(1, 1-absOff*2.2))
					a.stageCarouselCard(c, sa, it.idx, n, carouselPose{
						box:      ui.Rect{X: centerX - cw*.5, Y: centerY - ch*.5, W: cw, H: ch},
						distance: absOff, dx: dx, scale: sc, rotation: rotY,
						dim: dim, edgeAlpha: edgeAlpha, ctaAlpha: ctaAlpha, labelDelay: delay + 26*time.Millisecond,
					}, &anyDragActive)
				}
				if n > 1 && navAlpha > 0.01 {
					shift := (1 - navAlpha) * 8
					prevBtn := ui.ButtonBase(c.Key("car-prev")).Absolute().Left(8-shift).Top(centerY-18).
						Size(36, 36).Radius(18).Center().Opacity(navAlpha).
						Label(locales.SourcesStagePrevArtist())
					ph := prevBtn.AnimateTo("btn-hov", b2f(prevBtn.Hovered()), ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
					prevBtn.Background(ui.RGBA(18, 18, 22, 0.78).Mix(ui.RGBA(34, 34, 42, 0.94), ph)).
						Transform(ui.Scaling(1+0.07*ph, 1+0.07*ph))
					if prevBtn.Draw(func(p *ui.Painter, r ui.Rect) {
						cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
						p.StrokePolyline([][2]float32{{cx + 3, cy - 6}, {cx - 3, cy}, {cx + 3, cy + 6}}, 2, theme.StageInk)
					}).Clicked() {
						a.stepCarousel(-1)
					}
					nextBtn := ui.ButtonBase(c.Key("car-next")).Absolute().Right(8-shift).Top(centerY-18).
						Size(36, 36).Radius(18).Center().Opacity(navAlpha).
						Label(locales.SourcesStageNextArtist())
					nh := nextBtn.AnimateTo("btn-hov", b2f(nextBtn.Hovered()), ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
					nextBtn.Background(ui.RGBA(18, 18, 22, 0.78).Mix(ui.RGBA(34, 34, 42, 0.94), nh)).
						Transform(ui.Scaling(1+0.07*nh, 1+0.07*nh))
					if nextBtn.Draw(func(p *ui.Painter, r ui.Rect) {
						cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
						p.StrokePolyline([][2]float32{{cx - 3, cy - 6}, {cx + 3, cy}, {cx - 3, cy + 6}}, 2, theme.StageInk)
					}).Clicked() {
						a.stepCarousel(1)
					}
				}
			})
			if !anyDragActive {
				a.srcDragActive = false
				a.srcDragMoved = false
				a.srcDragDelta = 0
			}

			// Bottom dot / pill indicator bar.
			if n > 1 {
				ui.Row(c).FillWidth().Gap(6).Justify(ui.Center).AlignItems(ui.Center).Wrap().Children(func() {
					for i := 0; i < n; i++ {
						active := i == center
						c.Key("car-dot:" + fmt.Sprint(i))
						w := float32(7)
						col := ui.RGBA(255, 255, 255, 0.24)
						if active {
							w = 22
							col = filtered[i].theme.dotColor
						}
						db := ui.ButtonBase(c).Size(w, 7).Radius(4).Label(filtered[i].artistName).
							Transition(ui.ElementTransition{
								Width:     true,
								Colors:    true,
								Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.10}},
							})
						if !active && db.Hovered() {
							col = ui.RGBA(255, 255, 255, 0.46)
						}
						if db.Background(col).Clicked() {
							a.setCarouselIndex(i, n)
						}
					}
				})
			}

			// Compact upcoming shows strip beneath the carousel (no middle dots).
			a.stageUpcomingStrip(c, allArtists)

			if len(others) > 0 {
				ui.Column(c).FillWidth().Gap(8).Margin(8, 0, 0).Children(func() {
					ui.Text(c, locales.SourcesOther()).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.StageMuted)
					a.stageFlatRows(c, others, allArtists)
				})
			}
		})
		if showRoster {
			a.stageRoster(c, filtered, filtered[center].key, true)
		}
	})
}

type carouselPose struct {
	box                           ui.Rect
	distance, dx, scale, rotation float32
	dim, edgeAlpha, ctaAlpha      float32
	labelDelay                    time.Duration
}

func (a *App) stageCarouselCard(c *ui.Context, sa stageArtist, idx, n int, pose carouselPose, anyDragActive *bool) {
	t := sa.theme
	cw := pose.box.W
	edgeAlpha, ctaAlpha := pose.edgeAlpha, pose.ctaAlpha
	isCenter := pose.distance < .45
	centerW := max(0, 1-pose.distance)
	labelsReady := a.stageReady(c, pose.labelDelay)
	var bv *stageBrandVisual
	if labelsReady {
		bv = a.brandVisual(sa.artistID)
	}
	// Keep the artwork on a fixed pixel grid throughout the spring.
	// Translation is part of the pose, never the texture being cached.
	b := ui.ButtonBase(c.Key("car-artist:"+sa.key)).Absolute().Left(pose.box.X).Top(pose.box.Y).Size(cw, pose.box.H).
		Column().Padding(18, 20, 20, 20).Radius(20).
		AlignItems(ui.Stretch).Justify(ui.Start).Label(sa.artistName)
	if a.srcWall != nil && idx == a.srcCarouselIdx {
		b.Bind(&a.srcWall.target)
	}

	hov := b.Hovered()
	hovT := b.AnimateTo("car-hov", b2f(hov), ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	liftY := -carouselHoverLift * centerW * hovT
	scHover := pose.scale * (1 + 0.016*hovT)
	tf := ui.Perspective(1100).Then(ui.Translation(0, liftY)).Then(ui.RotationY(pose.rotation)).Then(ui.Scaling(scHover, scHover))
	b.Transform(tf.Then(ui.Translation(pose.dx, 0)))
	dragSwallowed := n > 1 && a.processCarouselDrag(b, cw, anyDragActive)
	if a.stageReady(c, pose.labelDelay+24*time.Millisecond) {
		bmp := a.cardBitmap(sa.artistID, bv)
		if bmp == nil {
			bmp = a.firstSleeve(sa.artistID).bmp
		}
		art := ui.Local(b, "artwork", func() carouselArtwork { return carouselArtwork{} })
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			// Dim the artwork with a tint in the same sampling pass. The live
			// label and button layers keep their own opacity and hit targets.
			tex := art.texture(p, r, t, bmp)
			shade := pose.dim * (1 - .28*hovT)
			tint := ui.RGB(255, 255, 255).Mix(ui.RGB(8, 8, 10), shade).Alpha(edgeAlpha)
			p.ImageRegion(tex, ui.Rect{}, ui.Rect{X: r.X - 4, Y: r.Y - 4, W: r.W + 8, H: r.H + 8}, ui.ImageOptions{Tint: tint})
		})
	}
	if b.Children(func() {
		if labelsReady {
			// Top row: monospace index + real official site icon + status dot/tag.
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Cache().Opacity(edgeAlpha).Children(func() {
				ui.Text(c, fmt.Sprintf("%02d", idx+1)).Font(t.monoFont).FontSize(theme.FontMicro).
					FontWeight(theme.WeightMedium).TextColor(ui.RGBA(255, 255, 255, 0.72)).SingleLine()
				drawOfficialIcon(c, bv, 18, 5, sa.artistName)
				ui.Spacer(c)
				if sa.failed > 0 {
					stageTag(c, locales.SourcesStageFailedShort(sa.failed), theme.StageError, ui.RGBA(220, 38, 38, 0.30))
				} else if sa.check > 0 {
					stageTag(c, locales.SourcesStageCheckShort(), theme.StageWarn, ui.RGBA(217, 119, 6, 0.30))
				} else {
					stageDot(c, t.dotColor, 7, true)
				}
			})

			ui.Spacer(c)

			// Raise the artist information continuously as the action appears.
			ui.Column(c).FillWidth().Cache().Opacity(edgeAlpha).Transform(ui.Translation(0, -46*ctaAlpha)).Children(func() {
				// Hero identity: prefer real fetched official logo on the dark-masked card!
				if bv != nil && bv.hasLogoFor(true) {
					ui.Box(c).AlignItems(ui.Start).Padding(0, 0, 4).Children(func() {
						drawOfficialLogo(c, bv, true, ui.Hex("#FFFFFF"), cw-48, 38, sa.artistName)
					})
					if bv.logoIsLabel {
						ui.Text(c, sa.artistName).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
							TextColor(ui.RGBA(240, 238, 234, 0.80)).SingleLine()
					}
				} else {
					nameSize := carouselNameSize(sa.artistName)
					// Blur a single copy of the line inside the cached label layer.
					// A per-glyph 12pt shadow otherwise stalls the first frame
					// for each new artist typeface. The live text stays sharp.
					ui.Box(c).FillWidth().Children(func() {
						name := func(ink ui.Color) ui.Element {
							el := ui.Text(c, sa.artistName).Lang("ja").TextColor(ink).SingleLine()
							return applyArtistTextStyle(el, t, nameSize, t.displayWeight, t.displayTrack, false)
						}
						name(ui.RGBA(0, 0, 0, 0.78)).Absolute().Top(2).Left(0).Right(0).
							ZIndex(-1).AccessHidden(true).PassThrough().Blur(6).Cache()
						name(ui.Hex("#FFFFFF"))
					})
				}

				sub := sa.primaryTour
				if sub == "" && len(sa.aliases) > 0 {
					sub = sa.aliases[0]
				}
				if sub != "" {
					ui.Text(c, sub).Lang("ja").FontSize(theme.FontCaption).
						TextColor(ui.RGBA(235, 232, 226, 0.78)).Margin(4, 0, 0).MaxLines(2)
				}

				// Divider + stats.
				var meta string
				switch {
				case sa.upcoming > 0:
					meta = locales.SourcesStageUpcomingShort(sa.upcoming)
				case len(sa.shows) > 0:
					meta = locales.ShowsCount(len(sa.shows))
				default:
					meta = locales.SourcesCount(len(sa.statuses))
				}
				ui.Column(c).FillWidth().Margin(12, 0, 0).Padding(10, 0, 0).Gap(4).
					BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(255, 255, 255, 0.16)).Children(func() {
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, meta).Font(t.monoFont).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
							TextColor(t.dotColor).SingleLine()
						ui.Spacer(c)
						if sa.upcoming > 0 && len(sa.shows) > 0 {
							ui.Text(c, compactDate(sa.shows[0].StartDate)).Font(t.monoFont).FontSize(theme.FontMicro).
								TextColor(ui.RGBA(235, 232, 226, 0.72)).SingleLine()
						}
					})
					if sa.upcoming > 0 && len(sa.shows) > 0 {
						ui.Text(c, stageVenueText(sa.shows[0])).Lang("ja").FontSize(theme.FontMicro).
							TextColor(ui.RGBA(235, 232, 226, 0.68)).SingleLine()
					}
				})
			})
		}
		// White pill CTA fades smoothly with distance from spotlight center.
		if ctaAlpha > 0.02 {
			ctaBg := ui.Hex("#FFFFFF").Mix(ui.Hex("#FFF6E8"), hovT)
			ui.Row(c).Absolute().Bottom(20).Left(20).Height(32).Padding(0, 16).Gap(6).Cache().Opacity(ctaAlpha).
				Radius(theme.RadiusFull).Background(ctaBg).AlignItems(ui.Center).AlignSelf(ui.Start).Children(func() {
				ui.Text(c, locales.SourcesStageOpenArtist()).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
					TextColor(ui.Hex("#18171A")).SingleLine()
				ui.Text(c, "→").FontSize(theme.FontCaption).FontWeight(theme.WeightBold).
					TextColor(t.dotColor.Mix(ui.Hex("#18171A"), 0.25)).
					Transform(ui.Translation(3*hovT, 0)).SingleLine()
			})
		}
	}).Clicked() && !dragSwallowed {
		if isCenter {
			a.openStageArtist(sa.key, srcArtistOverview)
		} else {
			a.setCarouselIndex(idx, n)
		}
	}
}

// A card owns the texture only while it is in the visible stack.
type carouselArtwork struct {
	bmp           *ui.Bitmap
	theme         artistTheme
	cw, ch, scale float32
	canvas        *ui.Canvas
}

func (art *carouselArtwork) texture(p *ui.Painter, r ui.Rect, t artistTheme, bmp *ui.Bitmap) *ui.Bitmap {
	scale := p.Scale()
	if art.canvas != nil && art.cw == r.W && art.ch == r.H && art.scale == scale && art.bmp == bmp && art.theme == t {
		return art.canvas.Bitmap()
	}
	w, h := int(math.Ceil(float64((r.W+8)*scale))), int(math.Ceil(float64((r.H+8)*scale)))
	*art = carouselArtwork{bmp: bmp, theme: t, cw: r.W, ch: r.H, scale: scale, canvas: ui.NewCanvas(w, h)}
	// Canvas.Draw uses physical pixels. Keep the corner clip axis-aligned
	// at native resolution even on fractional-scale displays.
	art.canvas.Draw(p, func(cp *ui.Painter) {
		pad := 4 * scale
		box := ui.Rect{X: pad, Y: pad, W: float32(w) - 2*pad, H: float32(h) - 2*pad}
		drawCarouselArtwork(cp, box, t, bmp, scale)
	})
	return art.canvas.Bitmap()
}

func drawCarouselArtwork(p *ui.Painter, r ui.Rect, t artistTheme, bmp *ui.Bitmap, scale float32) {
	rad := 20 * scale
	p.Shadow(r, rad, 0, 18*scale, 36*scale, -16*scale, ui.RGBA(0, 0, 0, 0.62))
	p.Shadow(r, rad, 0, 10*scale, 30*scale, -10*scale, t.dotColor.Alpha(.28))
	p.Clip(r, rad, func() {
		if bmp != nil {
			p.Image(bmp, r, ui.Cover)
		} else {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 128,
				Stops: []ui.GradientStop{
					{Color: t.cardGradA, At: 0},
					{Color: t.cardGradB, At: 0.65},
					{Color: t.accent2.Mix(ui.Hex("#08080A"), 0.55), At: 1},
				},
			}, 0)
		}
		// Top-right specular light + concentric rings (#harha motif).
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.74, Y: 0.16},
			Radius: r.W * 0.78,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0.22), At: 0},
				{Color: t.dotColor.Alpha(0.24), At: 0.35},
				{Color: ui.Transparent, At: 1},
			},
		}, 0)
		rcx, rcy := r.X+r.W*0.86, r.Y+r.H*0.18
		r1 := r.W * 0.39
		r2 := r.W * 0.23
		p.Stroke(ui.Rect{X: rcx - r1, Y: rcy - r1, W: r1 * 2, H: r1 * 2}, t.dotColor.Alpha(0.38), r1, 1.4*scale)
		p.Stroke(ui.Rect{X: rcx - r2, Y: rcy - r2, W: r2 * 2, H: r2 * 2}, t.dotColor.Alpha(0.28), r2, 1.2*scale)
	})
	// The tilted watermark runs across the middle of the card. A rectangular
	// scissor here avoids rasterizing a transformed full-card corner mask.
	p.Clip(r, 0, func() {
		if t.watermark != "" {
			p.Transform(ui.Rotation(-8), r.X+r.W*0.50, r.Y+r.H*0.45, func() {
				p.RichText(r.X-24*scale, r.Y+r.H*0.24, r.W+120*scale, ui.Span{
					Text:   t.watermark,
					Font:   t.watermarkFont,
					Size:   72 * scale,
					Weight: 800,
					Color:  ui.RGBA(255, 255, 255, 0.085),
				})
			})
		}
	})
	// Cinematic black mask scrim.
	p.FillGradient(r, ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: ui.RGBA(8, 8, 10, 0.16), At: 0},
			{Color: ui.RGBA(8, 8, 10, 0.46), At: 0.48},
			{Color: ui.RGBA(8, 8, 10, 0.92), At: 1},
		},
	}, rad)
}

func (a *App) stageUpcomingStrip(c *ui.Context, artists []stageArtist) {
	// Keep just the first three, in stable date order, without copying the
	// directory or sorting its event payloads on every spring frame.
	var first [3]*stageArtist
	n := 0
	for i := range artists {
		sa := &artists[i]
		if sa.upcoming == 0 || len(sa.shows) == 0 {
			continue
		}
		at := n
		for at > 0 && sa.shows[0].StartDate.Before(first[at-1].shows[0].StartDate) {
			at--
		}
		if at < len(first) {
			copy(first[at+1:], first[at:])
			first[at] = sa
			n = min(n+1, len(first))
		}
	}
	if n == 0 {
		return
	}
	strip := ui.Row(c).Cache().FillWidth().Padding(10, 14).Gap(16).Radius(theme.RadiusMD)
	// Reserve its height immediately so the carousel never shifts at handoff.
	if !a.stageReady(c, 460*time.Millisecond) {
		strip.Invisible()
	}
	strip.
		Background(ui.RGBA(255, 255, 255, 0.035)).AlignItems(ui.Center).Children(func() {
		for _, sa := range first[:n] {
			ev := sa.shows[0]
			c.Key("ticker:" + ev.ID)
			b := ui.ButtonBase(c).Row().Grow(1).Shrink(1).MinWidth(0).Gap(7).AlignItems(ui.Center).
				Justify(ui.Start).Label(sa.artistName + " " + stageVenueText(ev))
			if b.Children(func() {
				stageDot(c, sa.theme.dotColor, 6, true)
				ui.Text(c, compactDate(ev.StartDate)).Font(theme.FontMono).FontSize(theme.FontMicro).
					TextColor(theme.StageMuted).SingleLine().Shrink(0)
				ui.Text(c, sa.artistName).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
					TextColor(theme.StageInk).SingleLine().Shrink(0)
				ui.Text(c, stageVenueText(ev)).Lang("ja").FontSize(theme.FontMicro).
					TextColor(theme.StageMuted).SingleLine().Shrink(1)
			}).Clicked() {
				a.openEvent(ev)
			}
		}
	})
}

// stageArtistGridCard renders a #harha-inspired dark-masked artist namecard
// using the artist's HD photo (or bespoke gradient), tilted ghost watermark,
// official-site vector emblem, and adapted display typography.
func (a *App) stageArtistGridCard(c *ui.Context, sa stageArtist, idx int) {
	t := sa.theme
	bv := a.brandVisual(sa.artistID)
	bmp := a.cardBitmap(sa.artistID, bv)
	b := ui.ButtonBase(c).Column().Grow(1).Shrink(1).MinWidth(0).Height(182).
		Padding(14, 16, 14, 16).Radius(16).AlignItems(ui.Stretch).Justify(ui.Start).
		Clip().Label(sa.artistName)
	hov := b.Hovered()
	if hov {
		a.srcHoverAccent = t.dotColor
	}
	hovT := b.AnimateTo("grid-hov", b2f(hov), ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	b.Transform(ui.Translation(0, -3*hovT).Then(ui.Scaling(1+0.010*hovT, 1+0.010*hovT)))
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		const rad = float32(16)
		p.Shadow(r, rad, 0, 10+4*hovT, 22+6*hovT, -10+2*hovT, ui.RGBA(0, 0, 0, 0.58).Mix(t.dotColor.Alpha(0.32), hovT))
		p.Clip(r, rad, func() {
			// 1. Backdrop artwork: HD portrait or rich bespoke diagonal gradient.
			if bmp != nil {
				p.Image(bmp, r, ui.Cover)
			} else {
				p.FillGradient(r, ui.LinearGradient{
					Angle: 128,
					Stops: []ui.GradientStop{
						{Color: t.cardGradA, At: 0},
						{Color: t.cardGradB, At: 0.65},
						{Color: t.accent2.Mix(ui.Hex("#08080A"), 0.62), At: 1},
					},
				}, 0)
			}
			// 2. #harha top-right specular color glow + two concentric accent rings.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.78, Y: 0.18},
				Radius: r.W * 0.65,
				Stops: []ui.GradientStop{
					{Color: t.dotColor.Alpha(0.32), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			rcx, rcy := r.X+r.W*0.86, r.Y+r.H*0.18
			r1 := r.W * 0.36
			r2 := r.W * 0.22
			p.Stroke(ui.Rect{X: rcx - r1, Y: rcy - r1, W: r1 * 2, H: r1 * 2}, t.dotColor.Alpha(0.28), r1, 1.3)
			p.Stroke(ui.Rect{X: rcx - r2, Y: rcy - r2, W: r2 * 2, H: r2 * 2}, t.dotColor.Alpha(0.22), r2, 1.1)

			// 3. Giant tilted ghost watermark in the artist's display font.
			if t.watermark != "" {
				p.Transform(ui.Rotation(-8), r.X+r.W*0.48, r.Y+r.H*0.48, func() {
					p.RichText(r.X-16, r.Y+r.H*0.20, r.W+80, ui.Span{
						Text:   t.watermark,
						Font:   t.watermarkFont,
						Size:   46,
						Weight: 800,
						Color:  ui.RGBA(255, 255, 255, 0.075),
					})
				})
			}

			// 4. Cinematic black mask scrim keeping every artist name sharp & legible.
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.RGBA(8, 8, 10, 0.22), At: 0},
					{Color: ui.RGBA(8, 8, 10, 0.52), At: 0.45},
					{Color: ui.RGBA(8, 8, 10, 0.90), At: 1},
				},
			}, 0)

			// 5. #harha depth dim veil lifted smoothly on hover.
			if veil := 0.18 * (1 - hovT); veil > 0.005 {
				p.Fill(r, ui.RGBA(8, 8, 10, veil), 0)
			}
		})
		// Outer rim only on hover to keep resting grid cards borderless.
		if hovT > 0.01 {
			p.Stroke(r, t.dotColor.Alpha(0.85*hovT), rad, 1.5)
		}
	})
	if b.Children(func() {
		// Top bar: index number + real official site icon on left, status dot/tag on right.
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("%02d", idx+1)).Font(t.monoFont).FontSize(theme.FontMicro).
				FontWeight(theme.WeightMedium).TextColor(ui.RGBA(255, 255, 255, 0.58)).SingleLine()
			drawOfficialIcon(c, bv, 18, 5, sa.artistName)
			ui.Spacer(c)
			dotCol := t.dotColor
			if sa.failed > 0 {
				stageTag(c, locales.SourcesStageFailedShort(sa.failed), theme.StageError, ui.RGBA(220, 38, 38, 0.28))
			} else if sa.check > 0 {
				stageTag(c, locales.SourcesStageCheckShort(), theme.StageWarn, ui.RGBA(217, 119, 6, 0.28))
			} else {
				stageDot(c, dotCol, 7, true)
			}
		})

		ui.Spacer(c)

		// Lower dark-masked hero identity: artist-adapted font + tour subtitle.
		nameSize := float32(22)
		if utf8.RuneCountInString(sa.artistName) > 11 {
			nameSize = 19
		}
		nameEl := ui.Text(c, sa.artistName).Lang("ja").TextColor(ui.Hex("#FAF8F5")).
			TextShadow(0, 1, 8, ui.RGBA(0, 0, 0, 0.72)).SingleLine()
		applyArtistTextStyle(nameEl, t, nameSize, t.displayWeight, t.displayTrack, false)

		sub := sa.primaryTour
		if sub == "" && len(sa.aliases) > 0 {
			sub = sa.aliases[0]
		}
		if sub != "" {
			ui.Text(c, sub).Lang("ja").FontSize(theme.FontMicro).
				TextColor(ui.RGBA(235, 232, 226, 0.74)).Margin(2, 0, 0).SingleLine()
		}

		// Footer row: show count in artist accent on left, next date + arrow on right.
		var meta string
		switch {
		case sa.upcoming > 0:
			meta = locales.SourcesStageUpcomingShort(sa.upcoming)
		case len(sa.shows) > 0:
			meta = locales.ShowsCount(len(sa.shows))
		default:
			meta = locales.SourcesCount(len(sa.statuses))
		}
		ui.Row(c).FillWidth().Margin(8, 0, 0).Padding(8, 0, 0).Gap(8).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(255, 255, 255, 0.14)).Children(func() {
			ui.Text(c, meta).Font(t.monoFont).FontSize(theme.FontMicro).FontWeight(theme.WeightSemi).
				TextColor(t.dotColor).SingleLine()
			ui.Spacer(c)
			if sa.upcoming > 0 && len(sa.shows) > 0 {
				ui.Text(c, compactDate(sa.shows[0].StartDate)).Font(t.monoFont).FontSize(theme.FontMicro).
					TextColor(ui.RGBA(235, 232, 226, 0.65)).SingleLine()
			}
			arrowCol := ui.RGBA(255, 255, 255, 0.45).Mix(t.dotColor, hovT)
			ui.Text(c, "→").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(arrowCol).
				Transform(ui.Translation(3*hovT, 0)).SingleLine()
		})
	}).Clicked() {
		a.openStageArtist(sa.key, srcArtistOverview)
	}
}

func (a *App) stageRoster(c *ui.Context, upcoming []stageArtist, activeKey string, carouselMode bool) {
	rosterBox := ui.Column(c).Width(264).Shrink(0).Padding(14).Gap(10).Radius(theme.RadiusMD)
	if carouselMode {
		rosterBox.Cache()
	}
	rosterBox.
		Background(ui.RGBA(255, 255, 255, 0.035)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			title := locales.SourcesStageRosterTitle()
			if carouselMode {
				title = locales.SourcesStageArtistsTab()
			}
			ui.Text(c, title).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.StageMuted)
			ui.Spacer(c)
			ui.Text(c, fmt.Sprint(len(upcoming))).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.StageSubtle)
		})
		list := func() {
			for i, sa := range upcoming {
				// Shape just a few artist-specific typefaces at a time.
				if carouselMode && !a.stageReady(c, time.Duration(480+min(i/2, 10)*32)*time.Millisecond) {
					break
				}
				c.Key("roster:" + sa.key)
				active := activeKey == sa.key || (activeKey == "" && a.srcArtistKey == sa.key)
				b := ui.ButtonBase(c).Row().FillWidth().Padding(6, 6).Gap(10).Radius(theme.RadiusSM).
					AlignItems(ui.Center).Label(sa.artistName)
				targetBG := ui.Transparent
				if active {
					targetBG = sa.theme.dotColor.Alpha(0.16)
					if carouselMode {
						// Wait for the selected row's batch, then leave further
						// scrolling to the user for the rest of this visit.
						revealed := ui.Local(rosterBox, "entry-revealed", func() bool { return false })
						if !*revealed && sa.key == a.srcEntranceKey {
							b.ScrollIntoView()
						}
						*revealed = true
					}
				} else if b.Hovered() {
					targetBG = theme.StagePanelHover
					a.srcHoverAccent = sa.theme.dotColor
				}
				b.Background(b.AnimateColor("row-bg", targetBG, ui.Animation{Duration: 200 * time.Millisecond, NonMotion: true}))
				if b.Children(func() {
					a.avatarView(c, sa.artistID, sa.artistName, 28)
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
						nameEl := ui.Text(c, sa.artistName).Lang("ja").TextColor(theme.StageInk).SingleLine()
						applyArtistTextStyle(nameEl, sa.theme, theme.FontCaption, sa.theme.displayWeight, sa.theme.displayTrack*0.4, false)
						if sa.primaryTour != "" {
							ui.Text(c, sa.primaryTour).Lang("ja").FontSize(theme.FontMicro).TextColor(theme.StageMuted).SingleLine()
						}
					})
					if sa.upcoming > 0 {
						ui.Text(c, fmt.Sprint(sa.upcoming)).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(sa.accent).Shrink(0)
					}
				}).Clicked() {
					if carouselMode && !active {
						a.setCarouselIndex(i, len(upcoming))
					} else {
						a.openStageArtist(sa.key, srcArtistOverview)
					}
				}
			}
		}
		if carouselMode {
			roster := ui.Scroll(c.Key("roster-scroll")).MaxHeight(476).FillWidth()
			// Reserve the final height as soon as the list will fill the viewport.
			if len(upcoming) >= 12 {
				roster.Height(476)
			}
			roster.Children(func() {
				ui.Column(c).FillWidth().Gap(3).Children(list)
			})
		} else {
			list()
		}
	})
}

// stageSourceShortName strips a redundant leading artist name or alias when
// displayed inside that artist's own group or detail page.
func stageSourceShortName(fullName, artistName string, aliases []string) string {
	full := strings.TrimSpace(fullName)
	if full == "" {
		return fullName
	}
	candidates := make([]string, 0, 1+len(aliases))
	if strings.TrimSpace(artistName) != "" {
		candidates = append(candidates, strings.TrimSpace(artistName))
	}
	for _, al := range aliases {
		if t := strings.TrimSpace(al); t != "" {
			candidates = append(candidates, t)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return len(candidates[i]) > len(candidates[j])
	})
	lowFull := strings.ToLower(full)
	for _, cand := range candidates {
		lowCand := strings.ToLower(cand)
		if strings.HasPrefix(lowFull, lowCand) {
			rest := strings.TrimLeft(full[len(cand):], " \t　:：-—·/")
			if rest != "" {
				return rest
			}
		}
	}
	return full
}

func sourceHost(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// stageSourceOriginIcon draws the most specific icon for a source:
// Demo flask, bright service brand mark (Sony/Spotify/Apple/QQ), RSS icon,
// Universal Music badge, host-matched official site icon, or artist official icon.
func (a *App) stageSourceOriginIcon(c *ui.Context, src domain.SourceConfig, artistID, artistName string, size float32, onDark bool) {
	badgeBG := ui.RGBA(0, 0, 0, 0.05)
	fg := theme.InkCharcoal
	if onDark {
		badgeBG = ui.RGBA(255, 255, 255, 0.08)
		fg = ui.RGBA(244, 243, 239, 0.94)
	}
	if src.Kind == domain.SourceDemo {
		bg, ic := ui.RGBA(120, 130, 150, 0.14), ui.Hex("#5E6678")
		if onDark {
			bg, ic = ui.RGBA(169, 177, 194, 0.14), ui.Hex("#C6CEDD")
		}
		ui.Box(c).Size(size, size).Radius(6).Background(bg).Center().Shrink(0).Tooltip(kindLabel(src.Kind)).Children(func() {
			icons.Draw(c, icons.StageDemo, size*0.64, ic)
		})
		return
	}
	if _, ok := brands.For(src.URL); ok {
		ui.Box(c).Size(size, size).Radius(5).Background(badgeBG).Center().Shrink(0).Children(func() {
			brandMarkTinted(c, src.URL, size*0.80, fg)
		})
		return
	}
	if src.Kind == domain.SourceRSS {
		bg, ic := ui.RGBA(217, 119, 6, 0.14), ui.Hex("#B45309")
		if onDark {
			bg, ic = ui.RGBA(242, 153, 74, 0.16), ui.Hex("#FFAD66")
		}
		ui.Box(c).Size(size, size).Radius(5).Background(bg).Center().Shrink(0).Tooltip(kindLabel(src.Kind)).Children(func() {
			icons.Draw(c, icons.StageRSS, size*0.64, ic)
		})
		return
	}
	if h := sourceHost(src.URL); strings.Contains(h, "universal-music.co.jp") {
		bg, ic := ui.RGBA(37, 99, 235, 0.12), ui.Hex("#1D4ED8")
		if onDark {
			bg, ic = ui.RGBA(74, 160, 255, 0.18), ui.Hex("#7CC0FF")
		}
		ui.Box(c).Size(size, size).Radius(5).Background(bg).Center().Shrink(0).Tooltip("Universal Music").Children(func() { // i18n:ignore brand name
			ui.Text(c, "U").FontSize(max(10, size*0.50)).FontWeight(theme.WeightBold).TextColor(ic).SingleLine() // i18n:ignore brand mark
		})
		return
	}
	if av, ok := a.opt.Avatars.Get(artistID); ok && av.Source == avatar.SourceConfig && av.Image != nil {
		if ar, ok := a.snap.Artist(artistID); ok {
			if host := sourceHost(src.URL); host != "" && host == sourceHost(ar.OfficialURL) {
				if bmp := a.bitmap(artistID); bmp != nil {
					ui.Box(c).Size(size, size).Radius(6).Clip().Shrink(0).Tooltip(artistName).Children(func() {
						ui.Image(c, bmp).Fit(ui.Cover).Size(size, size)
					})
					return
				}
			}
		}
	}
	bv := a.brandVisualByHost(src.URL)
	if bv == nil || bv.iconBmp == nil {
		bv = a.brandVisual(artistID)
	}
	if drawOfficialIcon(c, bv, size, 6, artistName) {
		return
	}
	ui.Box(c).Size(size, size).Radius(5).Background(badgeBG).Center().Shrink(0).Children(func() {
		sourceMarkTinted(c, src, size*0.72, fg)
	})
}

func stageSourceOriginTag(c *ui.Context, src domain.SourceConfig, onDark bool) {
	var text string
	var fg, bg ui.Color
	switch {
	case src.Kind == domain.SourceDemo:
		return
	case src.Kind == domain.SourceRSS:
		text = "RSS" // i18n:ignore protocol name
		fg, bg = ui.Hex("#B45309"), ui.RGBA(217, 119, 6, 0.14)
		if onDark {
			fg, bg = ui.Hex("#FFAD66"), ui.RGBA(242, 153, 74, 0.15)
		}
	case strings.Contains(sourceHost(src.URL), "sonymusic.co.jp"):
		text = "Sony API" // i18n:ignore brand name
		fg, bg = theme.InkCharcoal, ui.RGBA(0, 0, 0, 0.06)
		if onDark {
			fg, bg = ui.Hex("#E6E8F0"), ui.RGBA(255, 255, 255, 0.11)
		}
	case strings.Contains(sourceHost(src.URL), "universal-music.co.jp"):
		text = "Universal" // i18n:ignore brand name
		fg, bg = ui.Hex("#1D4ED8"), ui.RGBA(37, 99, 235, 0.12)
		if onDark {
			fg, bg = ui.Hex("#7CC0FF"), ui.RGBA(74, 160, 255, 0.16)
		}
	default:
		return
	}
	ui.Box(c).Height(16).Padding(0, 6).Radius(4).Background(bg).Center().Shrink(0).Children(func() {
		ui.Text(c, text).FontSize(10).FontWeight(theme.WeightSemi).TextColor(fg).SingleLine()
	})
}

func (a *App) stageFlatSourcesView(c *ui.Context, artists []stageArtist, sts []crawler.SourceStatus, onlyIssues bool) {
	q := strings.ToLower(strings.TrimSpace(a.srcQuery))
	matchesWith := func(st crawler.SourceStatus, extra string) bool {
		if onlyIssues && !(st.Config.Enabled && (st.State == domain.SyncFailed || len(st.Warnings) > 0)) {
			return false
		}
		if q != "" {
			hay := strings.ToLower(st.Config.DisplayName(lang()) + " " + st.Config.Name + " " + st.Config.Artist + " " + st.Config.URL + " " + st.Config.ID + " " + kindLabel(st.Config.Kind) + " " + extra)
			if !strings.Contains(hay, q) {
				return false
			}
		}
		return true
	}
	type sourceGroupCard struct {
		artist stageArtist
		rows   []crawler.SourceStatus
	}
	inArtist := map[string]bool{}
	var groups []sourceGroupCard
	for _, sa := range artists {
		extra := sa.artistName + " " + strings.Join(sa.aliases, " ")
		var rows []crawler.SourceStatus
		for _, st := range sa.statuses {
			inArtist[st.Config.ID] = true
			if matchesWith(st, extra) {
				rows = append(rows, st)
			}
		}
		if len(rows) > 0 {
			groups = append(groups, sourceGroupCard{artist: sa, rows: rows})
		}
	}
	var otherRows []crawler.SourceStatus
	for _, st := range sts {
		if !inArtist[st.Config.ID] && matchesWith(st, "") {
			otherRows = append(otherRows, st)
		}
	}
	if len(groups) == 0 && len(otherRows) == 0 {
		if onlyIssues && q == "" {
			stageCenteredEmpty(c, 0, icons.Checked, ui.Hex("#30D158"),
				ui.RGBA(48, 209, 88, 0.12), ui.RGBA(48, 209, 88, 0.28), locales.SourcesStageNoIssues())
			return
		}
		minH := float32(0)
		if !onlyIssues {
			minH = max(0, a.sheetHeight(c)-50)
		}
		stageCenteredEmpty(c, minH, icons.Search, theme.StageMuted,
			ui.RGBA(255, 255, 255, 0.055), ui.RGBA(255, 255, 255, 0.12), locales.SourcesStageNoMatches())
		return
	}
	wrap := ui.Column(c).FillWidth().Gap(12)
	if onlyIssues {
		wrap.MaxWidth(960).AlignSelf(ui.Center)
	}
	wrap.Children(func() {
		for _, g := range groups {
			sa := g.artist
			c.Key("src-grp:" + sa.key)
			collapsed := a.srcGroupCollapsed[sa.key]
			enabledN := 0
			var enabledIDs []string
			groupRunning := false
			for _, st := range g.rows {
				if st.Config.Enabled {
					enabledN++
					enabledIDs = append(enabledIDs, st.Config.ID)
				}
				if st.State == domain.SyncRunning {
					groupRunning = true
				}
			}
			ui.Column(c).FillWidth().Radius(14).Background(ui.RGBA(255, 255, 255, 0.032)).Clip().Children(func() {
				hdr := ui.Row(c.Key("grp-head:"+sa.key)).FillWidth().Padding(10, 14).Gap(10).AlignItems(ui.Center)
				hdrTarget := ui.Transparent
				if hdr.Hovered() {
					hdrTarget = ui.RGBA(255, 255, 255, 0.04)
				}
				hdr.Background(hdr.AnimateColor("bg", hdrTarget, ui.Animation{Duration: 140 * time.Millisecond, NonMotion: true}))
				hdr.Children(func() {
					toggle := ui.ButtonBase(c.Key("grp-toggle:" + sa.key)).Row().Grow(1).Shrink(1).MinWidth(0).
						Gap(10).AlignItems(ui.Center).Justify(ui.Start).Label(sa.artistName)
					openProg := toggle.AnimateTo("fold", b2f(!collapsed), ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
					if toggle.Children(func() {
						// Group heading uses the artist's portrait avatar directly.
						a.avatarView(c, sa.artistID, sa.artistName, 26)
						ui.Text(c, sa.artistName).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightSemi).
							TextColor(theme.StageInk).SingleLine()
						ui.Box(c).Height(19).Padding(0, 7).Radius(theme.RadiusFull).
							Background(ui.RGBA(255, 255, 255, 0.06)).Center().Shrink(0).Children(func() {
							ui.Text(c, fmt.Sprintf("%d / %d", enabledN, len(g.rows))).Font(theme.FontMono).
								FontSize(theme.FontMicro).TextColor(theme.StageMuted).SingleLine()
						})
						if collapsed {
							ui.Row(c).Gap(5).Margin(0, 0, 0, 4).AlignItems(ui.Center).Shrink(0).Children(func() {
								for _, st := range g.rows {
									a.stageSourceOriginIcon(c, st.Config, sa.artistID, sa.artistName, 18, true)
								}
							})
						}
					}).Clicked() {
						a.srcGroupCollapsed[sa.key] = !collapsed
					}
					if stageIconBtnRotating(c.Key("grp-sync:"+sa.key), icons.StageSync, locales.SourcesSync(sa.artistName), theme.StageMuted, theme.StageInk, groupRunning, len(enabledIDs) == 0 || groupRunning).Clicked() {
						a.Refresh(enabledIDs...)
					}
					chev := ui.ButtonBase(c.Key("grp-chev:"+sa.key)).Size(24, 24).Radius(theme.RadiusFull).Center().Label(sa.artistName)
					if chev.Children(func() {
						icons.Draw(c, icons.Fold, theme.IconXS, theme.StageMuted).Rotate(90 * openProg)
					}).Clicked() {
						a.srcGroupCollapsed[sa.key] = !collapsed
					}
				})
				if !collapsed {
					ui.Column(c.Key("grp-rows:"+sa.key)).FillWidth().
						BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(255, 255, 255, 0.055)).
						Transition(ui.ElementTransition{
							Duration:     200 * time.Millisecond,
							Ease:         ui.EaseOut,
							ExitDuration: 140 * time.Millisecond,
							Enter:        &ui.Motion{Collapse: true, Opacity: 0},
							Exit:         &ui.Motion{Collapse: true, Opacity: 0},
						}).Children(func() {
						for i, st := range g.rows {
							a.stageSourceRow(c, st, sa.key, sa.artistID, sa.artistName, sa.aliases, i > 0)
						}
					})
				}
			})
		}
		if len(otherRows) > 0 {
			// Demo and ungrouped sources always stay pinned at the very bottom.
			ui.Column(c.Key("src-grp:demo-bottom")).FillWidth().Margin(6, 0, 0).Radius(14).
				Background(ui.RGBA(255, 255, 255, 0.022)).
				Border(1, ui.RGBA(255, 255, 255, 0.08)).Clip().Children(func() {
				ui.Row(c).FillWidth().Padding(10, 14).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(24, 24).Radius(6).Background(ui.RGBA(169, 177, 194, 0.14)).Center().Shrink(0).Children(func() {
						icons.Draw(c, icons.StageDemo, 14, ui.Hex("#C6CEDD"))
					})
					ui.Text(c, locales.SourcesOther()).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).
						TextColor(theme.StageMuted).SingleLine()
					ui.Box(c).Height(19).Padding(0, 7).Radius(theme.RadiusFull).
						Background(ui.RGBA(255, 255, 255, 0.05)).Center().Shrink(0).Children(func() {
						ui.Text(c, fmt.Sprint(len(otherRows))).Font(theme.FontMono).
							FontSize(theme.FontMicro).TextColor(theme.StageSubtle).SingleLine()
					})
				})
				ui.Column(c).FillWidth().BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(255, 255, 255, 0.055)).Children(func() {
					for i, st := range otherRows {
						a.stageSourceRow(c, st, "", "", "", nil, i > 0)
					}
				})
			})
		}
	})
}

func (a *App) stageSourceRow(c *ui.Context, st crawler.SourceStatus, artistKey, artistID, artistName string, aliases []string, divider bool) {
	src := st.Config
	name := src.DisplayName(lang())
	displayTitle := name
	if artistName != "" {
		displayTitle = stageSourceShortName(name, artistName, aliases)
	}
	c.Key("flat:" + src.ID)
	row := ui.Column(c).FillWidth()
	if divider {
		row.BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(255, 255, 255, 0.045))
	}
	row.Children(func() {
		b := ui.Row(c).FillWidth().Padding(10, 14).Gap(10).AlignItems(ui.Center)
		targetBG := ui.Transparent
		if b.Hovered() {
			targetBG = theme.StagePanelHover
		}
		b.Background(b.AnimateColor("row-bg", targetBG, ui.Animation{Duration: 140 * time.Millisecond, NonMotion: true}))
		b.Children(func() {
			info := ui.ButtonBase(c.Key("flat-open:" + src.ID)).Row().Grow(1).Shrink(1).MinWidth(0).
				Gap(10).AlignItems(ui.Center).Justify(ui.Start).Label(name)
			if info.Children(func() {
				stageDot(c, stageStatusColor(st), 7, src.Enabled)
				a.stageSourceOriginIcon(c, src, artistID, artistName, 22, true)
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).MinWidth(0).Children(func() {
						ui.Text(c, displayTitle).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).
							TextColor(theme.StageInk).SingleLine().Shrink(1)
						stageSourceOriginTag(c, src, true)
					})
					a.stageFlatSubtitleRow(c, st)
				})
			}).Clicked() {
				if artistKey != "" {
					a.openStageArtist(artistKey, srcArtistSources)
				} else {
					open := a.srcRulesOpen[src.ID]
					if open == nil {
						open = new(bool)
						a.srcRulesOpen[src.ID] = open
					}
					*open = !*open
				}
			}
			running := st.State == domain.SyncRunning
			if src.Enabled && (st.State == domain.SyncFailed || len(st.Warnings) > 0) && !running {
				fg := theme.StageWarn
				if st.State == domain.SyncFailed {
					fg = theme.StageError
				}
				if stageMiniRetry(c.Key("flat-retry:"+src.ID), locales.SourcesStageRetry(), fg).Clicked() {
					a.Refresh(src.ID)
				}
			}
			if stageIconBtnRotating(c.Key("flat-sync:"+src.ID), icons.StageSync, locales.SourcesSync(name), theme.StageMuted, theme.StageInk, running, !src.Enabled || running).Clicked() {
				a.Refresh(src.ID)
			}
			if src.URL != "" && stageIconBtn(c.Key("flat-url:"+src.ID), icons.StageOpen, locales.InspectorOpenSource(), theme.StageMuted, theme.StageInk, false, false).
				Tooltip(src.URL).Clicked() {
				c.OpenURL(src.URL)
			}
			if src.Kind != domain.SourceDemo {
				del := a.deleteOpen[src.ID]
				if del == nil {
					del = new(bool)
					a.deleteOpen[src.ID] = del
				}
				if stageIconBtn(c.Key("flat-del:"+src.ID), icons.StageDelete, locales.SourcesDelete(name), theme.StageMuted, theme.StageError, false, running).Clicked() {
					*del = true
				}
				if a.confirmRemoval(c, del, name) {
					a.removeSource(c, src)
				}
			}
			a.stageThemedSwitch(c, src.ID, locales.SourcesEnable(name), src.Enabled, stageIndexTheme())
		})
		if artistKey == "" {
			if open := a.srcRulesOpen[src.ID]; open != nil && *open {
				ui.Column(c.Key("flat-rules-body:"+src.ID)).FillWidth().Padding(0, 14, 12).
					Transition(collapseTransition()).Children(func() {
					a.stageRulesDisclosure(c, src, stageIndexTheme())
				})
			}
		}
	})
}

func (a *App) stageFlatRows(c *ui.Context, rows []crawler.SourceStatus, artists []stageArtist) {
	artistBySource := map[string]stageArtist{}
	for _, sa := range artists {
		for _, st := range sa.statuses {
			artistBySource[st.Config.ID] = sa
		}
	}
	ui.Column(c).FillWidth().Radius(theme.RadiusMD).Background(ui.RGBA(255, 255, 255, 0.032)).Clip().Children(func() {
		for i, st := range rows {
			sa, ok := artistBySource[st.Config.ID]
			if ok {
				a.stageSourceRow(c, st, sa.key, sa.artistID, sa.artistName, sa.aliases, i > 0)
			} else {
				a.stageSourceRow(c, st, "", "", "", nil, i > 0)
			}
		}
	})
}

func (a *App) stageFlatSubtitleRow(c *ui.Context, st crawler.SourceStatus) {
	if st.State == domain.SyncFailed && st.LastRun.Err != "" {
		ui.Text(c, st.LastRun.Err).FontSize(theme.FontMicro).TextColor(theme.StageError).SingleLine()
		return
	}
	if len(st.Warnings) > 0 {
		ui.Text(c, st.Warnings[0]).FontSize(theme.FontMicro).TextColor(theme.StageWarn).SingleLine()
		return
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, kindLabel(st.Config.Kind)).FontSize(theme.FontMicro).TextColor(theme.StageMuted).SingleLine()
		if anns := a.snap.PerSource[st.Config.ID]; anns > 0 {
			ui.Text(c, locales.SourcesStageAnnsShort(anns)).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.StageMuted).SingleLine()
		}
		ui.Text(c, everyLabel(st.Config)).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.StageMuted).SingleLine()
	})
}

func (a *App) stageLogsView(c *ui.Context) {
	log := a.opt.Scheduler.Log()
	if len(log) == 0 {
		stageCenteredEmpty(c, 0, icons.ExpandLog, theme.StageMuted,
			ui.RGBA(255, 255, 255, 0.055), ui.RGBA(255, 255, 255, 0.12), locales.SourcesLogEmpty())
		return
	}
	ui.Column(c).FillWidth().MaxWidth(960).AlignSelf(ui.Center).Radius(theme.RadiusMD).Background(theme.StagePanel).
		Border(1, theme.StageLine).Padding(4, 14).Children(func() {
		for i, r := range log {
			if i == 50 {
				break
			}
			c.Key("log:" + fmt.Sprint(i))
			row := ui.Row(c).FillWidth().Gap(12).Padding(8, 0).AlignItems(ui.Center)
			if i > 0 {
				row.BorderWidth(1, 0, 0, 0).BorderColor(theme.StageLine)
			}
			row.Children(func() {
				ui.Text(c, stamp(r.FinishedAt)).Font(theme.FontMono).FontSize(theme.FontMicro).
					TextColor(theme.StageSubtle).Width(122).Shrink(0).SingleLine()
				ui.Text(c, a.sourceName(r.SourceID)).FontSize(theme.FontCaption).
					TextColor(theme.StageInk).Width(190).Shrink(0).SingleLine()
				switch r.State {
				case domain.SyncFailed:
					ui.Text(c, locales.SourcesLogFailed(r.Err)).Font(theme.FontMono).FontSize(theme.FontMicro).
						TextColor(theme.StageError).Grow(1).Shrink(1).SingleLine()
				default:
					s := locales.SourcesLogOk(r.Fetched, r.New, r.Updated, fmt.Sprintf("%.1f", r.FinishedAt.Sub(r.StartedAt).Seconds()))
					if r.NotModified {
						s = locales.SourcesLogUnchanged()
					}
					ui.Text(c, s).Font(theme.FontMono).FontSize(theme.FontMicro).
						TextColor(theme.StageMuted).Grow(1).Shrink(1).SingleLine()
				}
			})
		}
	})
}
