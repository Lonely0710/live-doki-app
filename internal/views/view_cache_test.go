package views

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
)

func newTestAppForCache(t *testing.T) *App {
	t.Helper()
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{
		{Name: "Aimer"},
		{Name: "Vaundy"},
	}})
	cat.Ingest([]domain.PublicAnnouncement{
		{
			SourceID: "s1", URL: "https://example.com/1", Title: "Aimer TOUR",
			RawText:     "2027年1月10日(日) 東京都 東京ドーム\nOPEN 17:00 / START 18:00",
			ArtistHints: []string{"Aimer"}, Schedule: true, PublishedAt: now, FetchedAt: now,
		},
		{
			SourceID: "s2", URL: "https://example.com/2", Title: "Vaundy TOUR",
			RawText:     "2027年1月12日(火) 大阪府 京セラドーム大阪\nOPEN 17:00 / START 18:00",
			ArtistHints: []string{"Vaundy"}, Schedule: true, PublishedAt: now, FetchedAt: now,
		},
	})
	cat.Rebuild()
	app := New(Options{Catalog: cat, Now: func() time.Time { return now }})
	app.snap = cat.Snapshot()
	return app
}

func TestViewCacheInvalidation(t *testing.T) {
	app := newTestAppForCache(t)
	first := domain.Date{Year: 2027, Month: 1, Day: 1}
	last := domain.Date{Year: 2027, Month: 1, Day: 31}

	evs, lives, tickets := app.rangeEntries(first, last)
	if len(evs) != 2 || lives != 2 || tickets != 0 {
		t.Fatalf("rangeEntries = %d (%d/%d), want 2 (2/0)", len(evs), lives, tickets)
	}
	// Cached hit returns identical stats.
	_, lives2, _ := app.rangeEntries(first, last)
	if lives2 != 2 {
		t.Fatalf("cached lives = %d, want 2", lives2)
	}
	// Changing filter query invalidates range and map caches immediately.
	app.query = "aimer"
	evsFiltered, livesF, _ := app.rangeEntries(first, last)
	if len(evsFiltered) != 1 || livesF != 1 {
		t.Fatalf("filtered rangeEntries = %d, want 1", len(evsFiltered))
	}
	st1, gen1 := app.mapStatsWithGen()
	st2, gen2 := app.mapStatsWithGen()
	if st1.total != 1 || st2.total != 1 || gen1 != gen2 {
		t.Fatalf("mapStats cache mismatch: total=%d/%d gen=%d/%d", st1.total, st2.total, gen1, gen2)
	}
	app.query = ""
	st3, gen3 := app.mapStatsWithGen()
	if st3.total != 2 || gen3 == gen2 {
		t.Fatalf("mapStats did not invalidate on query change: total=%d gen=%d/%d", st3.total, gen2, gen3)
	}

	// Pinning increments pinsVer and re-sorts cached artistSummaries.
	before := app.artistSummaries()
	if len(before) < 2 {
		t.Fatalf("artists = %d, want >= 2", len(before))
	}
	target := before[1].Artist.ID
	app.pins[target] = true
	app.pinsVer++
	after := app.artistSummaries()
	if after[0].Artist.ID != target {
		t.Fatalf("pinned artist %s not first after pinsVer bump (got %s)", target, after[0].Artist.ID)
	}

	// cachedMarkers returns the exact same slice for unchanged statsGen and camera.
	r := ui.Rect{W: 800, H: 600}
	m1 := app.mapCam.cachedMarkers(st3, gen3, r)
	m2 := app.mapCam.cachedMarkers(st3, gen3, r)
	if len(m1) != len(m2) || len(m1) == 0 || &m1[0] != &m2[0] {
		t.Fatal("cachedMarkers did not reuse cached marker slice")
	}
}

func BenchmarkRangeEntries(b *testing.B) {
	app := newTestAppForCache(&testing.T{})
	first := domain.Date{Year: 2027, Month: 1, Day: 1}
	last := domain.Date{Year: 2027, Month: 1, Day: 31}
	b.ResetTimer()
	for b.Loop() {
		app.rangeEntries(first, last)
	}
}

func BenchmarkArtistSummaries(b *testing.B) {
	app := newTestAppForCache(&testing.T{})
	b.ResetTimer()
	for b.Loop() {
		app.artistSummaries()
	}
}

func BenchmarkMapLayoutCached(b *testing.B) {
	app := newTestAppForCache(&testing.T{})
	st, gen := app.mapStatsWithGen()
	r := ui.Rect{W: 900, H: 620}
	b.ResetTimer()
	for b.Loop() {
		app.mapCam.cachedMarkers(st, gen, r)
	}
}

func TestConcurrentCalendarRangesAndSearch(t *testing.T) {
	app := newTestAppForCache(t)
	first := domain.Date{Year: 2027, Month: 1, Day: 1}
	last := first.AddDays(30)
	month := app.entries(first, last)
	day := first.AddDays(9)
	app.entries(day, day)
	app.filteredRange(&app.cache.week, day, day.AddDays(6))
	if got := app.entries(first, last); len(got) != 2 || &got[0] != &month[0] {
		t.Fatal("day and week strip displaced the month")
	}
	app.query = "aimer"
	initial := app.searchResults()
	if got := app.searchResults(); len(got) != 1 || &got[0] != &initial[0] {
		t.Fatalf("cached search = %v", got)
	}
	app.scope = ScopePast
	if len(app.searchResults()) != 0 {
		t.Fatal("past scope included future entries")
	}
	app.opt.Now = func() time.Time { return time.Date(2027, 1, 11, 0, 0, 0, 0, domain.Tokyo) }
	if len(app.searchResults()) != 1 {
		t.Fatal("scope did not advance after midnight in Japan")
	}
	app.query = "vaundy"
	if len(app.searchResults()) != 0 {
		t.Fatal("query did not invalidate cached search")
	}
}
