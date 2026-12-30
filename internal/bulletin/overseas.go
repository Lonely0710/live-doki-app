package bulletin

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

var (
	taipeiBlock  = regexp.MustCompile(`演出時間[:： ]*([^|｜]{1,240})[｜|]?演出地點[:： ]*台北小巨蛋`)                            // i18n:ignore promoter text
	taipeiRow    = regexp.MustCompile(`(\d{4}年\d{1,2}月\d{1,2}日)[（(].[)）]\s*(\d\d?:\d\d)開場\s*/\s*(\d\d?:\d\d)開演`) // i18n:ignore promoter text
	keedanPost   = regexp.MustCompile(`^https://keedan\.com/track/20\d\d/\d\d/\d\d/[-\w]+/$`)
	o2Listing    = regexp.MustCompile(`(?i)` + dateUK + ` Doors:\s*` + ampm + `(?:\s+(?:Show starts|Show time|Start):\s*` + ampm + `)?`)
	mexicoVenue  = regexp.MustCompile(`^https://www\.ocesa\.com\.mx/todos-los-eventos/[-a-z0-9]+-ae\d+$`)
	mexicoTicket = regexp.MustCompile(`^https://www\.ticketmaster\.com\.mx/[-a-z0-9]+/event/[A-F0-9]+$`)
)

func taipeiSlot(text, title string, d domain.Date) []string {
	_, body, ok := strings.Cut(text, title)
	if !ok {
		return nil
	}
	list := taipeiBlock.FindAllStringSubmatch(body, -1)
	if len(list) != 1 {
		return nil
	}
	var row []string
	for _, m := range taipeiRow.FindAllStringSubmatch(list[0][1], -1) {
		if m[1] != jp(d) {
			continue
		}
		if row != nil {
			return nil
		}
		row = m
	}
	return row
}

// Require the promoter's date-by-date block in two publications. The
// official Facebook post may require login, so keep the secondary flag.
func (r reader) taipei(t task, c *domain.ScheduleCheck) error {
	name := strings.Replace(t.e.Tour, "Asia Tour", "ASIA TOUR", 1)
	title := name + " in TAIPEI"
	refs, err := r.references(t, name, "台北小巨蛋") // i18n:ignore venue
	if err != nil {
		return err
	}
	x := taipeiSlot(refs.text, title, c.Date)
	if x == nil || !strings.Contains(refs.text, "大鴻藝術") || !slices.ContainsFunc(refs.links, func(s string) bool { return strings.HasPrefix(s, "https://www.facebook.com/share/p/") }) { // i18n:ignore promoter
		return errNoMatch
	}
	const base = "https://keedan.com/track/"
	index, err := r.page(base + "tag/" + slug(t.artist) + "/")
	if err != nil {
		return err
	}
	for _, m := range anchorRE.FindAllStringSubmatch(index.Text, -1) {
		u, ok := trusted(base, m[1])
		if !ok || !keedanPost.MatchString(u) || !strings.Contains(u, "/"+slug(t.artist)+"-") || !strings.Contains(u, fmt.Sprint(c.Date.Year)) {
			continue
		}
		if c.URL != "" && c.URL != u {
			return errNoMatch
		}
		c.URL = u
	}
	if c.URL == "" {
		return errNoMatch
	}
	p, err := r.page(c.URL)
	if err != nil {
		return err
	}
	y := taipeiSlot(flat(p.Text), title, c.Date)
	if y == nil || x[2] != y[2] || x[3] != y[3] {
		return errNoMatch
	}
	loc, err := time.LoadLocation("Asia/Taipei")
	if err != nil {
		return err
	}
	c.Open, c.Start = stamp(c.Date, x[2], loc), stamp(c.Date, x[3], loc)
	if c.Open == nil || c.Start == nil || !c.Open.Before(*c.Start) {
		return errNoMatch
	}
	c.NeedsReview = true
	c.Text = title + " | " + x[0] + " | Asia/Taipei\n" + refs.trace()
	return nil
}

func (r reader) london(t task, c *domain.ScheduleCheck, res *Result) error {
	query, _, _ := strings.Cut(t.a.Title, " / ")
	refs, err := r.references(t, query, "The O2 Arena")
	if err != nil {
		res.Warnings = append(res.Warnings, err.Error())
	}
	c.URL = "https://www.theo2.co.uk/events/detail/" + slug(international(t.artist))
	p, err := r.page(c.URL)
	if err != nil {
		return err
	}
	text := flat(p.Text)
	if !strings.Contains(text, "The O2 arena") || !strings.Contains(normalize.Key(text), normalize.Key(t.a.Title)) {
		return errNoMatch
	}
	for _, m := range o2Listing.FindAllStringSubmatch(text, -1) {
		if !dayMatches(c.Date, m[1]) {
			continue
		}
		if c.Text != "" {
			return errNoMatch
		}
		c.Text = t.a.Title + " | The O2 arena | " + m[0] + " | Europe/London"
		if slices.Contains(refs.links, c.URL) {
			c.Text += "\n" + refs.trace()
		}
		// The schema startDate and the iCal entry can both denote doors.
		// Keep doors in the evidence until a show time establishes the JST date.
		if m[3] != "" {
			loc, err := time.LoadLocation("Europe/London")
			if err != nil {
				return err
			}
			c.Open, c.Start = stamp(c.Date, m[2], loc), stamp(c.Date, m[3], loc)
			if c.Start == nil || c.Open == nil || !c.Open.Before(*c.Start) {
				return errNoMatch
			}
		}
	}
	if c.Text == "" {
		return errNoMatch
	}
	return nil
}

// Follow the artist's own promoter link and require the same venue,
// artist and day. The promoter currently emits 00:00 and 23:59 placeholders.
// Resolve the local MusicEvent via a regional calendar, without requesting
// or monitoring Ticketmaster pages. Retain the linked ticket as a reference.
func (r reader) mexico(t task, c *domain.ScheduleCheck) error {
	const base = "https://www.ocesa.com.mx/todos-los-eventos/"
	const venue = "Palacio de los Deportes"
	name := international(t.artist)
	if !strings.HasPrefix(t.a.URL, "https://reissuerecords.net/") {
		return errNoMatch
	}
	root, err := r.page(t.a.URL)
	if err != nil {
		return err
	}
	var parent string
	for _, m := range anchorRE.FindAllStringSubmatch(root.Text, -1) {
		u, ok := trusted(base, m[1])
		if !ok || !strings.HasPrefix(u, base+slug(name)+"-") || !mexicoVenue.MatchString(u) {
			continue
		}
		if parent != "" && u != parent {
			return errNoMatch
		}
		parent = u
	}
	if parent == "" {
		return errNoMatch
	}
	show, err := r.page(parent)
	if err != nil {
		return err
	}
	body := flat(show.Text)
	label := c.Date.Time(time.UTC).Format("1/2/06")
	if !strings.Contains(body, venue) || !strings.Contains(body, "Mexico City") || !strings.Contains(body, label+" ") || !strings.Contains(strings.ToLower(body), strings.ToLower(name)) {
		return errNoMatch
	}
	const directory = "https://japan-pulse.com/conciertos/"
	u, err := r.find(strings.TrimSuffix(directory, "/"), directory, name, c.Date)
	if err != nil {
		return err
	}
	detail, err := r.page(u)
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return err
	}
	for _, m := range eventSchema.FindAllStringSubmatch(detail.Text, -1) {
		var ev struct {
			Type                              string `json:"@type"`
			Name, URL, StartDate, EventStatus string
			Location                          struct {
				Name    string
				Address struct{ AddressCountry string }
			}
			Offers struct{ URL string }
		}
		if json.Unmarshal([]byte(m[1]), &ev) != nil || ev.Type != "MusicEvent" || ev.EventStatus != "https://schema.org/EventScheduled" ||
			ev.URL != u || ev.Location.Name != venue || ev.Location.Address.AddressCountry != "MX" || normalize.Key(ev.Name) != normalize.Key(t.a.Title) ||
			!mexicoTicket.MatchString(ev.Offers.URL) || !strings.HasPrefix(ev.Offers.URL, "https://www.ticketmaster.com.mx/"+slug(name)+"-") {
			continue
		}
		x, err := time.Parse(time.RFC3339, ev.StartDate)
		if err != nil || domain.DateOf(x, loc) != c.Date || x.Format("15:04") == "23:59" || x.Format("-0700") != x.In(loc).Format("-0700") || c.Start != nil {
			return errNoMatch
		}
		c.Start = stamp(c.Date, x.Format("15:04"), loc)
		c.URL = u
		c.NeedsReview = true
		c.Text = ev.Name + " | " + venue + " | startDate " + ev.StartDate + "\n" + parent + "\n" + ev.Offers.URL
	}
	if c.Start == nil {
		return errNoMatch
	}
	return nil
}
