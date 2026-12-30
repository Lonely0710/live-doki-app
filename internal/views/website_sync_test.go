package views

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"livedoki/config"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
)

func TestWebsiteDetailAndFeatureRevalidateAfterRestart(t *testing.T) {
	var details, features, edits, listHits, detailHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		match := r.Header.Get("If-None-Match")
		switch r.URL.Path {
		case "/robots.txt":
			fmt.Fprint(w, "User-agent: *\nAllow: /")
		case "/list":
			if match == `"list"` {
				listHits.Add(1)
				w.WriteHeader(304)
				return
			}
			w.Header().Set("ETag", `"list"`)
			fmt.Fprint(w, `<a href="/detail">Live</a>`)
		case "/detail":
			details.Add(1)
			if match == `"detail"` {
				detailHits.Add(1)
				w.WriteHeader(304)
				return
			}
			w.Header().Set("ETag", `"detail"`)
			fmt.Fprint(w, `<a href="/tour">Tour</a>`)
		case "/tour":
			features.Add(1)
			start, end := "18:00", "20日（火）"
			if edits.Load() > 0 {
				start, end = "19:00", "22日（木）"
			}
			fmt.Fprintf(w, `<title>ステラリウム TOUR 2026</title>
				<p>▼ツアー情報</p><p>11月8日（日）東京 Spotify O-EAST</p>
				<p>OPEN 17:00 / START %s</p><p>▼チケット情報</p>
				<p>【オフィシャル最速先行（抽選）】</p>
				<p>受付期間：10月12日（月）12:00～10月%s23:59</p>
				<p><a href="https://tickets.example/%d">チケット購入</a></p>`, start, end, edits.Load())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, domain.Tokyo)
	opt := Options{Config: config.Config{Sources: []domain.SourceConfig{
		{ID: "band", URL: server.URL + "/list", Kind: domain.SourceOfficialSite, Follow: "/detail$", Feature: "/tour$", Enabled: true, Interval: 6 * time.Hour},
	}}, CachePath: filepath.Join(t.TempDir(), "cache.json"), Now: func() time.Time { return now }, Go: func(fn func()) { fn() }}
	open := func() *App {
		app := New(opt)
		app.opt.Scheduler.Getter = &crawler.Fetcher{Client: server.Client(), Delay: time.Millisecond}
		return app
	}
	app := open()
	app.Refresh()
	if snap := app.opt.Catalog.Snapshot(); len(snap.Events) != 1 || len(snap.Rounds) != 1 {
		t.Fatalf("bad initial content: %+v %+v", snap.Events, snap.Rounds)
	}
	now = now.Add(time.Minute)
	app = open()
	app.Refresh()
	if details.Load() != 1 || features.Load() != 1 {
		t.Fatal("unchanged pages downloaded again")
	}
	if len(app.opt.Scheduler.Due(now.Add(6*time.Hour-time.Minute))) != 1 {
		t.Fatal("list check postponed scheduled detail refresh")
	}
	edits.Store(1)
	now = now.Add(6 * time.Hour)
	app = open()
	app.Refresh()
	if details.Load() != 2 || features.Load() != 2 || listHits.Load() != 2 || detailHits.Load() != 1 {
		t.Fatal("304 on parent suppressed a scheduled check")
	}
	app = open()
	snap := app.opt.Catalog.Snapshot()
	if len(snap.Events) != 1 || len(snap.Rounds) != 1 {
		t.Fatalf("lost events or rounds: %+v %+v", snap.Events, snap.Rounds)
	}
	e, r := snap.Events[0], snap.Rounds[0]
	if e.StartAt == nil || e.StartAt.Hour != 19 || r.ClosesAt == nil || r.ClosesAt.Date.Day != 22 || len(e.Changes) == 0 || len(r.Changes) == 0 {
		t.Fatalf("missed in-place edits: event=%+v round=%+v", e, r)
	}
	if r.PurchaseURL != "https://tickets.example/1" {
		t.Fatalf("ticket URL=%q", r.PurchaseURL)
	}
	edits.Store(2)
	app.Refresh("band")
	if details.Load() != 3 || features.Load() != 3 {
		t.Fatal("single-source refresh should bypass recent checks")
	}
	app = open()
	r = app.opt.Catalog.Snapshot().Rounds[0]
	if r.PurchaseURL != "https://tickets.example/2" || r.Changes[len(r.Changes)-1].Old != "https://tickets.example/1" {
		t.Fatalf("href-only edit lost: %+v", r)
	}
	now = now.Add(24 * time.Hour)
	app.Refresh()
	if listHits.Load() != 2 || detailHits.Load() != 1 || details.Load() != 4 || features.Load() != 4 {
		t.Fatal("stale validators must be bypassed after a day")
	}
}
