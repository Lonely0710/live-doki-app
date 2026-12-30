package views

import (
	"sort"

	"livedoki/internal/catalog"
	"livedoki/internal/domain"
)

// filterCacheKey uniquely captures every filter input that changes which
// calendar or map entries match. It holds only comparable values so cache
// lookups are allocation-free once disabled sources are fingerprinted.
type filterCacheKey struct {
	query       string
	kindOn      [5]bool
	onlyChanged bool
	onlyReview  bool
	region      string
	city        string
	disabledSrc string
}

type rangeCacheKey struct {
	snap  *catalog.Snapshot
	first domain.Date
	last  domain.Date
	fkey  filterCacheKey
}

type scopedFilterKey struct {
	snap  *catalog.Snapshot
	today domain.Date
	scope int
	fkey  filterCacheKey
}

type rawArtistsCacheKey struct {
	snap  *catalog.Snapshot
	today domain.Date
}

type sortedArtistsCacheKey struct {
	snap    *catalog.Snapshot
	today   domain.Date
	pinsVer uint64
}

// viewCache holds per-App derived read-only data so immediate-mode frames
// do not repeat full catalog scans during hover, scroll, or animation ticks.
// It never stores ui.Element or *ui.Context references.
type viewCache struct {
	stage *stageSnapshot

	// These lists can be visible together. Keep one result per consumer.
	calendar, week, day, deadlines entryRange
	searchKey                      scopedFilterKey
	searchList                     []domain.Entry

	mapKey   scopedFilterKey
	mapData  mapStats
	mapGen   uint64
	mapValid bool

	rawArtistsKey   rawArtistsCacheKey
	rawArtists      []catalog.ArtistSummary
	rawArtistsValid bool

	sortedArtistsKey   sortedArtistsCacheKey
	sortedArtists      []catalog.ArtistSummary
	sortedArtistsValid bool
}

type entryRange struct {
	key   rangeCacheKey
	list  []domain.Entry
	lives int
}

func (r *entryRange) entries(key rangeCacheKey, compute func() []domain.Entry) ([]domain.Entry, int, int) {
	if r.key != key {
		list := compute()
		lives := 0
		for i := range list {
			if list[i].Kind == domain.EntryLive {
				lives++
			}
		}
		*r = entryRange{key: key, list: list, lives: lives}
	}
	return r.list, r.lives, len(r.list) - r.lives
}

func (vc *viewCache) mapStats(snap *catalog.Snapshot, today domain.Date, scope int, fkey filterCacheKey, compute func() mapStats) (mapStats, uint64) {
	key := scopedFilterKey{snap: snap, today: today, scope: scope, fkey: fkey}
	if vc.mapValid && vc.mapKey == key {
		return vc.mapData, vc.mapGen
	}
	st := compute()
	vc.mapKey = key
	vc.mapData = st
	vc.mapGen++
	vc.mapValid = true
	return st, vc.mapGen
}

func (vc *viewCache) rawArtistSummaries(snap *catalog.Snapshot, today domain.Date) []catalog.ArtistSummary {
	key := rawArtistsCacheKey{snap: snap, today: today}
	if vc.rawArtistsValid && vc.rawArtistsKey == key {
		return vc.rawArtists
	}
	sums := snap.ArtistSummaries(today)
	vc.rawArtistsKey = key
	vc.rawArtists = sums
	vc.rawArtistsValid = true
	return sums
}

func (vc *viewCache) artistSummaries(snap *catalog.Snapshot, today domain.Date, pinsVer uint64, pins map[string]bool) []catalog.ArtistSummary {
	key := sortedArtistsCacheKey{snap: snap, today: today, pinsVer: pinsVer}
	if vc.sortedArtistsValid && vc.sortedArtistsKey == key {
		return vc.sortedArtists
	}
	base := vc.rawArtistSummaries(snap, today)
	out := make([]catalog.ArtistSummary, len(base))
	copy(out, base)
	sort.SliceStable(out, func(i, j int) bool {
		return pins[out[i].Artist.ID] && !pins[out[j].Artist.ID]
	})
	vc.sortedArtistsKey = key
	vc.sortedArtists = out
	vc.sortedArtistsValid = true
	return out
}
