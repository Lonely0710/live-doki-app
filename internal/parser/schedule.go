package parser

import (
	"regexp"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

var (
	splitScheduleDate = regexp.MustCompile(`^(20\d\d)\s+(\d{1,2}\.\d{1,2}\s*\([A-Za-z]{3}\))$`)
	cityHeading       = regexp.MustCompile(`^[A-Z]{3,15}$`)
	festivalRange     = regexp.MustCompile(`^【公演日】(20\d\d年)\d{1,2}月.*~`)
	performerDay      = regexp.MustCompile(`出演は(\d{1,2}月\d{1,2}日\([^)]+\))`)
	ordinalClock      = regexp.MustCompile(`^公演(\d+)日目\s+(\d{1,2}:\d\d)\s*/\s*(\d{1,2}:\d\d)$`)
	weekdayClock      = regexp.MustCompile(`(?:^|\s)([日月火水木金土](?:[,・、][日月火水木金土])*)\s*:\s*(\d{1,2}:\d\d)\s*/\s*(\d{1,2}:\d\d)`)
	showDayClock      = regexp.MustCompile(`^(\d{1,2})日\([日月火水木金土][^)]*\)\s*:\s*(.+)$`)
	zonedClock        = regexp.MustCompile(`(?i)^(\d{1,2}:\d\d)\s*(AM|PM)\s*/\s*(\d{1,2}:\d\d)\s*(AM|PM)\s*\[(ICT|SGT|JST|KST|HKT)\]$`)
	scheduleIndex     = regexp.MustCompile(`^\d{1,3}\s+(\d{1,2}月\d{1,2}日\([^)]+\).*開場.*開演.*)$`)
	closingTime       = regexp.MustCompile(`^\d{1,2}:\d\d\s*(?:まで|[~-]\s*\d{1,2}[月/.]|[~-]$)`)
	endingClock       = regexp.MustCompile(`\d{1,2}時(?:半|\d{1,2}分)?頃?終演予定`)
	inlineField       = regexp.MustCompile(`^【(会場|公演日|日時)】\s*(.+)$`)
	saleOfGoods       = regexp.MustCompile(`(?:抽選販売限定\d+点|商品のお届け|グッズ抽選販売)`)
)

// A time table sometimes follows a whole list of paired dates. Apply a
// day number only when every stop actually has that many consecutive
// dates at the same venue; a single added show must not shift the pairs.
func (p *state) ordinalTimes(lines []string) {
	if len(lines) < 4 || lines[0] != "【OPEN/START】" || lines[1] != "全日程" {
		return
	}
	var pairs [][2]*domain.Clock
	for _, line := range lines[2:] {
		m := ordinalClock.FindStringSubmatch(line)
		if m == nil {
			break
		}
		o, ok := normalize.ParseClock(m[2])
		s, valid := normalize.ParseClock(m[3])
		if !ok || !valid || normalize.Atoi(m[1]) != len(pairs)+1 || o.Minutes() > s.Minutes() {
			return
		}
		pairs = append(pairs, [2]*domain.Clock{&o, &s})
	}
	n := len(pairs)
	if n < 2 || len(p.res.Events)%n != 0 {
		return
	}
	for i, e := range p.res.Events {
		first := p.res.Events[i-i%n]
		if e.Venue == "" || e.Venue != first.Venue || e.Date != first.Date.AddDays(i%n) || e.Line != first.Line {
			return
		}
	}
	for i := range p.res.Events {
		e := &p.res.Events[i]
		if e.OpenAt == nil && e.StartAt == nil {
			e.OpenAt, e.StartAt = pairs[i%n][0], pairs[i%n][1]
		}
	}
}

// These rows belong only to the date block directly above them. The
// announcement's time zone is honored when explicitly stated.
func (p *state) dayTimes(l string) bool {
	if len(p.last) == 0 || p.since > 5 {
		return false
	}
	assign := func(e *Event, o, s *domain.Clock) {
		if e.OpenAt == nil && e.StartAt == nil && o != nil && s != nil && o.Minutes() <= s.Minutes() {
			e.OpenAt, e.StartAt = o, s
		}
	}
	if m := showDayClock.FindStringSubmatch(l); m != nil {
		o, s, ok := times(m[2])
		if !ok {
			return false
		}
		for _, i := range p.last {
			if e := &p.res.Events[i]; e.Date.Day == normalize.Atoi(m[1]) {
				assign(e, o, s)
			}
		}
		return true
	}
	if rows := weekdayClock.FindAllStringSubmatch(l, -1); len(rows) > 0 {
		for _, m := range rows {
			o, ok := normalize.ParseClock(m[2])
			s, valid := normalize.ParseClock(m[3])
			if !ok || !valid {
				continue
			}
			for _, i := range p.last {
				e := &p.res.Events[i]
				if strings.ContainsRune(m[1], []rune("日月火水木金土")[e.Date.Weekday()]) {
					assign(e, &o, &s)
				}
			}
		}
		return true
	}
	if m := zonedClock.FindStringSubmatch(l); m != nil {
		o, ok := parseClockAMPM(m[1], m[2])
		s, valid := parseClockAMPM(m[3], m[4])
		offset := map[string]int{"ICT": 7, "SGT": 8, "HKT": 8, "KST": 9, "JST": 9}[strings.ToUpper(m[5])]
		o.Hour += 9 - offset
		s.Hour += 9 - offset
		if ok && valid && s.Hour < 24 {
			for _, i := range p.last {
				assign(&p.res.Events[i], &o, &s)
			}
		}
		return true
	}
	return false
}

var (
	appearanceDate = regexp.MustCompile(`(?:は[、 ]*|出演日(?:時)?[: ]*)(?:20\d\d年)?(\d{1,2})[月/](\d{1,2})日?(?:\([^)]+\))?([^。]{0,50})`)
	stageTime      = regexp.MustCompile(`(?i)(?:[a-z]+\s+stage\s*)?(\d{1,2}:\d\d)\s*~`)
)

// Prefer the artist's actual appearance over the gates or the first act
// of a multi-day festival. Match the month and day to an explicit schedule,
// never extrapolate other dates from the festival's full span.
func (p *state) festivalSlots(lines []string) {
	if len(p.res.Events) == 0 {
		return
	}
	slots := map[[2]int]*domain.Clock{}
	for _, l := range lines {
		if !strings.Contains(l, "出演") {
			continue
		}
		for _, m := range appearanceDate.FindAllStringSubmatch(l, -1) {
			if !containsAny(m[3], "出演", "STAGE") && !containsAny(l, "出演は", "出演日:", "出演日時:") {
				continue
			}
			day := [2]int{normalize.Atoi(m[1]), normalize.Atoi(m[2])}
			if t := stageTime.FindStringSubmatch(m[3]); t != nil {
				if c, ok := normalize.ParseClock(t[1]); ok {
					slots[day] = &c
				}
			} else if _, ok := slots[day]; !ok {
				slots[day] = nil
			}
		}
	}
	if len(slots) == 0 {
		return
	}
	var out []Event
	for _, e := range p.res.Events {
		if c, ok := slots[[2]int{int(e.Date.Month), e.Date.Day}]; ok {
			if c != nil {
				if strings.HasSuffix(strings.ToUpper(e.Venue), " STAGE") {
					continue
				}
				e.StartAt = c
				e.Type = domain.TypeFestival
			}
			out = append(out, e)
		}
	}
	if len(out) > 0 {
		var venues []string
		for _, l := range lines {
			if m := venueLabelRe.FindStringSubmatch(label(l)); m != nil && venueLike(m[1]) {
				venues = append(venues, m[1])
			}
		}
		if len(venues) == 1 {
			pref, v := normalize.SplitPrefecture(venues[0])
			for i := range out {
				if out[i].Venue == "" {
					out[i].setVenue(pref, v, p.msgs)
				}
			}
		}
		p.res.Events = out
	}
}
