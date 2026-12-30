// Command _audit performs an isolated public sync and checks a second
// sync after restoring only the first pass. It never opens the app cache.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"livedoki/config"
	"livedoki/internal/buildinfo"
	"livedoki/internal/cache"
	"livedoki/internal/catalog"
	"livedoki/internal/crawler"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/sources"
)

// Record actual query dispatches below the run cache, without keeping any
// unrelated search results or account metadata.
type observer struct {
	*crawler.Fetcher
	mu      sync.Mutex
	queries map[string]int
}

func (o *observer) GetWebsitePage(ctx context.Context, raw, etag, modified string, spacing time.Duration) (*sources.Response, error) {
	if u, err := url.Parse(raw); err == nil && u.Host == "search.yahoo.co.jp" && u.Path == "/realtime/search" {
		o.mu.Lock()
		o.queries[u.Query().Get("p")]++
		o.mu.Unlock()
	}
	return o.Fetcher.GetWebsitePage(ctx, raw, etag, modified, spacing)
}

type pass struct {
	Searches                                                    map[string]int
	ArtistsSearched, Posts, Destinations                        int
	Runs                                                        []domain.SyncRun
	Warnings                                                    map[string][]string
	Announcements, Checks, DateOnly, Provisional, Cancellations int
	Events, MissingStart, UpcomingMissingStart                  int
	Rounds, Entries                                             int
	Problems, MultiShow                                         []string
}
type audit struct {
	Cold, Restored          pass
	Added, Removed, Changed []string
}

func inspect(s *catalog.Snapshot, anns []domain.PublicAnnouncement, runs []domain.SyncRun, status []crawler.SourceStatus) (pass, map[string]string) {
	r := pass{Runs: runs, Warnings: map[string][]string{}, Announcements: len(anns), Events: len(s.Events), Rounds: len(s.Rounds), Entries: len(s.Entries)}
	facts := map[string]string{}
	add := func(k, val string) {
		if _, ok := facts[k]; ok {
			r.Problems = append(r.Problems, "duplicate "+k)
		}
		facts[k] = val
	}
	for _, st := range status {
		if len(st.Warnings) > 0 {
			r.Warnings[st.Config.ID] = st.Warnings
		}
	}
	for _, run := range runs {
		if run.State != domain.SyncSucceeded {
			r.Problems = append(r.Problems, run.SourceID+" "+run.Err)
		}
	}
	// Numeric offsets round-trip through JSON. A time.Location name does not.
	stamp := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.Format(time.RFC3339)
	}
	artists, posts, targets := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, a := range anns {
		if l := a.Social; l != nil {
			add("lookup/"+a.ID, fmt.Sprint(l.Query, l.Post, l.Target, l.PublishedAt.Unix()))
			if len(a.ArtistHints) == 1 {
				artists[a.ArtistHints[0]] = true
			}
			if l.Post != "" {
				posts[l.Post] = true
			}
			if l.Target != "" {
				targets[normalize.URL(l.Target)] = true
			}
		}
		add("announcement/"+a.ID, a.ContentHash+"/"+a.SourceID)
		for _, c := range a.Checks {
			if !c.CancelledAt.IsZero() {
				r.Cancellations++
			} else if c.DateOnly {
				r.DateOnly++
			} else {
				r.Checks++
			}
			if c.NeedsReview {
				r.Provisional++
			}
			add("check/"+a.ID+"/"+c.Date.String()+"/"+c.Venue, fmt.Sprint(c.URL, c.Text, stamp(c.Start), stamp(c.Open), c.OnlyAppearance, c.NeedsReview, c.DateOnly, c.CancelledAt.Unix()))
		}
	}
	r.ArtistsSearched, r.Posts, r.Destinations = len(artists), len(posts), len(targets)
	evidence := map[string]bool{}
	for _, a := range s.Announcements {
		if _, seen := evidence[a.ID]; seen {
			r.Problems = append(r.Problems, "duplicate evidence "+a.ID)
		}
		evidence[a.ID] = a.URL != "" && a.RawText != "" && !a.FetchedAt.IsZero()
	}
	verify := func(id string, ids []string) {
		if !slices.ContainsFunc(ids, func(k string) bool { return evidence[k] }) {
			r.Problems = append(r.Problems, "no evidence "+id)
		}
	}
	today := domain.DateOf(time.Now(), domain.Tokyo)
	shows := map[string]bool{}
	slots := map[string][]string{}
	for _, e := range s.Events {
		add("event/"+e.ID, fmt.Sprint(e.StartDate, e.OpenAt, e.StartAt, e.VenueName, e.Status, e.Title, e.ArtistIDs, e.NeedsReview, e.SourceIDs))
		shows[e.ID] = true
		verify(e.ID, e.AnnouncementIDs)
		seen := map[string]bool{}
		for _, ref := range e.AnnouncementIDs {
			if seen[ref] || !evidence[ref] {
				r.Problems = append(r.Problems, "invalid evidence "+e.ID+"/"+ref)
			}
			seen[ref] = true
		}
		if e.StartAt == nil {
			r.MissingStart++
			if !e.StartDate.Before(today) {
				r.UpcomingMissingStart++
			}
		} else if e.StartAt.Minutes() == 0 || e.OpenAt != nil && e.OpenAt.Minutes() > e.StartAt.Minutes() {
			r.Problems = append(r.Problems, "clock "+e.ID)
		}
		for _, a := range e.ArtistIDs {
			k := a + "/" + e.StartDate.String() + "/" + normalize.Key(e.VenueName)
			start := fmt.Sprint(e.StartAt)
			if slices.Contains(slots[k], start) {
				r.Problems = append(r.Problems, "same slot "+k+" "+start)
			}
			slots[k] = append(slots[k], start)
		}
	}
	for k, v := range slots {
		if len(v) > 1 {
			r.MultiShow = append(r.MultiShow, k+" "+strings.Join(v, " / "))
		}
	}
	for _, t := range s.Rounds {
		add("round/"+t.ID, fmt.Sprint(t.Name, t.OpensAt, t.ClosesAt, t.ResultAt, t.PurchaseURL, t.SourceIDs, t.EventIDs))
		verify(t.ID, t.AnnouncementIDs)
		for _, id := range t.EventIDs {
			if !shows[id] {
				r.Problems = append(r.Problems, "orphan "+t.ID+" "+id)
			}
		}
	}
	for _, e := range s.Entries {
		add("entry/"+e.ID, "")
	}
	slices.Sort(r.MultiShow)
	return r, facts
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	out := flag.String("out", "", "new directory for cold.json, restored.json and report.json")
	flag.Parse()
	if *out == "" {
		log.Fatal("specify -out <new directory>")
	}
	must(os.Mkdir(*out, 0700))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cfg, err := config.Load()
	must(err)
	syncPass := func(input, output string) (pass, map[string]string) {
		c := catalog.New(dedup.Options{Artists: cfg.Artists})
		sc := crawler.New(c, cfg.Sources)
		obs := &observer{Fetcher: sc.Getter.(*crawler.Fetcher), queries: map[string]int{}}
		sc.Getter = obs
		if input != "" {
			a, state, err := cache.LoadWithRefresh(filepath.Join(*out, input))
			must(err)
			c.Restore(a)
			sc.RestoreRefreshState(state)
		}
		runs := sc.RunOnce(ctx)
		must(ctx.Err())
		anns := c.Announcements()
		if len(anns) == 0 {
			log.Fatal("empty sync")
		}
		must(cache.SaveWithRefresh(filepath.Join(*out, output), buildinfo.Version, anns, sc.RefreshState()))
		summary, facts := inspect(c.Snapshot(), anns, runs, sc.Statuses())
		summary.Searches = obs.queries
		for q, n := range obs.queries {
			if n > 1 {
				summary.Problems = append(summary.Problems, "repeated query "+q)
			}
		}
		return summary, facts
	}
	var report audit
	var a, b map[string]string
	report.Cold, a = syncPass("", "cold.json")
	report.Restored, b = syncPass("cold.json", "restored.json")
	for k, v := range a {
		if w, ok := b[k]; !ok {
			report.Removed = append(report.Removed, k)
		} else if w != v {
			report.Changed = append(report.Changed, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			report.Added = append(report.Added, k)
		}
	}
	slices.Sort(report.Added)
	slices.Sort(report.Changed)
	slices.Sort(report.Removed)
	raw, err := json.MarshalIndent(report, "", "  ")
	must(err)
	must(os.WriteFile(filepath.Join(*out, "report.json"), raw, 0600))
	fmt.Printf("cold %d sources, %d shows, %d checks, %d rounds, %d entries, %d sources with warnings\n", len(report.Cold.Runs), report.Cold.Events, report.Cold.Checks, report.Cold.Rounds, report.Cold.Entries, len(report.Cold.Warnings))
	fmt.Printf("restored +%d -%d changed %d\n", len(report.Added), len(report.Removed), len(report.Changed))
	if len(report.Cold.Problems)+len(report.Restored.Problems) > 0 {
		log.Fatal("see report.json")
	}
}
