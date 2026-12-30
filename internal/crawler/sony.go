package crawler

import (
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

// The Sony feeds share one rate-limited host. A bulk refresh can reuse a
// recent complete read. Never move LastSuccess or Next on a cache hit.
func (s *Scheduler) recentSony(st *SourceStatus, now time.Time, upcoming map[string]domain.Date) bool {
	if st.State != domain.SyncSucceeded || len(st.Warnings) != 0 || !sources.IsSonyFeed(st.Config) || st.Config.Interval <= 0 {
		return false
	}
	age := now.Sub(st.LastSuccess)
	window := 5 * time.Minute
	if st.site != nil && st.site.MaxAgeSec > 300 {
		window = min(time.Duration(st.site.MaxAgeSec)*time.Second, 10*time.Minute)
	}
	if age < 0 || age >= window || !st.Next.After(now) || !st.site.FeedReady(s.Catalog.Has) {
		return false
	}
	if age >= time.Minute {
		today := domain.DateOf(now, domain.Tokyo)
		for u := range st.site.Items {
			if d, ok := upcoming[u]; ok && today.DaysUntil(d) <= 3 {
				return false
			}
		}
	}
	return true
}

// Place Sony feeds in separate minute slots, at or before the regular
// deadline. Keeping the same slot across restarts avoids a new burst.
// Called under s.mu. Leave retries and short custom intervals alone.
func (s *Scheduler) nextSync(st *SourceStatus, at time.Time) time.Time {
	next := st.site.Next(at, st.Config.Interval)
	if !sources.IsSonyFeed(st.Config) || st.Config.Interval < time.Hour || st.site == nil || st.site.Pending {
		return next
	}
	var slot time.Duration
	for _, id := range s.order {
		if id == st.Config.ID {
			break
		}
		if cfg := s.status[id].Config; cfg.Enabled && sources.IsSonyFeed(cfg) {
			slot += time.Minute
		}
	}
	return next.Add(-slot).Truncate(15 * time.Minute).Add(slot)
}
