package bulletin

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

var (
	liveID     = regexp.MustCompile(`^https://www\.sonymusic\.co\.jp/PR/YOASOBI/live/(\d+)$`)
	kyodoPage  = regexp.MustCompile(`^https://kyodo-osaka\.co\.jp/search/detail/\d+$`)
	dayRow     = regexp.MustCompile(`(20\d\d)[./](\d{1,2})[./](\d{1,2})\s*\([月火水木金土日祝・]+\)`)                                 // i18n:ignore Japanese date
	dayClock   = regexp.MustCompile(`(?i)(?:OPEN|開場)\s*[:：]?\s*(\d{1,2}:\d\d)\s*/?\s*(?:START|開演)\s*[:：]?\s*(\d{1,2}:\d\d)`) // i18n:ignore Japanese schedule
	kyodoClock = regexp.MustCompile(`^(\d{1,2}:\d\d)開場\s*/?\s*(\d{1,2}:\d\d)開演$`)                                            // i18n:ignore Japanese schedule
	jamStart   = regexp.MustCompile(`(?i)(\d\d?:\d\d)\s*[~～-]\s*(?:\d\d?:\d\d)?\s+(.+)$`)
)

// Tour references are independent of clocks. Even when the index has
// no links, regional promoter pages should still be checked.
func (r reader) japanTour(t task, c *domain.ScheduleCheck, res *Result) error {
	id := liveID.FindStringSubmatch(t.a.URL)
	if id == nil {
		return errNoMatch
	}
	refs, err := r.references(t, t.a.Title, t.e.Venue)
	if err != nil {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%s %s %v", t.artist, c.Date, err))
	}
	official := "https://www.yoasobi-music.jp/live/" + id[1]
	c.URL = official
	var section string
	switch c.Venue {
	case "大阪城ホール": // i18n:ignore venue
		const base = "https://kyodo-osaka.co.jp/search/detail/"
		p, err := r.page("https://kyodo-osaka.co.jp/artist/detail/2360")
		if err != nil {
			return err
		}
		for _, m := range anchorRE.FindAllStringSubmatch(p.Text, -1) {
			u, ok := trusted(base, m[1])
			if !ok || !kyodoPage.MatchString(u) || !strings.Contains(flat(m[2]), t.a.Title) {
				continue
			}
			if c.URL != official && c.URL != u {
				return errNoMatch
			}
			c.URL = u
		}
		if c.URL == official {
			return errNoMatch
		}
	case "真駒内セキスイハイムアイスアリーナ": // i18n:ignore venue
		c.URL = "https://wess.jp/" + slug(t.artist) + "/"
	case "横浜アリーナ": // i18n:ignore venue
		c.URL = "https://www.yokohama-arena.co.jp/event/detail/" + slug(t.a.Title)
	default:
		if !slices.Contains(refs.links, official) {
			return errNoMatch
		}
		// This JS page is the same tour as Sony's liveItem, not another
		// announcement. Store the link, never create another event.
		c.Text = t.a.Title + " | " + t.e.Line + "\n" + refs.trace()
		return nil
	}
	p, err := r.page(c.URL)
	if err != nil {
		return err
	}
	body := normalize.Text(flat(p.Text))
	if !strings.Contains(body, t.a.Title) || !strings.Contains(body, c.Venue) {
		return errNoMatch
	}
	switch {
	case strings.HasPrefix(c.URL, "https://wess.jp/"):
		for _, row := range tableRow.FindAllString(p.Text, -1) {
			line := normalize.Text(flat(row))
			if strings.Contains(line, c.Date.Time(domain.Tokyo).Format("2006.01.02")) && strings.Contains(line, c.Venue) {
				if section != "" {
					return errNoMatch
				}
				section = line
			}
		}
	default:
		start := "日時 " // i18n:ignore field
		if strings.Contains(c.URL, "yokohama-arena") {
			start = "日程 " // i18n:ignore field
		}
		_, rest, ok := strings.Cut(body, start)
		if !ok {
			return errNoMatch
		}
		section, _, ok = strings.Cut(rest, " 会場 ") // i18n:ignore field
		if !ok {
			return errNoMatch
		}
	}
	if err := tourDay(c, section); err != nil {
		return err
	}
	c.Text = t.a.Title + " | " + c.Venue + " | " + c.Text
	if refs.page != "" {
		c.Text += "\n" + refs.trace()
	}
	return nil
}

var tableRow = regexp.MustCompile(`(?is)<tr\b[^>]*>.*?</tr>`)

// Bind the clock to a single day. Never use a sibling show, sale or
// enquiry time, even if the two dates share one table cell.
func tourDay(c *domain.ScheduleCheck, section string) error {
	rows := dayRow.FindAllStringSubmatchIndex(section, -1)
	for i, row := range rows {
		part := func(n int) int { return normalize.Atoi(section[row[n*2]:row[n*2+1]]) }
		if part(1) != c.Date.Year || part(2) != int(c.Date.Month) || part(3) != c.Date.Day {
			continue
		}
		if c.Text != "" {
			return errNoMatch
		}
		end := len(section)
		if i+1 < len(rows) {
			end = rows[i+1][0]
		}
		tail := strings.TrimSpace(section[row[1]:end])
		c.Text = strings.TrimSpace(section[row[0]:end])
		clocks := dayClock.FindAllStringSubmatch(tail, -1)
		if len(clocks) == 0 {
			clocks = kyodoClock.FindAllStringSubmatch(tail, -1)
		}
		if len(clocks) > 1 {
			return errNoMatch
		}
		if len(clocks) == 1 {
			c.Open = stamp(c.Date, clocks[0][1], domain.Tokyo)
			c.Start = stamp(c.Date, clocks[0][2], domain.Tokyo)
			if c.Open == nil || c.Start == nil || !c.Open.Before(*c.Start) {
				return errNoMatch
			}
		}
	}
	if c.Text == "" {
		return errNoMatch
	}
	return nil
}

func (r reader) jam(t task, c *domain.ScheduleCheck, res *Result) error {
	refs, err := r.references(t, t.a.Title, t.e.Venue)
	if err != nil {
		res.Warnings = append(res.Warnings, err.Error())
	}
	base := fmt.Sprintf("https://japanjam.jp/%d/", c.Date.Year)
	index := base + "api/get/artist/"
	p, err := r.page(index)
	if err != nil {
		return err
	}
	var listing struct {
		Contents []struct {
			Name    string
			Dates   []string
			Display bool
		}
	}
	day := c.Date.Time(domain.Tokyo).Format("0102")
	if json.Unmarshal(p.Body, &listing) != nil {
		return errNoMatch
	}
	count := 0
	for _, a := range listing.Contents {
		if a.Display && a.Name == t.artist && slices.Contains(a.Dates, day) {
			count++
		}
	}
	if count != 1 {
		return errNoMatch
	}
	c.URL = base + "artist/"
	c.Text = t.a.Title + " | " + t.artist + " | dates " + day + "\n" + index
	if refs.page != "" {
		c.Text += "\n" + refs.trace()
	}
	nav, err := r.page(c.URL)
	if err != nil {
		return err
	}
	for _, link := range anchorRE.FindAllStringSubmatch(nav.Text, -1) {
		if link[1] != fmt.Sprintf("/%d/timetable/", c.Date.Year) || strings.Contains(link[0], "is-disabled") {
			continue
		}
		timetable := base + "timetable/"
		page, err := r.page(timetable)
		if err != nil {
			return err
		}
		// Only an act's own row in the selected day is a performance time.
		// A site-wide START label is the festival gate, not a set.
		_, rest, ok := strings.Cut(page.Text, `id="timetable`+day+`"`)
		if !ok {
			return errNoMatch
		}
		block, _, _ := strings.Cut(rest, "</section>")
		for _, row := range tableRow.FindAllString(block, -1) {
			if m := jamStart.FindStringSubmatch(flat(row)); m != nil && m[2] == t.artist {
				if c.Start != nil {
					return errNoMatch
				}
				c.Start = stamp(c.Date, m[1], domain.Tokyo)
				c.URL = timetable
				c.Text += "\n" + m[0]
			}
		}
		if c.Start == nil {
			return errNoMatch
		}
		break
	}
	return nil
}
