package sources

import (
	"time"
)

// Review keeps the shortest cadence and the latest crossed boundary for
// pages with several different ticket rounds or shows.
type Review struct {
	Every time.Duration
	After time.Time
}

func (r Review) Merge(other Review) Review {
	if r.Every == 0 || other.Every > 0 && other.Every < r.Every {
		r.Every = other.Every
	}
	if other.After.After(r.After) {
		r.After = other.After
	}
	return r
}

func (r Review) Due(last, now time.Time) bool {
	return last.Before(r.After) || r.Every > 0 && (last.After(now) || now.Sub(last) >= r.Every)
}

// ScanHealth counts list candidates before and after selection. Neither
// number describes new shows: an unchanged list can require no detail GETs.
type ScanHealth struct {
	Candidates int `json:"candidates"`
	Selected   int `json:"selected"`
}

// SiteState contains only public links and validation metadata. A list
// validator never certifies the contents of the pages it points to.
type SiteState struct {
	Checked   time.Time            `json:"checked,omitzero"`
	Health    ScanHealth           `json:"health,omitzero"`
	Items     map[string]string    `json:"items,omitempty"` // Sony announcement URL to payload fingerprint
	ETag      string               `json:"etag,omitempty"`
	Modified  string               `json:"modified,omitempty"`
	MaxAgeSec int                  `json:"max_age_sec,omitempty"`
	ReadAt    time.Time            `json:"read_at"`
	Details   []Link               `json:"details,omitempty"`
	Features  []Link               `json:"features,omitempty"`
	Pages     map[string]PageCheck `json:"pages,omitempty"`
	Pending   bool                 `json:"pending,omitempty"`
}

type PageCheck struct {
	Label    string    `json:"label,omitempty"`
	Checked  time.Time `json:"checked"`
	ETag     string    `json:"etag,omitempty"`
	Modified string    `json:"modified,omitempty"`
	Features []Link    `json:"features,omitempty"`
	Dates    []string  `json:"dates,omitempty"`
	ReadAt   time.Time `json:"read_at"`
	Deferred bool      `json:"deferred,omitempty"`
	Feature  bool      `json:"feature,omitempty"`
	Archived bool      `json:"archived,omitempty"`
}

// Recheck invalidates the rejected body's validators. This is called on
// a fresh scan only, before the scheduler publishes it as immutable.
func (s *SiteState) Recheck(u string) {
	s.ETag, s.Modified = "", ""
	s.Pending = true
	delete(s.Items, u)
	if p, ok := s.Pages[u]; ok {
		p.Checked, p.ReadAt = time.Time{}, time.Time{}
		p.ETag, p.Modified = "", ""
		p.Deferred = true
		s.Pages[u] = p
	}
}

// Next keeps a quick list-only refresh from postponing a scheduled check
// of the underlying pages. A full queue or partial failure gets another turn.
func (s *SiteState) Next(last time.Time, interval time.Duration) time.Time {
	next := last.Add(interval)
	if s == nil {
		return next
	}
	if s.Pending {
		return minTime(next, last.Add(5*time.Minute))
	}
	for _, p := range s.Pages {
		if p.Archived {
			next = minTime(next, p.ReadAt.Add(archiveInterval))
		} else {
			next = minTime(next, p.Checked.Add(interval))
		}
	}
	return next
}

// FeedReady reports whether a feed validator is safe to reuse because all
// selected bodies are still stored locally.
func (s *SiteState) FeedReady(known func(string) bool) bool {
	if s == nil || s.Pending || s.ReadAt.IsZero() || s.Health.Selected != len(s.Items) {
		return false
	}
	for u := range s.Items {
		if known == nil || !known(u) {
			return false
		}
	}
	return true
}

// Include links discovered in retained pages, including 1-hop subpages
// discovered from feature pages (such as a tour's _ticket page).
func (s *SiteState) featureCandidates() []Link {
	out := append([]Link(nil), s.Features...)
	seen := map[string]bool{}
	for _, l := range s.Details {
		seen[l.URL] = true
		out = append(out, s.Pages[l.URL].Features...)
	}
	for u, p := range s.Pages {
		if !seen[u] {
			out = append(out, p.Features...)
		}
	}
	return out
}

// A broken validator must not hide edits forever. Periodically request
// the full page, even when the server keeps giving us a stale ETag.
func needsBody(now, read time.Time) bool {
	return read.IsZero() || now.Before(read) || now.Sub(read) >= 24*time.Hour
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
