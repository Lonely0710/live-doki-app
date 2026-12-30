package parser

import (
	"regexp"
	"strings"
	"time"

	"livedoki/internal/normalize"
)

var (
	pendingCity   = regexp.MustCompile(`(?i)\s+([^\s]{1,32})\s+(?:TBA|未定|会場未定)$`)
	cancelledStop = regexp.MustCompile(`^「([^」]+)」([^\s「」]+)公演(?:開催)?中止(?:のお知らせ|について)?$`)
	cancelledDays = regexp.MustCompile(`(20\d\d)年(\d{1,2})月(\d{1,2}日(?:[・、]\d{1,2}日)*)に開催を予定しておりました「([^」]+)」([^\s「」]+)公演[^。]{0,80}開催を中止(?:させていただくこととなりました|いたします|します)`)
)

// PendingCity preserves the city label for matching, never as a venue.
func PendingCity(e Event) string {
	if e.Venue != "" || e.StartAt != nil {
		return ""
	}
	if m := pendingCity.FindStringSubmatch(normalize.Text(e.Line)); m != nil {
		return m[1]
	}
	return ""
}

// CancellationLine binds the explicit cancellation sentence to both its
// heading and the original stop. Refund dates and other cities do not count.
func CancellationLine(e Event, title, text string) string {
	city := PendingCity(e)
	m := cancelledStop.FindStringSubmatch(normalize.Text(title))
	if city == "" || e.Tour == "" || m == nil || m[2] != city || normalize.Key(m[1]) != normalize.Key(e.Tour) {
		return ""
	}
	for _, d := range cancelledDays.FindAllStringSubmatch(strings.ReplaceAll(normalize.Text(text), "\n", ""), -1) {
		if normalize.Key(d[4]) != normalize.Key(e.Tour) || d[5] != city || normalize.Atoi(d[1]) != e.Date.Year || time.Month(normalize.Atoi(d[2])) != e.Date.Month {
			continue
		}
		for _, day := range strings.FieldsFunc(d[3], func(c rune) bool { return c == '・' || c == '、' }) {
			if normalize.Atoi(strings.TrimSuffix(day, "日")) == e.Date.Day {
				return d[0]
			}
		}
	}
	return ""
}
