package views

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// lang is the language the views say their messages in: the one MyGo
// resolved from the system or the user's choice.
func lang() string { return i18n.Locale() }

func weekdayName(w time.Weekday) string {
	names := [7]string{
		locales.WeekdayLongSun(), locales.WeekdayLongMon(), locales.WeekdayLongTue(),
		locales.WeekdayLongWed(), locales.WeekdayLongThu(), locales.WeekdayLongFri(),
		locales.WeekdayLongSat(),
	}
	return names[int(w)%7]
}

// weekdayHeaders returns the column titles from theme.WeekStart.
func weekdayHeaders() []string {
	short := [7]string{
		locales.WeekdayShortSun(), locales.WeekdayShortMon(), locales.WeekdayShortTue(),
		locales.WeekdayShortWed(), locales.WeekdayShortThu(), locales.WeekdayShortFri(),
		locales.WeekdayShortSat(),
	}
	out := make([]string, 7)
	for i := range out {
		out[i] = short[(int(theme.WeekStart)+i)%7]
	}
	return out
}

func dateOf(d domain.Date, skeleton string) string {
	return i18n.FormatDate(lang(), d.Time(theme.DisplayZone), i18n.DateOptions{Skeleton: skeleton})
}

// monthTitle is the month's name with its year. The abbreviated month
// ("Oct 2026") is what English writes; zh and ja are unchanged, and the
// short form is what leaves room for the counts in the toolbar.
func monthTitle(d domain.Date) string { return dateOf(d, "yMMM") }

func dayTitle(d domain.Date) string { return dateOf(d, "yMMMMEEEEd") }

func shortDay(d domain.Date) string { return dateOf(d, "MMMd") }

// dayAndWeekday is a day with its weekday: "11月3日 周二", "11月3日(月)"
// or "Tue, Nov 3" — the order and the weekday's form are the language's,
// so they come from the formatter, not from joining two parts.
func dayAndWeekday(d domain.Date) string { return dateOf(d, "MMMdE") }

func yearDayAndWeekday(d domain.Date) string { return dateOf(d, "yMMMdE") }

// showDateLabel includes the year whenever the tour crosses year boundaries
// or the show falls outside the current year.
func (a *App) showDateLabel(d domain.Date, crossYear bool) string {
	if crossYear || d.Year != a.today().Year {
		return yearDayAndWeekday(d)
	}
	return dayAndWeekday(d)
}

func showsCrossYear(events []domain.PublicEvent) bool {
	year := 0
	for _, ev := range events {
		if ev.StartDate.Year == 0 {
			continue
		}
		if year == 0 {
			year = ev.StartDate.Year
		} else if ev.StartDate.Year != year {
			return true
		}
	}
	return false
}

// nextDay is a day still ahead, as the artist list says it: "1月15日",
// with the year once it is not this year's.
func (a *App) nextDay(d domain.Date) string {
	if d.Year != a.today().Year {
		return dateOf(d, "yMMMd")
	}
	return shortDay(d)
}

func weekTitle(d domain.Date) string {
	s := d.WeekStart(theme.WeekStart)
	e := s.AddDays(6)
	end := ""
	switch {
	case s.Year != e.Year:
		end = dateOf(e, "yMMMd")
	case s.Month != e.Month:
		end = dateOf(e, "MMMd")
	default:
		end = dateOf(e, "d")
	}
	return locales.DateRange(dateOf(s, "yMMMd"), end)
}

func (a *App) title() string {
	switch a.section {
	case SectionArtists:
		return locales.NavArtists()
	case SectionSources:
		return locales.NavSources()
	case SectionSettings:
		return locales.NavSettings()
	}
	switch Mode(a.mode) {
	case ModeWeek:
		return weekTitle(a.cursor)
	case ModeDay:
		return dayTitle(a.cursor)
	case ModeAgenda:
		return locales.CalendarFromDate(shortDay(a.cursor))
	}
	return monthTitle(a.cursor)
}

func (a *App) artistNames(ids []string) string {
	var out string
	for _, id := range ids {
		if ar, ok := a.snap.Artist(id); ok {
			if out != "" {
				out += " / "
			}
			out += ar.Name
		}
	}
	return out
}

// momentLabel is "11月3日 周二 23:59", or the catalog's "TBA".
func momentLabel(m *domain.Moment) string {
	if m == nil {
		return locales.CommonTba()
	}
	s := dayAndWeekday(m.Date)
	if m.Clock != nil {
		s += " " + m.Clock.String()
	}
	return s
}

// stamp formats a publish or fetch time.
func stamp(t time.Time) string {
	if t.IsZero() {
		return locales.CommonUnknown()
	}
	return t.In(theme.DisplayZone).Format("2006-01-02 15:04")
}

// shortStamp formats a compact publish or fetch time (MM-DD HH:MM).
func shortStamp(t time.Time) string {
	if t.IsZero() {
		return locales.CommonUnknown()
	}
	return t.In(theme.DisplayZone).Format("01-02 15:04")
}

// relativeUpdated formats how long ago a source announcement was fetched/updated.
func relativeUpdated(t, now time.Time) string {
	if t.IsZero() {
		return locales.CommonUnknown()
	}
	d := now.Sub(t)
	if d < time.Minute {
		return locales.InspectorUpdatedJustNow()
	}
	if d < time.Hour {
		return locales.InspectorUpdatedMinutes(int(d / time.Minute))
	}
	if d < 24*time.Hour {
		return locales.InspectorUpdatedHours(int(d / time.Hour))
	}
	return locales.InspectorUpdatedDays(int(d / (24 * time.Hour)))
}

// countdown says how far a moment is from now: "还有 3 天", "今天", "已过".
func countdown(m *domain.Moment, now time.Time) string {
	if m == nil {
		return ""
	}
	at := m.Time(theme.DisplayZone)
	if m.Clock == nil {
		at = at.Add(24*time.Hour - time.Second)
	}
	if at.Before(now) {
		return locales.CalendarPast()
	}
	days := domain.DateOf(now, theme.DisplayZone).DaysUntil(m.Date)
	if days == 0 {
		if m.Clock != nil {
			return locales.CalendarCountdownHours(int(at.Sub(now).Hours() + 0.5))
		}
		return locales.CommonToday()
	}
	return locales.CalendarCountdownDays(days)
}

func eventTypeLabel(t domain.EventType) string {
	switch t {
	case domain.TypeFestival:
		return locales.EventTypeFestival()
	case domain.TypeEvent:
		return locales.EventTypeEvent()
	}
	return locales.EventTypeSolo()
}

// joinMeta keeps metadata visually separate without adding punctuation.
func joinMeta(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "  ")
}

// formatVenueLine joins a venue label with a localized prefecture when known.
func formatVenueLine(venue, pref string) string {
	if pref == "" {
		return venue
	}
	return joinMeta(venue, prefLabel(pref))
}

// formatLinkAction renders an inline navigation link consistently.
func formatLinkAction(label string) string { return label + " →" }

// formatBullet formats a secondary list item consistently.
func formatBullet(text string) string { return "– " + text }

func (a *App) stageShowMoment(ev domain.PublicEvent) string {
	s := compactDate(ev.StartDate) + " " + weekdayShortAt(ev.StartDate.Time(theme.DisplayZone).Weekday())
	if ev.StartAt != nil {
		return joinMeta(s, ev.StartAt.String())
	}
	return joinMeta(s, locales.CalendarTimeTba())
}

func compactDate(d domain.Date) string {
	return fmt.Sprintf("%02d.%02d.%02d", d.Year%100, d.Month, d.Day)
}

func compactMoment(m *domain.Moment) string {
	if m == nil {
		return locales.CommonTba()
	}
	s := compactDate(m.Date)
	if m.Clock != nil {
		s += " " + m.Clock.String()
	}
	return s
}

func weekdayShortAt(w time.Weekday) string {
	short := [7]string{
		locales.WeekdayShortSun(), locales.WeekdayShortMon(), locales.WeekdayShortTue(),
		locales.WeekdayShortWed(), locales.WeekdayShortThu(), locales.WeekdayShortFri(),
		locales.WeekdayShortSat(),
	}
	return short[int(w)%7]
}

func stageVenueText(ev domain.PublicEvent) string {
	if ev.VenueName != "" {
		return ev.VenueName
	}
	if ev.Title != "" {
		return ev.Title
	}
	return locales.CalendarVenueTba()
}
