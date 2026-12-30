package views

import (
	"path/filepath"
	"testing"
	"time"

	"livedoki/config"
	"livedoki/internal/cache"
	"livedoki/internal/crawler"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
	"livedoki/locales"
)

func TestRefreshSurvivesRestart(t *testing.T) {
	now := time.Date(2026, 10, 21, 12, 0, 0, 0, domain.Tokyo)
	opt := Options{
		Config: config.Config{Sources: []domain.SourceConfig{
			{ID: "demo", Kind: domain.SourceDemo, Enabled: true, Interval: 6 * time.Hour},
		}},
		Now:       func() time.Time { return now },
		CachePath: filepath.Join(t.TempDir(), "cache.json"),
		Go:        func(fn func()) { fn() },
	}
	app := New(opt)
	app.Refresh()
	n := len(app.opt.Catalog.Snapshot().Events)
	if n == 0 {
		t.Fatal("missing demo shows")
	}
	again := New(opt)
	s := again.opt.Scheduler
	if len(again.snap.Events) != n || !s.Statuses()[0].LastSuccess.Equal(now) {
		t.Fatal("missing restored data or last sync time")
	}
	if len(s.Due(now.Add(6*time.Hour-time.Second))) != 0 || len(s.Due(now.Add(6*time.Hour))) != 1 {
		t.Fatal("restart changed the refresh interval")
	}
	if err := cache.Save(opt.CachePath, opt.Version, app.opt.Catalog.Announcements()); err != nil {
		t.Fatal(err)
	}
	legacy := New(opt)
	if len(legacy.snap.Events) != n || len(legacy.opt.Scheduler.Due(now)) != 1 {
		t.Fatal("a legacy cache needs to show its events and refresh once")
	}
}

func TestSourceHealthLabels(t *testing.T) {
	st := crawler.SourceStatus{Config: domain.SourceConfig{Enabled: true}, State: domain.SyncSucceeded, Health: sources.ScanHealth{Candidates: 10}}
	st.LastRun.NotModified = true
	if label, _, _ := stateLabel(st); label != locales.SourcesStateFiltered() {
		t.Fatal(label)
	}
	warning := st
	warning.Warnings = []string{"layout changed"}
	if label, _, _ := stateLabel(warning); label != locales.SourcesStateCheck() {
		t.Fatal(label)
	}
	if ok, failed, off, check := groupCounts([]crawler.SourceStatus{st, warning}); ok != 1 || failed != 0 || off != 0 || check != 1 {
		t.Fatal(ok, failed, off, check)
	}
}
