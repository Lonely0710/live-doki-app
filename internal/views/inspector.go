package views

import (
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// inspectorPanel is the right floating drawer: the selected entry, or the
// summary view of the active page (Calendar day or Map region/prefecture).
func (a *App) inspectorPanel(c *ui.Context) {
	e, ok := a.snap.Entry(a.entryID)
	stageKey := "day:" + a.selected.String()
	if ok {
		stageKey = "entry:" + e.ID
	} else if a.section == SectionMap {
		stageKey = "map:" + a.mapPref
	}
	ui.Box(c.Key("insp-stage")).Grow(1).Shrink(1).MinHeight(0).Clip().Children(func() {
		stage := ui.Column(c.Key(stageKey)).Absolute().Top(0).Left(0).Right(0).Bottom(0)
		if a.inspDir != 0 {
			stage.Transition(enterSlideTransition(a.inspDir, 14))
		}
		stage.Children(func() {
			if !ok {
				if a.section == SectionMap {
					a.mapInspector(c)
				} else {
					a.dayInspector(c)
				}
				return
			}
			back := locales.InspectorBackDay()
			if a.section == SectionMap {
				back = locales.InspectorBackRegion()
			}
			ui.Row(c).Padding(12, 12, 2).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				if capsuleIcon(c, icons.Previous, back, false).Clicked() {
					a.inspDir = -1
					a.entryID = ""
				}
				ui.Spacer(c)
				if iconButton(c, icons.Clear, locales.CommonClose(), false, false).Clicked() {
					a.inspector = false
				}
			})
			scrollFadeContainer(c, a.usesGlassVisual(), func() {
				ui.Scroll(c.Key("insp-entry-scroll:" + e.ID)).Fill().Children(func() {
					ui.Column(c).Padding(6, 18, 18).Gap(12).Children(func() {
						if e.EventID != "" {
							a.eventInspector(c, e)
						} else {
							a.roundInspector(c, e)
						}
					})
				})
			})
		})
	})
}

func (a *App) inspectorSummaryHeader(c *ui.Context, backLabel string, onBack func(), title string, subtitle func()) {
	leftPad := float32(18)
	if onBack != nil {
		leftPad = 12
	}
	ui.Row(c).Padding(16, 12, 8, leftPad).Gap(8).AlignItems(ui.Start).Shrink(0).Children(func() {
		if onBack != nil {
			if capsuleIcon(c, icons.Previous, backLabel, false).Clicked() {
				onBack()
			}
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, title).FontSize(theme.FontTitleLg).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
			if subtitle != nil {
				subtitle()
			}
		})
		if iconButton(c, icons.Clear, locales.CommonClose(), false, false).Clicked() {
			a.inspector = false
		}
	})
}

// dayInspector (04-B + C): header splits weekday/today on the left and live/
// ticket totals on the right (no middots); entries follow chronological order
// with a fixed time gutter and refined artist-tinted Live cards.
func (a *App) dayInspector(c *ui.Context) {
	d := a.selected
	raw, liveN, ticketN := a.rangeEntries(d, d)
	a.inspectorSummaryHeader(c, "", nil, shortDay(d), func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			caption(c, weekdayName(d.Weekday())).SingleLine()
			if d == a.today() {
				ui.Text(c, locales.CommonToday()).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(theme.CoralText).SingleLine()
			}
			ui.Spacer(c)
			if liveN > 0 {
				caption(c, locales.InspectorDayLives(liveN)).SingleLine()
			}
			if ticketN > 0 {
				caption(c, locales.InspectorDayTickets(ticketN)).SingleLine()
			}
		})
	})
	if len(raw) == 0 {
		emptyState(c, sceneDay, locales.InspectorEmptyTitle(), locales.InspectorEmptyBody())
		return
	}
	evs := make([]domain.Entry, len(raw))
	copy(evs, raw)
	sort.SliceStable(evs, func(i, j int) bool {
		ai, aj := evs[i].At, evs[j].At
		switch {
		case ai != nil && aj == nil:
			return true
		case ai == nil && aj != nil:
			return false
		case ai == nil && aj == nil:
			return false
		case ai.Hour != aj.Hour:
			return ai.Hour < aj.Hour
		default:
			return ai.Minute < aj.Minute
		}
	})
	scrollFadeContainer(c, a.usesGlassVisual(), func() {
		ui.Scroll(c.Key("insp-day-scroll:" + d.String())).Fill().Children(func() {
			ui.Column(c).Padding(8, 14, 16).Gap(7).Children(func() {
				for _, e := range evs {
					c.Key(e.ID)
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
						timeTxt := locales.CommonTba()
						timeCol := theme.TextDisabled
						if e.At != nil {
							timeTxt = e.At.String()
							timeCol = theme.TextSecondary
						}
						ui.Text(c, timeTxt).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(timeCol).
							TextAlign(ui.End).Width(44).Shrink(0).Padding(8, 0, 0, 0).SingleLine()
						ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
							if e.Kind == domain.EntryLive {
								a.dayLiveCard(c, e)
							} else {
								a.dayTicketRow(c, e)
							}
						})
					})
				}
			})
		})
	})
}

// dayLiveCard is Option C's refined artist-tinted Live card inside the day timeline.
func (a *App) dayLiveCard(c *ui.Context, e domain.Entry) {
	pal := a.entryPalette(e)
	_, artist := a.entryArtist(e)
	name := artist
	if name == "" {
		name = e.Title
	}
	off := e.Status == domain.StatusPostponed || e.Status == domain.StatusCancelled
	b := ui.ButtonBase(c).FillWidth().Gap(7).Radius(theme.RadiusSM).Padding(7, 8, 7, 3).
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
	if b.Children(func() {
		ui.Box(c).Width(4).Radius(2).Shrink(0).Background(pal.Accent)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				t := ui.Text(c, name).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(pal.Text).SingleLine().Shrink(1)
				if e.Status == domain.StatusCancelled {
					t.Strikethrough()
				}
				if off {
					tag(c, e.Status.Label(lang()), theme.StatusError)
				} else if e.Changed {
					tag(c, locales.CalendarUpdateTag(), theme.StatusInfo)
				}
				if e.NeedsReview {
					tag(c, locales.CalendarNeedsReview(), theme.StatusWarning)
				}
			})
			ui.Text(c, liveVenue(e)).Lang("ja").FontSize(theme.FontMicro).TextColor(info).SingleLine()
		})
		ui.Box(c).Center().Shrink(0).Children(func() {
			icons.Draw(c, icons.Next, theme.IconXS, pal.Text.Alpha(0.55))
		})
	}).Clicked() {
		a.selectEntry(e)
	}
}

func (a *App) dayTicketRow(c *ui.Context, e domain.Entry) {
	pal := a.entryPalette(e)
	b := ui.ButtonBase(c).FillWidth().MinHeight(30).Gap(6).Radius(theme.RadiusSM).Padding(6, 9).
		Justify(ui.Start).AlignItems(ui.Center).Label(chipLabel(e))
	switch {
	case a.entryID == e.ID:
		b.Background(pal.Strong).InsetShadow(0, 0, 0, 1.5, pal.Accent)
	case b.Pressed():
		b.Background(pal.Strong)
	case b.Hovered():
		b.Background(pal.Hover)
	default:
		b.Background(pal.Tint)
	}
	if b.Children(func() {
		dot(c, pal.Accent, 6.5).Shrink(0)
		ui.Text(c, e.Kind.Label(lang())).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(pal.Text).SingleLine().Shrink(0)
		ui.Text(c, e.Title).Lang("ja").FontSize(theme.FontMicro).TextColor(pal.Text).SingleLine().Shrink(1)
		if e.Changed {
			tag(c, locales.CalendarUpdateTag(), theme.StatusInfo)
		}
		if e.NeedsReview {
			tag(c, locales.CalendarNeedsReview(), theme.StatusWarning)
		}
	}).Clicked() {
		a.selectEntry(e)
	}
}

func kindIcon(k domain.EntryKind) icons.Name {
	switch k {
	case domain.EntryLotteryOpen, domain.EntryLotteryClose:
		return ""
	case domain.EntryResult:
		return icons.Result
	case domain.EntrySaleOpen:
		return icons.GeneralSale
	}
	return icons.Live
}

func (a *App) entryHeader(c *ui.Context, e domain.Entry, title, sub string, extraTag func()) {
	col := theme.KindColor(e.Kind, e.Status)
	if e.Kind == domain.EntryLive && e.Status != domain.StatusPostponed && e.Status != domain.StatusCancelled {
		col = a.entryPalette(e).Accent
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Label(locales.InspectorFieldTypeStatus()).Children(func() {
			icon := kindIcon(e.Kind)
			pillTagMD(c, e.Kind.Label(lang()), col, icon, icon == "")
			if extraTag != nil {
				extraTag()
			}
			if e.Status == domain.StatusSoldOut {
				soldOutStamp(c, false, false)
			} else if e.Status != "" && e.Status != domain.StatusAnnounced {
				pillTagMD(c, e.Status.Label(lang()), theme.StatusError, "", false)
			}
			if e.Changed {
				pillTagMD(c, locales.CalendarUpdated(), theme.StatusInfo, "", false)
			}
			if e.NeedsReview {
				pillTagMD(c, locales.CalendarNeedsReview(), theme.StatusWarning, "", false)
			}
		})
		t := ui.Text(c, title).Lang("ja").FontSize(theme.FontTitleMd).FontWeight(theme.WeightSemi).LineHeight(theme.LineTight)
		if e.Status == domain.StatusCancelled {
			t.Strikethrough()
		}
		if sub != "" {
			ui.Text(c, sub).Lang("ja").FontSize(theme.FontBody).TextColor(theme.TextSecondary)
		}
	})
}

// artistPills renders compact clickable full-pill artist chips shared by Live
// and Ticket Round inspectors (01-A & 02-A).
func (a *App) artistPills(c *ui.Context, ids []string) {
	if len(ids) == 0 {
		return
	}
	ui.Row(c).Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
		for _, id := range ids {
			ar, ok := a.snap.Artist(id)
			if !ok {
				continue
			}
			c.Key("artist:" + id)
			pal := theme.Artist(a.artistColor(id, ar.Name))
			b := ui.ButtonBase(c).Padding(4, 9, 4, 4).Gap(6).Radius(theme.RadiusFull).
				Background(pal.Tint).AlignItems(ui.Center).
				Label(locales.InspectorArtistLabel(ar.Name)).Tooltip(locales.InspectorArtistAll())
			switch {
			case b.Pressed():
				b.Background(pal.Strong)
			case b.Hovered():
				b.Background(pal.Hover)
			}
			if b.Children(func() {
				a.avatarView(c, id, ar.Name, 24)
				ui.Text(c, ar.Name).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(pal.Text).SingleLine()
				icons.Draw(c, icons.Next, theme.IconXS, pal.Text.Alpha(0.65))
			}).Clicked() {
				a.section, a.artistID = SectionArtists, id
			}
		}
	})
}

// factLabel renders a vertically centered icon + label row with an optional
// trailing badge (used across eventInspector's fact card and field rows).
func factLabel(c *ui.Context, name icons.Name, col ui.Color, label string, trailing func()) {
	ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
		icons.Draw(c, name, theme.IconSM, col).Shrink(0)
		caption(c, label).SingleLine()
		if trailing != nil {
			trailing()
		}
	})
}

// field is an icon+label row above its value, aligned flush-left.
func field(c *ui.Context, name icons.Name, iconCol ui.Color, label, value string, strong bool) {
	ui.Column(c).Gap(3).MinWidth(0).Children(func() {
		factLabel(c, name, iconCol, label, nil)
		t := ui.Text(c, value).FontSize(theme.FontBody).LineHeight(theme.LineBody)
		if strong {
			t.FontWeight(theme.WeightSemi)
		}
	})
}

// eventInspector (01-A): 18px title, compact artist pills, single white fact
// card (2-col date/time + venue with prefecture tag), hide normal Announced
// badge and hide ticket section completely when unannounced.
func (a *App) eventInspector(c *ui.Context, e domain.Entry) {
	ev, ok := a.snap.Event(e.EventID)
	if !ok {
		return
	}
	artistAccent := a.entryPalette(e).Accent
	a.entryHeader(c, e, ev.Title, "", func() {
		pillTagMD(c, eventTypeLabel(ev.Type), theme.TextSecondary, "", false)
	})
	a.artistPills(c, ev.ArtistIDs)
	softCard(c).FillWidth().Padding(12, 14).Gap(10).Children(func() {
		ui.Grid(c).ColumnTracks(ui.Fr(1.1), ui.Fr(1.0)).Gap(10).Children(func() {
			dateStr := dayAndWeekday(ev.StartDate)
			if ev.StartDate.Year != a.today().Year {
				dateStr = dayTitle(ev.StartDate)
			}
			ui.Column(c).Gap(3).MinWidth(0).Children(func() {
				factLabel(c, icons.Calendar, theme.TextSecondary, locales.InspectorFieldDate(), nil)
				ui.Text(c, dateStr).Font(theme.FontMono).FontSize(theme.FontBody).FontWeight(theme.WeightSemi)
			})
			times := locales.CalendarTimeTba()
			timeKnown := ev.OpenAt != nil || ev.StartAt != nil
			if timeKnown {
				times = locales.InspectorTimes(clockOr(ev.OpenAt), clockOr(ev.StartAt))
			}
			ui.Column(c).Gap(3).MinWidth(0).Children(func() {
				factLabel(c, icons.ShowTime, theme.TextSecondary, locales.InspectorFieldTimes(), nil)
				t := ui.Text(c, times).Font(theme.FontMono).FontSize(theme.FontBody)
				if timeKnown {
					t.FontWeight(theme.WeightSemi)
				} else {
					t.TextColor(theme.TextDisabled)
				}
			})
		})
		ui.Column(c).Gap(3).MinWidth(0).Children(func() {
			factLabel(c, icons.Venue, artistAccent, locales.FieldVenue(), func() {
				if ev.Prefecture != "" {
					pillTagSM(c, prefLabel(ev.Prefecture), theme.TextSecondary)
				}
			})
			if ev.VenueName != "" {
				ui.Text(c, ev.VenueName).Lang("ja").FontSize(theme.FontBody).LineHeight(theme.LineBody)
			} else {
				ui.Text(c, locales.CalendarVenueTba()).FontSize(theme.FontBody).TextColor(theme.TextDisabled)
			}
		})
		if ev.Tour != "" && ev.Tour != ev.Title {
			ui.Column(c).Gap(3).MinWidth(0).Children(func() {
				factLabel(c, icons.Tour, artistAccent, locales.InspectorFieldTour(), nil)
				ui.Text(c, ev.Tour).Lang("ja").FontSize(theme.FontBody).LineHeight(theme.LineBody)
			})
		}
		for _, n := range ev.Notes {
			field(c, icons.Notes, theme.TextSecondary, locales.InspectorFieldNotes(), n, false)
		}
	})
	a.reviewBox(c, ev.ReviewNotes)
	rounds := a.snap.RoundsFor(ev.ID)
	if len(rounds) > 0 || ev.TicketURL != "" {
		section(c, locales.InspectorRounds(len(rounds)), func() {
			for _, r := range rounds {
				c.Key(r.ID)
				a.roundCard(c, r)
			}
			if ev.TicketURL != "" && len(rounds) == 0 {
				a.linkRow(c, locales.InspectorTicketPage(), ev.TicketURL)
			}
		})
	}
	a.provenanceSection(c, ev.Changes, ev.AnnouncementIDs)
}

func clockOr(cl *domain.Clock) string {
	if cl == nil {
		return locales.CommonTba()
	}
	return cl.String()
}

// roundCard summarizes a ticket round inside an event's inspector; a click
// opens the round.
func (a *App) roundCard(c *ui.Context, r domain.PublicTicketRound) {
	now := a.opt.Now()
	ended := a.endedRound(r)
	b := ui.ButtonBase(c).Column().FillWidth().AlignItems(ui.Stretch).Padding(10, 12).Gap(4).Radius(theme.CardRadius).
		Background(theme.CloudWhite).Border(1, theme.PaperRim).Shadow(0, 1, 2, 0, theme.ShadowSubtle).
		Label(locales.InspectorRoundLabel(r.Name))
	switch {
	case b.Pressed():
		b.Background(theme.Pressed)
	case b.Hovered():
		b.Background(theme.Hover)
	}
	if b.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			dot(c, theme.StatusWarning, 6)
			ui.Text(c, r.Name).Lang("ja").FontSize(theme.FontBody).FontWeight(theme.WeightSemi).Shrink(1)
			ui.Spacer(c)
			countLabel(c, lotteryLabel(r))
		})
		ticketTimeline(c, r, "", now)
	}).Clicked() {
		for _, k := range []domain.EntryKind{domain.EntryLotteryClose, domain.EntryLotteryOpen, domain.EntrySaleOpen, domain.EntryResult} {
			if e, ok := a.snap.Entry(string(k) + ":" + r.ID); ok {
				a.selectEntry(e)
				a.cursor = e.Date
				break
			}
		}
	}
	if ended {
		b.Children(func() { endedVeil(c, theme.CardRadius) })
	}
}

func lotteryLabel(r domain.PublicTicketRound) string {
	if r.Lottery {
		return r.Type.Label(lang()) + locales.InspectorLotterySuffix()
	}
	return r.Type.Label(lang()) + locales.InspectorFirstcomeSuffix()
}

// roundInspector (02-A): clickable artist pills, timeline wrapped in a soft
// white card highlighting active/deadline nodes, full-width primary purchase CTA.
func (a *App) roundInspector(c *ui.Context, e domain.Entry) {
	r, ok := a.snap.Round(e.RoundID)
	if !ok {
		return
	}
	now := a.opt.Now()
	title := r.Tour
	if title == "" {
		title = e.Title
	}
	if title == r.Name || title == a.artistNames(r.ArtistIDs) {
		title = ""
	} else if len(r.ArtistIDs) == 1 {
		if ar, ok := a.snap.Artist(r.ArtistIDs[0]); ok && title == ar.Name {
			title = ""
		}
	}
	a.entryHeader(c, e, r.Name, title, func() {
		pillTagMD(c, lotteryLabel(r), theme.TextSecondary, "", false)
	})
	if len(r.ArtistIDs) > 0 {
		a.artistPills(c, r.ArtistIDs)
	} else {
		caption(c, locales.InspectorUnknown())
	}
	softCard(c).FillWidth().Padding(12, 14).Gap(10).Children(func() {
		ticketTimeline(c, r, e.Kind, now)
		if r.PurchaseURL != "" {
			if pillButton(c, locales.InspectorPurchasePage(), btnPrimary, btnMD, icons.PurchaseTicket, false).
				FillWidth().Justify(ui.Center).Tooltip(r.PurchaseURL).Clicked() {
				c.OpenURL(r.PurchaseURL)
			}
		}
	})
	a.reviewBox(c, r.ReviewNotes)
	section(c, locales.InspectorEvents(len(r.EventIDs)), func() {
		if len(r.EventIDs) == 0 {
			caption(c, locales.InspectorNoEvents())
		}
		for _, id := range r.EventIDs {
			ev, ok := a.snap.Event(id)
			if !ok {
				continue
			}
			c.Key(id)
			a.showRow(c, ev, false)
		}
	})
	a.provenanceSection(c, r.Changes, r.AnnouncementIDs)
}

// showRow is a show a ticket round is for: its day, time and venue.
func (a *App) showRow(c *ui.Context, ev domain.PublicEvent, withTitle bool) {
	pal := theme.Artist(theme.KindColor(domain.EntryLive, ev.Status))
	for _, id := range ev.ArtistIDs {
		if ar, ok := a.snap.Artist(id); ok {
			pal = theme.Artist(a.artistColor(id, ar.Name))
			break
		}
	}
	col := pal.Accent
	if ev.Status == domain.StatusPostponed || ev.Status == domain.StatusCancelled {
		col = theme.StatusError
	}
	ended := a.endedEvent(ev)
	when := a.showDateLabel(ev.StartDate, false)
	if ev.StartAt != nil {
		when += " " + ev.StartAt.String()
	} else {
		when += "  " + locales.CalendarTimeTba()
	}
	where := ev.VenueName
	if where == "" {
		where = locales.CalendarVenueTba()
	}
	if ev.Prefecture != "" {
		where = ev.Prefecture + "  " + where
	}
	if withTitle {
		where = ev.Title + "  " + where
	}
	b := ui.ButtonBase(c).FillWidth().Gap(8).Radius(theme.RadiusSM).Padding(6, 8, 6, 0).Justify(ui.Start).
		Label(when + " " + where).Tooltip(when + "\n" + where)
	wide := a.section == SectionArtists && a.sheetWidth(c) > 915
	if !wide {
		b.Background(pal.Tint)
	}
	switch {
	case b.Pressed():
		b.Background(pal.Strong)
	case b.Hovered():
		b.Background(pal.Hover)
	}
	if b.Children(func() {
		if wide {
			ui.Box(c).Width(4).Height(18).Radius(2).Background(col)
			ui.Text(c, when).Font(theme.FontMono).FontSize(theme.FontBody).Width(194).Shrink(0)
			ui.Text(c, where).Lang("ja").FontSize(theme.FontBody).TextColor(theme.TextSecondary).SingleLine().Shrink(1)
		} else {
			ui.Box(c).Width(4).FillHeight().Radius(2).Background(col)
			ui.Column(c).Gap(1).Shrink(1).Children(func() {
				ui.Text(c, when).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).SingleLine()
				caption(c, where).Lang("ja").SingleLine()
			})
		}
		ui.Spacer(c)
		if ev.Status == domain.StatusSoldOut {
			soldOutStamp(c, false, ended)
		} else if ev.Status == domain.StatusPostponed || ev.Status == domain.StatusCancelled {
			tag(c, ev.Status.Label(lang()), theme.StatusError)
		}
	}).Clicked() {
		a.showEntry("live:" + ev.ID)
	}
	if ended {
		b.Children(func() { endedVeil(c, theme.RadiusSM) })
	}
}

// section is a titled group in the inspector.
func section(c *ui.Context, title string, fn func()) {
	ui.Column(c).Gap(8).Padding(4, 0, 0).Children(func() {
		ui.Text(c, title).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary)
		fn()
	})
}

func (a *App) reviewBox(c *ui.Context, notes []string) {
	if len(notes) == 0 {
		return
	}
	ui.Column(c).Gap(4).Padding(10, 12).Radius(theme.Radius).Background(theme.StatusWarning.Alpha(0.12)).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			icons.Draw(c, icons.Review, 14, theme.StatusWarning)
			ui.Text(c, locales.InspectorReviewTitle()).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi)
			ui.Spacer(c)
			caption(c, locales.InspectorReviewHint()).SingleLine()
		})
		for _, n := range notes {
			ui.Text(c, formatBullet(n)).FontSize(theme.FontCaption).LineHeight(theme.LineBody)
		}
	})
}

func (a *App) linkRow(c *ui.Context, label, url string) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		icons.Draw(c, icons.Link, theme.IconMD, theme.CoralText)
		ui.Link(c, label, url).Tooltip(url).Shrink(1)
		ui.Spacer(c)
		copyButton(c, "link:"+url, locales.InspectorCopyLink(label), url, btnSM)
	})
}

// provenanceSection (03-B): collapsed by default; expanded announcements sit
// in soft translucent white cards with aligned trailing-icon action pills and
// dynamic relative freshness timestamps.
func (a *App) provenanceSection(c *ui.Context, changes []domain.Change, annIDs []string) {
	ui.Column(c).Gap(8).Padding(4, 0, 0).Children(func() {
		ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			sTr := ui.ToggleBase(c.Key("prov-sources"), &a.showSources).Expanded(a.showSources)
			sProg := sTr.Animate("chev", b2f(a.showSources), 180*time.Millisecond)
			pillDisclosure(c, sTr, sProg, icons.Document, locales.InspectorSourceAnnouncements(len(annIDs)), a.showSources)
			if len(changes) > 0 {
				cTr := ui.ToggleBase(c.Key("prov-changes"), &a.showChanges).Expanded(a.showChanges)
				cProg := cTr.Animate("chev", b2f(a.showChanges), 180*time.Millisecond)
				pillDisclosure(c, cTr, cProg, icons.ExpandLog, locales.InspectorChanges(len(changes)), a.showChanges)
			}
		})
		if a.showSources && len(annIDs) > 0 {
			ui.Box(c.Key("prov-sources-body")).FillWidth().Transition(collapseTransition()).Children(func() {
				a.sourceCards(c, annIDs)
			})
		}
		if a.showChanges && len(changes) > 0 {
			ui.Box(c.Key("prov-changes-body")).FillWidth().Transition(collapseTransition()).Children(func() {
				a.flatChangeLog(c, changes)
			})
		}
	})
}

func (a *App) flatChangeLog(c *ui.Context, changes []domain.Change) {
	ui.Column(c).Gap(8).Padding(10, 12).Radius(theme.CardRadius).
		Background(theme.CloudWhite.Alpha(0.78)).Border(1, theme.PaperRim).Children(func() {
		for i := len(changes) - 1; i >= 0; i-- {
			ch := changes[i]
			c.Key(i)
			ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
				icons.Draw(c, icons.UpdateLog, theme.IconSM, theme.TextSecondary)
				ui.Column(c).Gap(1).Shrink(1).Children(func() {
					ui.Row(c).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
						ui.Text(c, ch.Field).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium)
						ui.Text(c, ch.Old).FontSize(theme.FontCaption).Strikethrough().TextColor(theme.TextSecondary)
						icons.Draw(c, icons.Arrow, theme.IconXS, theme.TextSecondary)
						ui.Text(c, ch.New).FontSize(theme.FontCaption)
					})
					caption(c, locales.InspectorAnnouncedAt(stamp(ch.At))).Font(theme.FontMono)
				})
			})
		}
	})
}

// sourceCards (03-B): frosted white announcement cards with aligned trailing-
// icon actions ("打开原文 ↗" and "解析用文本 ›"), relative update freshness,
// and an inline heading-free quote panel with icon-only Copy button.
func (a *App) sourceCards(c *ui.Context, annIDs []string) {
	now := a.opt.Now()
	cardBG := theme.CloudWhite
	if a.usesGlassVisual() {
		cardBG = theme.CloudWhite.Alpha(0.78)
	}
	ui.Column(c).Gap(8).Children(func() {
		for i := len(annIDs) - 1; i >= 0; i-- {
			an, ok := a.snap.Announcement(annIDs[i])
			if !ok {
				continue
			}
			c.Key(an.ID)
			open := a.rawOpen[an.ID]
			if open == nil {
				open = new(bool)
				a.rawOpen[an.ID] = open
			}
			ui.Column(c).FillWidth().Gap(6).Padding(10, 12).Radius(theme.CardRadius).
				Background(cardBG).Border(1, theme.PaperRim).Shadow(0, 1, 2, 0, theme.ShadowSubtle).
				Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						sourceMark(c, a.sourceConfig(an), theme.IconMD)
						caption(c, a.sourceName(an.SourceID)).FontWeight(theme.WeightSemi).SingleLine().Shrink(1)
						ui.Spacer(c)
						caption(c, shortStamp(an.PublishedAt)).Font(theme.FontMono).SingleLine().Shrink(0).
							Tooltip(locales.InspectorPublished(stamp(an.PublishedAt)))
					})
					ui.Text(c, an.Title).Lang("ja").FontSize(theme.FontBody).LineHeight(theme.LineTight).MaxLines(3)
					ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
						if a.sourceKind(an.SourceID) != domain.SourceDemo && an.URL != "" {
							openBtn := ui.ButtonBase(c.Key("src-open:"+an.ID)).Height(24).Padding(0, 10).Gap(4).
								Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).
								Label(locales.InspectorOpenSource()).Tooltip(an.URL)
							switch {
							case openBtn.Pressed():
								openBtn.Background(theme.Pressed)
							case openBtn.Hovered():
								openBtn.Background(theme.Hover)
							default:
								openBtn.Background(theme.SurfaceMuted)
							}
							hot := openBtn.Hovered() || openBtn.FocusVisible()
							fg := theme.CoralText
							if openBtn.Children(func() {
								ui.Text(c, locales.InspectorOpenSource()).FontSize(theme.FontMicro).TextColor(fg).SingleLine()
								icons.DrawHot(c, icons.OpenAnnouncement, theme.IconXS, fg, hot)
							}).Clicked() {
								c.OpenURL(an.URL)
							}
						}
						tr := ui.ToggleBase(c.Key("raw-col:"+an.ID), open).Expanded(*open)
						prog := tr.Animate("chev", b2f(*open), 180*time.Millisecond)
						pillDisclosure(c, tr, prog, "", locales.InspectorParseText(), *open)
						ui.Spacer(c)
						ui.Text(c, relativeUpdated(an.FetchedAt, now)).Font(theme.FontMono).FontSize(theme.FontMicro).
							TextColor(theme.TextSecondary).SingleLine().
							Tooltip(locales.InspectorFetched(stamp(an.FetchedAt), an.Revision))
					})
					if a.sourceKind(an.SourceID) == domain.SourceDemo {
						caption(c, locales.InspectorDemo())
					}
					if *open {
						ui.Row(c.Key("raw-body:"+an.ID)).Gap(6).AlignItems(ui.Start).
							Padding(4, 0, 4, 10).Margin(2, 0, 0, 2).
							BorderWidth(0, 0, 0, 2).BorderColor(theme.ControlBorder).
							Transition(collapseTransition()).Children(func() {
							ui.Text(c, an.RawText).Lang("ja").Font(theme.FontMono).FontSize(theme.FontMicro).
								LineHeight(theme.LineQuote).TextColor(theme.TextSecondary).Selectable().Grow(1).Shrink(1)
							copyButton(c, "raw-copy:"+an.ID, locales.InspectorCopyRaw(), an.RawText, btnSM)
						})
					}
				})
		}
	})
}
