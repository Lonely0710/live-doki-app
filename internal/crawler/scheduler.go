// Package crawler syncs the configured public sources into the catalog.
//
// Every source runs with its own timeout and a
// recover, so a failing, slow or panicking source never stops the others
// and never touches the data the others brought. The UI never fetches: it
// asks the scheduler to run and reads the catalog's snapshot.
package crawler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"livedoki/internal/bulletin"
	"livedoki/internal/catalog"
	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/sources"
	"livedoki/locales"
)

// SourceStatus is what the UI shows about a source.
type SourceStatus struct {
	Config      domain.SourceConfig
	State       domain.SyncState
	LastRun     domain.SyncRun
	LastSuccess time.Time
	Warnings    []string
	Health      sources.ScanHealth
	Next        time.Time // regular sync or retry. Due also checks approaching dates.

	site     *sources.SiteState // immutable after a successful website or API scan
	failures int                // consecutive temporary failures, for the retry backoff
}

// Scheduler runs sources into a catalog.
type Scheduler struct {
	Catalog  *catalog.Catalog
	Adapters map[domain.SourceKind]sources.Adapter
	Getter   sources.Getter
	Now      func() time.Time
	Timeout  time.Duration // per source; 0 is 2 minutes
	OnChange func()        // called after any state change, from any goroutine

	// AfterSync, when set, is called at the end of every RunOnce that ran a
	// source, from a background goroutine: the cache is saved here.
	AfterSync func()

	mu      sync.Mutex
	order   []string
	status  map[string]*SourceStatus
	log     []domain.SyncRun
	running map[string]bool
	summary atomic.Pointer[StatusSummary]
}

// New returns a scheduler for the sources.
func New(cat *catalog.Catalog, srcs []domain.SourceConfig) *Scheduler {
	s := &Scheduler{
		Catalog:  cat,
		Adapters: sources.Default(),
		Getter:   NewFetcher(),
		status:   map[string]*SourceStatus{},
		running:  map[string]bool{},
	}
	for _, c := range srcs {
		s.order = append(s.order, c.ID)
		s.status[c.ID] = &SourceStatus{Config: c, State: domain.SyncIdle}
	}
	s.refreshSummaryLocked()
	return s
}

func (s *Scheduler) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Scheduler) changed() {
	if s.OnChange != nil {
		s.OnChange()
	}
}

// Statuses returns every source's status in configuration order.
func (s *Scheduler) Statuses() []SourceStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]SourceStatus, 0, len(s.order))
	for _, id := range s.order {
		st := *s.status[id]
		st.Warnings = append([]string(nil), st.Warnings...)
		out = append(out, st)
	}
	return out
}

// Log returns the latest sync runs, newest first.
func (s *Scheduler) Log() []domain.SyncRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.SyncRun, len(s.log))
	for i, r := range s.log {
		out[len(s.log)-1-i] = r
	}
	return out
}

// Running reports whether any source is syncing.
func (s *Scheduler) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.running) > 0
}

// Enabled reports whether a source is on.
func (s *Scheduler) Enabled(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.status[id]
	return ok && st.Config.Enabled
}

// SetEnabled turns a source on or off; its stored announcements stay but
// are hidden while it is off.
func (s *Scheduler) SetEnabled(id string, on bool) {
	s.mu.Lock()
	if st, ok := s.status[id]; ok {
		st.Config.Enabled = on
		if !on {
			st.State = domain.SyncSkipped
		} else if st.State == domain.SyncSkipped {
			st.State = domain.SyncIdle
		}
		s.refreshSummaryLocked()
	}
	s.mu.Unlock()
	s.Catalog.SetInclude(s.Enabled)
	s.changed()
}

// Add appends a source to the scheduler, as the 数据源 page's form does;
// the next RunOnce reads it. Adding an existing ID keeps the old source.
func (s *Scheduler) Add(cfg domain.SourceConfig) {
	s.mu.Lock()
	if _, ok := s.status[cfg.ID]; ok {
		s.mu.Unlock()
		return
	}
	s.order = append(s.order, cfg.ID)
	s.status[cfg.ID] = &SourceStatus{Config: cfg, State: domain.SyncIdle}
	s.refreshSummaryLocked()
	s.mu.Unlock()
	s.Catalog.SetInclude(s.Enabled)
	s.changed()
}

// Remove deletes a source: it no longer shows, syncs or brings
// announcements to the catalog, which drops the ones it brought.
func (s *Scheduler) Remove(id string) {
	s.mu.Lock()
	if _, ok := s.status[id]; !ok {
		s.mu.Unlock()
		return
	}
	delete(s.status, id)
	for i, x := range s.order {
		if x == id {
			s.order = append(s.order[:i:i], s.order[i+1:]...)
			break
		}
	}
	s.refreshSummaryLocked()
	s.mu.Unlock()
	s.Catalog.SetInclude(s.Enabled)
	s.changed()
}

// A source ID may be reused for a different feed or extraction rules.
// Keep the configuration itself out of the public announcement cache.
func syncKey(cfg domain.SourceConfig) string {
	b, _ := json.Marshal(cfg)
	return normalize.Hash(string(b))
}

// Due includes regular scans, retries and active checks. Failure backoff
// always wins over an approaching deadline.
func (s *Scheduler) Due(now time.Time) []string {
	w := indexWatches(s.Catalog.Snapshot(), now)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.includeNews(w)
	var out []string
	for _, id := range s.order {
		if s.due(s.status[id], now, w) {
			out = append(out, id)
		}
	}
	return out
}

func (s *Scheduler) due(st *SourceStatus, now time.Time, w watchIndex) bool {
	cfg := st.Config
	if !cfg.Enabled || s.running[cfg.ID] || cfg.Interval <= 0 {
		return false
	}
	if st.Next.IsZero() {
		return st.LastRun.FinishedAt.IsZero() || !now.Before(st.LastRun.FinishedAt.Add(cfg.Interval))
	}
	if !now.Before(st.Next) {
		return true
	}
	if cfg.Kind == domain.SourceDemo || st.failures > 0 || st.State != domain.SyncSucceeded {
		return false
	}
	if w.feeds[cfg.ID].Due(st.checked(), now) {
		return true
	}
	if st.site != nil && !st.site.Pending {
		for u, p := range st.site.Pages {
			if w.pages[u].Due(p.Checked, now) {
				return true
			}
		}
	}
	return false
}

// A slow detail queue may straddle a deadline. Use the start of the list
// check, not the completion of the last unrelated page.
func (st *SourceStatus) checked() time.Time {
	if st.site != nil && !st.site.Checked.IsZero() {
		return st.site.Checked
	}
	return st.LastSuccess
}

// retryBackoff is how long a temporary failure waits before its next
// attempt: 5 minutes, doubling to an hour at most, never beyond the
// source's own interval.
func retryBackoff(failures int, interval time.Duration) time.Duration {
	d := 5 * time.Minute
	for i := 1; i < failures && d < time.Hour; i++ {
		d *= 2
	}
	if d > time.Hour {
		d = time.Hour
	}
	if interval > 0 && d > interval {
		d = interval
	}
	return d
}

// RunOnce syncs the given sources and returns the runs in order. A bulk
// refresh (no IDs) skips recently checked, healthy Sony feeds.
func (s *Scheduler) RunOnce(ctx context.Context, ids ...string) []domain.SyncRun {
	return s.runOnce(ctx, manual, ids...)
}

// RefreshSource is the explicit single-source action. Bypass the short
// detail reuse window as well as conditional HTTP validators.
func (s *Scheduler) RefreshSource(ctx context.Context, id string) []domain.SyncRun {
	return s.runOnce(ctx, forced, id)
}

type syncMode int

const (
	manual syncMode = iota
	forced
	automatic
)

func (s *Scheduler) runOnce(ctx context.Context, mode syncMode, ids ...string) []domain.SyncRun {
	now := s.now()
	w := indexWatches(s.Catalog.Snapshot(), now)
	bulk := len(ids) == 0
	s.mu.Lock()
	s.includeNews(w)
	priority := map[string]bool{}
	if bulk {
		ids = s.order
	}
	var todo []domain.SourceConfig
	for _, id := range ids {
		st, ok := s.status[id]
		if !ok || !st.Config.Enabled || s.running[id] {
			continue
		}
		if mode == automatic && !s.due(st, now, w) {
			continue
		}
		priority[id] = w.feeds[id].Due(st.checked(), now)
		if mode == manual && bulk && !priority[id] && s.recentSony(st, now, w.upcoming) {
			continue
		}
		s.running[id] = true
		st.State = domain.SyncRunning
		todo = append(todo, st.Config)
	}
	if len(todo) > 0 {
		s.refreshSummaryLocked()
	}
	s.mu.Unlock()
	if len(todo) == 0 {
		return nil
	}
	s.changed()

	getter := s.Getter
	if getter != nil && (mode != forced && len(todo) > 1 || len(todo) == 1 && bulletin.Supports(todo[0])) {
		getter = newRunGetter(getter)
	}
	runs := make([]domain.SyncRun, len(todo))
	done := make(chan int, len(todo))
	progress := make(chan struct{}, 1)
	run := func(i int, release func()) {
		src := todo[i]
		env := sources.Env{
			Get: getter, Known: s.Catalog.Has, Now: s.now, BatchStarted: now,
			Upcoming: w.upcoming, Reviews: w.pages, LastDay: w.lastDay,
			Automatic: mode == automatic, ForceDetails: mode == forced, ReviewList: priority[src.ID],
		}
		runs[i] = s.runSource(ctx, src, env, progress, release)
		done <- i
	}
	// Start each Sony timeout when the feed reaches the head of the
	// queue. Check imminent dates first, then NEWS, then other LIVE feeds.
	var urgent, news, live []int
	for i, src := range todo {
		switch {
		case !sources.IsSonyFeed(src):
			go run(i, nil)
		case priority[src.ID]:
			urgent = append(urgent, i)
		case src.Layer == domain.LayerNews:
			news = append(news, i)
		default:
			live = append(live, i)
		}
	}
	if len(urgent)+len(news)+len(live) > 0 {
		go func() {
			for _, i := range append(append(urgent, news...), live...) {
				// Only the primary feed uses the Sony queue. Venue checks
				// may continue while the next Sony request is in flight.
				ready := make(chan struct{})
				go run(i, sync.OnceFunc(func() { close(ready) }))
				<-ready
			}
		}()
	}

	// Readers get progress immediately. Coalesce changes arriving together
	// into one snapshot, even when a slow source is still fetching. Headless
	// exports need only the final snapshot.
	var publish <-chan time.Time
	for remaining := len(todo); remaining > 0; {
		select {
		case i := <-done:
			r := runs[i]
			remaining--
			if remaining == 0 {
				// Include refreshed fetch times even for unchanged content.
				s.Catalog.SetInclude(s.Enabled)
			}
			s.finish(r)
		case <-progress:
			if publish == nil {
				publish = time.After(250 * time.Millisecond)
			}
			continue
		case <-publish:
			publish = nil
			s.Catalog.SetInclude(s.Enabled)
		}
		s.changed()
	}
	if s.AfterSync != nil {
		s.AfterSync()
	}
	return runs
}

func (s *Scheduler) finish(r domain.SyncRun) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.status[r.SourceID]
	delete(s.running, r.SourceID)
	if st == nil {
		return // removed while it ran
	}
	st.LastRun, st.State = r, r.State
	switch {
	case r.State == domain.SyncSucceeded:
		st.LastSuccess = r.FinishedAt
		if st.site != nil && st.site.Pending && len(st.Warnings) > 0 && st.Config.Interval > 0 {
			st.failures++
			st.Next = r.FinishedAt.Add(retryBackoff(st.failures, st.Config.Interval))
		} else {
			st.failures = 0
			st.Next = time.Time{}
			if st.Config.Interval > 0 {
				st.Next = s.nextSync(st, r.FinishedAt)
			}
		}
	case r.Retry && st.Config.Interval > 0:
		// A robots.txt that could not be read, as on a site under
		// maintenance: retry soon, backing off while it stays down.
		st.failures++
		st.Next = r.FinishedAt.Add(retryBackoff(st.failures, st.Config.Interval))
	default:
		st.failures = 0
		st.Next = time.Time{}
	}
	s.log = append(s.log, r)
	if len(s.log) > 50 {
		s.log = s.log[len(s.log)-50:]
	}
	s.refreshSummaryLocked()
}

func (s *Scheduler) runSource(ctx context.Context, src domain.SourceConfig, env sources.Env, progress chan<- struct{}, release func()) (run domain.SyncRun) {
	if release != nil {
		defer release()
	}
	run = domain.SyncRun{SourceID: src.ID, StartedAt: s.now()}
	var warnings []string
	defer func() {
		if r := recover(); r != nil {
			run.State, run.Err = domain.SyncFailed, locales.CrawlInternal(fmt.Sprint(r))
		}
		run.FinishedAt = s.now()
		s.mu.Lock()
		if st := s.status[src.ID]; st != nil {
			st.Warnings = warnings
		}
		s.mu.Unlock()
	}()
	ad := s.Adapters[src.Kind]
	if ad == nil {
		run.State, run.Err = domain.SyncFailed, locales.CrawlUnsupported(string(src.Kind))
		return run
	}
	timeout := s.Timeout
	if timeout == 0 {
		timeout = 2 * time.Minute
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	s.mu.Lock()
	current := s.status[src.ID]
	if current != nil {
		env.Previous = current.site
		if current.LastRun.State == domain.SyncFailed {
			// Retry the failed list unconditionally. Unrelated successful
			// pages keep their own deadlines during automatic recovery.
			env.ReviewList = true
			if !env.Automatic {
				env.ForceDetails = true
			}
		}
	}
	s.mu.Unlock()
	var rejected []domain.PublicAnnouncement
	var archived []string
	ingest := func(anns []domain.PublicAnnouncement) {
		var active []domain.PublicAnnouncement
		for _, a := range anns {
			a.SourceID = src.ID
			// A previously imported URL still needs change detection.
			if src.Layer == domain.LayerLive && !s.Catalog.Has(a.URL) && ArchivedSchedule(a, run.StartedAt) {
				archived = append(archived, a.URL)
				continue
			}
			active = append(active, a)
		}
		stats := s.Catalog.Ingest(active)
		run.Fetched += stats.Fetched
		run.New += stats.New
		run.Updated += stats.Updated
		rejected = append(rejected, stats.Unreadable...)
		if s.OnChange != nil && stats.New+stats.Updated > 0 {
			select {
			case progress <- struct{}{}:
			default:
			}
		}
	}
	if s.OnChange != nil {
		env.OnPage = func(a domain.PublicAnnouncement) { ingest([]domain.PublicAnnouncement{a}) }
	}
	res, err := ad.Fetch(cctx, src, env)
	warnings = res.Warnings
	if err != nil {
		run.State, run.Err = domain.SyncFailed, cleanErr(err)
		run.Retry = errors.Is(err, ErrRobotsUnavailable) || (env.Automatic || env.ReviewList) && !errors.Is(err, ErrDisallowed)
		return run
	}
	ingest(res.Announcements)
	if release != nil {
		release()
	}
	if bulletin.Supports(src) && env.Get != nil {
		artists := map[string]string{}
		for _, st := range s.Statuses() {
			v := st.Config
			if v.Enabled && v.Layer == domain.LayerLive && v.Artist != "" && artists[v.Artist] == "" {
				artists[v.Artist] = v.ID
			}
		}
		artist := s.Catalog.ArtistConfig(src.Artist)
		extra := bulletin.Review(cctx, env.Get, s.now(), src, s.Catalog.Announcements(), artists, artist, env.ForceDetails)
		for _, a := range extra.Pages {
			if !s.Enabled(a.SourceID) || !s.Catalog.Has(a.URL) && ArchivedSchedule(a, run.StartedAt) {
				continue
			}
			stats := s.Catalog.Ingest([]domain.PublicAnnouncement{a})
			run.Fetched += stats.Fetched
			run.New += stats.New
			run.Updated += stats.Updated
			rejected = append(rejected, stats.Unreadable...)
		}
		extra.Discover(cctx, env.Get, s.now(), src, s.Catalog.Announcements(), artist, env.ForceDetails)
		warnings = append(warnings, extra.Warnings...)
		for _, lookup := range extra.Lookups {
			if s.Catalog.RecordLookup(lookup.Parent, lookup.Result) {
				run.Updated++
			}
		}
		for _, check := range extra.Checks {
			if s.Catalog.Confirm(check.Parent, check.Proof) {
				run.Updated++
			}
		}
	}
	// A feed validator must only require bodies selected for storage.
	if res.Site != nil && len(archived) > 0 && res.Site.Items != nil {
		for _, u := range archived {
			delete(res.Site.Items, u)
		}
		res.Site.Health.Selected = len(res.Site.Items)
	}
	for _, a := range rejected {
		warnings = append(warnings, locales.SourceParseLost(a.Title)+" "+a.URL)
		if res.Site != nil {
			res.Site.Recheck(a.URL)
		}
	}
	if res.Site != nil {
		s.mu.Lock()
		if current != nil && s.status[src.ID] == current {
			current.site = res.Site
			current.Health = res.Site.Health
		}
		s.mu.Unlock()
	}
	run.State, run.NotModified = domain.SyncSucceeded, res.NotModified && run.New+run.Updated == 0
	return run
}

func cleanErr(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "context deadline exceeded") {
		return locales.CrawlTimeout()
	}
	return msg
}

// Start reevaluates the current snapshot on launch and every minute.
func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for ctx.Err() == nil {
			s.runOnce(ctx, automatic)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}
