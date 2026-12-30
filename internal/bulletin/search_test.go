package bulletin

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
)

func searchPage(query, best, entries string) string {
	return `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"pageData":{"query":"` + query + `","status":200,"bestTweet":` + best + `,"timeline":{"entry":[` + entries + `]}}}}}</script>`
}

func TestSearchOriginalAndQuoted(t *testing.T) {
	const title = "YOASOBI 2MAN ARENA TOUR 2027"
	const post = "https://x.com/YOASOBI_staff/status/2129531316689326395"
	const target = "https://www.yoasobi-music.jp/live/56034"
	const item = `{"id":"2129531316689326395","url":"https://twitter.com/yoasobi_staff/status/2129531316689326395?utm_source=yjrealtime","screenName":"YOASOBI_staff","createdAt":1796554805,"displayTextBody":"\tSTART\tYOASOBI\tEND\t 2MAN ARENA TOUR 2027 https://t.co/TCAYoVR6w5","urls":[{"url":"https://t.co/TCAYoVR6w5","expandedUrl":"https://www.yoasobi-music.jp/live/56034?utm_campaign=test"}]}`
	artist := domain.Artist{Name: "YOASOBI", OfficialURL: "https://www.yoasobi-music.jp/", XAccounts: []string{"YOASOBI_staff"}}
	p := searchPlan{title: title, query: title}
	address := realtime + url.QueryEscape(title)
	f := fixture{}
	r := reader{ctx: t.Context(), now: time.Date(2026, 12, 30, 0, 0, 0, 0, domain.Tokyo), get: f}
	fan := strings.ReplaceAll(item, "YOASOBI_staff", "fan")
	quote := `{"screenName":"fan","quotedTweet":` + item + "}"
	for _, s := range []string{searchPage(title, "null", fan+","+quote), searchPage(title, item, quote+","+item+","+fan)} {
		f[address] = s
		result, err := r.search(p, artist)
		if err != nil || result.Post != post || result.Target != target || result.PublishedAt.Unix() != 1796554805 {
			t.Fatal(result, err)
		}
	}
	for _, s := range []string{fan, strings.Replace(item, "2MAN", "3MAN", 1), strings.Replace(item, "status/212", "status/222", 1), strings.Replace(item, "yoasobi_staff/", "another/", 1)} {
		f[address] = searchPage(title, s, "")
		if result, err := r.search(p, artist); err != nil || result.Post != "" || result.Target != "" {
			t.Fatal(result, err)
		}
	}
	f[address] = strings.Replace(searchPage(title, "null", ""), `"status":200`, `"status":200,"searchError":{"errorType":"zeromatch"}`, 1)
	if result, err := r.search(p, artist); err != nil || result.Post != "" {
		t.Fatal(result, err)
	}
	f[address] = searchPage("wrong query", item, "")
	if _, err := r.search(p, artist); err == nil {
		t.Fatal("unrelated page")
	}
}
func TestOtherArtistAndVenue(t *testing.T) {
	const home = "https://band.example/"
	const target = home + "special/winter/"
	const title = "Winter Stage 2027"
	const query = "Band Winter Stage 2027"
	const item = `{"id":"1234567890123456789","url":"https://x.com/OtherStaff/status/1234567890123456789","screenName":"OtherStaff","createdAt":1796554805,"displayTextBody":"Winter Stage 2027 17:00","urls":[{"expandedUrl":"https://band.example/special/winter/"}]}`
	f := fixture{home: `<meta name="twitter:site" content="@OtherStaff">`, realtime + url.QueryEscape(query): searchPage(query, item, ""), target: title + "<p>大阪城ホール</p><p>2027年10月19日(火) 開場 17:30 開演 18:30</p>"}
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, domain.Tokyo)
	a := domain.PublicAnnouncement{ID: "n-1", SourceID: "new-source", URL: home + "live/main", Title: title, Schedule: true, ArtistHints: []string{"Band"}, RawText: "2027.10.19(火) 大阪府 大阪城ホール\n2027.10.20(水) 大阪府 大阪城ホール"}
	s := domain.SourceConfig{ID: a.SourceID, Artist: "Band", Layer: domain.LayerNews, Interval: time.Hour}
	artist := domain.Artist{Name: "Band", OfficialURL: home}
	run := func() Result {
		var result Result
		result.Discover(t.Context(), f, now, s, []domain.PublicAnnouncement{a}, artist, false)
		return result
	}
	out := run()
	if len(out.Lookups) != 1 || out.Lookups[0].Result.Target != target || len(out.Checks) != 1 || out.Checks[0].Proof.Start.Format("15:04") != "18:30" || out.Checks[0].Proof.Date.Day != 19 {
		t.Fatalf("%+v", out)
	}
	f[target] = strings.Replace(f[target], "大阪城ホール", "横浜アリーナ", 1)
	if len(run().Checks) > 0 {
		t.Fatal("different venue")
	}
	a.Social = &out.Lookups[0].Result
	if len(run().Lookups) > 0 {
		t.Fatal("repeated lookup within TTL")
	}
	for _, v := range []string{"https://band.example.evil/live/a", "https://fan@band.example/live/1", "https://band.example/live/%2e%2e/fc", "https://band.example/live/fc/1", "https://t.co/example", "https://band.example/login/", "http://band.example/live/1"} {
		if officialDetail(v, home) != "" {
			t.Fatal(v)
		}
	}
}
func TestBillingAndHighlight(t *testing.T) {
	p, ok := planSearch(domain.PublicAnnouncement{Title: "美波「Timesick Traveler 2027」国内・アジアツアーの開催が決定いたしました（12.19 UPDATE）"}, []parser.Event{{}}, domain.Artist{Name: "美波"}, domain.Date{})
	if !ok || p.query != "美波 Timesick Traveler 2027" {
		t.Fatal(p, ok)
	}
	p.title = "milet Asia Tour 2027"
	artist := domain.Artist{Name: "milet"}
	if !matchesPost(p, artist, "#\tSTART\tmilet\tEND\t 2年ぶり2度目の ASIA TOUR 開催決定！ 2027年1月24日") || matchesPost(p, artist, "milet Asia Tour 2026") {
		t.Fatal("tour year")
	}
}

func TestNoMerchOrTracking(t *testing.T) {
	const home = "https://kinggnu.jp/"
	const address = home + "news/in.html?id=588991"
	if got := officialDetail(address+"&utm_source=x#top", home); got != address {
		t.Fatal(got)
	}
	if officialDetail(address+"&next=login", home) != "" {
		t.Fatal("unapproved redirect parameter")
	}
	const title = "King Gnu 10th Anniversary Opening Live"
	const item = `{"id":"2130935554921644351","url":"https://x.com/KingGnu_JP/status/2130935554921644351","screenName":"KingGnu_JP","createdAt":1796554805,"displayTextBody":"King Gnu 10th Anniversary Opening Live オフィシャルグッズ事前通販は本日23:59まで","urls":[{"expandedUrl":"https://kinggnu.jp/news/in.html?id=588991"}]}`
	f := fixture{realtime + url.QueryEscape(title): searchPage(title, item, "")}
	r := reader{ctx: t.Context(), get: f, now: time.Date(2026, 12, 30, 0, 0, 0, 0, domain.Tokyo)}
	result, err := r.search(searchPlan{title: title, query: title}, domain.Artist{Name: "King Gnu", OfficialURL: home, XAccounts: []string{"KingGnu_JP"}})
	if err != nil || result.Post != "" {
		t.Fatal(result, err)
	}
}
