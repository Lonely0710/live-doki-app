package sources

import (
	"regexp"
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

var featureRow = regexp.MustCompile(`(20\d\d)年(\d{1,2})月(\d{1,2})日\([月火水木金土日祝・]+\)\s*(?:開場|OPEN)\s*(\d\d?:\d\d)\s*/?\s*(?:開演|START)\s*(\d\d?:\d\d)`) // i18n:ignore Japanese schedule

// DatedShowLine selects the original OPEN/START text under a venue
// header, before the Sony feed drops its repeated tour description.
// The two clocks are kept together and never borrowed from a sibling day.
func DatedShowLine(text, venue string, d domain.Date) (row, open, start string) {
	if normalize.Key(venue) == "" {
		return
	}
	active := false
	for _, line := range strings.Split(normalize.Text(text), "\n") {
		if line == "" {
			continue
		}
		m := featureRow.FindStringSubmatch(line)
		if m == nil {
			active = normalize.Key(line) == normalize.Key(venue)
			continue
		}
		if !active || normalize.Atoi(m[1]) != d.Year || normalize.Atoi(m[2]) != int(d.Month) || normalize.Atoi(m[3]) != d.Day {
			continue
		}
		o, oe := time.Parse("15:04", m[4])
		s, se := time.Parse("15:04", m[5])
		if row != "" || oe != nil || se != nil || !o.Before(s) || len(featureRow.FindAllString(line, -1)) != 1 {
			return "", "", ""
		}
		row, open, start = m[0], m[4], m[5]
	}
	return
}
