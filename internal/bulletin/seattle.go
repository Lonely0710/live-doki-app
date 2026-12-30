package bulletin

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"livedoki/internal/domain"
)

var (
	arenaSlot   = regexp.MustCompile(`(?i)([A-Za-z]+ \d{1,2}, \d{4}) / ` + ampm + `\s+([^|]{1,80})`)
	archiveShow = regexp.MustCompile(`<a href="(/concerts/\d+)"[^>]*><time datetime="(\d{4}-\d\d-\d\d)"`)
)

// Seattle Center supplies a calendar entry, which may start at admission.
// Never promote that time to show time. Only use the open archive's explicit
// Show field when the official calendar corroborates the bill, venue and day.
// Keep the secondary status visible even when restoring from disk.
func (r reader) seattle(c domain.ScheduleCheck, v venue, a string, loc *time.Location) (domain.ScheduleCheck, error) {
	day := c.Date.Time(loc)
	official := v.base + "?events_date=" + day.Format("2006-01") + "-01&events_view=list"
	if p, err := r.page(official); err == nil {
		for _, m := range arenaSlot.FindAllStringSubmatch(flat(p.Text), -1) {
			if dayMatches(c.Date, m[1]) && strings.HasPrefix(strings.ToLower(m[3]), strings.ToLower(a)+" ") {
				c.Start = stamp(c.Date, m[2], loc)
				if c.Start != nil {
					c.URL = official
					c.Text = m[0]
					return c, nil
				}
			}
		}
	}
	if a != "YOASOBI" {
		return c, errNoMatch
	}
	const city = "https://seattlecenter.com/events/event-calendar"
	cal, err := r.page(city + "?date=" + day.Format("01-02-2006"))
	if err != nil {
		return c, err
	}
	detail := city + "/" + slug(a)
	if !strings.Contains(cal.Text, strings.TrimPrefix(detail, "https://seattlecenter.com/")) {
		return c, errNoMatch
	}
	page, err := r.page(detail)
	if err != nil {
		return c, err
	}
	if !strings.Contains(page.Text, "eventStartDate="+c.Date.String()) || !strings.Contains(strings.ToLower(page.Text), strings.ToLower(a+" at "+v.name)) {
		return c, errNoMatch
	}
	const archive = "https://openconcertdb.org"
	listing, err := r.page(archive + "/artists/7767")
	if err != nil {
		return c, err
	}
	for _, link := range archiveShow.FindAllStringSubmatch(listing.Text, -1) {
		if link[2] != c.Date.String() {
			continue
		}
		p, err := r.page(archive + link[1])
		if err != nil {
			return c, err
		}
		s := flat(p.Text)
		if !strings.Contains(s, a+" at "+v.name) {
			continue
		}
		for _, m := range usTime.FindAllStringSubmatch(s, -1) {
			if !dayMatches(c.Date, m[1]) || !strings.Contains(m[0], " Show ") {
				continue
			}
			c.Start = stamp(c.Date, m[2], loc)
			if c.Start == nil {
				return c, errNoMatch
			}
			c.URL = archive + link[1]
			c.Text = fmt.Sprintf("%s | %s | %s | %s | %s | %s", a, v.name, m[0], v.zone, detail, official)
			c.NeedsReview = true
			return c, nil
		}
	}
	return c, errNoMatch
}
