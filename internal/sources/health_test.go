package sources

import (
	"context"
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
)

type validationGetter struct {
	fakeGetter
	etag string
}

func (g *validationGetter) GetPage(ctx context.Context, u, tag, modified string) (*Response, error) {
	g.etag = tag
	if tag != "" {
		return &Response{NotModified: true}, nil
	}
	r, err := g.Get(ctx, u)
	if err == nil {
		r.ETag = "v1"
	}
	return r, err
}

func TestSonyChecksAllItemsAndValidatesCachedBodies(t *testing.T) {
	src := domain.SourceConfig{Kind: domain.SourceAPI, URL: "https://www.sonymusic.co.jp/json/v2/artist/A/information/start/0/count/30", Article: domain.ArticleOptions{Keywords: []string{"チケット"}}}
	g := &validationGetter{}
	const feed = `callback({"items":[{"title":"チケット","article":"先行受付","link":"/1"},{"title":"チケット","article":"締切 23:59","link":"/2"},{"title":"新曲","link":"/3"}]});`
	g.pages = map[string]string{src.URL: feed}
	now := time.Now()
	env := Env{Get: g, Now: func() time.Time { return now }, Known: func(u string) bool { return !strings.HasSuffix(u, "/3") }}
	scan := func(n int, unchanged bool) {
		t.Helper()
		r, err := (API{}).Fetch(t.Context(), src, env)
		if err != nil || r.NotModified != unchanged || len(r.Announcements) != n || r.Site.Health != (ScanHealth{3, 2}) || len(r.Warnings) != 0 {
			t.Fatalf("result %+v, %v", r, err)
		}
		if n == 1 && (!strings.Contains(r.Announcements[0].RawText, "22:00") || !strings.HasSuffix(r.Announcements[0].URL, "/2")) {
			t.Fatal("missed a deadline edit below the first item")
		}
		env.Previous = r.Site
	}
	scan(2, false)
	scan(0, true)
	if g.etag != "v1" {
		t.Fatal("missing persisted validator")
	}
	env.Previous.ETag = ""
	scan(0, true)
	env.Previous.ETag = ""
	g.pages[src.URL] = strings.Replace(feed, "23:59", "22:00", 1)
	scan(1, false)
	g.pages[src.URL] = strings.Replace(g.pages[src.URL], `"チケット","article":"締切`, `"延期","article":"締切`, 1)
	env.Previous.ETag = ""
	scan(1, false)
	now = now.Add(24 * time.Hour)
	scan(2, false)
	env.ForceDetails = true
	scan(2, false)
	env.ForceDetails = false
	env.Known = func(u string) bool { return strings.HasSuffix(u, "/2") }
	scan(2, false)
}

func TestSonyFeedHealth(t *testing.T) {
	src := domain.SourceConfig{URL: "https://www.sonymusic.co.jp/json/v2/artist/A/live/start/0/count/50", Kind: domain.SourceAPI}
	g := &fakeGetter{pages: map[string]string{src.URL: `{"items":[]}`}}
	env := Env{Get: g}
	scan := func() (Result, error) { return (API{}).Fetch(t.Context(), src, env) }
	if r, err := scan(); err != nil || len(r.Warnings) > 0 {
		t.Fatalf("valid empty list %v %v", r, err)
	}
	env.Previous = &SiteState{Health: ScanHealth{Candidates: 1}}
	for _, bad := range []string{`{}`, `{"items":null}`, `{"items":[]}`, `{"items":[{}]}`, `{"items":[{"tourName":"TOUR","link":"/1"}]}`, `<html>maintenance</html>`} {
		g.pages[src.URL] = bad
		if r, err := scan(); err == nil || r.Site != nil {
			t.Fatalf("bad feed accepted: %s", bad)
		}
	}
	g.pages[src.URL] = `{"items":[{"tourName":"TOUR","link":"/1","tourInfo":"12/14 東京ドーム"},{}]}`
	if r, err := scan(); err != nil || len(r.Announcements) != 1 || len(r.Warnings) != 1 || !r.Site.Pending {
		t.Fatalf("partial list: %+v %v", r, err)
	}
	src.URL = "https://notsonymusic.co.jp/json/v2/artist/X/live/"
	if IsSonyFeed(src) {
		t.Fatal("unrelated host identified as Sony")
	}
}

func TestWebsiteHealthSeparatesFiltersFromMissingSelectors(t *testing.T) {
	src := domain.SourceConfig{URL: "https://example.org/", Follow: "/news/", Article: domain.ArticleOptions{Keywords: []string{"LIVE"}, Exclude: []string{"DVD"}}}
	g := &fakeGetter{pages: map[string]string{src.URL: `<a href="/news/1"></a><a href="/news/1">LIVE DVD</a><a href="/news/2">新曲</a>`}}
	env := Env{Get: g}
	scan := func(warnings int) Result {
		t.Helper()
		r, err := (Website{}).Fetch(t.Context(), src, env)
		if err != nil || len(r.Warnings) != warnings {
			t.Fatalf("%+v %v", r, err)
		}
		return r
	}
	if h := scan(0).Site.Health; h != (ScanHealth{2, 0}) {
		t.Fatal(h)
	}
	g.pages[src.URL] = `<a href="/news/1"><img></a>`
	scan(1)
	g.pages[src.URL] = `<a href="/new-path/1">LIVE</a>`
	scan(1)
	g.pages[src.URL] = `<a href="/news/1"></a><a href="/news/1">LIVE</a>`
	g.pages[src.URL+"news/1"] = "Tour"
	if h := scan(0).Site.Health; h != (ScanHealth{1, 1}) {
		t.Fatal(h)
	}
	in := inlineSource(domain.ArticleOptions{Keywords: []string{"no matches"}})
	if r := fetchInline(t, in, read(t, "higedan_list.html")); r.Site.Health.Candidates == 0 || len(r.Warnings) != 0 {
		t.Fatalf("filtered inline list %+v", r)
	}
}
