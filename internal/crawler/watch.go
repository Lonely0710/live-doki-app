package crawler

import (
	"time"

	"livedoki/internal/catalog"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

// Build from the current snapshot on each tick. An edited deadline immediately
// replaces its old schedule, including after sleep or a restart.
type watchIndex struct {
	upcoming map[string]domain.Date
	lastDay  map[string]domain.Date
	pages    map[string]sources.Review
	feeds    map[string]sources.Review
}

func watchAt(now time.Time, m domain.Moment, result bool) sources.Review {
	const hour = time.Hour
	if m.Clock == nil {
		// No inferred midnight. Watch the whole published Tokyo calendar day.
		switch domain.DateOf(now, domain.Tokyo).DaysUntil(m.Date) {
		case 0:
			return sources.Review{Every: hour}
		case 1, 2, 3:
			return sources.Review{Every: 3 * hour}
		default:
			return sources.Review{}
		}
	}
	at := m.Time(domain.Tokyo)
	d := at.Sub(now)
	switch {
	case d < -24*hour:
		return sources.Review{}
	case d <= 0:
		// Check once across the boundary even if we checked just before it.
		// Results can be posted late, so look again during the next two hours.
		r := sources.Review{After: at}
		if result && d >= -2*hour {
			r.Every = 30 * time.Minute
		}
		return r
	case d <= 5*time.Minute:
		return sources.Review{Every: 5 * time.Minute}
	case d <= hour:
		return sources.Review{Every: 10 * time.Minute}
	case d <= 6*hour:
		return sources.Review{Every: 30 * time.Minute}
	case d <= 24*hour:
		return sources.Review{Every: hour}
	case d <= 72*hour:
		return sources.Review{Every: 3 * hour}
	default:
		return sources.Review{}
	}
}

func indexWatches(snap *catalog.Snapshot, now time.Time) watchIndex {
	today := domain.DateOf(now, domain.Tokyo)
	w := watchIndex{
		upcoming: map[string]domain.Date{}, lastDay: map[string]domain.Date{},
		pages: map[string]sources.Review{}, feeds: map[string]sources.Review{},
	}
	add := func(ids []string, m domain.Moment, result bool) {
		if m.Date.Year == 0 {
			return
		}
		watch := watchAt(now, m, result)
		d := m.Date
		if m.Clock != nil && m.Clock.Hour >= 24 {
			d = domain.DateOf(m.Time(domain.Tokyo), domain.Tokyo)
		}
		for _, id := range ids {
			a, ok := snap.Announcement(id)
			if !ok {
				continue
			}
			if w.lastDay[a.URL].Before(d) {
				w.lastDay[a.URL] = d
			}
			if !d.Before(today) || watch != (sources.Review{}) {
				if current, ok := w.upcoming[a.URL]; !ok || d.Before(current) {
					w.upcoming[a.URL] = d
				}
			}
			if watch != (sources.Review{}) {
				w.pages[a.URL] = w.pages[a.URL].Merge(watch)
				w.feeds[a.SourceID] = w.feeds[a.SourceID].Merge(watch)
			}
		}
	}
	for _, e := range snap.Events {
		add(e.AnnouncementIDs, domain.Moment{Date: e.StartDate, Clock: e.StartAt}, false)
	}
	for _, r := range snap.Rounds {
		if r.OpensAt != nil {
			add(r.AnnouncementIDs, *r.OpensAt, false)
		}
		if r.ClosesAt != nil {
			add(r.AnnouncementIDs, *r.ClosesAt, false)
		}
		if r.ResultAt != nil {
			add(r.AnnouncementIDs, *r.ResultAt, true)
		}
	}
	return w
}

// Cancellations and extensions may be announced on a separate NEWS list.
// Only revisit the related artist's feed, not every configured endpoint.
func (s *Scheduler) includeNews(w watchIndex) {
	artists := map[string]sources.Review{}
	for id, r := range w.feeds {
		if st := s.status[id]; st != nil && st.Config.Enabled && st.Config.Interval > 0 && st.Config.Kind != domain.SourceDemo && st.Config.Artist != "" {
			artists[st.Config.Artist] = artists[st.Config.Artist].Merge(r)
		}
	}
	for id, st := range s.status {
		if st.Config.Layer == domain.LayerNews {
			if r, ok := artists[st.Config.Artist]; ok {
				if r.Every > 0 && r.Every < 30*time.Minute {
					r.Every = 30 * time.Minute
				}
				w.feeds[id] = w.feeds[id].Merge(r)
			}
		}
	}
}
