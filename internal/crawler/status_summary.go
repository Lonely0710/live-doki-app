package crawler

import (
	"time"

	"livedoki/internal/domain"
)

// StatusSummary is an immutable, lock-free snapshot of aggregate sync status
// used by per-frame UI chrome (sidebar badges and sync footers).
type StatusSummary struct {
	Revision     uint64 // advances even when two publications have identical totals
	Running      bool
	Enabled      int
	Failed       int
	LastFinished time.Time
}

// Summary returns the latest aggregate sync status without locking or
// copying per-source slices.
func (s *Scheduler) Summary() StatusSummary {
	if p := s.summary.Load(); p != nil {
		return *p
	}
	return StatusSummary{}
}

// refreshSummaryLocked recomputes and publishes summary. Caller must hold s.mu.
func (s *Scheduler) refreshSummaryLocked() {
	sum := StatusSummary{Revision: s.Summary().Revision + 1, Running: len(s.running) > 0}
	for _, id := range s.order {
		st := s.status[id]
		if st == nil {
			continue
		}
		if st.State == domain.SyncFailed {
			sum.Failed++
		}
		if !st.Config.Enabled {
			continue
		}
		sum.Enabled++
		if st.LastRun.FinishedAt.After(sum.LastFinished) {
			sum.LastFinished = st.LastRun.FinishedAt
		}
	}
	s.summary.Store(&sum)
}
