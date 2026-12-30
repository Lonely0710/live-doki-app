package crawler

import (
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

// RefreshState is saved in the same snapshot as the announcements. Both
// maps use the full source configuration fingerprint as their key.
type RefreshState struct {
	Times  map[string]time.Time          `json:"sync_times,omitempty"`
	Sites  map[string]*sources.SiteState `json:"sites,omitempty"`
	Robots map[string]RobotsRecord       `json:"robots,omitempty"`
}

// RefreshState records only complete successes for startup scheduling.
// Partial scans still provide useful links for the next retry.
func (s *Scheduler) RefreshState() RefreshState {
	state := RefreshState{Times: make(map[string]time.Time), Sites: make(map[string]*sources.SiteState)}
	for _, st := range s.Statuses() {
		key := syncKey(st.Config)
		if st.site != nil {
			state.Sites[key] = st.site
		}
		if st.State == domain.SyncSucceeded && len(st.Warnings) == 0 && st.Config.Interval > 0 {
			state.Times[key] = st.LastSuccess
		}
	}
	if exporter, ok := s.Getter.(interface {
		ExportRobots(time.Time) map[string]RobotsRecord
	}); ok {
		state.Robots = exporter.ExportRobots(s.now())
	}
	return state
}

// RestoreRefreshState seeds the schedule before Start. Old snapshots have
// no page metadata and get a complete check on the first website sync.
func (s *Scheduler) RestoreRefreshState(state RefreshState) {
	now := s.now()
	if restorer, ok := s.Getter.(interface {
		RestoreRobots(map[string]RobotsRecord, time.Time)
	}); ok && len(state.Robots) > 0 {
		restorer.RestoreRobots(state.Robots, now)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.status {
		cfg := st.Config
		key := syncKey(cfg)
		st.site = state.Sites[key]
		if !cfg.Enabled || cfg.Interval <= 0 {
			continue
		}
		if sources.IsSonyFeed(cfg) && !st.site.FeedReady(s.Catalog.Has) {
			continue
		}
		if cfg.Kind == domain.SourceOfficialSite && st.site == nil && (cfg.Follow != "" || cfg.Feature != "") {
			continue
		}
		at := state.Times[key]
		if at.IsZero() || at.After(now) {
			continue
		}
		if st.site != nil {
			st.Health = st.site.Health
		}
		st.LastSuccess, st.Next = at, s.nextSync(st, at)
		st.State = domain.SyncSucceeded
		st.LastRun = domain.SyncRun{SourceID: cfg.ID, State: st.State, FinishedAt: at}
	}
	s.refreshSummaryLocked()
}
