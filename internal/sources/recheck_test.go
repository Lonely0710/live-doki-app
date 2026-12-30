package sources

import (
	"slices"
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
)

func TestSiteChecksNewChangedAndRolledOffPages(t *testing.T) {
	const root = "https://site.example/"
	const first, second, third = root + "show/1", root + "show/2", root + "show/3"
	src := domain.SourceConfig{ID: "a", URL: root, Follow: "/show/", Article: domain.ArticleOptions{MaxPerSync: 2, Exclude: []string{"中止"}}}
	g := &fakeGetter{pages: map[string]string{
		root:  `<a href="show/1">One</a><a href="show/2">Two</a>`,
		first: "one", second: "two", third: "three",
	}}
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, domain.Tokyo)
	env := Env{Get: g, Known: func(string) bool { return true }, Now: func() time.Time { return now }}
	scan := func(want ...string) Result {
		t.Helper()
		g.got = nil
		res, err := Website{}.Fetch(t.Context(), src, env)
		if err != nil || !slices.Equal(g.got, want) {
			t.Fatalf("requests = %v, want %v, err = %v", g.got, want, err)
		}
		env.Previous = res.Site
		return res
	}
	scan(root, first, second)
	now = now.Add(time.Minute)
	scan(root)
	g.pages[root] += `<a href="show/3">Three</a>`
	scan(root, third)
	g.pages[root] = strings.Replace(g.pages[root], "Two", "Two 中止", 1)
	scan(root, second)
	env.Upcoming = map[string]domain.Date{first: domain.DateOf(now, domain.Tokyo).AddDays(2)}
	g.pages[root] = `<a href="show/2">Two 中止</a><a href="show/3">Three</a>`
	now = now.Add(5 * time.Minute)
	scan(root, first)
	env.ForceDetails = true
	if !scan(root, second, third).Site.Pending {
		t.Fatal("over-budget page not scheduled for followup")
	}
	env.ForceDetails = false
	scan(root, first)
}

func TestPageRetryAndMissingBody(t *testing.T) {
	const root = "https://site.example/"
	const detail = root + "show/1"
	g := &fakeGetter{pages: map[string]string{root: `<a href="show/1">One</a>`, detail: "old"}}
	src := domain.SourceConfig{URL: root, Follow: "/show/"}
	known := true
	env := Env{Get: g, Known: func(string) bool { return known }}
	scan := func() Result {
		t.Helper()
		g.got = nil
		res, err := Website{}.Fetch(t.Context(), src, env)
		if err != nil || !slices.Equal(g.got, []string{root, detail}) {
			t.Fatalf("requests=%v err=%v", g.got, err)
		}
		env.Previous = res.Site
		return res
	}
	scan()
	known = false
	scan()
	known = true
	g.pages[root] = `<a href="show/1">Updated</a>`
	delete(g.pages, detail)
	for _, failure := range []string{"", "<html></html>"} {
		if failure != "" {
			g.pages[detail] = failure
		}
		res := scan()
		if !res.Site.Pending || len(res.Warnings) == 0 || len(res.Announcements) != 0 {
			t.Fatalf("bad partial result: %+v", res)
		}
	}
	g.pages[detail] = "new"
	if res := scan(); res.Site.Pending || len(res.Announcements) != 1 || res.Announcements[0].RawText != "new" {
		t.Fatalf("retry failed: %+v", res)
	}
}

func TestWebsiteRechecksOrdinaryPagesAtBoundary(t *testing.T) {
	const root = "https://site.example/"
	const detail = root + "show/1"
	src := domain.SourceConfig{URL: root, Follow: "/show/", Interval: 12 * time.Hour}
	g := &fakeGetter{pages: map[string]string{root: `<a href="show/1">One</a>`, detail: "old"}}
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, domain.Tokyo)
	env := Env{Get: g, Known: func(string) bool { return true }, Now: func() time.Time { return now }}
	scan := func() Result {
		t.Helper()
		r, err := Website{}.Fetch(t.Context(), src, env)
		if err != nil {
			t.Fatal(err)
		}
		env.Previous = r.Site
		return r
	}
	scan()
	g.pages[detail] = "new"
	now = now.Add(30*time.Minute - time.Second)
	if got := scan(); len(got.Announcements) > 0 {
		t.Fatal("early refresh reloaded an unchanged listing")
	}
	now = now.Add(time.Second)
	if got := scan(); len(got.Announcements) != 1 || got.Announcements[0].RawText != "new" {
		t.Fatal("same label hid a detail change")
	}
}

func TestInlineListAndFeatureUseSeparateBodyMarkers(t *testing.T) {
	src := inlineSource(domain.ArticleOptions{})
	src.Feature = "/feature/"
	const feature = "https://event.higedan.example/feature/dometour"
	g := &fakeGetter{pages: map[string]string{
		src.URL: read(t, "higedan_list.html") + `<a href="` + feature + `">Dome Tour</a>`,
		feature: "<title>Dome Tour</title><p>2027年11月8日 東京ドーム</p>",
	}}
	res, err := Website{}.Fetch(t.Context(), src, Env{Get: g})
	if err != nil || len(res.Warnings) > 0 || len(res.Announcements) != 4 || res.Announcements[3].URL != feature || res.Site.Pending {
		t.Fatalf("independent tour page rejected: %+v err=%v", res, err)
	}
}

func TestArchiveRequiresPostEventBodyAndUnchangedLabel(t *testing.T) {
	const root = "https://site.example/"
	const old = root + "show/1"
	const unknown = root + "show/2"
	src := domain.SourceConfig{URL: root, Interval: 12 * time.Hour, Follow: "/show/"}
	g := &fakeGetter{pages: map[string]string{root: `<a href="show/1">LIVE</a><a href="show/2">Other</a>`, old: "old", unknown: "unknown"}}
	now := time.Date(2027, 1, 4, 9, 0, 0, 0, domain.Tokyo)
	last := domain.DateOf(now, domain.Tokyo)
	env := Env{Automatic: true, Get: g, Known: func(string) bool { return true }, Now: func() time.Time { return now }, LastDay: map[string]domain.Date{old: last}}
	scan := func(want ...string) {
		t.Helper()
		g.got = nil
		res, err := Website{}.Fetch(t.Context(), src, env)
		if err != nil || !slices.Equal(g.got, want) {
			t.Fatalf("got %v, want %v err=%v", g.got, want, err)
		}
		env.Previous = res.Site
	}
	scan(root, old, unknown)
	now = now.Add(10 * 24 * time.Hour)
	scan(root, old, unknown)
	checked := env.Previous.Pages[old].Checked
	now = now.Add(72 * time.Hour)
	scan(root, unknown)
	if !env.Previous.Pages[old].Checked.Equal(checked) || !env.Previous.Next(now, src.Interval).After(now) {
		t.Fatal("archive hit postponed verification or caused busy polling")
	}
	now = now.Add(4 * 24 * time.Hour)
	scan(root, old, unknown)
	now = now.Add(24 * time.Hour)
	g.pages[root] = strings.Replace(g.pages[root], "LIVE", "追加公演", 1)
	scan(root, old, unknown)
	env.ForceDetails = true
	scan(root, old, unknown)
}

func TestUrgentTourOffListPrecedesOrdinaryJobs(t *testing.T) {
	const root = "https://site.example/"
	const detail = root + "show/1"
	const tour = root + "tour/1"
	src := domain.SourceConfig{URL: root, Interval: 12 * time.Hour, Follow: "/show/", Feature: "/tour/"}
	g := &fakeGetter{pages: map[string]string{root: `<a href="show/1">LIVE</a><a href="tour/1">Tour</a>`, detail: "ordinary", tour: "tickets"}}
	now := time.Now()
	env := Env{Get: g, Known: func(string) bool { return true }, Now: func() time.Time { return now }, Automatic: true}
	first, err := Website{}.Fetch(t.Context(), src, env)
	if err != nil {
		t.Fatal(err)
	}
	env.Previous = first.Site
	env.Upcoming = map[string]domain.Date{tour: domain.DateOf(now, domain.Tokyo).AddDays(3)}
	env.Reviews = map[string]Review{tour: {Every: 30 * time.Minute}}
	g.pages[root] = `<a href="show/1">LIVE</a>`
	g.got = nil
	now = now.Add(72 * time.Hour)
	res, err := Website{}.Fetch(t.Context(), src, env)
	if err != nil || len(res.Announcements) != 2 || !slices.Equal(g.got, []string{root, tour, detail}) || res.Site.Pending {
		t.Fatalf("order %v, result %+v, error %v", g.got, res, err)
	}
}

func TestSeriesCollapseAndFeatureSubpages(t *testing.T) {
	const root = "https://site.example/"
	const tour = root + "feature/tour_2027"
	const ticket = root + "feature/tour_2027_ticket"
	const d1 = root + "news/detail/1"
	const d2 = root + "news/detail/2"
	const d3 = root + "news/detail/3"
	const d4 = root + "news/detail/4"
	const d5 = root + "news/detail/5"
	const fest = root + "news/detail/9"

	src := domain.SourceConfig{
		ID: "t", URL: root, Interval: 12 * time.Hour,
		Follow:  `/news/detail/\d+$`,
		Feature: `/feature/tour_2027(?:_ticket)?$`,
		Article: domain.ArticleOptions{ItemTitle: `<h3>`, Exclude: []string{"CANCELLED"}, MaxPerSync: 4},
	}
	listHTML := strings.Join([]string{
		`<a href="` + d1 + `"><span>2027/09/01</span><h3>My Tour 2027【東京】</h3></a>`,
		`<a href="` + d2 + `"><span>2027/09/02</span><h3>My Tour 2027【東京】（FC限定）</h3></a>`,
		`<a href="` + d3 + `"><span>2027/09/10</span><h3>My Tour 2027【大阪】</h3></a>`,
		`<a href="` + d4 + `"><span>2027/09/11</span><h3>My Tour 2027【大阪】</h3></a>`,
		`<a href="` + d5 + `"><span>2027/09/20</span><h3>My Tour 2027【追加公演】</h3></a>`,
		`<a href="` + fest + `"><span>2027/10/01</span><h3>Autumn Fest 2027</h3></a>`,
	}, "\n")
	g := &fakeGetter{pages: map[string]string{
		root:   listHTML,
		d1:     `<p>Detail 1 <a href="` + tour + `">Tour</a></p>`,
		d2:     `<p>Detail 2</p>`,
		d3:     `<p>Detail 3</p>`,
		d4:     `<p>Detail 4</p>`,
		d5:     `<p>Detail 5</p>`,
		fest:   `<p>Fest body</p>`,
		tour:   `<title>My Tour 2027</title><p>2027</p><p>9.1 wed. 豊洲PIT</p><p>9.2 thu. 豊洲PIT</p><p>9.10 fri. Zepp Osaka</p><p>9.11 sat. Zepp Osaka</p><p>9.20 mon. 福岡</p><a href="` + ticket + `">ticket</a>`,
		ticket: `<title>Ticket</title><p>先行受付 2027年1月10日(日)12:00〜2027年1月20日(水)23:59</p>`,
	}}
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	env := Env{Get: g, Known: func(string) bool { return true }, Now: func() time.Time { return now }}
	scan := func(want ...string) Result {
		t.Helper()
		g.got = nil
		res, err := Website{}.Fetch(t.Context(), src, env)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !slices.Equal(g.got, want) {
			t.Fatalf("requests = %v, want %v (warnings=%v)", g.got, want, res.Warnings)
		}
		env.Previous = res.Site
		return res
	}

	// 1. Cold sync: 1 tour rep + 1 fest (discovered below limit=4) + tour feature + 1-hop _ticket.
	res := scan(root, d1, fest, tour, ticket)
	if res.Site.Pending || len(res.Warnings) > 0 {
		t.Fatalf("unexpected pending/warnings: pending=%v warnings=%v", res.Site.Pending, res.Warnings)
	}
	if _, ok := res.Site.Pages[d2]; ok {
		t.Fatal("covered sibling must not be stored with zero Checked time in SiteState.Pages")
	}

	// 2. Warm sync immediately after: list page only, keeps rep + feature + _ticket alive.
	now = now.Add(time.Minute)
	res = scan(root)
	if _, ok := res.Site.Pages[tour]; !ok {
		t.Fatal("tour feature dropped on warm sync")
	}
	if _, ok := res.Site.Pages[ticket]; !ok {
		t.Fatal("ticket subpage dropped on warm sync")
	}

	// 3. Sibling label changes to CANCELLED (matches exclude): kept by detailLinks, fetched, forces feature refresh.
	g.pages[root] = strings.Replace(listHTML, `My Tour 2027【大阪】</h3></a>`, `My Tour 2027【大阪】 CANCELLED</h3></a>`, 1)
	now = now.Add(time.Minute)
	res = scan(root, d3, tour)
	if res.Site.Pending {
		t.Fatalf("unexpected pending after cancel refresh: %+v", res.Warnings)
	}

	// 4. Newly added sibling whose date IS covered vs NOT covered by feature page.
	const d6 = root + "news/detail/6"
	const d7 = root + "news/detail/7"
	g.pages[d6] = `<p>Detail 6 <a href="` + tour + `">Tour</a></p>`
	g.pages[d7] = `<p>Detail 7 unannounced extra</p>`
	g.pages[tour] += `<p>9.25 sat. 仙台</p>`
	g.pages[root] += "\n" +
		`<a href="` + d6 + `"><span>2027/09/25</span><h3>My Tour 2027【宮城】</h3></a>` + "\n" +
		`<a href="` + d7 + `"><span>2027/09/30</span><h3>My Tour 2027【福岡】</h3></a>`
	now = now.Add(time.Minute)
	res = scan(root, d6, tour, d7)
	if res.Site.Pending {
		t.Fatalf("unexpected pending: %+v", res.Warnings)
	}
}

func TestSeriesCollapseUncoveredSiblingAndNoFeatureAndFeatureFailure(t *testing.T) {
	const root = "https://site.example/"
	const tour = root + "feature/tour_2027"
	const d1 = root + "news/detail/1"
	const d2 = root + "news/detail/2"

	src := domain.SourceConfig{
		ID: "t", URL: root, Interval: 12 * time.Hour,
		Follow:  `/news/detail/\d+$`,
		Feature: `/feature/tour_2027$`,
		Article: domain.ArticleOptions{ItemTitle: `<h3>`, MaxPerSync: 4},
	}
	listHTML := `<a href="` + d1 + `"><span>2027/09/01</span><h3>Solo Live</h3></a>` +
		`<a href="` + d2 + `"><span>2027/09/02</span><h3>Solo Live</h3></a>`
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)

	// Sibling date missing from feature page: fetch sibling too.
	g := &fakeGetter{pages: map[string]string{
		root: listHTML,
		d1:   `<a href="` + tour + `">Tour</a>`,
		d2:   `<p>Day 2 body</p>`,
		tour: `<p>2027年9月1日(水) 東京</p>`,
	}}
	res, err := Website{}.Fetch(t.Context(), src, Env{Get: g, Now: func() time.Time { return now }})
	if err != nil || !slices.Equal(g.got, []string{root, d1, tour, d2}) || res.Site.Pending {
		t.Fatalf("uncovered sibling: got=%v res=%+v err=%v", g.got, res, err)
	}

	// Non-feature series (2-day ONE-MAN with no feature link): fetch both.
	g = &fakeGetter{pages: map[string]string{root: listHTML, d1: `<p>Day 1</p>`, d2: `<p>Day 2</p>`}}
	res, err = Website{}.Fetch(t.Context(), src, Env{Get: g, Now: func() time.Time { return now }})
	if err != nil || !slices.Equal(g.got, []string{root, d1, d2}) || res.Site.Pending {
		t.Fatalf("no feature series: got=%v res=%+v err=%v", g.got, res, err)
	}

	// Failed feature fetch: fall back to fetching sibling detail page.
	g = &fakeGetter{pages: map[string]string{
		root: listHTML,
		d1:   `<a href="` + tour + `">Tour</a>`,
		d2:   `<p>Day 2 fallback</p>`,
	}}
	res, err = Website{}.Fetch(t.Context(), src, Env{Get: g, Now: func() time.Time { return now }})
	if err != nil || !slices.Equal(g.got, []string{root, d1, tour, d2}) || !res.Site.Pending {
		t.Fatalf("feature failure fallback: got=%v res=%+v err=%v", g.got, res, err)
	}
}
