package crawler

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

func TestReviewWindowsUseTokyoAndKeepUnknownTimes(t *testing.T) {
	m := domain.Moment{Date: domain.Date{Year: 2027, Month: 1, Day: 1}, Clock: &domain.Clock{Hour: 25}}
	at := time.Date(2027, 1, 1, 16, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ before, interval time.Duration }{
		{73 * time.Hour, 0}, {72 * time.Hour, 3 * time.Hour}, {24 * time.Hour, time.Hour}, {6 * time.Hour, 30 * time.Minute}, {time.Hour, 10 * time.Minute}, {5 * time.Minute, 5 * time.Minute},
	} {
		if v := watchAt(at.Add(-tc.before), m, false); v.Every != tc.interval {
			t.Errorf("%v before: %v", tc.before, v)
		}
	}
	r := watchAt(at, m, false)
	if !r.Due(at.Add(-time.Second), at) || r.Due(at, at) {
		t.Fatal("missed or repeated boundary")
	}
	if !watchAt(at.Add(4*time.Hour), m, false).Due(at.Add(-time.Hour), at.Add(4*time.Hour)) {
		t.Fatal("missed while asleep")
	}
	if !watchAt(at.Add(30*time.Minute), m, true).Due(at, at.Add(30*time.Minute)) || watchAt(at.Add(121*time.Minute), m, true).Due(at, at.Add(121*time.Minute)) {
		t.Fatal("late results")
	}
	m.Clock = nil
	if r := watchAt(at.Add(-2*time.Hour), m, false); r.Every != time.Hour || !r.After.IsZero() {
		t.Fatal("date-only: ", r)
	}
}

const (
	listURL      = "https://example.org/"
	hotURL       = listURL + "detail/1"
	otherURL     = listURL + "detail/2"
	upcomingHTML = `<title>ステラリウム TOUR 2026</title><p>▼ツアー情報</p><p>11月8日（日）東京 Spotify O-EAST</p><p>OPEN 17:00 / START 18:00</p><p>▼チケット情報</p><p>【オフィシャル最速先行（抽選）】</p><p>受付期間：10月12日（月）12:00～10月20日（火）23:59</p><p>当落発表：10月23日（金）18:00</p>`
)

type watchGetter struct {
	pages map[string]string
	got   []string
	block chan struct{}
}

func (g *watchGetter) Get(ctx context.Context, u string) (*sources.Response, error) {
	return g.GetPage(ctx, u, "", "")
}
func (g *watchGetter) GetPage(ctx context.Context, u, tag, modified string) (*sources.Response, error) {
	g.got = append(g.got, u)
	if u == otherURL && g.block != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-g.block:
		}
	}
	body, ok := g.pages[u]
	if !ok {
		return nil, errors.New("offline")
	}
	return &sources.Response{URL: u, Text: body, ETag: "stale", NotModified: tag != ""}, nil
}
func watchScheduler(now *time.Time) (*Scheduler, *watchGetter) {
	cfg := domain.SourceConfig{ID: "live", Kind: domain.SourceOfficialSite, Artist: "ステラリウム", Enabled: true, URL: listURL, Follow: "/detail/", Interval: 12 * time.Hour}
	s := New(catalog.New(dedup.Options{}), []domain.SourceConfig{cfg})
	s.Now = func() time.Time { return *now }
	g := &watchGetter{pages: map[string]string{listURL: `<a href="/detail/2">Other</a><a href="/detail/1">LIVE</a>`, hotURL: upcomingHTML, otherURL: "Other"}}
	s.Getter = g
	return s, g
}

func TestActiveCheckFindsBodyOnlyEditAndReschedules(t *testing.T) {
	now := time.Date(2026, 10, 20, 23, 10, 0, 0, domain.Tokyo)
	s, g := watchScheduler(&now)
	s.runOnce(t.Context(), automatic)
	if n := len(s.Catalog.Snapshot().Rounds); n != 1 {
		t.Fatalf("%d rounds", n)
	}
	g.got = nil
	now = now.Add(9 * time.Minute)
	if len(s.Due(now)) != 0 {
		t.Fatal("premature watch")
	}
	now = now.Add(time.Minute)
	g.pages[hotURL] = strings.Replace(upcomingHTML, "20日（火）", "22日（木）", 1)
	s.runOnce(t.Context(), automatic)
	r := s.Catalog.Snapshot().Rounds[0]
	if !slices.Equal(g.got, []string{listURL, hotURL}) || r.ClosesAt.Date.Day != 22 || len(r.Changes) == 0 {
		t.Fatalf("%v %+v", g.got, r)
	}
	if len(s.Due(now.Add(time.Hour))) != 0 {
		t.Fatal("old deadline still scheduled")
	}
	if len(s.Due(now.Add(3*time.Hour))) != 1 {
		t.Fatal("new deadline not scheduled")
	}
	// A review of one page must not advance the ordinary page's deadline.
	if !s.Statuses()[0].Next.Equal(now.Add(12*time.Hour - 10*time.Minute)) {
		t.Fatal("postponed regular check")
	}
}

func TestResultBoundaryAfterRestartAndRetry(t *testing.T) {
	now := time.Date(2026, 10, 23, 17, 59, 0, 0, domain.Tokyo)
	s, _ := watchScheduler(&now)
	s.runOnce(t.Context(), automatic)
	state := s.RefreshState()
	again, g := watchScheduler(&now)
	again.Catalog.Restore(s.Catalog.Announcements())
	again.RestoreRefreshState(state)
	if len(again.Due(now)) > 0 {
		t.Fatal("too early")
	}
	now = now.Add(time.Minute)
	delete(g.pages, hotURL)
	again.runOnce(t.Context(), automatic)
	if len(g.got) != 2 || len(again.Statuses()[0].Warnings) == 0 || len(again.Catalog.Snapshot().Rounds) != 1 {
		t.Fatalf("%v %v", g.got, again.Statuses())
	}
	if len(again.Due(now.Add(time.Minute))) != 0 {
		t.Fatal("retry storm")
	}
	g.pages[hotURL] = upcomingHTML
	now = now.Add(5 * time.Minute)
	if len(again.runOnce(t.Context(), automatic)) != 1 || len(again.Due(now)) > 0 || len(again.Due(now.Add(30*time.Minute))) != 1 {
		t.Fatal("failed to recover or schedule late result")
	}
}

func TestResumePublishesUrgentChangeBeforeSlowPage(t *testing.T) {
	now := time.Date(2026, 11, 5, 17, 20, 0, 0, domain.Tokyo)
	s, g := watchScheduler(&now)
	s.runOnce(t.Context(), automatic)
	now = now.Add(72 * time.Hour)
	g.got = nil
	g.pages[hotURL] = strings.Replace(upcomingHTML, "START 18:00", "START 19:00", 1)
	g.block = make(chan struct{})
	release := sync.OnceFunc(func() { close(g.block) })
	defer release()
	visible := make(chan struct{})
	notify := sync.OnceFunc(func() { close(visible) })
	s.OnChange = func() {
		if e := s.Catalog.Snapshot().Events; len(e) == 1 && e[0].StartAt != nil && e[0].StartAt.Hour == 19 {
			notify()
		}
	}
	done := make(chan []domain.SyncRun, 1)
	go func() { done <- s.runOnce(t.Context(), automatic) }()
	select {
	case <-visible:
	case <-time.After(3 * time.Second):
		t.Fatal("urgent change waiting for unrelated page")
	}
	if !s.Running() {
		t.Fatal("did not keep the slower check")
	}
	release()
	if runs := <-done; len(runs) != 1 || runs[0].Updated != 1 || runs[0].Fetched != 2 || !slices.Equal(g.got, []string{listURL, hotURL, otherURL}) {
		t.Fatalf("%+v %v", runs, g.got)
	}
}

func TestWatchIncludesMatchingNewsOnly(t *testing.T) {
	now := time.Date(2026, 11, 8, 17, 0, 0, 0, domain.Tokyo)
	s, _ := watchScheduler(&now)
	for _, id := range []string{"news", "off", "manual", "other"} {
		cfg := domain.SourceConfig{ID: id, Kind: "fake", Enabled: id != "off", Artist: "ステラリウム", Layer: domain.LayerNews, Interval: 6 * time.Hour}
		if id == "other" {
			cfg.Artist = "other"
		}
		if id == "manual" {
			cfg.Interval = 0
		}
		s.Add(cfg)
	}
	s.Adapters["fake"] = fakeAdapter(func(domain.SourceConfig) (sources.Result, error) { return sources.Result{}, nil })
	s.runOnce(t.Context(), automatic)
	if got := s.Due(now.Add(30 * time.Minute)); !slices.Equal(got, []string{"live", "news"}) {
		t.Fatal(got)
	}
}

func TestHostSpacingCountsTransferButPreservesCooldown(t *testing.T) {
	start := time.Now()
	for _, tc := range []struct{ latency, spacing, prior, want time.Duration }{
		{500 * time.Millisecond, 2 * time.Second, 0, 2 * time.Second},
		{1500 * time.Millisecond, 2 * time.Second, 0, 2500 * time.Millisecond},
		{time.Second, 2 * time.Second, 4 * time.Second, 4 * time.Second},
		{3 * time.Second, 0, 0, 4 * time.Second},
	} {
		hs := hostState{started: start, last: start.Add(tc.latency), spacing: tc.prior}
		if got := hs.nextRequest(time.Second, tc.spacing).Sub(start); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}

func TestSonyOnShowDayHasPriorityAndBypassesStaleValidators(t *testing.T) {
	now := time.Date(2027, 11, 13, 17, 35, 0, 0, domain.Tokyo)
	live, news := sonySource("live"), sonySource("information")
	news.Layer = domain.LayerNews
	news.Artist = "other"
	s := New(catalog.New(dedup.Options{}), []domain.SourceConfig{news, live})
	s.Now = func() time.Time { return now }
	g := &watchGetter{pages: map[string]string{live.URL: sonyLiveJSON, news.URL: `{"items":[]}`}}
	s.Getter = g
	s.runOnce(t.Context(), automatic)
	g.got = nil
	now = now.Add(10 * time.Minute)
	g.pages[live.URL] = strings.Replace(sonyLiveJSON, "18:00", "19:00", 1)
	if got := s.Due(now); !slices.Equal(got, []string{"live"}) {
		t.Fatal(got)
	}
	s.RunOnce(t.Context())
	if !slices.Equal(g.got, []string{live.URL, news.URL}) || s.Catalog.Snapshot().Events[0].StartAt.Hour != 19 {
		t.Fatalf("priority or update lost: %v", g.got)
	}
}

func TestStartupOfflineRetriesAndRespectsDisable(t *testing.T) {
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, domain.Tokyo)
	s, g := watchScheduler(&now)
	delete(g.pages, listURL)
	s.runOnce(t.Context(), automatic)
	if len(s.Due(now.Add(4*time.Minute))) != 0 || len(s.Due(now.Add(5*time.Minute))) != 1 {
		t.Fatal("offline startup did not back off")
	}
	s.SetEnabled("live", false)
	if len(s.Due(now.Add(6*time.Hour))) != 0 {
		t.Fatal("disabled source retried")
	}
}
