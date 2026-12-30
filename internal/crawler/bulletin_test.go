package crawler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

func TestRetryTruncatedBody(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "5")
		if attempts.Add(1) == 1 {
			fmt.Fprint(w, "cu")
			return
		}
		fmt.Fprint(w, "whole")
	}))
	defer srv.Close()
	f := NewFetcher()
	f.IgnoreRobots = true
	p, err := f.Get(t.Context(), srv.URL)
	if err != nil || string(p.Body) != "whole" || attempts.Load() != 2 {
		t.Fatalf("%v %v", p, err)
	}
}

type venueGetter struct{ clock string }

func (g *venueGetter) Get(_ context.Context, u string) (*sources.Response, error) {
	if g.clock == "" || u != "https://www.tdgarden.com/events/detail/yoasobi" {
		return nil, errors.New("unavailable")
	}
	return &sources.Response{URL: u, Text: "YOASOBI | TD Garden Date August 4, 2026 Event Starts " + g.clock + " Doors All doors open at 7:00 PM"}, nil
}

func TestSyncRechecksUnchangedArtistPage(t *testing.T) {
	cat := catalog.New(dedup.Options{})
	cfg := domain.SourceConfig{ID: "official-yoasobi", Kind: domain.SourceAPI, Enabled: true, Layer: domain.LayerLive, Artist: "YOASOBI", Interval: time.Hour}
	sc := New(cat, []domain.SourceConfig{cfg})
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, domain.Tokyo)
	sc.Now = func() time.Time { return now }
	getter := &venueGetter{"8:00PM"}
	sc.Getter = getter
	var calls int
	sc.Adapters[cfg.Kind] = fakeAdapter(func(_ domain.SourceConfig) (sources.Result, error) {
		calls++
		if calls > 1 {
			return sources.Result{NotModified: true}, nil
		}
		return sources.Result{Announcements: []domain.PublicAnnouncement{{URL: "https://artist.example/show", Schedule: true, FetchedAt: now, ArtistHints: []string{"YOASOBI"}, Title: "YOASOBI NORTH AMERICA TOUR", RawText: "2026.08.04(火) その他 ボストン/TD Garden(アメリカ)"}}}, nil
	})
	check := func(want string) {
		t.Helper()
		res := sc.RunOnce(t.Context(), cfg.ID)
		events := cat.Snapshot().Events
		if len(res) != 1 || res[0].State != domain.SyncSucceeded || len(events) != 1 || events[0].StartAt == nil || events[0].StartAt.String() != want || events[0].StartDate.Day != 5 || len(cat.Announcements()[0].Checks) != 1 {
			t.Fatalf("%+v %+v", res, events)
		}
	}
	check("09:00")
	before := cat.Announcements()[0]
	now = now.Add(2 * time.Hour)
	getter.clock = "8:30PM"
	check("09:30")
	if len(cat.Announcements()[0].Edits) != 1 || before.Checks[0].Start.Minute() != 0 {
		t.Fatal("lost revision history or mutated previous snapshot")
	}
	now = now.Add(2 * time.Hour)
	getter.clock = ""
	check("09:30")
	if len(sc.Statuses()[0].Warnings) == 0 {
		t.Fatal("missing lookup warning")
	}
	next := before
	next.RawText += "\nSTART 18:00"
	next.ContentHash = ""
	cat.Ingest([]domain.PublicAnnouncement{next})
	if cat.Confirm(before, before.Checks[0]) || len(cat.Announcements()[0].Checks) > 0 {
		t.Fatal("stale response applied to new revision")
	}
}

func TestReferenceDoesNotFollowRedirect(t *testing.T) {
	var redirected atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/live/tour" {
			http.Redirect(w, req, "/login", http.StatusFound)
			return
		}
		redirected.Add(1)
	}))
	defer site.Close()
	f := NewFetcher()
	f.IgnoreRobots = true
	if _, err := newRunGetter(f).GetReference(t.Context(), site.URL+"/live/tour"); err == nil || redirected.Load() != 0 {
		t.Fatalf("redirect: %v, followed %d", err, redirected.Load())
	}
}
