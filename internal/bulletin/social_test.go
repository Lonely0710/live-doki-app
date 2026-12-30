package bulletin

import (
	"livedoki/internal/domain"
	"livedoki/internal/parser"
	"strings"
	"testing"
	"time"
)

func TestPublicLinksAndOfficialFeature(t *testing.T) {
	const title = "YOASOBI 2MAN ARENA TOUR 2027"
	const live = "https://www.yoasobi-music.jp/live/56034"
	const feature = "https://www.yoasobi-music.jp/special/example/"
	const tweet = "https://x.com/YOASOBI_staff/status/2129531316689326395"
	const feed = "https://note.com/hashtag/YOASOBI/rss"
	for _, raw := range []string{"http://x.com/YOASOBI_staff/status/2129531316689326395", "https://x.com/YOASOBI_staff2/status/2129531316689326395", "https://x.com.evil.example/YOASOBI_staff/status/2129531316689326395", tweet + "/photo/1", "https://user@x.com/YOASOBI_staff/status/2129531316689326395"} {
		if socialLink(raw, "YOASOBI_staff", "", false) != "" {
			t.Fatal(raw)
		}
	}
	const index = publicIndex + "/actors/YOASOBI/56723/events"
	const entry = publicIndex + "/events/503151"
	const listing = `<div class="date"><p>2027-11-30 (火)</p></div><h4><a href="/events/503151">YOASOBI 2MAN ARENA TOUR 2027 福岡公演 1日目</a></h4><a href="/places/9">マリンメッセ福岡A館</a>`
	f := fixture{
		index: listing + listing,
		entry: `<h1>YOASOBI 2MAN ARENA TOUR 2027</h1><div>開催日時 2027-11-30 (火) 時間 開場 17:00 開演 18:00 開催場所 マリンメッセ福岡A館</div><a href="/actors/YOASOBI/56723">YOASOBI</a><td>関連リンク</td><td><a href="` + live + `">link</a></td>`,
		feed:  `<rss><channel><item><title>YOASOBI 2MAN ARENA TOUR 2027</title><description><![CDATA[<a href="` + tweet + `?s=20">post</a><a href="https://twitter.com/yoasobi_staff/status/2129531316689326395">same</a><a href="https://x.com/fan/status/2129531316689326395">fan</a>]]></description></item><item><title>SUPER PLANET</title><description>https://www.yoasobi-music.jp/special/wrong/</description></item></channel></rss>`,
	}
	r := reader{ctx: t.Context(), get: f, now: time.Date(2026, 12, 30, 0, 0, 0, 0, domain.Tokyo)}
	tk := task{artist: "YOASOBI", a: domain.PublicAnnouncement{URL: "https://www.sonymusic.co.jp/PR/YOASOBI/live/56034", Title: title, SourceID: "official-yoasobi"}, e: parser.Event{Date: domain.Date{Year: 2027, Month: 11, Day: 30}, Venue: "マリンメッセ福岡 A館", Prefecture: "福岡", Line: "2027.11.30(火) 福岡県 マリンメッセ福岡 A館"}}
	res, err := r.followUp(tk)
	if err != nil || len(res.Checks) != 1 || len(res.Pages) != 0 || len(res.Warnings) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	c := res.Checks[0].Proof
	if !c.DateOnly || c.Start != nil || c.URL != live {
		t.Fatalf("%+v", c)
	}
	profile := domain.Artist{Name: tk.artist, OfficialURL: "https://www.yoasobi-music.jp/", XAccounts: []string{"YOASOBI_staff"}}
	plan := searchPlan{parent: tk.a, query: title, title: title, missing: true, events: []parser.Event{tk.e}}
	found, err := r.discover(plan, profile)
	if err != nil || len(found.Lookups) != 1 || found.Lookups[0].Result.Post != tweet || len(found.Checks) > 0 {
		t.Fatalf("%+v %v", found, err)
	}
	f[feed] = strings.Replace(f[feed], "post</a>", "post</a> "+feature+" ", 1)
	f[feature] = title + "<p>マリンメッセ福岡A館</p><p>2027年11月30日(火) 開場 17:30 開演 18:30</p><p>2027年12月1日(水) 開場 18:30 開演 19:30</p>"
	res, err = r.discover(plan, profile)
	if err != nil || len(res.Checks) != 1 || res.Checks[0].Proof.Start.Format("15:04") != "18:30" || res.Checks[0].Proof.URL != feature {
		t.Fatalf("%+v %v", res, err)
	}
	f[feature] = strings.Replace(f[feature], "マリンメッセ福岡A館", "マリンメッセ福岡B館", 1)
	if res, err = r.discover(plan, profile); err != nil || len(res.Checks) > 0 {
		t.Fatal("another hall")
	}
	f[index] += strings.Replace(listing, "503151", "503152", 1)
	if _, err = r.references(tk, title, tk.e.Venue); err == nil {
		t.Fatal("two different event IDs for one slot")
	}
}
func TestTwoTaipeiShows(t *testing.T) {
	const refs = publicIndex + "/places/5397/events"
	const url = "https://keedan.com/track/2026/12/19/milet-2027/"
	const title = "milet ASIA TOUR 2027 in TAIPEI"
	const timeBlock = "演出時間：2027年4月10日（六）17:30開場 / 19:00開演；2027年4月11日（日）15:30開場 / 17:00開演 ｜演出地點：台北小巨蛋"
	const day = `<div class="date"><p>2027-04-10</p></div><h4><a href="/events/492560">milet ASIA TOUR 2027 in TAIPEI 1日目</a></h4><a href="/places/5397">台北小巨蛋(Taipei Arena)</a>`
	const detail = `開催日時 2027-04-10 (土) 開催場所 台北小巨蛋(Taipei Arena) <a href="/actors/milet/47448">milet(ミレイ)</a><td>関連リンク</td><td><a href="https://www.facebook.com/share/p/194SAmQY5g/?mibextid=wwXIfr">link</a></td> 登記抽選 12:00 大鴻藝術 ` + title + " | " + timeBlock
	f := fixture{
		refs:                                  day + strings.NewReplacer("04-10", "04-11", "492560", "492561").Replace(day),
		publicIndex + "/events/492560":        detail,
		publicIndex + "/events/492561":        strings.Replace(detail, "04-10", "04-11", 1),
		"https://keedan.com/track/tag/milet/": `<a href="` + url + `">milet</a>`,
		url:                                   title + " Information " + timeBlock,
	}
	r := reader{ctx: t.Context(), get: f}
	tk := task{a: domain.PublicAnnouncement{SourceID: "official-milet", RawText: "https://www.facebook.com/bigart.tw/"}, artist: "milet", e: parser.Event{Tour: "milet Asia Tour 2027"}}
	for i, w := range []string{"18:30/20:00", "16:30/18:00"} {
		c := domain.ScheduleCheck{Date: domain.Date{Year: 2027, Month: 4, Day: 10 + i}}
		tk.e.Date = c.Date
		if err := r.taipei(tk, &c); err != nil || !c.NeedsReview || c.Open.In(domain.Tokyo).Format("15:04")+"/"+c.Start.In(domain.Tokyo).Format("15:04") != w {
			t.Fatalf("%+v %v", c, err)
		}
	}
	f[url] = strings.Replace(f[url], "17:00開演", "17:30開演", 1)
	if r.taipei(tk, &domain.ScheduleCheck{Date: tk.e.Date}) == nil {
		t.Fatal("conflicting reprints")
	}
}
func TestNoDoorsOrNeighbourTime(t *testing.T) {
	c := domain.ScheduleCheck{Date: domain.Date{Year: 2027, Month: 11, Day: 6}}
	if err := tourDay(&c, "2027.11.06(土) 詳細は、後日ご案内致します OPEN / START 2027.11.07(日) OPEN 16:00 / START 18:00"); err != nil || c.Start != nil {
		t.Fatalf("%+v %v", c, err)
	}
	c = domain.ScheduleCheck{Date: domain.Date{Year: 2027, Month: 2, Day: 24}}
	const url = "https://www.theo2.co.uk/events/detail/kenshi-yonezu"
	const title = "KENSHI YONEZU 2026-2027 WORLD TOUR / GHOST"
	f := fixture{url: title + " The O2 arena Wednesday 24 Feb 2027 Doors: 6:30 PM Buy tickets"}
	r := reader{ctx: t.Context(), get: f}
	tk := task{artist: "米津玄師", a: domain.PublicAnnouncement{Title: title, SourceID: "official-yonezu"}}
	if err := r.london(tk, &c, &Result{}); err != nil || c.Start != nil || c.Open != nil || !strings.Contains(c.Text, "Doors: 6:30 PM") {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestPromoterAndMexicoCityMatch(t *testing.T) {
	const artist = "https://reissuerecords.net/2026/10/22/world-tour/"
	const promoter = "https://www.ocesa.com.mx/todos-los-eventos/kenshi-yonezu-boletos-ae1511852"
	const dir = "https://japan-pulse.com/conciertos"
	const show = dir + "/kenshi-yonezu-cdmx-2027"
	f := fixture{
		artist:   `<a href="` + promoter + `">TICKET</a>`,
		promoter: "KENSHI YONEZU: GHOST WORLD TOUR Eventos Mexico CityPalacio de los Deportes General de ventas Mexico City, KENSHI YONEZU: GHOST WORLD TOUR, 2/9/27 , Días de la semana",
		dir:      `<a href="/conciertos/kenshi-yonezu-cdmx-2027">Kenshi Yonezu</a>`,
		show:     `<script type="application/ld+json">{"@type":"MusicEvent","name":"Kenshi Yonezu: 2026-2027 WORLD TOUR / GHOST","url":"` + show + `","startDate":"2027-02-09T20:00:00-06:00","eventStatus":"https://schema.org/EventScheduled","location":{"name":"Palacio de los Deportes","address":{"addressCountry":"MX"}},"offers":{"url":"https://www.ticketmaster.com.mx/kenshi-yonezu-20262027-world-tour-ghost-ciudad-de-mexico-09-02-2027/event/1400653EBF07467F"}}</script>`,
	}
	r := reader{ctx: t.Context(), get: f}
	tk := task{a: domain.PublicAnnouncement{URL: artist, Title: "KENSHI YONEZU 2026-2027 WORLD TOUR / GHOST"}, artist: "米津玄師"}
	d := domain.Date{Year: 2027, Month: 2, Day: 9}
	c := domain.ScheduleCheck{Date: d}
	if err := r.mexico(tk, &c); err != nil || !c.NeedsReview || c.Start.In(domain.Tokyo).Format("2006-01-02 15:04") != "2027-02-10 11:00" {
		t.Fatalf("%+v %v", c, err)
	}
	good := f[show]
	for _, bad := range []string{"23:59:00-06:00", "20:00:00-08:00", "00:00:00-06:00"} {
		f[show] = strings.Replace(good, "20:00:00-06:00", bad, 1)
		if err := r.mexico(tk, &domain.ScheduleCheck{Date: d}); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}
func TestFestivalOnlyArtistTime(t *testing.T) {
	const root = "https://japanjam.jp/2027/"
	const timetable = `<a href="/2027/timetable/" class="is-disabled">TIMETABLE</a>`
	f := fixture{
		root + "artist/":         timetable + " START 11:00",
		root + "api/get/artist/": `{"contents":[{"name":"緑黄色社会","display":true,"dates":["0503"]}]}`,
		root + "timetable/":      `<section id="timetable0502"><tr><td>16:00～</td><td>緑黄色社会</td></tr></section><section id="timetable0503"><tr><td>12:00～</td><td>他</td></tr><tr><td>17:30～</td><td>緑黄色社会</td></tr></section>`,
	}
	r := reader{ctx: t.Context(), get: f}
	tk := task{a: domain.PublicAnnouncement{Title: "JAPAN JAM 2027", SourceID: "official-ryokushaka"}, artist: "緑黄色社会"}
	d := domain.Date{Year: 2027, Month: 5, Day: 3}
	c := domain.ScheduleCheck{Date: d}
	if err := r.jam(tk, &c, &Result{}); err != nil || c.Start != nil {
		t.Fatalf("%+v %v", c, err)
	}
	f[root+"artist/"] = strings.Replace(timetable, "is-disabled", "", 1)
	if err := r.jam(tk, &c, &Result{}); err != nil || c.Start.Format("15:04") != "17:30" {
		t.Fatalf("%+v %v", c, err)
	}
}
