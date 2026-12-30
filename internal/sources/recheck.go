package sources

import (
	"context"
	"errors"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/locales"
)

// Website validators must come from the same committed snapshot as the body.
type pageGetter interface {
	GetPage(context.Context, string, string, string) (*Response, error)
}

func getPage(ctx context.Context, g Getter, u, etag, modified string) (*Response, error) {
	if f, ok := g.(pageGetter); ok {
		return f.GetPage(ctx, u, etag, modified)
	}
	return g.Get(ctx, u)
}

type siteScan struct {
	src           domain.SourceConfig
	env           Env
	now           time.Time
	prev          *SiteState
	next          *SiteState
	result        Result
	feature       *regexp.Regexp
	dirtyFeatures map[string]bool
	requests      int
	delivered     bool
}

// The production fetcher spaces all requests per host, even when two
// sources use it simultaneously. Keep delays for simpler custom getters.
func (s *siteScan) get(ctx context.Context, u, etag, modified string) (*Response, error) {
	if g, ok := s.env.Get.(interface {
		GetWebsitePage(context.Context, string, string, string, time.Duration) (*Response, error)
	}); ok {
		return g.GetWebsitePage(ctx, u, etag, modified, s.src.Article.Delay)
	}
	if s.requests > 0 {
		if err := sleep(ctx, s.src.Article.Delay); err != nil {
			return nil, err
		}
	}
	s.requests++
	return getPage(ctx, s.env.Get, u, etag, modified)
}

func (s *siteScan) featureLinks(links []Link) []Link {
	var out []Link
	seen := map[string]int{}
	if s.feature != nil {
		for _, l := range links {
			if !s.feature.MatchString(l.URL) || (s.src.ID == "official-radwimps" && !strings.Contains(l.Text, "こちら")) {
				continue
			}
			key := normalize.URL(l.URL)
			if idx, ok := seen[key]; ok {
				if !strings.Contains(l.URL, "?") && strings.Contains(out[idx].URL, "?") {
					out[idx] = l
				}
				continue
			}
			seen[key] = len(out)
			out = append(out, l)
		}
	}
	return out
}

// Leave the normal list window intact. Also follow insertions below that
// window and changes to a tracked item, even if its new label says 中止.
func (s *siteScan) detailLinks(links []Link, pattern *regexp.Regexp) []Link {
	prevListed := make(map[string]bool, len(s.prev.Details))
	for _, l := range s.prev.Details {
		prevListed[l.URL] = true
	}
	var out []Link
	seen := map[string]bool{}
	titles := 0
	for _, l := range links {
		if !pattern.MatchString(l.URL) {
			continue
		}
		if selected, found := seen[l.URL]; selected {
			continue
		} else if !found {
			s.next.Health.Candidates++
			seen[l.URL] = false
		}
		if l.Text != "" {
			titles++
		}
		_, tracked := s.prev.Pages[l.URL]
		if !tracked && expiredLink(l.Text, s.src.Article.MaxAge, s.now) {
			continue
		}
		if excludedByPolicy(l.Text, s.src.Article) {
			continue
		}
		if !tracked && !prevListed[l.URL] && !wanted(l.Text, s.src.Article) {
			continue
		}
		seen[l.URL] = true
		out = append(out, l)
	}
	s.next.Health.Selected = len(out)
	if s.next.Health.Candidates == 0 {
		s.result.Warnings = append(s.result.Warnings, locales.SiteNoLinks())
	} else if titles == 0 && len(s.src.Article.Keywords) > 0 {
		s.result.Warnings = append(s.result.Warnings, locales.SiteMissingTitles())
	}
	return out
}

func (s *siteScan) fetchFeatures(ctx context.Context, remaining *int) error {
	for range 2 {
		if *remaining <= 0 {
			break
		}
		before := len(s.next.Pages)
		fjobs := s.jobs(s.next.featureCandidates(), true, *remaining)
		if len(fjobs) > 0 {
			if err := s.fetchJobs(ctx, fjobs, true, *remaining); err != nil {
				return err
			}
			*remaining = max(0, *remaining-min(len(fjobs), *remaining))
		}
		if len(fjobs) == 0 && len(s.next.Pages) == before {
			break
		}
	}
	return nil
}

func (s *siteScan) recent(p PageCheck, u string) bool {
	age := s.now.Sub(p.Checked)
	window := 30 * time.Minute
	if d, ok := s.env.Upcoming[u]; ok && !s.prev.Pending && domain.DateOf(s.now, domain.Tokyo).DaysUntil(d) <= 3 {
		window = 5 * time.Minute
	}
	if interval := s.src.Interval; interval > 0 && interval < window {
		window = interval
	}
	return age >= 0 && age < window
}

const archiveInterval = 7 * 24 * time.Hour

// Only slow down a page whose last known date is over a week behind us
// and whose body was actually read after that day. Never infer that an
// undated page is finished or postpone a new link, edit or deferred job.
func (s *siteScan) reusePage(p PageCheck, u string) bool {
	if s.env.ForceDetails || s.dirtyFeatures[u] || p.Deferred || p.Checked.IsZero() || p.Checked.After(s.now) || s.env.Reviews[u].Due(p.Checked, s.now) {
		return false
	}
	if !s.env.Automatic {
		return s.recent(p, u) && !needsBody(s.now, p.ReadAt)
	}
	if last, ok := s.env.LastDay[u]; ok && last.DaysUntil(domain.DateOf(s.now, domain.Tokyo)) > 7 &&
		last.Before(domain.DateOf(p.ReadAt, domain.Tokyo)) && !p.ReadAt.After(s.now) && s.now.Sub(p.ReadAt) < archiveInterval {
		return true
	}
	return s.now.Sub(p.Checked) < s.src.Interval && !needsBody(s.now, p.ReadAt)
}

type pageJob struct {
	Link
	old     PageCheck
	changed bool
	urgent  bool
}

// New links and changed labels first, followed by the oldest checks. Keep
// watching previously discovered pages for upcoming dates after they roll
// off the first list page. Never wander down an unbounded archive.
func (s *siteScan) jobs(links []Link, feature bool, limit int) []pageJob {
	previous := map[string]string{}
	prior := s.prev.Details
	if feature {
		prior = s.prev.featureCandidates()
	}
	for _, l := range prior {
		previous[l.URL] = l.Text
	}
	seen := map[string]bool{normalize.URL(s.src.URL): true}
	for u := range s.next.Pages {
		seen[normalize.URL(u)] = true
	}
	var jobs []pageJob
	add := func(l Link, inWindow bool) {
		key := normalize.URL(l.URL)
		if seen[key] {
			return
		}
		seen[key] = true
		p, tracked := s.prev.Pages[l.URL]
		oldLabel, listed := previous[l.URL]
		changed := !tracked || l.Text != p.Label
		_, upcoming := s.env.Upcoming[l.URL]
		recent := s.recent(p, l.URL)
		if !inWindow && !upcoming && !p.Deferred {
			newListing := s.env.Previous != nil && (!listed || oldLabel != l.Text)
			if !newListing && (!tracked || !recent && !p.Checked.IsZero()) {
				return
			}
		}
		if !changed && !s.env.known(l.URL) {
			changed = true
		}
		if !changed && s.reusePage(p, l.URL) {
			p.Archived = s.env.Automatic && s.now.Sub(p.Checked) >= s.src.Interval
			s.next.Pages[l.URL] = p
			return
		}
		jobs = append(jobs, pageJob{l, p, changed, s.env.Reviews[l.URL].Due(p.Checked, s.now)})
	}
	collapsible := !feature && s.feature != nil && s.src.Article.ItemTitle != "" && s.src.Article.Item == ""
	seriesSeen := map[string]bool{}
	for i, l := range links {
		inWin := i < limit
		if collapsible && l.Series != "" && !seriesSeen[l.Series] && len(seriesSeen) < limit {
			seriesSeen[l.Series] = true
			inWin = true
		}
		add(l, inWin)
	}
	for u, p := range s.prev.Pages {
		if p.Feature == feature {
			if _, ok := s.env.Upcoming[u]; ok || p.Deferred {
				add(Link{URL: u, Text: p.Label}, false)
			}
		}
	}
	sortJobs(jobs)
	return jobs
}

func sortJobs(jobs []pageJob) {
	sort.SliceStable(jobs, func(i, j int) bool {
		if jobs[i].urgent != jobs[j].urgent {
			return jobs[i].urgent
		}
		if jobs[i].old.Deferred != jobs[j].old.Deferred {
			return jobs[i].old.Deferred
		}
		if jobs[i].changed != jobs[j].changed {
			return jobs[i].changed
		}
		if jobs[i].changed {
			return false
		}
		return jobs[i].old.Checked.Before(jobs[j].old.Checked)
	})
}

func (s *siteScan) fetchJobs(ctx context.Context, jobs []pageJob, feature bool, limit int) error {
	for i, job := range jobs {
		p := job.old
		p.Feature = feature
		p.Archived = false
		p.Deferred = i >= limit
		if p.Deferred {
			if p.Checked.IsZero() {
				p.Label = job.Text
			}
			s.next.Pending = true
			s.next.Pages[job.URL] = p
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		etag, modified := p.ETag, p.Modified
		if job.urgent || job.changed || s.env.ForceDetails || s.dirtyFeatures[job.URL] || p.Checked.IsZero() || needsBody(s.now, p.ReadAt) {
			etag, modified = "", ""
		}
		started := s.env.now()
		r, err := s.get(ctx, job.URL, etag, modified)
		if err == nil && r.NotModified && (job.changed || p.Checked.IsZero() || etag == "" && modified == "") {
			err = errors.New(locales.CrawlReadFailed(io.ErrUnexpectedEOF.Error()))
		}
		if err == nil && !r.NotModified {
			a := s.page(job.URL, r.Text, job.Text)
			// An inline list's item markers do not apply to a separate tour site.
			if !feature && s.src.Article.BodyStart != "" && !strings.Contains(r.Text, s.src.Article.BodyStart) {
				err = errors.New(locales.RssNoMarker(job.URL))
			} else if strings.TrimSpace(a.RawText) == "" {
				err = errors.New(locales.CrawlReadFailed(io.ErrUnexpectedEOF.Error()))
			} else {
				if s.env.OnPage != nil {
					s.env.OnPage(a)
					s.delivered = true
				} else {
					s.result.Announcements = append(s.result.Announcements, a)
				}
				p.ETag, p.Modified, p.ReadAt = r.ETag, r.LastModified, started
				if s.feature != nil {
					p.Features = s.featureLinks(Links(r.Text, job.URL))
				}
				if feature {
					p.Dates = extractFeatureDates(a.RawText)
				}
			}
		}
		if err != nil {
			s.next.Pending = true
			p.Checked = time.Time{}
			msg := locales.SiteItemFailed(job.Text, err.Error())
			if feature {
				msg = locales.SiteFeatureFailed(job.URL, err.Error())
			}
			s.result.Warnings = append(s.result.Warnings, msg)
		} else {
			p.Label, p.Checked = job.Text, started
		}
		s.next.Pages[job.URL] = p
	}
	return nil
}

// On dated archives use the list stamp, never an arbitrary date
// mentioned in the middle of a headline. Always admit status changes.
func expiredLink(text string, age time.Duration, now time.Time) bool {
	if age <= 0 || now.IsZero() || statusChangeTitle(text) {
		return false
	}
	fields := strings.Fields(normalize.Text(text))
	if len(fields) < 2 {
		return false
	}
	for _, stamp := range []string{fields[0], fields[len(fields)-1]} {
		if t, err := time.ParseInLocation("2006.01.02", stamp, domain.Tokyo); err == nil {
			return t.AddDate(0, 0, 1).Before(now.Add(-age))
		}
	}
	return false
}
