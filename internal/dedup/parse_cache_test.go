package dedup

import (
	"reflect"
	"testing"

	"livedoki/internal/domain"
)

func TestParseCacheMatchesFreshBuild(t *testing.T) {
	cache := make(ParseCache)
	a := ann("a", "https://example.org/1", "ステラリウム TOUR 2026", first, at(1, 9))
	a.ArtistHints = []string{"ステラリウム"}
	b := ann("b", "https://example.org/2", a.Title, "▼公演情報\n11月8日（日）東京 Spotify O-EAST\nOPEN 17:00 / START 18:00", at(2, 9))
	b.ArtistHints = a.ArtistHints
	opts := Options{Locale: "zh-Hans"}
	check := func(label string) {
		t.Helper()
		anns := []domain.PublicAnnouncement{a, b}
		got, want := cache.Build(anns, opts), Build(anns, opts)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: cached merge differs from a fresh build", label)
		}
	}
	check("first")
	check("unchanged")
	opts.Locale = "ja"
	check("language")
	a.ArtistHints = []string{"別のアーティスト"}
	check("artist")
	a.PublishedAt = at(1, 9).AddDate(1, 0, 0)
	check("reference date")
	a.Schedule = true
	check("schedule")
	a.RawText = "2027年11月8日 東京 Spotify O-EAST"
	check("body")
	a.Title = "公演中止"
	check("title")
	opts.Include = func(id string) bool { return id == "a" }
	check("filtered")
	if len(cache) != 2 {
		t.Fatalf("%d cached entries for two announcements", len(cache))
	}
}
