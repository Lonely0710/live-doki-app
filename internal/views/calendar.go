package views

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func (a *App) calendar(c *ui.Context) {
	ui.Column(c).Grow(1).Shrink(1).Padding(14, 20, 16, 20).Gap(10).Children(func() {
		mode := a.mode
		a.calendarHeading(c)
		if mode != a.mode {
			a.calDir = a.mode - mode
		}
		if a.query != "" {
			ui.Column(c.Key("cal-search")).Grow(1).Shrink(1).MinHeight(0).Gap(10).Children(func() {
				a.searchView(c)
			})
			return
		}
		a.summaryBar(c)
		periodKey := a.calendarPeriodKey()
		ui.Box(c.Key("cal-body-host")).Grow(1).Shrink(1).MinHeight(0).Clip().Children(func() {
			pane := ui.Column(c.Key(periodKey)).Absolute().Top(0).Left(0).Right(0).Bottom(0)
			if a.calDir != 0 {
				pane.Transition(enterSlideTransition(a.calDir, 12))
			}
			pane.Children(func() {
				switch Mode(a.mode) {
				case ModeMonth:
					a.monthView(c)
				case ModeWeek:
					a.timeGrid(c, a.cursor.WeekStart(theme.WeekStart), 7)
				case ModeDay:
					a.timeGrid(c, a.cursor, 1)
				case ModeAgenda:
					a.agendaView(c)
				}
			})
		})
	})
}

func (a *App) calendarPeriodKey() string {
	switch Mode(a.mode) {
	case ModeWeek:
		return "week:" + a.cursor.WeekStart(theme.WeekStart).String()
	case ModeDay:
		return "day:" + a.cursor.String()
	case ModeAgenda:
		return "agenda:" + a.cursor.String()
	default:
		return fmt.Sprintf("month:%04d-%02d", a.cursor.Year, a.cursor.Month)
	}
}

// summaryBar sits at the top of the calendar sheet: legend items on the left
// and split-flap event counts on the right.
func (a *App) summaryBar(c *ui.Context) {
	avail := a.sheetWidth(c) - 2*theme.ContentPadding
	lives, tickets := a.visibleCounts()
	counts := [2]calendarStat{
		{fmt.Sprint(lives), locales.StatShows(lives)},
		{fmt.Sprint(tickets), locales.StatTickets(tickets)},
	}
	used := statsWidth(c, counts) + 14
	measure := func(s string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: s, Size: float32(theme.FontCaption)})
		return w
	}
	fits := func(w float32) bool {
		return avail <= 0 || used+w+20 <= avail
	}
	ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
		liveW := 15 + 5 + measure(locales.LegendLive())
		if fits(liveW) {
			used += liveW
			ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Tooltip(locales.CalendarLiveTooltip()).Children(func() {
				liveSwatch(c)
				caption(c, locales.LegendLive()).SingleLine()
			})
			labels := []string{
				locales.LegendLottery(), locales.LegendResult(),
				locales.LegendSale(), locales.LegendPostponed(),
			}
			for i, col := range theme.Legend[1:] {
				w := 7 + 5 + measure(labels[i])
				if !fits(w) {
					break
				}
				used += 14 + w
				ui.Row(c).Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
					dot(c, col, 7)
					caption(c, labels[i]).SingleLine()
				})
			}
		}
		ui.Spacer(c)
		a.statsLine(c, counts)
	})
}

type calendarStat struct{ value, unit string }

// statsLine shows the split-flap counts and active filter tag at the right of
// the calendar summary bar.
func (a *App) statsLine(c *ui.Context, counts [2]calendarStat) ui.Element {
	return ui.Row(c).Gap(10).Shrink(0).AlignItems(ui.Center).Tooltip(locales.CalendarStatsTooltip()).Children(func() {
		for _, count := range counts {
			stat(c, count.value, count.unit)
		}
		if a.filtersActive() {
			tag(c, locales.CalendarFiltered(), theme.StatusInfo)
		}
	})
}

func (a *App) visibleCounts() (lives, tickets int) {
	first, last := a.visibleRange()
	_, lives, tickets = a.rangeEntries(first, last)
	return lives, tickets
}

// zone identifies the time zone shared by all calendar entries.
func zone(c *ui.Context) ui.Element {
	return caption(c, "JST").Font(theme.FontMono).Tooltip("Asia/Tokyo").SingleLine().Shrink(0)
}

// statsWidth measures the counts line, reserving room for the filter tag so
// toggling a filter does not shift the legend.
func statsWidth(c *ui.Context, counts [2]calendarStat) float32 {
	measure := func(text string, size float32, weight int) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: text, Size: size, Weight: weight})
		return w
	}
	width := measure(locales.CalendarFiltered(), theme.FontMicro, theme.WeightMedium) + 10 + 8*3
	for _, count := range counts {
		width += flipBoardWidth(count.value) + flipUnitGap + measure(count.unit, theme.FontCaption, theme.WeightRegular)
	}
	return width
}

// The figures of the summary are split-flap boards: one ink tile a digit,
// as the counter of a venue turns.
const (
	flipTileW   = 14
	flipTileH   = 19
	flipTileGap = 2
	flipUnitGap = 5
	flipRadius  = theme.RadiusXS
)

// flipBoardWidth is the room a board of n digits takes.
func flipBoardWidth(text string) float32 {
	n := float32(len([]rune(text)))
	if n == 0 {
		return 0
	}
	return n*flipTileW + (n-1)*flipTileGap
}

// stat is a count in the summary: its digits on a split-flap board, and its
// unit after them.
func stat(c *ui.Context, value, unit string) ui.Element {
	return ui.Row(c).Gap(flipUnitGap).Shrink(0).AlignItems(ui.Center).Children(func() {
		flipBoard(c, value)
		ui.Text(c, unit).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).SingleLine()
	})
}

// flipBoard draws a number as a board of split-flap tiles: an ink tile per
// digit, lit above the seam where the two flaps meet and shaded below it.
func flipBoard(c *ui.Context, value string) ui.Element {
	runes := []rune(value)
	return ui.Row(c).Gap(flipTileGap).Shrink(0).AlignItems(ui.Center).Children(func() {
		for i, d := range runes {
			c.Key(len(runes) - 1 - i)
			tile := ui.Box(c).Size(flipTileW, flipTileH).Radius(flipRadius).Center().
				Background(theme.InkCharcoal)
			tile.Draw(func(p *ui.Painter, r ui.Rect) {
				mid := r.Y + float32(int(r.H/2))
				p.Clip(r, flipRadius, func() {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: mid - r.Y}, theme.FlapLit, 0)
					p.Fill(ui.Rect{X: r.X, Y: mid, W: r.W, H: r.Y + r.H - mid}, theme.FlapShade, 0)
				})
			})
			// The seam is painted over the digit, so each figure is split in
			// two as a turned flap is.
			tile.DrawOver(func(p *ui.Painter, r ui.Rect) {
				mid := r.Y + float32(int(r.H/2))
				p.Clip(r, flipRadius, func() {
					p.Fill(ui.Rect{X: r.X, Y: mid, W: r.W, H: 1}, theme.FlapSeam, 0)
				})
			})
			tile.Children(func() {
				ui.Text(c, string(d)).Font(theme.FontMono).FontSize(theme.FontCaption).FontWeight(theme.WeightBold).
					TextColor(theme.FlapDigit)
			})
		}
	})
}

func divider(c *ui.Context) ui.Element {
	return ui.Box(c).Width(1).Height(12).Shrink(0).Background(theme.MistGray)
}

// liveSwatch is the legend's marker of Live: a tiny Live chip, a tinted
// block with the thin line on its left.
func liveSwatch(c *ui.Context) {
	ui.Row(c).Size(15, 11).Radius(3).Shrink(0).Background(theme.LiveCoral.Alpha(0.2).Over(theme.CloudWhite)).Children(func() {
		ui.Box(c).Size(2.5, 8).Radius(1.25).Margin(1.5, 0, 1.5, 1.5).Background(theme.LiveCoral)
	})
}

func (a *App) visibleRange() (domain.Date, domain.Date) {
	switch Mode(a.mode) {
	case ModeWeek:
		s := a.cursor.WeekStart(theme.WeekStart)
		return s, s.AddDays(6)
	case ModeDay:
		return a.cursor, a.cursor
	case ModeAgenda:
		return a.cursor, a.cursor.AddDays(59)
	}
	g := a.cursor.MonthGrid(theme.WeekStart)
	return g[0], g[41]
}

func byDate(evs []domain.Entry) map[domain.Date][]domain.Entry {
	m := map[domain.Date][]domain.Entry{}
	// Filtered snapshot entries are already in date order. Share the
	// read-only runs without copying every event on each animation frame.
	for start := 0; start < len(evs); {
		d := evs[start].Date
		end := start + 1
		for end < len(evs) && evs[end].Date == d {
			end++
		}
		m[d] = evs[start:end:end]
		start = end
	}
	return m
}

// Heights in a month cell, to fit as many chips as the cell has room for.
const (
	cellPad     = 4
	cellHeader  = 24
	liveChipH   = 34
	ticketChipH = 21
	chipGap     = 2
	moreH       = 16
)

func chipHeight(e domain.Entry) float32 {
	if e.Kind == domain.EntryLive {
		return liveChipH
	}
	return ticketChipH
}

// fitChips is how many of evs a cell of height h shows, keeping room for
// the "还有 N 场" line when some do not fit; at least one.
func fitChips(evs []domain.Entry, h float32) int {
	if h <= 0 {
		h = 2*cellPad + cellHeader + 2*(liveChipH+chipGap) + moreH + chipGap // first frame
	}
	avail := h - 2*cellPad - cellHeader - chipGap
	used := float32(0)
	for i, e := range evs {
		ch := chipHeight(e) + chipGap
		need := ch
		if i < len(evs)-1 {
			need += moreH
		}
		if used+need > avail && i > 0 {
			return i
		}
		used += ch
	}
	return len(evs)
}

func (a *App) monthView(c *ui.Context) {
	today := a.today()
	days := a.cursor.MonthGrid(theme.WeekStart)
	entries := byDate(a.entries(days[0], days[41]))
	ui.Grid(c).Columns(7).Children(func() {
		for i, h := range weekdayHeaders() {
			col := theme.TextSecondary
			if day := (int(theme.WeekStart) + i) % 7; day == 0 || day == 6 {
				col = theme.CoralText
			}
			ui.Text(c, h).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextAlign(ui.Center).Padding(0, 0, 8, 0).TextColor(col)
		}
	})
	// Open hairline grid: top border on every cell, left border except column 0.
	ui.Grid(c).Columns(7).GridRows(6).Gap(0).Grow(1).Shrink(1).Children(func() {
		for i, d := range days {
			c.Key(d)
			a.dayCell(c, d, d.Month == a.cursor.Month, d == today, i%7 == 0, entries[d])
		}
	})
}

func (a *App) dayCell(c *ui.Context, d domain.Date, inMonth, isToday, firstCol bool, evs []domain.Entry) {
	isWeekend := d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
	bg := theme.CloudWhite
	switch {
	case isToday:
		bg = theme.TodayTint
	case isWeekend:
		bg = theme.WeekendCell
	}
	selected := d == a.selected
	cellSelected := selected && a.entryID == ""
	leftBorder := float32(1)
	if firstCol {
		leftBorder = 0
	}
	b := ui.ButtonBase(c).Column().Justify(ui.Start).AlignItems(ui.Stretch).Padding(cellPad).Gap(chipGap).
		Background(bg).BorderWidth(1, 0, 0, leftBorder).BorderColor(theme.GridLine).
		Label(shortDay(d)).Clip()
	switch {
	case b.Pressed():
		b.Background(theme.Pressed)
	case cellSelected:
		b.Background(theme.TodayTint)
	case b.Hovered():
		b.Background(theme.Hover.Alpha(0.6).Over(bg))
	}
	if cellSelected {
		b.InsetShadow(0, 0, 0, 1.5, theme.LiveCoral.Alpha(0.75))
	}
	bounds := b.Bounds()
	n := fitChips(evs, bounds.H)
	clicked := b.Children(func() {
		ui.Row(c).Height(cellHeader).Gap(4).AlignItems(ui.Center).Children(func() {
			dayNumber(c, d.Day, inMonth, isToday, selected, isWeekend)
			if isToday && bounds.W >= 82 {
				ui.Text(c, locales.CommonToday()).FontSize(theme.FontMicro).TextColor(theme.CoralText).SingleLine()
			} else if d.Day == 1 && !isToday {
				col := theme.TextSecondary
				switch {
				case !inMonth && isWeekend:
					col = theme.CoralText.Alpha(0.45)
				case !inMonth:
					col = theme.TextDisabled
				case isWeekend:
					col = theme.CoralText
				}
				ui.Text(c, dateOf(d, "MMM")).Font(theme.FontMono).FontSize(theme.FontCaption).TextColor(col).SingleLine()
			}
		})
		for _, e := range evs[:n] {
			c.Key(e.ID)
			a.chip(c, e, true)
		}
		if rest := evs[n:]; len(rest) > 0 {
			allLives := true
			for _, e := range rest {
				if e.Kind != domain.EntryLive {
					allLives = false
				}
			}
			label := locales.CalendarMoreItems(len(rest))
			if allLives {
				label = locales.CalendarMoreShows(len(rest))
			}
			more := ui.ButtonBase(c).Height(moreH).Padding(0, 4).Radius(theme.RadiusXS).Justify(ui.Start).
				Label(shortDay(d) + " " + label)
			switch {
			case more.Pressed():
				more.Background(theme.Pressed)
			case more.Hovered():
				more.Background(theme.Hover)
			}
			if more.Children(func() {
				if bounds.W < 95 {
					label = fmt.Sprintf("+%d", len(rest))
				} else {
					icons.Draw(c, icons.More, theme.IconXS, theme.TextSecondary)
					more.Gap(3).AlignItems(ui.Center)
				}
				ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.TextSecondary).SingleLine()
			}).Clicked() {
				a.cursor, a.selected, a.entryID = d, d, ""
				a.setMode(ModeDay)
			}
		}
	}).Clicked()
	if clicked {
		a.cursor, a.selected, a.entryID = d, d, ""
		a.filterOpen = false
		a.inspector = true
	}
}

func dayNumber(c *ui.Context, day int, inMonth, isToday, isSelected, isWeekend bool) {
	if isToday {
		ui.Box(c).Size(24, 24).Radius(12).Background(theme.Action).Center().Shrink(0).Children(func() {
			ui.Textf(c, "%d", day).Font(theme.FontMono).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(theme.CloudWhite)
		})
		return
	}
	if isSelected {
		ui.Box(c).Size(24, 24).Radius(12).Background(theme.LiveCoral.Alpha(0.16)).
			Border(1, theme.LiveCoral.Alpha(0.55)).Center().Shrink(0).Children(func() {
			ui.Textf(c, "%d", day).Font(theme.FontMono).FontSize(theme.FontBody).FontWeight(theme.WeightBold).TextColor(theme.CoralText)
		})
		return
	}
	col := theme.InkCharcoal
	switch {
	case isWeekend && inMonth:
		col = theme.CoralText
	case isWeekend && !inMonth:
		col = theme.CoralText.Alpha(0.45)
	case !inMonth:
		col = theme.TextDisabled
	}
	ui.Box(c).Size(24, 24).Center().Shrink(0).Children(func() {
		ui.Textf(c, "%d", day).Font(theme.FontMono).FontSize(theme.FontBody).TextColor(col)
	})
}

// chipLabel names an entry for its button: kind, time and title.
func chipLabel(e domain.Entry) string {
	t := locales.CalendarTimeTba()
	if e.At != nil {
		t = e.At.String()
	}
	return fmt.Sprintf("%s %s %s %s", e.Kind.Label(lang()), shortDay(e.Date), t, e.Title)
}

// liveLine is a Live chip's time and venue: "19:00  大阪 大阪城ホール".
func liveLine(e domain.Entry) string { return liveTime(e) + "  " + liveVenue(e) }

// liveTime is the time a Live starts, or that it is not out yet.
func liveTime(e domain.Entry) string {
	if e.At != nil {
		return e.At.String()
	}
	return locales.CalendarTimeTba()
}

// liveVenue is where a Live is: "大阪 大阪城ホール".
func liveVenue(e domain.Entry) string {
	if v := strings.ReplaceAll(e.Detail, " \u00b7 ", " "); v != "" {
		return v
	}
	return locales.CalendarVenueTba()
}

// chip is one entry in a calendar cell. Live shows are cards in their
// artist's theme color: the name in bold, then time and venue. Ticket
// steps use a dot of their kind's color, so the two
// read apart at a glance. Deadlines are bold; cancelled shows are struck
// through.
func (a *App) chip(c *ui.Context, e domain.Entry, compact bool) {
	if e.Kind == domain.EntryLive {
		a.liveChip(c, e, compact)
		return
	}
	pal := a.entryPalette(e)
	col := pal.Accent
	selected := a.entryID == e.ID
	tip := chipLabel(e) + "\n" + e.Detail
	if e.Changed {
		tip += "  " + locales.CalendarUpdated()
	}
	rad := float32(theme.RadiusSM)
	if compact {
		rad = theme.RadiusXS
	}
	b := ui.ButtonBase(c).FillWidth().Gap(5).Radius(rad).Justify(ui.Start).Label(chipLabel(e)).Tooltip(tip)
	if compact {
		b.Height(ticketChipH).Padding(0, 5, 0, 4)
	} else {
		b.MinHeight(24).Padding(3, 7, 3, 0)
	}
	switch {
	case selected:
		b.Background(pal.Strong).InsetShadow(0, 0, 0, 1.5, col)
	case b.Pressed():
		b.Background(pal.Strong)
	case b.Hovered():
		b.Background(pal.Hover)
	default:
		b.Background(pal.Tint)
	}
	if b.Children(func() {
		if !compact {
			ui.Box(c).Width(1)
		}
		dot(c, col, 6.5)
		if e.At != nil && (!compact || b.Bounds().W >= 96) {
			ui.Text(c, e.At.String()).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(pal.Text).SingleLine().Shrink(0)
		}
		_, artist := a.entryArtist(e)
		title := e.Kind.Short(lang()) + " " + e.Title
		if artist != "" && compact {
			title = e.Kind.Short(lang()) + " " + artist
		} else if !compact {
			title = e.Kind.Label(lang()) + "  " + e.Title
		}
		t := ui.Text(c, title).Lang("ja").TextColor(pal.Text).FontSize(theme.FontMicro).SingleLine().Shrink(1)
		if e.Important {
			t.FontWeight(theme.WeightSemi)
		}
		if !compact {
			t.FontSize(theme.FontCaption)
			if e.Changed {
				tag(c, locales.CalendarUpdateTag(), theme.StatusInfo)
			}
			if e.NeedsReview {
				tag(c, locales.CalendarNeedsReview(), theme.StatusWarning)
			}
		}
	}).Clicked() {
		a.selectEntry(e)
	}
}

// liveChip is a Live show on the calendar, in its artist's colors.
func (a *App) liveChip(c *ui.Context, e domain.Entry, compact bool) {
	pal := a.entryPalette(e)
	_, artist := a.entryArtist(e)
	name := artist
	if name == "" {
		name = e.Title
	}
	selected := a.entryID == e.ID
	off := e.Status == domain.StatusPostponed || e.Status == domain.StatusCancelled
	tip := e.Title + "\n" + liveLine(e)
	if off {
		tip += "  " + e.Status.Label(lang())
	} else if e.Changed {
		tip += "  " + locales.CalendarUpdated()
	}
	rad := float32(theme.RadiusSM)
	if compact {
		rad = theme.RadiusXS
	}
	b := ui.ButtonBase(c).FillWidth().Gap(5).Radius(rad).Justify(ui.Start).AlignItems(ui.Stretch).
		Label(chipLabel(e)).Tooltip(tip).Clip()
	if compact {
		b.Height(liveChipH)
	} else {
		b.MinHeight(56)
	}
	fill := pal.Tint
	switch {
	case selected:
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
	bar := pal.Accent
	info := pal.Detail()
	if b.Children(func() {
		// 15-C: 4pt solid artist vertical bar, no right dashed line.
		ui.Box(c).Width(4).Radius(2).Shrink(0).Margin(3, 0, 3, 3).Background(bar)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Justify(ui.Center).Gap(1).Padding(2, 5, 2, 0).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				t := ui.Text(c, name).Lang("ja").FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(pal.Text).SingleLine().Shrink(1)
				if e.Status == domain.StatusCancelled {
					t.Strikethrough()
				}
				if !compact {
					t.FontSize(theme.FontBody)
					ui.Spacer(c)
					if off {
						tag(c, e.Status.Label(lang()), theme.StatusError)
					} else if e.Changed {
						tag(c, locales.CalendarUpdateTag(), theme.StatusInfo)
					}
					if e.NeedsReview {
						tag(c, locales.CalendarNeedsReview(), theme.StatusWarning)
					}
				}
			})
			if compact {
				// One line in a month's cell: the time, then the venue.
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					if off {
						ui.Text(c, e.Status.Label(lang())).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.StatusError).SingleLine().Shrink(0).Margin(0, 2, 0, 0)
					}
					ui.Text(c, liveTime(e)).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(0)
					if b.Bounds().W >= 96 {
						ui.Text(c, liveVenue(e)).Lang("ja").FontSize(theme.FontMicro).TextColor(info).SingleLine().Shrink(1)
					}
				})
				return
			}
			if artist != "" && e.Title != artist {
				ui.Text(c, e.Title).Lang("ja").FontSize(theme.FontMicro).TextColor(pal.Text).SingleLine()
			}
			chipInfo(c, icons.Venue, liveVenue(e), info, theme.IconXS, true, false)
			chipInfo(c, icons.Time, liveTime(e), info, theme.IconXS, false, true)
		})
	}).Clicked() {
		a.selectEntry(e)
	}
}

// chipInfo is a line of a Live chip: a small icon in the chip's color,
// then the text.
func chipInfo(c *ui.Context, icon icons.Name, text string, col ui.Color, size float32, ja, mono bool) ui.Element {
	return ui.Row(c).Gap(3).AlignItems(ui.Center).MinWidth(0).Children(func() {
		icons.Draw(c, icon, size, col).Shrink(0)
		t := ui.Text(c, text).FontSize(theme.FontCaption).TextColor(col).SingleLine().Shrink(1)
		if ja {
			t.Lang("ja")
		}
		if mono {
			t.Font(theme.FontMono)
		}
	})
}

// tag is a compact full-pill status badge (12-B).
func tag(c *ui.Context, s string, col ui.Color) {
	pillTagSM(c, s, col)
}

// timeGrid is the week (n = 7) or day (n = 1) view: a header of days, the
// row of entries whose time is not announced, then 24 hours.
func (a *App) timeGrid(c *ui.Context, first domain.Date, n int) {
	today := a.today()
	entries := byDate(a.entries(first, first.AddDays(n-1)))
	tracks := []ui.Track{ui.Fixed(theme.TimeGutter)}
	for range n {
		tracks = append(tracks, ui.Fr(1))
	}
	// The scroll view shows about half a day: scroll so the evening (or
	// the last timed entry) is in view without hiding the first one.
	firstH, lastH := 24, 21
	for _, evs := range entries {
		for _, e := range evs {
			if e.At != nil {
				firstH, lastH = min(firstH, e.At.Hour), max(lastH, e.At.Hour)
			}
		}
	}
	scrollTo := min(lastH, firstH+12, 23)
	card(c).Grow(1).Shrink(1).Clip().Children(func() {
		ui.Grid(c).ColumnTracks(tracks...).BorderWidth(0, 0, 1, 0).BorderColor(theme.GridLine).Children(func() {
			ui.Box(c)
			for i := range n {
				d := first.AddDays(i)
				c.Key(d)
				sel := d == a.selected
				b := ui.ButtonBase(c).Column().Padding(6, 6).AlignItems(ui.Center).Gap(2).Label(dayTitle(d))
				switch {
				case b.Pressed():
					b.Background(theme.Pressed)
				case sel:
					b.Background(theme.TodayTint)
				case b.Hovered():
					b.Background(theme.Hover)
				}
				if sel && n > 1 {
					b.InsetShadow(0, -2, 0, 0, theme.LiveCoral.Alpha(0.85))
				}
				if b.Children(func() {
					caption(c, weekdayName(d.Weekday()))
					dayNumber(c, d.Day, true, d == today, sel, d.Weekday() == time.Saturday || d.Weekday() == time.Sunday)
				}).Clicked() {
					a.cursor, a.selected, a.entryID, a.inspector = d, d, "", true
				}
			}
		})
		ui.Grid(c).ColumnTracks(tracks...).BorderWidth(0, 0, 1, 0).BorderColor(theme.GridLine).Children(func() {
			ui.Column(c).Padding(8, 8, 8, 0).AlignItems(ui.End).Children(func() {
				caption(c, locales.CalendarAllDay())
				caption(c, locales.CalendarTimeTba())
			})
			for i := range n {
				d := first.AddDays(i)
				c.Key(d)
				col := ui.Column(c).MinHeight(44).Padding(4).Gap(3).BorderWidth(0, 0, 0, 1).BorderColor(theme.GridLine)
				if n > 1 && d == a.selected {
					col.Background(theme.TodayTint.Alpha(0.45))
				} else if n > 1 && (d.Weekday() == time.Saturday || d.Weekday() == time.Sunday) {
					col.Background(theme.WeekendCell)
				}
				col.Children(func() {
					for _, e := range entries[d] {
						if e.At == nil {
							c.Key(e.ID)
							a.chip(c, e, n > 1)
						}
					}
				})
			}
		})
		ui.Scroll(c).Grow(1).Shrink(1).Children(func() {
			ui.Grid(c).ColumnTracks(tracks...).Children(func() {
				for h := range 24 {
					c.Key(h)
					l := caption(c, fmt.Sprintf("%02d:00", h)).Font(theme.FontMono).TextAlign(ui.End).Padding(4, 8, 0, 0).Height(theme.HourHeight)
					if h == scrollTo && a.scrollHours {
						l.ScrollIntoView()
					}
					for i := range n {
						d := first.AddDays(i)
						c.Key(hourKey{h, d})
						col := ui.Column(c).MinHeight(theme.HourHeight).Padding(3).Gap(2).
							BorderWidth(0, 0, 1, 1).BorderColor(theme.GridLine)
						if n > 1 && d == a.selected {
							col.Background(theme.TodayTint.Alpha(0.45))
						} else if n > 1 && (d.Weekday() == time.Saturday || d.Weekday() == time.Sunday) {
							col.Background(theme.WeekendCell)
						}
						col.Children(func() {
							for _, e := range entries[d] {
								if e.At != nil && e.At.Hour == h || (e.At != nil && h == 23 && e.At.Hour > 23) {
									c.Key(e.ID)
									a.chip(c, e, n > 1)
								}
							}
						})
					}
				}
			})
		})
	})
	a.scrollHours = false
}

type hourKey struct {
	h int
	d domain.Date
}

// entryRow is an entry in a list: time, avatar, kind pill, title, detail,
// styled with a left-to-right artist theme gradient fading to transparent.
func (a *App) entryRow(c *ui.Context, e domain.Entry) {
	artistID, artistName := a.entryArtist(e)
	var pal theme.ArtistPalette
	switch {
	case e.Date.Before(a.today()):
		pal = a.entryPalette(e)
	case e.Status == domain.StatusCancelled || e.Status == domain.StatusPostponed:
		pal = theme.Artist(theme.StatusError)
	case artistID != "":
		pal = theme.Artist(a.artistColor(artistID, artistName))
	default:
		pal = a.entryPalette(e)
	}
	b := ui.ButtonBase(c).FillWidth().Padding(10, 14).Gap(12).Radius(theme.CardRadius).
		Justify(ui.Start).AlignItems(ui.Center).Border(1, theme.InkCharcoal.Alpha(0.035)).
		Label(chipLabel(e)).Clip()
	switch {
	case a.entryID == e.ID:
		b.LinearGradient(themeLeftFade(pal.Accent, 0.44, 0.20, 0.07)).BorderColor(pal.Accent).InsetShadow(0, 0, 0, 0.5, pal.Accent)
	case b.Pressed():
		b.LinearGradient(themeLeftFade(pal.Accent, 0.44, 0.20, 0.07))
	case b.Hovered():
		b.LinearGradient(themeLeftFade(pal.Accent, 0.36, 0.15, 0.04))
	case e.Date.Before(a.today()):
		b.LinearGradient(themeLeftFade(pal.Accent, 0.14, 0.05, 0))
	case e.Date == a.today():
		b.LinearGradient(themeLeftFade(pal.Accent, 0.32, 0.13, 0.02))
	default:
		b.LinearGradient(themeLeftFade(pal.Accent, 0.26, 0.09, 0))
	}
	if b.Children(func() {
		t := locales.CommonTba()
		if e.At != nil {
			t = e.At.String()
		}
		ui.Text(c, t).Font(theme.FontMono).Width(52).FontSize(theme.FontCaption).TextColor(pal.Detail()).Shrink(0)
		if artistID != "" {
			a.avatarView(c, artistID, artistName, 30).Shrink(0)
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				pillTagSM(c, e.Kind.Label(lang()), theme.KindColor(e.Kind, e.Status))
				title := ui.Text(c, e.Title).Lang("ja").SingleLine().Shrink(1)
				if e.Important {
					title.FontWeight(theme.WeightSemi)
				}
				if e.Status == domain.StatusCancelled {
					title.Strikethrough()
				}
			})
			caption(c, a.entryDetail(e)).Lang("ja").SingleLine()
		})
		if e.Status == domain.StatusPostponed || e.Status == domain.StatusCancelled {
			tag(c, e.Status.Label(lang()), theme.StatusError)
		}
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

// entryDetail is the second line of a list row: artists and venue, or the
// round name.
func (a *App) entryDetail(e domain.Entry) string {
	s := a.artistNames(e.ArtistIDs)
	if e.Detail != "" {
		if s != "" {
			s += "  "
		}
		s += strings.ReplaceAll(e.Detail, " \u00b7 ", "  ")
	}
	if s == "" {
		s = locales.CalendarVenueTba()
	}
	return s
}

func (a *App) entryList(c *ui.Context, evs []domain.Entry, showYear bool) {
	scrollOnMove(c, ui.Scroll(c.Key("agenda-list")).Grow(1).Shrink(1), &a.agendaScroll).Children(func() {
		ui.Column(c).Gap(6).Padding(0, 6, 12, 0).Children(func() {
			var cur domain.Date
			for _, e := range evs {
				if e.Date != cur {
					cur = e.Date
					c.Key(cur)
					label := dayAndWeekday(cur)
					if showYear || cur.Year != a.today().Year {
						label = dayTitle(cur)
					}
					if cur == a.today() {
						label += locales.CalendarTodaySuffix()
					}
					ui.Text(c, label).Font(theme.FontMono).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).Padding(10, 0, 2)
				}
				c.Key(e.ID)
				a.entryRow(c, e)
			}
		})
	})
}

func (a *App) agendaView(c *ui.Context) {
	first, last := a.visibleRange()
	evs := a.entries(first, last)
	if len(evs) == 0 {
		card(c).Grow(1).Children(func() {
			emptyState(c, sceneShows, locales.CalendarEmptyTitle(),
				locales.CalendarEmptyBody(shortDay(first), shortDay(last)))
		})
		return
	}
	caption(c, locales.CalendarRangeCount(shortDay(first), shortDay(last), len(evs)))
	a.entryList(c, evs, false)
}

func (a *App) searchView(c *ui.Context) {
	res := a.searchResults()
	if len(res) == 0 {
		card(c).Grow(1).Children(func() {
			emptyState(c, sceneSearch, locales.CalendarNoResults(), locales.CalendarNoResultsBody())
		})
		return
	}
	a.entryList(c, res, true)
}
