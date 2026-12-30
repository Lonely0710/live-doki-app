package sources

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"livedoki/internal/dedup"
	"livedoki/internal/domain"
)

func TestPageTitleDropsSiteName(t *testing.T) {
	cases := map[string]string{
		"「Ringo Jam Tour “SHADOWS”」香川公演 -Mrs. GREEN APPLE OFFICIAL SITE|OFFICIAL FAN CLUB 「Ringo Jam」": "「Ringo Jam Tour “SHADOWS”」香川公演",
		"RADWIMPS Official Fan Club Tour 2026 “ユーリンチー” | RADWIMPS OFFICIAL SITE":                       "RADWIMPS Official Fan Club Tour 2026 “ユーリンチー”",
		"米津玄師 2026 TOUR / GHOST | 米津玄師 official site":                                                  "米津玄師 2026 TOUR / GHOST",
		"OFFICIAL HIGE DANDISM DOME TOUR 2027 - 2028":                                                  "OFFICIAL HIGE DANDISM DOME TOUR 2027 - 2028",
		"OFFICIAL HIGE DANDISM DOME TOUR 2027 - 2028 | Official髭男dism":                                 "OFFICIAL HIGE DANDISM DOME TOUR 2027 - 2028",
		`【Aimer Premium Concert 2026 "Sing like a Stray Cat" - hiss -】 | Aimer Official Fan Club`:      `【Aimer Premium Concert 2026 "Sing like a Stray Cat" - hiss -】`,
	}
	for in, want := range cases {
		if got := pageTitle(in, "Mrs. GREEN APPLE"); got != want {
			t.Errorf("pageTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWebsiteIncludeAndTrackedExclude(t *testing.T) {
	src := domain.SourceConfig{
		ID: "agency", URL: "https://agency.example/news/", Follow: `/news/p/\d+/$`,
		Article: domain.ArticleOptions{
			Include:  `^Ado\b`,
			Keywords: []string{"ツアー", "公演"},
			Exclude:  []string{"Blu-ray"},
		},
	}
	list := `<a href="/news/p/1/">Ado 「Adoの歌ってみたツアー2027」一般発売</a>
<a href="/news/p/2/">OtherArtist 全国ツアー開催</a>
<a href="/news/p/3/">Ado LIVE Blu-ray発売決定</a>
<a href="/news/p/4/">Ado ツアー公演中止のお知らせ Blu-ray特典あり</a>`
	g := &fakeGetter{pages: map[string]string{
		src.URL:                            list,
		"https://agency.example/news/p/1/": "<html><body>tour1</body></html>",
		"https://agency.example/news/p/3/": "<html><body>bd</body></html>",
		"https://agency.example/news/p/4/": "<html><body>cancel</body></html>",
	}}
	prev := &SiteState{Pages: map[string]PageCheck{
		"https://agency.example/news/p/3/": {Label: "Ado LIVE Blu-ray発売決定"},
	}}
	res, err := Website{}.Fetch(context.Background(), src, Env{Get: g, Previous: prev})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Announcements) != 2 {
		t.Fatalf("got %d announcements: %+v", len(res.Announcements), res.Announcements)
	}
	gotURLs := res.Announcements[0].URL + "|" + res.Announcements[1].URL
	if !strings.Contains(gotURLs, "/p/1/") || !strings.Contains(gotURLs, "/p/4/") || strings.Contains(gotURLs, "/p/3/") {
		t.Fatalf("unexpected fetched URLs: %s", gotURLs)
	}
}

func TestLinkTitle(t *testing.T) {
	in := "10.14 『ユイカ』TOUR「Anemone」オフィシャル最速先行スタート！ 2026.10.14 LIVE/EVENT"
	if got := linkTitle(in); got != "『ユイカ』TOUR「Anemone」オフィシャル最速先行スタート！" {
		t.Errorf("linkTitle = %q", got)
	}
	if got := pageTitle("NEWS | 『ユイカ』オフィシャルサイト&ファンクラブ「栞」", "『ユイカ』"); got != "" {
		t.Errorf("pageTitle = %q, want the link's text", got)
	}
}

// inlineSource is the higedan NEWS source: a list page whose announcements are
// inline, so the items are split out instead of followed.
func inlineSource(opt domain.ArticleOptions) domain.SourceConfig {
	if opt.Item == "" {
		opt.Item, opt.ItemTitle, opt.ItemDate = `<div class="trigger`, `<p class="tit">`, `<p class="date">`
		opt.BodyStart = `<div class="block--body">`
	}
	opt.MaxPerSync = 3
	return domain.SourceConfig{
		ID: "official-higedan-news", Name: "Official髭男dism 官网 NEWS",
		URL: "https://higedan.example/news/3/", Artist: "Official髭男dism",
		Kind: domain.SourceOfficialSite, Article: opt,
	}
}

func fetchInline(t *testing.T, src domain.SourceConfig, page string) Result {
	t.Helper()
	now := time.Date(2026, 11, 2, 16, 0, 0, 0, domain.Tokyo)
	env := Env{Get: &fakeGetter{pages: map[string]string{src.URL: page}}, Now: func() time.Time { return now }}
	res, err := Website{}.Fetch(context.Background(), src, env)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestInlineItems(t *testing.T) {
	res := fetchInline(t, inlineSource(domain.ArticleOptions{}), read(t, "higedan_list.html"))
	if len(res.Announcements) != 3 {
		t.Fatalf("announcements = %d, want 3 (max_per_sync)", len(res.Announcements))
	}
	first := res.Announcements[0]
	if first.Title != "「破顔」がJR東日本の企業広告CMソングに決定 !" {
		t.Errorf("title = %q", first.Title)
	}
	if got := first.PublishedAt.Format("2006-01-02"); got != "2026-11-02" {
		t.Errorf("published = %s, want the item's own date", got)
	}
	if first.URL != "https://higedan.example/news/3/" {
		t.Errorf("url = %q, want the page a reader opens", first.URL)
	}
	if !strings.Contains(first.RawText, "あたりまえの毎日") {
		t.Errorf("raw text = %q", first.RawText)
	}
	if !first.Schedule {
		t.Error("an artist's own page is read as a schedule")
	}

	// One page, three announcements: the anchor is what keeps them apart.
	store := dedup.NewStore()
	for _, a := range res.Announcements {
		store.Put(a)
	}
	if all := store.All(); len(all) != 3 {
		t.Fatalf("stored announcements = %d, want 3 distinct", len(all))
	}
}

func TestInlineItemsFiltersAndFallbacks(t *testing.T) {
	// The title is what the filters read, as for a list of links.
	src := inlineSource(domain.ArticleOptions{Exclude: []string{"グッズ"}})
	res := fetchInline(t, src, read(t, "higedan_list.html"))
	if len(res.Announcements) != 2 {
		t.Fatalf("announcements = %d, want 2 after excluding グッズ", len(res.Announcements))
	}
	for _, a := range res.Announcements {
		if strings.Contains(a.Title, "グッズ") {
			t.Errorf("excluded title kept: %q", a.Title)
		}
	}

	// A page without the marker is a page whose structure changed.
	empty := fetchInline(t, inlineSource(domain.ArticleOptions{}), "<html><body><p>ただいま準備中です</p></body></html>")
	if len(empty.Announcements) != 0 || len(empty.Warnings) != 1 {
		t.Fatalf("announcements=%d warnings=%v, want none and one", len(empty.Announcements), empty.Warnings)
	}
}

func TestFeatureLinksDeduplicateNormalBrowse(t *testing.T) {
	s := &siteScan{
		feature: regexp.MustCompile(`^https://mrsgreenapple\.com/feature/harmony[a-z0-9_]*(?:\?_normalbrowse_=1)?$`),
	}
	got := s.featureLinks([]Link{
		{URL: "https://mrsgreenapple.com/feature/harmony_2?_normalbrowse_=1", Text: "Harmony2"},
		{URL: "https://mrsgreenapple.com/feature/harmony_2", Text: "Harmony2"},
	})
	if len(got) != 1 || got[0].URL != "https://mrsgreenapple.com/feature/harmony_2" {
		t.Fatalf("featureLinks = %+v", got)
	}
}

func TestDatedArchiveAndBroadcastFilter(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, domain.Tokyo)
	age := 120 * 24 * time.Hour
	for text, want := range map[string]bool{"Prema World Tour 日本公演のチケット2次抽選受付決定！ 2026.08.10": true, "2025.07.04 RADWIMPS 20th ANNIVERSARY LIVE TOUR": true, "2025.07.04 振替公演": false, "LIVE 2025.07.04 開催": false, "LIVE 2026.12.01": false} {
		if expiredLink(text, age, now) != want {
			t.Errorf("age filter %s", text)
		}
	}
	if statusChangeTitle("【振替放送日時決定！】NHK総合") || !statusChangeTitle("振替公演のお知らせ") {
		t.Fatal("broadcast vs postponed show")
	}
}

func TestPromoterAndTourPages(t *testing.T) {
	s := siteScan{src: domain.SourceConfig{ID: "official-radwimps", Artist: "RADWIMPS"}, feature: regexp.MustCompile(`^https://radwimps\.jp/[A-Za-z0-9_-]+/$`)}
	links := s.featureLinks(Links(`<a href="/news/">NEWS</a><a href="/yurinchi/">詳細はこちら</a>`, "https://radwimps.jp/"))
	if len(links) != 1 || links[0].URL != "https://radwimps.jp/yurinchi/" {
		t.Fatalf("links: %+v", links)
	}
	a := s.page(links[0].URL, `<title>RADWIMPS Official Fan Club Tour 2026</title><div>2026.06.10 NEWS</div><section id="schedule" class="schedule section"><div>SCHEDULE</div><div>Zepp Nagoya</div></section><section id="ticket">GOODS</section>`, "")
	if !strings.Contains(a.RawText, "Zepp Nagoya") || strings.Contains(a.RawText, "NEWS") || strings.Contains(a.RawText, "GOODS") {
		t.Fatal(a.RawText)
	}
	s.src = domain.SourceConfig{ID: "official-yuika-sogo", Artist: "『ユイカ』", Article: domain.ArticleOptions{BodyStart: "<dt>EVENT TITLE</dt>", BodyEnd: "<dt>PRICE</dt>"}}
	a = s.page("https://sogotokyo.com/live_information/detail/3095", `<title>SOGO TOKYO</title><dt>EVENT TITLE</dt><p>『ユイカ』TOUR「Anemone」</p><p>2027年3月13日(土) 大宮ソニックシティ 大ホール</p><dt>PRICE</dt>`, "")
	if !strings.Contains(a.Title, "Anemone") || !a.Schedule {
		t.Fatal(a.Title)
	}
}
