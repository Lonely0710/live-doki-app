package bulletin

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
	"livedoki/internal/sources"
)

type fixture map[string]string

func (f fixture) Get(_ context.Context, u string) (*sources.Response, error) {
	s, ok := f[u]
	if !ok {
		return nil, fmt.Errorf("unexpected GET %s", u)
	}
	return &sources.Response{URL: u, Text: s, Body: []byte(s)}, nil
}
func TestVenueCalendar(t *testing.T) {
	const base = "https://www.asiaworld-expo.com/en-us/whats-on/upcoming-events/"
	const link = base + "events/jpop-concert-(m)/"
	f := fixture{base: `<a href="https://other.example/events/milet-2027">milet 2027</a>
 <a href="/en-us/whats-on/upcoming-events/events/milet-2024/">milet 2024</a>
 <a href="/en-us/whats-on/upcoming-events/events/jpop-concert-(m)/?event_type=Concert"><h3>milet Asia Tour 2027 in Hong Kong</h3></a>`,
		link: `milet 23 Oct 2026 at 3pm Dates And Times 24 Jan 2027 8:00 PM Location AsiaWorld-Arena (Hall 1)`}
	r := reader{ctx: t.Context(), get: f}
	tk := task{artist: "milet", e: parser.Event{Venue: "香港 AsiaWorld-Arena", Date: domain.Date{Year: 2027, Month: 1, Day: 24}}}
	v, _ := venueFor(tk)
	c, err := r.confirm(tk, v)
	if err != nil || c.URL != link || c.Start.In(domain.Tokyo).Hour() != 21 {
		t.Fatalf("%+v %v", c, err)
	}
	f[link] = strings.ReplaceAll(f[link], "8:00 PM", "8:00 PM 24 Jan 2027 9:00 PM")
	if _, err := r.confirm(tk, v); err == nil {
		t.Fatal("accepted conflicting times")
	}
	f[link] = strings.ReplaceAll(f[link], "Jan 2027", "Jan 2028")
	if _, err := r.confirm(tk, v); err == nil {
		t.Fatal("accepted a different year")
	}
}
func TestKoreanWeekdays(t *testing.T) {
	f := fixture{kopisIndex + url.PathEscape("요네즈 켄시"): `{"success":true,"data":{"resultList":[{"mt20Id":"PF304185","prfNm":"요네즈 켄시 내한공연","prfrFcltyNm":"인스파이어 아레나","prfPdFrom":"2027.01.14","prfPdTo":"2027.01.17"}]}}`, "https://kopis.or.kr:9001/api/prs/v1/por/db/prfrdb/perfo-infos/PF304185/null": `{"result":{"prfrId":"PF304185","prfrNm":"요네즈 켄시 내한공연","prfrFcltyNm":"인스파이어 아레나","prfrBgngDt":"2027.01.14","prfrEndDt":"2027.01.17","prfrTmGdCn":"목요일(19:30)<br />토요일 ~ 일요일(19:00)"}}`}
	r := reader{ctx: t.Context(), get: f}
	for i, want := range []string{"19:30", "", "19:00", "19:00", ""} {
		tk := task{artist: "米津玄師", e: parser.Event{Venue: "Seoul INSPIRE ARENA", Date: domain.Date{Year: 2027, Month: 1, Day: 14 + i}}}
		v, _ := venueFor(tk)
		c, err := r.confirm(tk, v)
		if want == "" && err == nil || want != "" && (err != nil || c.Start.Format("15:04") != want) {
			t.Fatalf("%d: %+v %v", i, c, err)
		}
	}
}
func TestTimetableColumns(t *testing.T) {
	rows := []box{{"23:30～", 0.15, 0.66}, {"23:35～", 0.36, 0.668}, {"なとり", 0.364, 0.681}, {"23:40～", 0.57, 0.67}}
	if got := slot("cdj", rows, "なとり"); got != "23:35" {
		t.Fatal(got)
	}
	rows = append(rows, box{"23:55～", 0.36, 0.667})
	if slot("cdj", rows, "なとり") != "" {
		t.Fatal("accepted conflicting OCR")
	}
	if slot("rsr", []box{{"16:50-", 0.76, 0.37}, {"『ユイカ』", 0.81, 0.39}}, "『ユイカ』") != "16:50" {
		t.Fatal("outer column")
	}
}
func TestTourAndMatinee(t *testing.T) {
	f := fixture{"https://atarayo-jp.com/": `<a href="/contents/tour/asia_tour2026">link</a><a href="/contents/tour/asia_tour2026_movie">video</a>`,
		tourBase + "asia_tour2026": "あたらよ ASIA TOUR 2026『夕立が去ったその後で』 大阪公演 ［日程］2026年8月22日(Sat) OPEN 17:30 / START 18:00 ［会場］心斎橋 Music Club JANUS 東京公演 ［日程］2026年9月18日(Fri) OPEN 18:00 / START 19:00 ［会場］Spotify O-EAST 香港公演 ［日程］2026年10月19日(Mon) ［会場］PORTAL - TICKET -",
		filmPage:                   "milet SCHEDULE 日程 2026年8月1日(土) 昼公演11:30 開場 / 13:00 開演 夜公演16:30 開場 / 18:00 開演 会場 パシフィコ横浜 国立大ホール Google map"}
	r := reader{ctx: t.Context(), get: f}
	tour, err := r.tours()
	if err != nil || len(tour.Pages) != 1 || strings.Count(tour.Pages[0].RawText, "START") != 2 {
		t.Fatalf("%+v %v", tour, err)
	}
	film, err := r.film(task{artist: "milet", e: parser.Event{Date: domain.Date{Year: 2026, Month: 8, Day: 1}, Venue: "パシフィコ横浜 国立大ホール", Prefecture: "神奈川"}})
	if err != nil || len(film.Pages) != 1 {
		t.Fatal(err)
	}
	p := parser.Parse(parser.Input{Text: film.Pages[0].RawText, Schedule: true})
	if len(p.Events) != 2 || p.Events[0].StartAt.Hour != 13 || p.Events[1].StartAt.Hour != 18 {
		t.Fatalf("%+v", p)
	}
}
func TestGuardTime(t *testing.T) {
	d := domain.Date{Year: 2027, Month: 2, Day: 6}
	for _, s := range []string{"00:00", "24:00", "8:99 PM", "12:00 AM", "TBC"} {
		if stamp(d, s, time.UTC) != nil {
			t.Fatal(s)
		}
	}
}
