package bulletin

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"livedoki/internal/domain"
)

type venue struct{ name, zone, base, index string }

// Directory roots are deliberately separate from event URLs. Do not follow
// checkout links, even when a venue puts them before its own details.
var venues = []venue{
	{"AsiaWorld-Arena", "Asia/Hong_Kong", "https://www.asiaworld-expo.com/en-us/whats-on/upcoming-events/events/", "https://www.asiaworld-expo.com/en-us/whats-on/upcoming-events/"},
	{"Rod Laver Arena", "Australia/Melbourne", "https://rodlaverarena.com.au/event/", "https://rodlaverarena.com.au/events/"},
	{"Afterpay Arena", "Australia/Sydney", "https://afterpayarena.com.au/event/", ""},
	{"The Star Theatre", "Asia/Singapore", "https://milet.sozolive.asia/", ""},
	{"Singapore Indoor Stadium", "Asia/Singapore", "https://www.thekallang.com.sg/en/things-to-do/events/", "https://www.thekallang.com.sg/sitemap.xml"},
	{"Oakland Arena", "America/Los_Angeles", "https://www.theoaklandarena.com/events/detail/", "https://www.theoaklandarena.com/events"},
	{"Prudential Center", "America/New_York", "https://www.prucenter.com/events/", "https://www.prucenter.com/concerts"},
	{"Scotiabank Arena", "America/Toronto", "https://www.scotiabankarena.com/events/detail/", ""},
	{"TD Garden", "America/New_York", "https://www.tdgarden.com/events/detail/", ""},
	{"Barclays Center", "America/New_York", "https://www.barclayscenter.com/events/detail/", ""},
	{"Hollywood Bowl", "America/Los_Angeles", "https://www.hollywoodbowl.com/events/instances/", "https://www.hollywoodbowl.com/sitemaps/event-instances-1.xml"},
	{"Ziggo Dome", "Europe/Amsterdam", "https://www.ziggodome.nl/", ""},
	{"Kia Forum", "America/Los_Angeles", "https://www.livenation.com/event/", ""},
	{"Accor Arena", "Europe/Paris", "https://www.accorarena.com/en/events-and-tickets/", "https://www.accorarena.com/en/events-and-tickets?view=calendar"},
	{"KSPO DOME", "Asia/Seoul", "https://www.kopis.or.kr/", ""},
	{"INSPIRE ARENA", "Asia/Seoul", "https://www.kopis.or.kr/", ""},
	{"高陽スタジアム", "Asia/Seoul", "https://www.kopis.or.kr/", ""}, // i18n:ignore Japanese venue
	{"Climate Pledge Arena", "America/Los_Angeles", "https://climatepledgearena.com/events/category/concerts/list/", ""},
}

func international(artist string) string {
	if artist == "米津玄師" { // i18n:ignore Japanese schedule data
		return "Kenshi Yonezu"
	}
	return artist
}
func venueFor(t task) (venue, bool) {
	for _, v := range venues {
		if !strings.Contains(strings.ToLower(t.e.Venue), strings.ToLower(v.name)) {
			continue
		}
		switch v.name {
		case "Kia Forum", "Scotiabank Arena":
			if promoterArtists[international(t.artist)] == "" {
				continue
			}
		case "The Star Theatre":
			if !strings.Contains(t.a.RawText, v.base) {
				continue
			}
		}
		return v, true
	}
	return venue{}, false
}

const (
	ampm   = `(\d{1,2}(?::\d{2})?\s*[AP]M)`
	dateUS = `([A-Za-z]+ \d{1,2}, \d{4})`
	dateUK = `(\d{1,2} [A-Za-z]+ \d{4})`
)

var (
	ukTime      = regexp.MustCompile(`(?i)` + dateUK + `(?: \|| EVENT TIME Ticketed Start Time:)?\s*` + ampm)
	usTime      = regexp.MustCompile(`(?i)` + dateUS + `(?: Event Starts| Show)?\s+` + ampm)
	bostonDoors = regexp.MustCompile(`(?i)Doors All doors open at ` + ampm)
	oakDoors    = regexp.MustCompile(`(?i)\(` + ampm + ` Doors\)`)
	sgTime      = regexp.MustCompile(`(?i)Event Time ` + ampm + ` Doors Open Time ` + ampm)
	sgDates     = regexp.MustCompile(`(?i)Event Information Date (\d{1,2})(?: & (\d{1,2}))? ([A-Za-z]+ \d{4}) Location Singapore Indoor Stadium`)
	sozoTime    = regexp.MustCompile(`(?i)` + dateUK + ` \(\w+\) Doors open\s*:\s*` + ampm + ` SGT Show starts\s*:\s*` + ampm + ` SGT Venue:\s*The Star Theatre`)
	startISO    = regexp.MustCompile(`"(?:startDate|date)"\s*:\s*"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d))"`)
	clock12     = regexp.MustCompile(`(?i)^(?:[1-9]|0[1-9]|1[012])(?::[0-5]\d)?[AP]M$`)
)

func dayMatches(d domain.Date, text string) bool {
	for _, layout := range []string{"Jan 2, 2006", "January 2, 2006", "2 Jan 2006", "2 January 2006", "2006.01.02"} {
		if v, err := time.Parse(layout, text); err == nil && domain.DateOf(v, time.UTC) == d {
			return true
		}
	}
	return false
}

func stamp(d domain.Date, clock string, loc *time.Location) *time.Time {
	clock = strings.ToUpper(strings.ReplaceAll(clock, " ", ""))
	layout := "15:04"
	if clock12.MatchString(clock) {
		layout = "3:04PM"
		if !strings.Contains(clock, ":") {
			layout = "3PM"
		}
	}
	v, err := time.Parse(layout, clock)
	if err != nil || v.Hour() == 0 && v.Minute() == 0 {
		return nil
	}
	x := time.Date(d.Year, d.Month, d.Day, v.Hour(), v.Minute(), 0, 0, loc)
	if x.Hour() != v.Hour() {
		return nil
	}
	return &x
}

func (r reader) confirm(t task, v venue) (domain.ScheduleCheck, error) {
	d := t.e.Date
	a := international(t.artist)
	c := domain.ScheduleCheck{Date: d, Venue: t.e.Venue, FetchedAt: r.now}
	loc, err := time.LoadLocation(v.zone)
	if err != nil {
		return c, err
	}

	switch v.name {
	case "Kia Forum", "Scotiabank Arena":
		return r.promoter(c, v, a, loc)
	case "Ziggo Dome":
		return r.ziggo(c, v, a, loc)
	case "INSPIRE ARENA", "高陽スタジアム", "KSPO DOME": // i18n:ignore Japanese schedule data
		return r.kopis(c, v.name, a, loc) // i18n:ignore Japanese venue
	case "Climate Pledge Arena":
		return r.seattle(c, v, a, loc)
	case "The Star Theatre":
		c.URL = v.base
	default:
		switch {
		case v.index != "":
			c.URL, err = r.find(v.index, v.base, a, d)
			if err != nil {
				return c, err
			}
		default:
			c.URL = v.base + slug(a)
		}
	}
	p, err := r.page(c.URL)
	if err != nil {
		return c, err
	}
	body := flat(p.Text)
	name := strings.ToLower(a)
	if !strings.Contains(strings.ToLower(body), name) || !strings.Contains(strings.ToLower(body), strings.ToLower(v.name)) {
		return c, fmt.Errorf("%s %w", c.URL, errNoMatch)
	}
	set := func(text, start, open string) error {
		s := stamp(d, start, loc)
		if s == nil || c.Start != nil && !c.Start.Equal(*s) {
			return errNoMatch
		}
		c.Start = s
		c.Open = stamp(d, open, loc)
		c.Text = a + " | " + v.name + " | " + text + " | " + v.zone
		return nil
	}
	switch v.name {
	case "Singapore Indoor Stadium":
		dates, m := sgDates.FindStringSubmatch(body), sgTime.FindStringSubmatch(body)
		if dates != nil && m != nil && (dayMatches(d, dates[1]+" "+dates[3]) || dayMatches(d, dates[2]+" "+dates[3])) {
			err = set(dates[0]+" "+m[0], m[1], m[2])
		}
	case "The Star Theatre":
		if m := sozoTime.FindStringSubmatch(body); m != nil && dayMatches(d, m[1]) {
			err = set(m[0], m[3], m[2])
		}
	case "Prudential Center", "Accor Arena", "Hollywood Bowl":
		for _, m := range startISO.FindAllStringSubmatch(strings.ReplaceAll(p.Text, "&q;", `"`), -1) {
			x, e := time.Parse(time.RFC3339, m[1])
			if e != nil || domain.DateOf(x, loc) != d {
				continue
			}
			err = set(m[0], x.In(loc).Format("15:04"), "")
			if err != nil {
				break
			}
		}
	default:
		dateTime := usTime
		var doors *regexp.Regexp
		switch v.name {
		case "AsiaWorld-Arena":
			_, body, _ = strings.Cut(body, "Dates And Times")
			body, _, _ = strings.Cut(body, "Location")
			dateTime = ukTime
		case "Rod Laver Arena", "Afterpay Arena":
			body, _, _ = strings.Cut(body, "Add to Calendar")
			dateTime = ukTime
		case "TD Garden":
			doors = bostonDoors
		case "Oakland Arena":
			doors = oakDoors
		}
		for _, m := range dateTime.FindAllStringSubmatch(body, -1) {
			if !dayMatches(d, m[1]) {
				continue
			}
			open, text := "", m[0]
			if doors != nil {
				if o := doors.FindStringSubmatch(body); o != nil {
					open = o[1]
					text += " " + o[0]
				}
			}
			if err = set(text, m[2], open); err != nil {
				break
			}
		}
	}
	if c.Start == nil || err != nil || c.Open != nil && c.Open.After(*c.Start) {
		return c, fmt.Errorf("%s %w", c.URL, errNoMatch)
	}
	return c, nil
}

func (r reader) ziggo(c domain.ScheduleCheck, v venue, a string, loc *time.Location) (domain.ScheduleCheck, error) {
	p, err := r.page(v.base + "api/search/" + url.PathEscape(strings.ToLower(a)))
	if err != nil {
		return c, err
	}
	var list struct {
		ResultsEvents []struct{ ID, ShowDate, PerformerName, ShowState string }
	}
	if err := json.Unmarshal([]byte(p.Text), &list); err != nil {
		return c, err
	}
	for _, ev := range list.ResultsEvents {
		// The arena search response uses UTC without a trailing Z.
		utc, e := time.Parse("2006-01-02 15:04:05", ev.ShowDate)
		x := utc.In(loc)
		if e != nil || ev.ID == "" || !strings.EqualFold(ev.PerformerName, a) || domain.DateOf(x, loc) != c.Date || ev.ShowState == "Cancelled" {
			continue
		}
		if c.Start != nil {
			return c, errNoMatch
		}
		c.URL = v.base + "en/events/" + url.PathEscape(ev.ID) + "/"
		c.Text = ev.PerformerName + " | Ziggo Dome | showDate " + ev.ShowDate + " UTC"
		c.Start = stamp(c.Date, x.Format("15:04"), loc)
	}
	if c.Start == nil {
		return c, errNoMatch
	}
	return c, nil
}

var weekdayTime = regexp.MustCompile(`([일월화수목금토])요일(?:\s*~\s*([일월화수목금토])요일)?\((\d{1,2}:\d{2})\)`)

const kopisIndex = "https://kopis.or.kr:9001/api/pco/por/search/selectConSrhList.json?orderGubun=01&srchIsDetail=Y&pageGugun=list&orderAscYn=DESC&pageRcdPer=30&pageIndex=1&searchWord="

var performanceID = regexp.MustCompile("^PF[0-9]+$")

func (r reader) kopis(c domain.ScheduleCheck, venue, a string, loc *time.Location) (domain.ScheduleCheck, error) {
	if a == "Kenshi Yonezu" {
		a = "요네즈 켄시"
	}
	venueName := map[string]string{"INSPIRE ARENA": "인스파이어", "高陽スタジアム": "고양종합운동장", "KSPO DOME": "KSPO DOME"}[venue] // i18n:ignore Korean venue aliases
	day := c.Date.Time(loc).Format("2006.01.02")
	listing, err := r.page(kopisIndex + url.PathEscape(a))
	if err != nil {
		return c, err
	}
	var index struct {
		Success bool
		Data    struct {
			ResultList []struct{ Mt20ID, PrfNm, Nm, PrfrFcltyNm, PrfPdFrom, PrfPdTo string }
		}
	}
	if err := json.Unmarshal([]byte(listing.Text), &index); err != nil {
		return c, err
	}
	matches := func(title, facility, from, to string) bool {
		return venueName != "" && strings.Contains(facility, venueName) && strings.Contains(strings.ToLower(title), strings.ToLower(a)) && len(from) == 10 && len(to) == 10 && from <= day && day <= to
	}
	key := ""
	for _, item := range index.Data.ResultList {
		if !index.Success || !performanceID.MatchString(item.Mt20ID) || !matches(item.PrfNm, item.PrfrFcltyNm+" "+item.Nm, item.PrfPdFrom, item.PrfPdTo) {
			continue
		}
		if key != "" && key != item.Mt20ID {
			return c, errNoMatch
		}
		key = item.Mt20ID
	}
	if key == "" {
		return c, errNoMatch
	}
	p, err := r.page("https://kopis.or.kr:9001/api/prs/v1/por/db/prfrdb/perfo-infos/" + key + "/null")
	if err != nil {
		return c, err
	}
	var info struct {
		Result struct{ PrfrID, PrfrNm, PrfrFcltyNm, PrfrBgngDt, PrfrEndDt, PrfrTmGdCn string }
	}
	if err := json.Unmarshal([]byte(p.Text), &info); err != nil {
		return c, err
	}
	e := info.Result
	if e.PrfrID != key || !matches(e.PrfrNm, e.PrfrFcltyNm, e.PrfrBgngDt, e.PrfrEndDt) {
		return c, errNoMatch
	}
	weekday := string([]rune("일월화수목금토")[c.Date.Weekday()])
	for _, m := range weekdayTime.FindAllStringSubmatch(e.PrfrTmGdCn, -1) {
		if weekday != m[1] && weekday != m[2] {
			continue
		}
		if c.Start != nil {
			return c, errNoMatch
		}
		c.Start = stamp(c.Date, m[3], loc)
		c.URL = "https://www.kopis.or.kr/por/db/pblprfr/pblprfrView.do?mt20Id=" + key
		c.Text = "KOPIS " + key + " | " + e.PrfrNm + " | " + e.PrfrBgngDt + " ~ " + e.PrfrEndDt + " | " + m[0]
	}
	if c.Start == nil {
		return c, errNoMatch
	}
	return c, nil
}
