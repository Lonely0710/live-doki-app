package views

import (
	"sort"
	"strings"

	"livedoki/internal/domain"
)

// Filtering.

func (a *App) kindVisible(k domain.EntryKind) bool {
	for i, x := range domain.Kinds {
		if x == k {
			return a.kindOn[i]
		}
	}
	return true
}

func (a *App) filterKey() filterCacheKey {
	var disabled string
	if len(a.sourceOff) > 0 {
		var offIDs []string
		for id, off := range a.sourceOff {
			if off != nil && *off {
				offIDs = append(offIDs, id)
			}
		}
		if len(offIDs) > 0 {
			sort.Strings(offIDs)
			disabled = strings.Join(offIDs, "\x00")
		}
	}
	return filterCacheKey{
		query:       a.query,
		kindOn:      a.kindOn,
		onlyChanged: a.onlyChanged,
		onlyReview:  a.onlyReview,
		region:      a.region,
		city:        a.city,
		disabledSrc: disabled,
	}
}

func (a *App) filtersActive() bool {
	for i, on := range a.kindOn {
		if a.section == SectionMap && domain.Kinds[i] != domain.EntryLive {
			continue
		}
		if !on {
			return true
		}
	}
	for _, off := range a.sourceOff {
		if *off {
			return true
		}
	}
	dateFiltered := a.scope != ScopeAll
	if a.section == SectionMap {
		dateFiltered = a.mapScope != MapUpcoming
	}
	return a.onlyChanged || a.onlyReview || dateFiltered ||
		(a.region != "" && a.region != allRegions) || (a.city != "" && a.city != allCities)
}

func (a *App) resetFilters() {
	for i := range a.kindOn {
		if a.section != SectionMap || domain.Kinds[i] == domain.EntryLive {
			a.kindOn[i] = true
		}
	}
	for _, off := range a.sourceOff {
		*off = false
	}
	a.onlyChanged, a.onlyReview = false, false
	if a.section == SectionMap {
		a.mapScope = MapUpcoming
	} else {
		a.scope = ScopeAll
	}
	a.region, a.city = allRegions, allCities
}

func (a *App) match(e domain.Entry, q []string) bool {
	if !a.kindVisible(e.Kind) || (a.onlyChanged && !e.Changed) || (a.onlyReview && !e.NeedsReview) {
		return false
	}
	if !a.placeMatches(e) {
		return false
	}
	if len(a.sourceOff) > 0 {
		shown := false
		for _, id := range e.SourceIDs {
			if off, ok := a.sourceOff[id]; !ok || !*off {
				shown = true
				break
			}
		}
		if !shown {
			return false
		}
	}
	for _, t := range q {
		if !strings.Contains(e.Search, t) {
			return false
		}
	}
	return true
}

func (a *App) terms() []string { return strings.Fields(strings.ToLower(a.query)) }

// entries returns the visible entries from first to last, cached per frame
// state in viewCache.
func (a *App) entries(first, last domain.Date) []domain.Entry {
	evs, _, _ := a.rangeEntries(first, last)
	return evs
}

func (a *App) rangeEntries(first, last domain.Date) ([]domain.Entry, int, int) {
	r := &a.cache.calendar
	if first == last {
		r = &a.cache.day
	}
	return a.filteredRange(r, first, last)
}

func (a *App) filteredRange(r *entryRange, first, last domain.Date) ([]domain.Entry, int, int) {
	key := rangeCacheKey{snap: a.snap, first: first, last: last, fkey: a.filterKey()}
	return r.entries(key, func() []domain.Entry {
		q := a.terms()
		var out []domain.Entry
		for _, e := range a.snap.Between(first, last) {
			if a.match(e, q) {
				out = append(out, e)
			}
		}
		return out
	})
}

// searchResults returns every entry matching the query in the scope.
func (a *App) searchResults() []domain.Entry {
	today := a.today()
	key := scopedFilterKey{snap: a.snap, today: today, scope: a.scope, fkey: a.filterKey()}
	if key == a.cache.searchKey {
		return a.cache.searchList
	}
	q := a.terms()
	var out []domain.Entry
	for _, e := range a.snap.Entries {
		switch a.scope {
		case ScopeUpcoming:
			if e.Date.Before(today) {
				continue
			}
		case ScopePast:
			if !e.Date.Before(today) {
				continue
			}
		}
		if a.match(e, q) {
			out = append(out, e)
		}
	}
	a.cache.searchKey, a.cache.searchList = key, out
	return out
}
