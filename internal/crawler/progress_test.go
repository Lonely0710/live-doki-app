package crawler

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

func TestProgressBeforeSlowSourceFinishes(t *testing.T) {
	cat := catalog.New(dedup.Options{})
	s := New(cat, []domain.SourceConfig{
		{ID: "slow", Kind: "test", Enabled: true},
		{ID: "fast", Kind: "test", Enabled: true},
	})
	release := make(chan struct{})
	resume := sync.OnceFunc(func() { close(release) })
	defer resume()
	s.Adapters["test"] = fakeAdapter(func(src domain.SourceConfig) (sources.Result, error) {
		if src.ID == "slow" {
			<-release
			return sources.Result{}, errors.New("offline")
		}
		return sources.Result{Announcements: []domain.PublicAnnouncement{{
			URL: "https://example.org/show", Title: "X、ワンマン開催",
			RawText:     "▼ライヴ情報\n12月5日(土) 東京 渋谷WWW",
			PublishedAt: time.Date(2026, 10, 1, 0, 0, 0, 0, domain.Tokyo),
		}}}, nil
	})
	visible := make(chan struct{})
	notify := sync.OnceFunc(func() { close(visible) })
	s.OnChange = func() {
		if len(cat.Snapshot().Events) == 1 {
			notify()
		}
	}
	saves := 0
	s.AfterSync = func() { saves++ }
	done := make(chan []domain.SyncRun, 1)
	go func() { done <- s.RunOnce(t.Context()) }()
	select {
	case <-visible:
	case <-time.After(3 * time.Second):
		t.Fatal("the fast source waited for the slow source")
	}
	st := s.Statuses()
	if !s.Running() || st[0].State != domain.SyncRunning || st[1].State != domain.SyncSucceeded || len(s.Log()) != 1 {
		t.Fatalf("progress = %+v", st)
	}
	resume()
	runs := <-done
	if len(runs) != 2 || runs[0].SourceID != "slow" || runs[0].State != domain.SyncFailed || runs[1].SourceID != "fast" {
		t.Fatalf("runs out of configuration order: %+v", runs)
	}
	if s.Running() || saves != 1 || len(cat.Snapshot().Events) != 1 {
		t.Fatalf("running = %v, saves = %d, events = %d", s.Running(), saves, len(cat.Snapshot().Events))
	}
}

func TestStartupSyncsOnlyDueSources(t *testing.T) {
	now := time.Date(2026, 12, 28, 16, 0, 0, 0, domain.Tokyo)
	var cfg []domain.SourceConfig
	for _, id := range []string{"fresh", "due", "changed", "failed", "partial", "future", "manual"} {
		cfg = append(cfg, domain.SourceConfig{ID: id, Kind: "test", Enabled: true, Interval: 6 * time.Hour})
	}
	cfg[6].Interval = 0
	newScheduler := func() *Scheduler {
		s := New(catalog.New(dedup.Options{}), cfg)
		s.Now = func() time.Time { return now }
		s.Adapters["test"] = fakeAdapter(func(src domain.SourceConfig) (sources.Result, error) {
			switch src.ID {
			case "partial":
				return sources.Result{Warnings: []string{"incomplete"}}, nil
			case "failed":
				return sources.Result{}, errors.New("offline")
			}
			return sources.Result{}, nil
		})
		return s
	}
	first := newScheduler()
	first.RunOnce(t.Context())
	state := first.RefreshState()
	times := state.Times
	if len(times) != 4 {
		t.Fatalf("saved %d successful automatic sources, want 4", len(times))
	}
	times[syncKey(cfg[1])] = now.Add(-6 * time.Hour)
	times[syncKey(cfg[5])] = now.Add(time.Minute)
	cfg[2].Follow = "/changed/"
	s := newScheduler()
	s.RestoreRefreshState(state)
	synced := make(chan struct{}, 1)
	s.AfterSync = func() { synced <- struct{}{} }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s.Start(ctx)
	select {
	case <-synced:
	case <-time.After(3 * time.Second):
		t.Fatal("due sources did not run at startup")
	}
	cancel()
	var ids []string
	for _, run := range s.Log() {
		ids = append(ids, run.SourceID)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"changed", "due", "failed", "future", "partial"}) {
		t.Fatalf("automatic runs = %v", ids)
	}
	if runs := s.RunOnce(t.Context()); len(runs) != len(cfg) {
		t.Fatalf("manual refresh skipped sources: %v", runs)
	}
}

func TestHostQueueHonorsCancellation(t *testing.T) {
	f := NewFetcher()
	host := f.host("example.org")
	host.slot <- struct{}{}
	defer func() { <-host.slot }()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := f.Get(ctx, "https://example.org/wait")
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled queue wait: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled request blocked on an occupied host")
	}
}
