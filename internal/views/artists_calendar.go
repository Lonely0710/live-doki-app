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
	"livedoki/internal/theme"
	"livedoki/locales"
)

// artistMilestone is a single dated ticket milestone extracted from a round
// for display on the Artists page mini-calendars and lottery rows.
type artistMilestone struct {
	Date      domain.Date
	Clock     *domain.Clock
	Kind      domain.EntryKind
	RoundName string
	Round     domain.PublicTicketRound
}

type artistMonthBucket struct {
	Key         int
	Year        int
	Month       time.Month
	LiveDays    map[int][]domain.PublicEvent
	TicketDays  map[int][]artistMilestone
	LiveCount   int
	TicketCount int
}

func milestonePriority(k domain.EntryKind) int {
	switch k {
	case domain.EntryLotteryClose:
		return 0
	case domain.EntryLotteryOpen:
		return 1
	case domain.EntryResult:
		return 2
	case domain.EntrySaleOpen:
		return 3
	default:
		return 4
	}
}

func roundMilestones(r domain.PublicTicketRound) []artistMilestone {
	var out []artistMilestone
	add := func(m *domain.Moment, kind domain.EntryKind) {
		if m == nil || m.Date.Year == 0 {
			return
		}
		out = append(out, artistMilestone{
			Date:      m.Date,
			Clock:     m.Clock,
			Kind:      kind,
			RoundName: r.Name,
			Round:     r,
		})
	}
	if r.OpensAt != nil {
		kind := domain.EntrySaleOpen
		if r.Lottery {
			kind = domain.EntryLotteryOpen
		}
		add(r.OpensAt, kind)
	}
	add(r.ClosesAt, domain.EntryLotteryClose)
	add(r.ResultAt, domain.EntryResult)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date.Before(out[j].Date)
		}
		return milestonePriority(out[i].Kind) < milestonePriority(out[j].Kind)
	})
	return out
}

func roundPrimaryColor(ms []artistMilestone) ui.Color {
	if len(ms) == 0 {
		return theme.StatusWarning
	}
	best := ms[0]
	for _, m := range ms[1:] {
		if milestonePriority(m.Kind) < milestonePriority(best.Kind) {
			best = m
		}
	}
	return theme.KindColor(best.Kind, "")
}

func buildArtistMonths(tours []catalog.Tour) []artistMonthBucket {
	byKey := map[int]*artistMonthBucket{}
	ensure := func(d domain.Date) *artistMonthBucket {
		k := monthKey(d)
		b, ok := byKey[k]
		if !ok {
			b = &artistMonthBucket{
				Key:        k,
				Year:       d.Year,
				Month:      d.Month,
				LiveDays:   map[int][]domain.PublicEvent{},
				TicketDays: map[int][]artistMilestone{},
			}
			byKey[k] = b
		}
		return b
	}
	for _, t := range tours {
		for _, ev := range t.Events {
			if ev.StartDate.Year == 0 {
				continue
			}
			b := ensure(ev.StartDate)
			b.LiveDays[ev.StartDate.Day] = append(b.LiveDays[ev.StartDate.Day], ev)
			b.LiveCount++
		}
		for _, r := range t.Rounds {
			for _, ms := range roundMilestones(r) {
				b := ensure(ms.Date)
				b.TicketDays[ms.Date.Day] = append(b.TicketDays[ms.Date.Day], ms)
				b.TicketCount++
			}
		}
	}
	out := make([]artistMonthBucket, 0, len(byKey))
	for _, b := range byKey {
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func hasMonthBucket(months []artistMonthBucket, key int) bool {
	for _, m := range months {
		if m.Key == key {
			return true
		}
	}
	return false
}

const maxCollapsedArtistMonths = 8

// visibleArtistMonths keeps very long artist histories compact by showing up
// to 8 months prioritizing current/upcoming months, always keeping an active
// month filter visible.
func visibleArtistMonths(months []artistMonthBucket, activeMonth int, today domain.Date, showAll bool) ([]artistMonthBucket, bool) {
	if len(months) <= maxCollapsedArtistMonths {
		return months, false
	}
	if showAll {
		return months, true
	}
	curKey := monthKey(today)
	split := len(months)
	for i, m := range months {
		if m.Key >= curKey {
			split = i
			break
		}
	}
	start := split
	end := min(len(months), start+maxCollapsedArtistMonths)
	if end-start < maxCollapsedArtistMonths {
		start = max(0, end-maxCollapsedArtistMonths)
	}
	chosen := make([]artistMonthBucket, 0, maxCollapsedArtistMonths+1)
	seen := map[int]bool{}
	for _, m := range months[start:end] {
		chosen = append(chosen, m)
		seen[m.Key] = true
	}
	if activeMonth != 0 && !seen[activeMonth] {
		for _, m := range months {
			if m.Key == activeMonth {
				chosen = append(chosen, m)
				break
			}
		}
		sort.Slice(chosen, func(i, j int) bool { return chosen[i].Key < chosen[j].Key })
	}
	return chosen, true
}

func (a *App) artistLegendBar(c *ui.Context, artistID string, pal theme.ArtistPalette, months []artistMonthBucket, activeMonth int) {
	ink := theme.InkCharcoal.Alpha(0.70)
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Wrap().Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(10, 10).Radius(3).Background(pal.Accent).Shrink(0)
				ui.Text(c, locales.LegendLive()).FontSize(theme.FontMicro).TextColor(ink).SingleLine()
			})
			for _, item := range []struct {
				col   ui.Color
				label string
			}{
				{theme.StatusWarning, locales.LegendLottery()},
				{theme.StatusInfo, locales.LegendResult()},
				{theme.StatusSuccess, locales.LegendSale()},
			} {
				ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
					dot(c, item.col, 7).Shrink(0)
					ui.Text(c, item.label).FontSize(theme.FontMicro).TextColor(ink).SingleLine()
				})
			}
			ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(11, 11).Radius(3).Background(pal.Accent).Shrink(0).Children(func() {
					ui.Box(c).Absolute().Top(-2).Right(-2).Size(6, 6).Radius(3).
						Background(theme.StatusWarning).Border(1, theme.CloudWhite)
				})
				ui.Text(c, locales.ArtistLegendBoth()).FontSize(theme.FontMicro).TextColor(ink).SingleLine()
			})
		})
		ui.Spacer(c)
		if activeMonth != 0 {
			d := domain.Date{Year: activeMonth / 100, Month: time.Month(activeMonth % 100), Day: 1}
			mLabel := monthTitle(d)
			clr := ui.ButtonBase(c.Key("mcal-clear")).Row().Height(22).Padding(0, 8).Gap(4).
				Radius(theme.RadiusFull).AlignItems(ui.Center).Background(theme.StatusInfo.Alpha(0.14)).
				Label(locales.ArtistMonthClear(mLabel)).Tooltip(locales.ArtistMonthClear(mLabel)).
				Transition(ui.ElementTransition{
					Duration:     180 * time.Millisecond,
					Ease:         ui.EaseOut,
					ExitDuration: 120 * time.Millisecond,
					Enter:        &ui.Motion{Scale: 0.88, Opacity: 0},
					Exit:         &ui.Motion{Scale: 0.88, Opacity: 0},
				})
			if clr.Hovered() {
				clr.Background(theme.StatusInfo.Alpha(0.22))
			}
			fg := theme.StatusInfo.Mix(theme.InkCharcoal, 0.35)
			if clr.Children(func() {
				ui.Text(c, mLabel).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
				icons.Draw(c, icons.Clear, 10, fg)
			}).Clicked() {
				delete(a.artistMonth, artistID)
			}
		}
	})
}

// artistMiniCalendarStrip renders frosted white-jade glass mini-calendars
// (03-B) and returns whether the >8-month expand/collapse toggle should appear
// in the control bar below.
func (a *App) artistMiniCalendarStrip(c *ui.Context, artistID string, pal theme.ArtistPalette, allMonths []artistMonthBucket, activeMonth int, detailW float32) bool {
	showAll := a.artistMonthsAll[artistID]
	visible, hasToggle := visibleArtistMonths(allMonths, activeMonth, a.today(), showAll)
	calCols := max(2, min(4, int(detailW/166)))
	calW := (detailW - float32(calCols-1)*8) / float32(calCols)
	if calW < 154 {
		calW = 154
	}
	if calW > 214 {
		calW = 214
	}
	wHeaders := weekdayHeaders()
	ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Stretch).Children(func() {
		for _, m := range visible {
			c.Key(fmt.Sprintf("mcal:%d", m.Key))
			a.artistMiniCalendarCard(c, artistID, pal, m, activeMonth == m.Key, calW, wHeaders)
		}
	})
	return hasToggle
}

func (a *App) artistMiniCalendarCard(c *ui.Context, artistID string, pal theme.ArtistPalette, m artistMonthBucket, active bool, width float32, wHeaders []string) {
	firstDay := domain.Date{Year: m.Year, Month: m.Month, Day: 1}
	title := monthTitle(firstDay)
	b := ui.ButtonBase(c).Column().Width(width).Padding(9, 10).Gap(5).
		Radius(theme.CardRadius).AlignItems(ui.Stretch).
		Selected(active).Label(locales.ArtistMonthSelect(title))
	// 03-B: white-jade frosted glass tiles with specular rim, zero drop shadow.
	if a.usesGlassVisual() {
		switch {
		case active:
			b.Background(ui.RGBA(255, 254, 251, 0.90)).
				Border(1, pal.Accent).
				InsetShadow(0, 0, 0, 1.35, theme.GlassInnerRim).
				InsetShadow(0, 0, 0, 0.5, pal.Accent)
		case b.Hovered():
			b.Background(ui.RGBA(255, 254, 251, 0.78)).
				Border(1, theme.ControlBorder).
				InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim)
		default:
			b.Background(ui.RGBA(255, 254, 251, 0.62)).
				Border(1, ui.RGBA(255, 255, 255, 0.74)).
				InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim)
		}
	} else {
		b.Background(theme.CloudWhite)
		switch {
		case active:
			b.Border(1, pal.Accent).InsetShadow(0, 0, 0, 0.5, pal.Accent)
		case b.Hovered():
			b.Border(1, theme.ControlBorder)
		default:
			b.Border(1, theme.PaperRim)
		}
	}
	wkCol := theme.InkCharcoal.Alpha(0.45)
	if b.Children(func() {
		ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(theme.FontMicro).Bold().TextColor(pal.Text).SingleLine()
			ui.Spacer(c)
			ui.Row(c).Gap(3).Shrink(0).AlignItems(ui.Center).Children(func() {
				if m.LiveCount > 0 {
					ui.Box(c).Height(15).Padding(0, 5).Radius(theme.RadiusFull).Background(pal.Tint).Center().Children(func() {
						ui.Text(c, fmt.Sprint(m.LiveCount)).FontSize(9.5).Bold().TextColor(pal.Text).SingleLine()
					})
				}
				if m.TicketCount > 0 {
					tkInk := theme.StatusWarning.Mix(theme.InkCharcoal, 0.42)
					ui.Box(c).Height(15).Padding(0, 5).Radius(theme.RadiusFull).Background(theme.StatusWarning.Alpha(0.16)).Center().Children(func() {
						ui.Text(c, fmt.Sprint(m.TicketCount)).FontSize(9.5).Bold().TextColor(tkInk).SingleLine()
					})
				}
			})
		})
		ui.Grid(c).Columns(7).Gap(2).FillWidth().Children(func() {
			for _, w := range wHeaders {
				ui.Box(c).Center().Children(func() {
					ui.Text(c, w).FontSize(8.5).TextColor(wkCol).SingleLine()
				})
			}
		})
		lead := (int(firstDay.Weekday()) - int(theme.WeekStart) + 7) % 7
		daysInMonth := time.Date(m.Year, m.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
		ui.Grid(c).Columns(7).Gap(2).FillWidth().Children(func() {
			for range lead {
				ui.Box(c).Height(19)
			}
			for day := 1; day <= daysInMonth; day++ {
				lives := m.LiveDays[day]
				tks := m.TicketDays[day]
				a.artistMiniDayCell(c, domain.Date{Year: m.Year, Month: m.Month, Day: day}, pal, lives, tks)
			}
		})
	}).Clicked() {
		a.artistID = artistID
		if active {
			delete(a.artistMonth, artistID)
		} else {
			a.artistMonth[artistID] = m.Key
		}
	}
}

func (a *App) artistMiniDayCell(c *ui.Context, d domain.Date, pal theme.ArtistPalette, lives []domain.PublicEvent, tks []artistMilestone) {
	label := fmt.Sprint(d.Day)
	cell := ui.Box(c).Height(19).Radius(5).Center()
	hasLive := len(lives) > 0
	hasTicket := len(tks) > 0
	if !hasLive && !hasTicket {
		cell.Children(func() {
			ui.Text(c, label).FontSize(9.5).TextColor(theme.InkCharcoal.Alpha(0.52)).SingleLine()
		})
		return
	}
	var tipLines []string
	tipLines = append(tipLines, shortDay(d))
	for _, ev := range lives {
		name := ev.VenueName
		if name == "" {
			name = ev.Title
		}
		if name == "" {
			name = locales.CalendarVenueTba()
		}
		tipLines = append(tipLines, locales.LegendLive()+" "+name)
	}
	for _, ms := range tks {
		line := ms.Kind.Label(lang())
		if ms.Clock != nil {
			line += " " + ms.Clock.String()
		}
		tipLines = append(tipLines, line+" "+ms.RoundName)
	}
	cell.Tooltip(strings.Join(tipLines, "\n"))

	topCol := roundPrimaryColor(tks)
	switch {
	case hasLive && hasTicket:
		cell.Background(pal.Accent).Children(func() {
			ui.Text(c, label).FontSize(9.5).Bold().TextColor(pal.OnBase).SingleLine()
			ui.Box(c).Absolute().Top(-2).Right(-2).Size(6.5, 6.5).Radius(3.25).
				Background(topCol).Border(1, theme.CloudWhite)
		})
	case hasLive:
		cell.Gradient(pal.Accent, pal.Accent.Mix(theme.CloudWhite, 0.16), 135).Children(func() {
			ui.Text(c, label).FontSize(9.5).Bold().TextColor(pal.OnBase).SingleLine()
		})
	default:
		ink := topCol.Mix(theme.InkCharcoal, 0.35)
		cell.Background(topCol.Alpha(0.16)).Children(func() {
			ui.Text(c, label).FontSize(9.5).Bold().TextColor(ink).SingleLine()
			ui.Box(c).Absolute().Bottom(1.5).Size(3.5, 3.5).Radius(1.75).Background(topCol)
		})
	}
}

func tourDateSpan(events []domain.PublicEvent) string {
	if len(events) == 0 {
		return ""
	}
	first, last := events[0].StartDate, events[0].StartDate
	for _, ev := range events[1:] {
		if ev.StartDate.Before(first) {
			first = ev.StartDate
		}
		if last.Before(ev.StartDate) {
			last = ev.StartDate
		}
	}
	k1, k2 := monthKey(first), monthKey(last)
	if k1 == k2 {
		return monthTitle(first)
	}
	return locales.DateRange(monthTitle(first), monthTitle(last))
}
