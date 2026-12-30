package crawler

import "time"

// RobotsRecord is a persisted per-host robots.txt decision (RFC 9309).
// Temporary fetch failures (unavailable) are never persisted.
type RobotsRecord struct {
	Allow     []string  `json:"allow,omitempty"`
	Disallow  []string  `json:"disallow,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
}

// ExportRobots returns all non-expired, successfully fetched host rules so
// the next launch can skip re-requesting /robots.txt for 24 hours.
func (f *Fetcher) ExportRobots(now time.Time) map[string]RobotsRecord {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.hosts) == 0 {
		return nil
	}
	var out map[string]RobotsRecord
	for host, hs := range f.hosts {
		if hs.robots == nil || hs.robots.unavailable || hs.robotsAt.IsZero() {
			continue
		}
		if hs.robotsAt.After(now) || now.Sub(hs.robotsAt) >= robotsCacheTTL {
			continue
		}
		if out == nil {
			out = make(map[string]RobotsRecord)
		}
		out[host] = RobotsRecord{
			Allow:     append([]string(nil), hs.robots.allow...),
			Disallow:  append([]string(nil), hs.robots.disallow...),
			FetchedAt: hs.robotsAt,
		}
	}
	return out
}

// RestoreRobots seeds unexpired robots.txt rules loaded from disk cache.
func (f *Fetcher) RestoreRobots(records map[string]RobotsRecord, now time.Time) {
	for host, r := range records {
		if host == "" || r.FetchedAt.IsZero() || r.FetchedAt.After(now) || now.Sub(r.FetchedAt) >= robotsCacheTTL {
			continue
		}
		hs := f.host(host)
		f.mu.Lock()
		hs.robots = &robots{
			allow:    append([]string(nil), r.Allow...),
			disallow: append([]string(nil), r.Disallow...),
		}
		hs.robotsAt = r.FetchedAt
		f.mu.Unlock()
	}
}
