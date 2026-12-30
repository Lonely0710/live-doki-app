package sources

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"livedoki/internal/dedup"
	"livedoki/internal/domain"
)

type fakeGetter struct {
	pages map[string]string
	got   []string
}

func (f *fakeGetter) Get(_ context.Context, url string) (*Response, error) {
	f.got = append(f.got, url)
	p, ok := f.pages[url]
	if !ok {
		return nil, errors.New("404")
	}
	return &Response{URL: url, Status: 200, Text: p}, nil
}

func read(t *testing.T, name string) string {
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var skreamLike = domain.ArticleOptions{
	Enabled: true, BodyStart: `<div id="entrybody">`, BodyEnd: `<div id="categories">`,
	ArtistStart: `<h3>関連アーティスト</h3>`, ArtistEnd: `</div>`,
	Keywords: []string{"ツアー", "ライヴ"}, MaxPerSync: 5,
}

func TestParseFeed(t *testing.T) {
	items, err := ParseFeed(read(t, "feed.xml"))
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%v err=%v", items, err)
	}
	if items[0].Published.Format(time.RFC3339) != "2026-10-20T12:00:00+09:00" || items[0].Categories[0] != "Example Band(エグザンプル・バンド)" {
		t.Errorf("item = %+v", items[0])
	}
	atom := `<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>A</title><link rel="alternate" href="https://x.example/a"/><updated>2026-10-01T10:00:00+09:00</updated><summary>s</summary></entry></feed>`
	items, err = ParseFeed(atom)
	if err != nil || len(items) != 1 || items[0].Link != "https://x.example/a" {
		t.Fatalf("atom = %+v %v", items, err)
	}
	if _, err := ParseFeed("<html><body>not a feed</body></html>"); err == nil {
		t.Error("html should not parse as a feed")
	}
}

func TestRSSOpensOnlyLiveArticles(t *testing.T) {
	g := &fakeGetter{pages: map[string]string{
		"https://news.example/feed.xml":                      read(t, "feed.xml"),
		"https://news.example/2026/10/example_band_tour.php": read(t, "article.html"),
	}}
	src := domain.SourceConfig{ID: "ex", Kind: domain.SourceRSS, URL: "https://news.example/feed.xml", Article: skreamLike}
	res, err := RSS{}.Fetch(context.Background(), src, Env{Get: g})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.got) != 2 {
		t.Errorf("fetched %v; the release article must not be opened", g.got)
	}
	if len(res.Announcements) != 2 {
		t.Fatalf("announcements = %d", len(res.Announcements))
	}
	tour := res.Announcements[0]
	if tour.MetadataOnly || strings.Contains(tour.RawText, "ここは本文ではない") || !strings.Contains(tour.RawText, "▼ツアー情報") {
		t.Errorf("body = %q", tour.RawText)
	}
	if strings.Join(tour.ArtistHints, "|") != "Example Band|ゲスト" {
		t.Errorf("hints = %v", tour.ArtistHints)
	}
	if !res.Announcements[1].MetadataOnly {
		t.Error("unopened item should be metadata only")
	}

	// Known pages are not fetched again.
	g.got = nil
	_, err = RSS{}.Fetch(context.Background(), src, Env{Get: g, Known: func(u string) bool { return strings.Contains(u, "tour") }})
	if err != nil || len(g.got) != 1 {
		t.Errorf("second sync fetched %v, %v", g.got, err)
	}

	built := dedup.Build(res.Announcements, dedup.Options{})
	if len(built.Events) != 2 || len(built.Rounds) != 1 || len(built.Rounds[0].EventIDs) != 2 {
		t.Fatalf("built %d events %d rounds", len(built.Events), len(built.Rounds))
	}
	for _, e := range built.Events {
		if e.StartAt == nil || e.StartAt.String() != "18:30" || e.StartDate.Year != 2027 {
			t.Errorf("event %+v", e)
		}
	}
}

func TestRSSMissingMarkerWarns(t *testing.T) {
	g := &fakeGetter{pages: map[string]string{
		"https://news.example/feed.xml":                      read(t, "feed.xml"),
		"https://news.example/2026/10/example_band_tour.php": "<html><body><p>changed layout</p></body></html>",
	}}
	src := domain.SourceConfig{ID: "ex", URL: "https://news.example/feed.xml", Article: skreamLike}
	res, err := RSS{}.Fetch(context.Background(), src, Env{Get: g})
	if err != nil || len(res.Warnings) == 0 {
		t.Fatalf("warnings = %v err = %v", res.Warnings, err)
	}
}

func TestHTMLText(t *testing.T) {
	got := HTMLText("<p>a<br />b&amp;c</p><script>x()</script><p>　d　e </p>")
	if got != "a\nb&c\n\nd e" {
		t.Errorf("got %q", got)
	}
	// A post's date and its category share a paragraph on the Yorushika
	// site; the category is not part of the date.
	got = HTMLText(`<p class="date">2026.10.09<span class="category">suis</span></p>`)
	if got != "2026.10.09\nsuis" {
		t.Errorf("category label: got %q", got)
	}
	// Schedule-bearing img alt text is kept; logos/goods/payment alts are dropped.
	got = HTMLText(`<div><img src="a.png" alt="FC限定追加公演 2027.1.23（土） SOLD OUT 東京国際フォーラム ホールA open 16:30 / start 17:30"><img src="b.png" alt="Official Logo"><img src="c.png" alt="Tシャツ ¥6,000"><img src="d.png" alt="VISA, Mastercard"></div>`)
	if !strings.Contains(got, "2027.1.23（土）") || !strings.Contains(got, "東京国際フォーラム") {
		t.Errorf("schedule img alt lost: %q", got)
	}
	for _, drop := range []string{"Official Logo", "Tシャツ", "VISA"} {
		if strings.Contains(got, drop) {
			t.Errorf("non-schedule img alt leaked (%s): %q", drop, got)
		}
	}
}

func TestExpandTableRowspans(t *testing.T) {
	// back number oneroomparty_vol8: rowspan="2" colspan="2" at end of row.
	bn := `<table><tbody>
<tr class="schedule__day"><th>9.2 fri.</th><td>OPEN/START 18:00/19:00</td><td rowspan="2" colspan="2"><dl><dd>東京</dd><dd>豊洲PIT</dd></dl></td></tr>
<tr class="schedule__day"><th>9.3 sat.</th><td>OPEN/START 17:00/18:00</td></tr>
</tbody><tbody>
<tr class="schedule__day"><th>9.10 fri.</th><td>OPEN/START 18:00/19:00</td></tr>
</tbody></table>`
	gotBN := HTMLText(bn)
	if strings.Count(gotBN, "東京") != 2 || strings.Count(gotBN, "豊洲PIT") != 2 {
		t.Fatalf("back number rowspan lost day 2 venue:\n%s", gotBN)
	}
	if !strings.Contains(gotBN, "9.10 fri.") || strings.Index(gotBN, "9.10 fri.") < strings.LastIndex(gotBN, "豊洲PIT") {
		t.Fatalf("tbody boundary did not reset rowspan:\n%s", gotBN)
	}

	// Vaundy ARENATOUR_2728: separate rowspan="2" cells for area and venue.
	vn := `<table>
<tr><td>202708.14土</td><td>17:00 / 18:00</td><td rowspan="2">兵庫</td><td rowspan="2">GLION ARENA KOBE</td></tr>
<tr><td>202708.15日</td><td>15:00 / 16:00</td></tr>
</table>`
	gotVN := HTMLText(vn)
	if strings.Count(gotVN, "兵庫") != 2 || strings.Count(gotVN, "GLION ARENA KOBE") != 2 {
		t.Fatalf("Vaundy multi-column rowspan lost day 2:\n%s", gotVN)
	}

	// rowspan="3" in column 0.
	col0 := `<table>
<tr><td rowspan="3">東京ドーム</td><td>2027/1/1</td></tr>
<tr><td>2027/1/2</td></tr>
<tr><td>2027/1/3</td></tr>
</table>`
	gotCol0 := HTMLText(col0)
	if strings.Count(gotCol0, "東京ドーム") != 3 {
		t.Fatalf("col0 rowspan=3 expected 3, got:\n%s", gotCol0)
	}

	// Malformed huge rowspan is capped and does not blow up.
	huge := `<table><tr><td rowspan="9999">会場</td><td>day1</td></tr><tr><td>day2</td></tr></table>`
	if got := HTMLText(huge); strings.Count(got, "会場") != 2 {
		t.Fatalf("huge rowspan unexpected output:\n%s", got)
	}

	// Nested tables do not corrupt inner expansion.
	nested := `<table><tr><td><table><tr><td rowspan="2">大阪</td><td>d1</td></tr><tr><td>d2</td></tr></table></td></tr></table>`
	if got := HTMLText(nested); strings.Count(got, "大阪") != 2 {
		t.Fatalf("nested leaf table rowspan lost:\n%s", got)
	}
}

func TestDemoBuildsEveryCase(t *testing.T) {
	now := time.Date(2026, 10, 20, 15, 0, 0, 0, domain.Tokyo)
	res, err := Demo{}.Fetch(context.Background(), domain.SourceConfig{ID: "demo"}, Env{Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	b := dedup.Build(res.Announcements, dedup.Options{Artists: DemoArtists})
	byDate := map[string][]domain.PublicEvent{}
	for _, e := range b.Events {
		byDate[e.StartDate.String()] = append(byDate[e.StartDate.String()], e)
	}
	// Stellarium Tokyo: written twice, time filled in later.
	tokyo := byDate["2026-11-10"]
	if len(tokyo) != 1 || tokyo[0].StartAt == nil || tokyo[0].StartAt.String() != "18:00" || len(tokyo[0].AnnouncementIDs) != 2 {
		t.Fatalf("tokyo = %+v", tokyo)
	}
	// Yakou Kurage: one-man written twice (merged) and a day event at
	// another venue and time (a separate show, nothing to review).
	nov4 := byDate["2026-11-04"]
	if len(nov4) != 2 || nov4[0].NeedsReview || nov4[1].NeedsReview {
		t.Fatalf("nov 4 = %+v", nov4)
	}
	if nagoya := byDate["2026-11-14"]; len(nagoya) != 1 || nagoya[0].Status != domain.StatusPostponed {
		t.Fatalf("nagoya = %+v", nagoya)
	}
	if moved := byDate["2026-12-19"]; len(moved) != 1 || len(moved[0].Notes) == 0 || moved[0].Status != domain.StatusAnnounced {
		t.Fatalf("振替 = %+v", moved)
	}
	if party := byDate["2026-10-28"]; len(party) != 1 || party[0].Status != domain.StatusCancelled || len(party[0].Changes) == 0 {
		t.Fatalf("cancelled = %+v", party)
	}
	if prose := byDate["2026-11-29"]; len(prose) != 1 || !prose[0].NeedsReview {
		t.Fatalf("prose = %+v", prose)
	}
	if fes := byDate["2026-11-18"]; len(fes) != 1 || len(fes[0].ArtistIDs) != 4 || fes[0].Type != domain.TypeFestival {
		t.Fatalf("fes = %+v", fes)
	}
	var moved bool
	for _, r := range b.Rounds {
		if strings.Contains(r.Name, "最速") && len(r.Changes) == 1 && r.ClosesAt.Date.String() == "2026-10-23" {
			moved = true
		}
		if len(r.EventIDs) == 0 {
			t.Errorf("round %s not linked", r.Name)
		}
	}
	if !moved {
		t.Error("最速先行 deadline change not recorded")
	}
	if len(b.Events) != 13 {
		for _, e := range b.Events {
			t.Logf("%s %s %s", e.StartDate, e.VenueName, e.Title)
		}
		t.Errorf("events = %d", len(b.Events))
	}
}

func TestSonyLiveFeed(t *testing.T) {
	u := "https://www.sonymusic.co.jp/json/v2/artist/ryokusyaka/live/start/0/count/100"
	g := &fakeGetter{pages: map[string]string{u: read(t, "sony_live.jsonp")}}
	src := domain.SourceConfig{ID: "s", Kind: domain.SourceAPI, URL: u, Artist: "緑黄色社会"}
	res, err := API{}.Fetch(context.Background(), src, Env{Get: g, Now: func() time.Time { return time.Date(2026, 10, 21, 12, 0, 0, 0, domain.Tokyo) }})
	if err != nil || len(res.Announcements) != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	a := res.Announcements[0]
	if a.Title != `ARENA TOUR 2026 "あたまご"` || a.URL != "https://www.sonymusic.co.jp/artist/ryokusyaka/live/55020" || !a.Schedule {
		t.Errorf("announcement = %+v", a)
	}
	if !strings.Contains(a.RawText, "2026.12.19(土) 千葉県 LaLa arena TOKYO-BAY\n17:00 / 18:00") {
		t.Errorf("shows not written as a schedule:\n%s", a.RawText)
	}
	if strings.Contains(a.RawText, "9月19日(土) 千葉") || !strings.Contains(a.RawText, "オフィシャル最速先行") {
		t.Errorf("the notes should keep the tickets, not their own list of shows:\n%s", a.RawText)
	}
	if b := res.Announcements[1]; !strings.Contains(b.RawText, "2/12(金) 13(土) 大阪 Zepp Osaka Bayside") {
		t.Errorf("notes-only tour = %q", b.RawText)
	}
}

func TestSonyTitleNewlinesAndMaxAge(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	liveURL := "https://www.sonymusic.co.jp/json/v2/artist/yoasobi/live/start/0/count/50"
	newsURL := "https://www.sonymusic.co.jp/json/v2/artist/yoasobi/information/start/0/count/30"
	g := &fakeGetter{pages: map[string]string{
		liveURL: `{"items":[
			{"tourName":"OLD FES 2022","link":"/PR/YOASOBI/live/1","tourInfo":"8/20(土) 会場","liveItem":[{"date":"2022.08.20","youbi":"土","area":"東京都","place":"会場","open":"10:00","start":"11:00"}]},
			{"tourName":"NO LIVEITEM 2025 TOUR","link":"/PR/YOASOBI/live/2","tourInfo":"5/1(木) 会場","liveItem":[]},
			{"tourName":"FUTURE\r\nTOUR 2027","link":"/PR/YOASOBI/live/3","tourInfo":"2/1(月) 会場","liveItem":[{"date":"2027.02.01","youbi":"月","area":"東京都","place":"東京ドーム","open":"17:00","start":"18:00"}]}
		]}`,
		newsURL: `{"items":[
			{"title":"OLD\nTICKET","date":"2025.10.01","article":"受付","link":"/PR/YOASOBI/info/1"},
			{"title":"NEW\r\nTOUR","date":"2026.12.01","article":"開催","link":"/PR/YOASOBI/info/2"},
			{"title":"GOODS TOUR","date":"2026.12.10","article":"物販","link":"/PR/YOASOBI/info/3"},
			{"title":"GOODS 中止","date":"2026.12.11","article":"中止","link":"/PR/YOASOBI/info/4"}
		]}`,
	}}
	liveSrc := domain.SourceConfig{ID: "l", Kind: domain.SourceAPI, URL: liveURL, Artist: "YOASOBI", Article: domain.ArticleOptions{MaxAge: 180 * 24 * time.Hour}}
	lr, err := API{}.Fetch(context.Background(), liveSrc, Env{Get: g, Now: func() time.Time { return now }})
	if err != nil || len(lr.Announcements) != 1 || lr.Announcements[0].Title != "FUTURE TOUR 2027" {
		t.Fatalf("live = %+v err=%v", lr.Announcements, err)
	}
	newsSrc := domain.SourceConfig{ID: "n", Kind: domain.SourceAPI, URL: newsURL, Artist: "YOASOBI", Article: domain.ArticleOptions{
		MaxAge:   180 * 24 * time.Hour,
		Keywords: []string{"TOUR", "TICKET", "GOODS"},
		Exclude:  []string{"GOODS"},
	}}
	nr, err := API{}.Fetch(context.Background(), newsSrc, Env{Get: g, Now: func() time.Time { return now }, Known: func(u string) bool { return strings.HasSuffix(u, "/3") }})
	if err != nil || len(nr.Announcements) != 2 {
		t.Fatalf("news = %+v err=%v", nr.Announcements, err)
	}
	if nr.Announcements[0].Title != "NEW TOUR" || nr.Announcements[1].Title != "GOODS 中止" {
		t.Fatalf("unexpected news titles: %q, %q", nr.Announcements[0].Title, nr.Announcements[1].Title)
	}
}

func TestRSSInclude(t *testing.T) {
	g := &fakeGetter{pages: map[string]string{
		"https://news.example/feed.xml": read(t, "feed.xml"),
	}}
	src := domain.SourceConfig{
		ID: "ex", Kind: domain.SourceRSS, URL: "https://news.example/feed.xml",
		Article: domain.ArticleOptions{Include: "全国ツアー"},
	}
	res, err := RSS{}.Fetch(context.Background(), src, Env{Get: g})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Announcements) != 1 || !strings.Contains(res.Announcements[0].Title, "全国ツアー") {
		t.Fatalf("announcements = %+v", res.Announcements)
	}
	if len(g.got) != 1 {
		t.Errorf("fetched %v; a metadata-only include must not open pages", g.got)
	}
}

func TestRSSTitleOnlyAndMaxAge(t *testing.T) {
	g := &fakeGetter{pages: map[string]string{
		"https://news.example/feed.xml": read(t, "feed.xml"),
	}}
	now := time.Date(2026, 10, 21, 0, 0, 0, 0, domain.Tokyo)
	src := domain.SourceConfig{
		ID: "ex", Kind: domain.SourceRSS, URL: "https://news.example/feed.xml",
		Article: domain.ArticleOptions{Enabled: true, TitleOnly: true, MaxAge: 24 * time.Hour, Keywords: []string{"存在しない記事"}},
	}
	res, err := RSS{}.Fetch(context.Background(), src, Env{Get: g, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Announcements) != 1 {
		t.Fatalf("announcements = %+v (the 2 day old item should be skipped)", res.Announcements)
	}
	a := res.Announcements[0]
	if !a.MetadataOnly || a.RawText != "" {
		t.Errorf("title-only item = %+v", a)
	}
	if len(g.got) != 1 {
		t.Errorf("fetched %v; no article should be opened", g.got)
	}
}

func TestUndatedTourOrdering(t *testing.T) {
	batch := time.Date(2026, 12, 30, 10, 0, 0, 0, domain.Tokyo)
	var original string
	for _, reverse := range []bool{false, true} {
		arrival := batch
		scan := siteScan{src: domain.SourceConfig{ID: "official-vaundy", Artist: "Vaundy"}, env: Env{BatchStarted: batch, Now: func() time.Time { return arrival }}}
		urls := []string{"https://vaundy.jp/news/detail/11110", "https://vaundy.jp/news/detail/11145"}
		if reverse {
			urls[0], urls[1] = urls[1], urls[0]
		}
		store := dedup.NewStore()
		for _, u := range urls {
			arrival = arrival.Add(2 * time.Second)
			a := scan.page(u, "<title>JAPAN ARENA TOUR</title><p>2027年8月14日(土) 兵庫県 GLION ARENA KOBE</p>", "")
			if !a.FetchedAt.Equal(arrival) || !a.PublishedAt.Equal(batch) {
				t.Fatalf("%+v", a)
			}
			store.Put(a)
		}
		r := dedup.Build(store.All(), dedup.Options{})
		if len(r.Events) != 1 || original != "" && original != r.Events[0].ID {
			t.Fatalf("%+v", r.Events)
		}
		original = r.Events[0].ID
		scan.feature = regexp.MustCompile("/feature/")
		feature := scan.page("https://event.higedan.com/feature/dometour2027_2028", "<title>Tour</title>", "")
		if !feature.PublishedAt.After(batch) {
			t.Fatal("the feature would be overwritten by its list")
		}
	}
}
