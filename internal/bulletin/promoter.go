package bulletin

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"livedoki/internal/domain"
)

var eventSchema = regexp.MustCompile(`(?is)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)

// An artist's promoter index supplies Event URLs and explicit startDate
// values. A time next to an unlabeled venue listing may instead be doors.
// Live Nation also emits 23:59 on date-only international listings.
func (r reader) promoter(c domain.ScheduleCheck, v venue, artist string, loc *time.Location) (domain.ScheduleCheck, error) {
	const base = "https://www.livenation.com/event/"
	index := "https://www.livenation.com/artist/" + promoterArtists[artist]
	p, err := r.page(index)
	if err != nil {
		return c, err
	}
	for _, m := range eventSchema.FindAllStringSubmatch(p.Text, -1) {
		var ev struct {
			Type                              string `json:"@type"`
			Name, StartDate, URL, EventStatus string
			Location                          struct{ Name string }
		}
		if json.Unmarshal([]byte(m[1]), &ev) != nil || ev.Type != "MusicEvent" || !strings.EqualFold(ev.Location.Name, v.name) ||
			!strings.Contains(strings.ToLower(ev.Name), strings.ToLower(artist)) || !strings.HasSuffix(ev.EventStatus, "EventScheduled") {
			continue
		}
		u, ok := trusted(base, ev.URL)
		x, e := time.Parse(time.RFC3339, ev.StartDate)
		if !ok || e != nil || domain.DateOf(x, loc) != c.Date {
			continue
		}
		_, off := x.Zone()
		_, venueOff := x.In(loc).Zone()
		if off != venueOff || x.Format("15:04") == "23:59" {
			continue
		}
		if c.Start != nil {
			return c, errNoMatch
		}
		c.Start = stamp(c.Date, x.Format("15:04"), loc)
		c.Text = ev.Name + " | " + ev.Location.Name + " | startDate " + ev.StartDate + " | " + index
		c.URL = u
	}
	if c.Start == nil {
		return c, errNoMatch
	}
	return c, nil
}

var promoterArtists = map[string]string{"Kenshi Yonezu": "K8vZ917q7K0/kenshi-yonezu-events"}
