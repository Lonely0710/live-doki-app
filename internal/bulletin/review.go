// Package bulletin follows public venue calendars and festival schedules
// when an artist's primary feed has an incomplete listing.
package bulletin

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
	"livedoki/internal/sources"
)

type Check struct {
	Parent domain.PublicAnnouncement
	Proof  domain.ScheduleCheck
}
type Result struct {
	Lookups  []Lookup
	Checks   []Check
	Pages    []domain.PublicAnnouncement
	Warnings []string
}
type task struct {
	a      domain.PublicAnnouncement
	e      parser.Event
	artist string
}
type reader struct {
	ctx     context.Context
	get     sources.Getter
	now     time.Time
	artists map[string]string
	artist  domain.Artist
}

func (r reader) page(address string) (*sources.Response, error) {
	if e := r.ctx.Err(); e != nil {
		return nil, e
	}
	// Only the extracted facts are retained. A 304 cannot be parsed as a page.
	var p *sources.Response
	var err error
	if g, ok := r.get.(interface {
		GetPage(context.Context, string, string, string) (*sources.Response, error)
	}); ok {
		p, err = g.GetPage(r.ctx, address, "", "")
	} else {
		p, err = r.get.Get(r.ctx, address)
	}
	if err != nil {
		return nil, fmt.Errorf("%s %w", address, err)
	}
	if p == nil || p.NotModified || len(p.Body) == 0 && p.Text == "" {
		return nil, fmt.Errorf("%s %w", address, errNoMatch)
	}
	return p, nil
}
func flat(s string) string { return strings.Join(strings.Fields(sources.HTMLText(s)), " ") }

var (
	errNoMatch = errors.New("未匹配到唯一的公演信息") // i18n:ignore diagnostic
	anchorRE   = regexp.MustCompile(`(?is)<a\b[^>]*?\bhref\s*=\s*["']([^"']+)["'][^>]*>(.*?)</a>`)
	locRE      = regexp.MustCompile(`(?i)<loc>([^<]+)</loc>`)
)

func trusted(base, raw string) (string, bool) {
	b, err := url.Parse(base)
	if err != nil {
		return "", false
	}
	u, err := b.Parse(html.UnescapeString(raw))
	if err != nil || u.Scheme != "https" || u.Host != b.Host || u.User != nil || !strings.HasPrefix(u.Path, b.Path) || strings.Contains(u.Path, "..") {
		return "", false
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), true
}

// Search only within the venue's event subtree. The link label matters:
// a venue can publish a page under an opaque slug such as jpop-concert-(m).
func (r reader) find(index, base, artist string, d domain.Date) (string, error) {
	p, err := r.page(index)
	if err != nil {
		return "", err
	}
	var best []string
	high := 0
	consider := func(raw, label string) {
		u, ok := trusted(base, raw)
		if !ok {
			return
		}
		text := strings.ToLower(u + " " + label)
		if !strings.Contains(text, slug(artist)) && !strings.Contains(text, strings.ToLower(artist)) {
			return
		}
		score := 1
		if strings.Contains(text, fmt.Sprint(d.Year)) {
			score++
		}
		if strings.Contains(text, d.String()) {
			score++
		}
		if score > high {
			best = nil
			high = score
		}
		if score == high && !slices.Contains(best, u) {
			best = append(best, u)
		}
	}
	for _, v := range locRE.FindAllStringSubmatch(p.Text, -1) {
		consider(v[1], "")
	}
	for _, v := range anchorRE.FindAllStringSubmatch(p.Text, -1) {
		if _, ok := trusted(base, v[1]); ok {
			consider(v[1], flat(v[2]))
		}
	}
	if len(best) != 1 {
		return "", fmt.Errorf("%s %s %w", index, artist, errNoMatch)
	}
	return best[0], nil
}
func slug(s string) string { return strings.ReplaceAll(strings.ToLower(s), " ", "-") }

func Supports(src domain.SourceConfig) bool {
	return src.Artist != "" && src.Kind != domain.SourceDemo
}

// Review can also run after an unchanged primary feed. Never re-use a
// slot from another local date, a multi-show day or a different venue.
func Review(ctx context.Context, g sources.Getter, now time.Time, src domain.SourceConfig, anns []domain.PublicAnnouncement, artists map[string]string, artist domain.Artist, force bool) Result {
	var out Result
	if g == nil || !Supports(src) {
		return out
	}
	r := reader{ctx: ctx, get: g, now: now, artists: artists, artist: artist}
	var jobs []func() (Result, error)
	var pending []task
	fresh := func(t time.Time) bool { return !force && now.Sub(t) >= 0 && now.Sub(t) < src.Interval }
	if src.ID == "official-atarayo-news" {
		due := true
		for _, a := range anns {
			if a.SourceID == src.ID && strings.HasPrefix(a.URL, tourBase) && fresh(a.FetchedAt) {
				due = false
			}
		}
		if due {
			jobs = append(jobs, r.tours)
		}
	}
	for _, a := range anns {
		if !a.Schedule || src.Layer != domain.LayerLive {
			continue
		}
		parsed, ok := listing(a, src)
		if !ok {
			continue
		}
		for _, e := range parsed.Events {
			if e.StartAt != nil || e.Status == domain.StatusCancelled || e.Status == domain.StatusPostponed {
				continue
			}
			n := 0
			for _, v := range parsed.Events {
				if e.Date == v.Date && (e.Venue == "" || e.Venue == v.Venue) {
					n++
				}
			}
			if n != 1 {
				continue
			}
			if slices.ContainsFunc(a.Checks, func(c domain.ScheduleCheck) bool {
				return c.Date == e.Date && c.Venue == e.Venue && (c.Start != nil || c.DateOnly || !c.CancelledAt.IsZero()) && fresh(c.FetchedAt)
			}) {
				continue
			}
			t := task{a, e, src.Artist}
			if e.Venue == "" {
				if parser.PendingCity(e) != "" && sources.IsSonyFeed(src) {
					pending = append(pending, t)
				}
				continue
			}
			if followUp(t) && !e.Date.Before(domain.DateOf(now, domain.Tokyo)) {
				jobs = append(jobs, func() (Result, error) { return r.followUp(t) })
			} else if festival(t) != "" {
				if festival(t) == "ns" && e.Date != parsed.Events[0].Date {
					continue
				}
				jobs = append(jobs, func() (Result, error) { return r.festival(t, parsed.Events) })
			} else if strings.Contains(a.RawText, filmPage) {
				if !slices.ContainsFunc(anns, func(v domain.PublicAnnouncement) bool { return v.URL == filmPage && fresh(v.FetchedAt) }) {
					jobs = append(jobs, func() (Result, error) { return r.film(t) })
				}
			} else if v, ok := venueFor(t); ok {
				jobs = append(jobs, func() (Result, error) {
					c, err := r.confirm(t, v)
					if err != nil {
						return Result{}, fmt.Errorf("%s %s %s %w", src.Artist, e.Date, e.Venue, err)
					}
					return Result{Checks: []Check{{a, c}}}, nil
				})
			}
		}
	}
	if len(pending) > 0 {
		jobs = append(jobs, func() (Result, error) { return r.cancellations(src, pending) })
	}
	out.run(ctx, anns, jobs)
	return out
}

func listing(a domain.PublicAnnouncement, src domain.SourceConfig) (parser.Result, bool) {
	if a.SourceID != src.ID || a.MetadataOnly || len(a.ArtistHints) != 1 || a.ArtistHints[0] != src.Artist {
		return parser.Result{}, false
	}
	ref := a.PublishedAt
	if ref.IsZero() {
		ref = a.FetchedAt
	}
	parsed := parser.Parse(parser.Input{Title: a.Title, Text: a.RawText, ArtistHints: a.ArtistHints, Schedule: a.Schedule, Published: ref})
	if parsed.Status == domain.StatusCancelled || parsed.Status == domain.StatusPostponed {
		return parser.Result{}, false
	}

	return parsed, true
}

// Discover runs after the venue and promoter pages have been ingested.
// Every lookup then belongs to the right revision, even on the first sync.
func (out *Result) Discover(ctx context.Context, g sources.Getter, now time.Time, src domain.SourceConfig, anns []domain.PublicAnnouncement, artist domain.Artist, force bool) {
	if g == nil || !Supports(src) {
		return
	}
	r := reader{ctx: ctx, get: g, now: now, artist: artist}
	var plans []searchPlan
	var jobs []func() (Result, error)
	fresh := func(t time.Time) bool { return !force && now.Sub(t) >= 0 && now.Sub(t) < src.Interval }
	for _, a := range anns {
		parsed, ok := listing(a, src)
		if !ok {
			continue
		}
		if plan, ok := planSearch(a, parsed.Events, artist, domain.DateOf(now, domain.Tokyo)); ok {
			plans = append(plans, plan)
		}
	}
	// Run the same public lookup for all named feeds, including NEWS-only
	// artists. Site-specific adapters above can provide independent evidence.
	if len(plans) > 0 {
		profile, err := r.identify(artist)
		if err != nil {
			out.Warnings = append(out.Warnings, err.Error())
		}
		if len(profile.XAccounts) > 0 {
			for _, plan := range selectPlans(plans) {
				if old := plan.parent.Social; old != nil && old.Query == plan.query && fresh(old.CheckedAt) {
					continue
				}
				jobs = append(jobs, func() (Result, error) { return r.discover(plan, profile) })
			}
		}
	}

	out.run(ctx, anns, jobs)
}

func (out *Result) run(ctx context.Context, anns []domain.PublicAnnouncement, jobs []func() (Result, error)) {
	// Bound independent venues and collect results in source order.
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	results := make([]Result, len(jobs))
	for i, fn := range jobs {
		wg.Go(func() {
			defer func() {
				if v := recover(); v != nil {
					results[i].Warnings = append(results[i].Warnings, fmt.Sprint(v))
				}
			}()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			res, err := fn()
			if err != nil {
				res.Warnings = append(res.Warnings, err.Error())
			}
			results[i] = res
		})
	}
	wg.Wait()
	for _, v := range results {
		out.Lookups = append(out.Lookups, v.Lookups...)
		for _, ck := range v.Checks {
			out.combine(ck)
		}
		for _, page := range v.Pages {
			// Keep the identity of a previously imported single-artist
			// timetable while giving every new slot its own stable anchor.
			if page.Anchor != "" {
				for _, previous := range anns {
					if previous.URL == page.URL && previous.Anchor == "" && slices.Equal(previous.ArtistHints, page.ArtistHints) {
						page.Anchor = ""
						break
					}
				}
			}
			out.Pages = append(out.Pages, page)
		}
		out.Warnings = append(out.Warnings, v.Warnings...)
	}
}

// A venue lookup and a tour feature can corroborate the same slot. Never
// let a second response silently revise the first clock in a single batch.
func (o *Result) combine(ck Check) {
	for i, prev := range o.Checks {
		x, y := prev.Proof, ck.Proof
		if prev.Parent.ID != ck.Parent.ID || x.Date != y.Date || x.Venue != y.Venue {
			continue
		}
		if x.DateOnly || x.NeedsReview && !y.NeedsReview && y.Start != nil {
			o.Checks[i] = ck
			return
		}
		if x.Start != nil && y.Start != nil && x.NeedsReview == y.NeedsReview && (!x.Start.Equal(*y.Start) || x.Open != nil && y.Open != nil && !x.Open.Equal(*y.Open)) {
			o.Warnings = append(o.Warnings, fmt.Sprintf("%s %s %s %s %v", x.Date, x.Venue, x.URL, y.URL, errNoMatch))
			o.Checks = slices.Delete(o.Checks, i, i+1)
		}
		return
	}
	o.Checks = append(o.Checks, ck)
}
