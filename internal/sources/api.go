package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/locales"
)

// API reads the structured public data an official site loads in the
// browser: the same JSON its own Live page shows, so a site whose
// schedule is drawn by JavaScript can be read without a browser.
//
// One kind is known: Sony Music's artist feed
// (https://www.sonymusic.co.jp/json/v2/artist/<folder>/live/start/0/count/100),
// which the sites of the Sony Music artists (YOASOBI, King Gnu, Aimer,
// 優里, 緑黄色社会, natori…) all use. Others need their own terms and code.
type API struct{}

// IsSonyFeed also identifies the feeds that share the scheduler's queue.
func IsSonyFeed(src domain.SourceConfig) bool {
	u, err := url.Parse(src.URL)
	return err == nil && src.Kind == domain.SourceAPI && sonyEndpoint(u)
}

func sonyEndpoint(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return (host == "sonymusic.co.jp" || strings.HasSuffix(host, ".sonymusic.co.jp")) &&
		strings.HasPrefix(u.Path, "/json/v2/artist/") && (strings.Contains(u.Path, "/live/") || strings.Contains(u.Path, "/information/"))
}

func (API) Fetch(ctx context.Context, src domain.SourceConfig, env Env) (Result, error) {
	base, err := url.Parse(src.URL)
	if err != nil {
		return Result{}, err
	}
	if !sonyEndpoint(base) {
		return Result{}, errors.New(locales.ApiUnknown(base.Host))
	}
	prev := env.Previous
	now := env.now()
	reuse := !env.ForceDetails && prev.FeedReady(env.Known) && !needsBody(now, prev.ReadAt)
	var etag, modified string
	if reuse && !env.ReviewList {
		etag, modified = prev.ETag, prev.Modified
	}
	resp, err := getPage(ctx, env.Get, src.URL, etag, modified)
	if err != nil {
		return Result{}, err
	}
	if resp.NotModified {
		if etag == "" && modified == "" {
			return Result{}, errors.New(locales.ApiInvalidItems())
		}
		next := *prev
		next.Checked = now
		if resp.MaxAge > 0 {
			next.MaxAgeSec = int(resp.MaxAge / time.Second)
		}
		return Result{NotModified: true, Site: &next}, nil
	}
	body := strings.TrimSpace(resp.Text)
	if i := strings.Index(body, "("); i >= 0 && !strings.HasPrefix(body, "{") {
		body = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(body[i+1:]), ";"), ")")
	}
	var feed struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &feed); err != nil {
		return Result{}, errors.New(locales.ApiBadJson(err.Error()))
	}
	if feed.Items == nil {
		return Result{}, errors.New(locales.ApiInvalidItems())
	}
	if len(feed.Items) == 0 && prev != nil && prev.Health.Candidates > 0 {
		return Result{}, errors.New(locales.ApiEmptyAfterData())
	}
	next := &SiteState{Checked: now, ETag: resp.ETag, Modified: resp.LastModified, MaxAgeSec: int(resp.MaxAge / time.Second), ReadAt: now, Items: map[string]string{}}
	next.Health.Candidates = len(feed.Items)
	res := Result{Site: next}
	news := strings.Contains(base.Path, "/information/")
	if u, err := url.Parse(resp.URL); err == nil && u.IsAbs() {
		base = u
	}
	invalid := false
	var cutoff time.Time
	if src.Article.MaxAge > 0 {
		cutoff = now.In(domain.Tokyo).Add(-src.Article.MaxAge)
	}
	for _, raw := range feed.Items {
		var it sonyItem
		if err := json.Unmarshal(raw, &it); err != nil {
			return Result{}, errors.New(locales.ApiBadJson(err.Error()))
		}
		title := strings.Join(strings.Fields(norm.NFKC.String(it.TourName)), " ")
		title = strings.TrimSpace(strings.TrimPrefix(title, "[終了]"))
		if news {
			title = strings.Join(strings.Fields(norm.NFKC.String(it.Title)), " ")
		}
		link := it.Link
		if !news && link == "" {
			link = it.RelatedLinkURL
		}
		ref, err := base.Parse(link)
		if title == "" || strings.TrimSpace(link) == "" || err != nil || (ref.Scheme != "https" && ref.Scheme != "http") || ref.Host == "" {
			invalid = true
			continue
		}
		u := ref.String()
		if excludedByPolicy(title, src.Article) {
			continue
		}
		if !cutoff.IsZero() && sonyTooOld(it, title, news, cutoff) {
			continue
		}
		// A cancellation or deadline edit can change the title enough to
		// drop a keyword. Keep checking previously accepted announcements.
		if news && !wanted(title, src.Article) && !env.known(u) {
			continue
		}
		digest := normalize.Hash(string(raw))
		if reuse && prev.Items[u] == digest {
			next.Items[u] = digest
			continue
		}
		when := now
		var text string
		if news {
			if t, err := time.ParseInLocation("2006.01.02", it.Date, domain.Tokyo); err == nil {
				when = t.Add(12 * time.Hour)
			}
			text = sonyText(it.Article, u)
		} else {
			text = it.liveText(u)
		}
		if text == "" {
			invalid = true
			continue
		}
		next.Items[u] = digest
		a := domain.PublicAnnouncement{SourceID: src.ID, URL: u, Title: title, RawText: title + "\n" + text,
			FetchedAt: now, PublishedAt: when, Schedule: !news && src.Artist != ""}
		if src.Artist != "" {
			a.ArtistHints = []string{src.Artist}
		}
		res.Announcements = append(res.Announcements, a)
	}
	next.Health.Selected = len(next.Items)
	if invalid {
		if len(next.Items) == 0 {
			return Result{}, errors.New(locales.ApiInvalidEntry())
		}
		res.Warnings = append(res.Warnings, locales.ApiInvalidEntry())
		next.Pending = true
		next.ETag, next.Modified = "", ""
	}
	res.NotModified = reuse && !invalid && len(res.Announcements) == 0 && maps.Equal(prev.Items, next.Items) && prev.Health == next.Health
	return res, nil
}

func sonyText(body, base string) string {
	text := strings.ReplaceAll(body, "\r\n", "<br>")
	return norm.NFKC.String(HTMLText(withTicketLinks(strings.ReplaceAll(text, "\n", "<br>"), base)))
}

// sonyItem holds the fields used by the two public Sony Music feeds.
type sonyItem struct {
	Title          string `json:"title"`
	Date           string `json:"date"`
	Article        string `json:"article"`
	TourName       string `json:"tourName"`
	TourInfo       string `json:"tourInfo"` // HTML: dates, venues, ticket rounds
	Link           string `json:"link"`
	RelatedLinkURL string `json:"relatedLinkUrl"`
	LiveItem       []struct {
		Date  string `json:"date"` // 2026.10.27
		Youbi string `json:"youbi"`
		Area  string `json:"area"` // 大阪府
		Place string `json:"place"`
		Open  string `json:"open"`
		Start string `json:"start"`
	} `json:"liveItem"`
}

// Emit one line per show, then keep the ticket section of the notes.
func (it sonyItem) liveText(base string) string {
	var b strings.Builder
	info := norm.NFKC.String(HTMLText(withTicketLinks(it.TourInfo, base)))
	counts := map[string]int{}
	for _, l := range it.LiveItem {
		counts[l.Date]++
	}
	for _, l := range it.LiveItem {
		if strings.TrimSpace(l.Date) == "" {
			return ""
		}
		line := strings.TrimSpace(fmt.Sprintf("%s(%s) %s %s", l.Date, l.Youbi, l.Area, l.Place))
		b.WriteString(norm.NFKC.String(line) + "\n")
		if l.Start == "" && l.Open == "" && counts[l.Date] == 1 && normalize.Prefecture(l.Area) != "" {
			if day, err := time.Parse("2006.01.02", l.Date); err == nil {
				_, l.Open, l.Start = DatedShowLine(info, l.Place, domain.DateOf(day, time.UTC))
			}
		}
		switch {
		case l.Open != "" && l.Start != "":
			b.WriteString(l.Open + " / " + l.Start + "\n")
		case l.Start != "":
			b.WriteString("開演 " + l.Start + "\n")
		}
	}
	if info != "" {
		if len(it.LiveItem) > 0 {
			// The shows are above: the notes are for the tickets.
			b.WriteString("\n■チケット・公演情報\n")
			info = afterSchedule(info)
		}
		b.WriteString(info + "\n")
	}
	// Preserve public feature links lost when reducing the schedule to
	// plain text. Discovery separately checks the configured artist domain.
	for _, link := range Links(it.TourInfo, base) {
		if featureAddress.MatchString(link.URL) && !strings.Contains(b.String(), link.URL) {
			b.WriteString(link.URL + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

var (
	featureAddress = regexp.MustCompile(`^https://[A-Za-z0-9.-]+/(?:special|feature)/[A-Za-z0-9_-]+/?$`)
	leadingDateRe  = regexp.MustCompile(`^\s*(?:\d{4}\s*[年./]\s*)?\d{1,2}\s*[月/.]\s*\d{1,2}`)
	sonyYearRe     = regexp.MustCompile(`20\d\d`)
)

func sonyTooOld(it sonyItem, title string, news bool, cutoff time.Time) bool {
	if news {
		if t, err := time.ParseInLocation("2006.01.02", strings.TrimSpace(it.Date), domain.Tokyo); err == nil {
			return t.Add(12 * time.Hour).Before(cutoff)
		}
		return false
	}
	if len(it.LiveItem) > 0 {
		parsed := false
		for _, l := range it.LiveItem {
			t, err := time.ParseInLocation("2006.01.02", strings.TrimSpace(l.Date), domain.Tokyo)
			if err != nil {
				continue
			}
			parsed = true
			if !t.Add(12 * time.Hour).Before(cutoff) {
				return false
			}
		}
		return parsed
	}
	maxYear := 0
	for _, m := range sonyYearRe.FindAllString(title, -1) {
		if y := normalize.Atoi(m); y > maxYear {
			maxYear = y
		}
	}
	return maxYear > 0 && maxYear < cutoff.Year()
}

// afterSchedule drops the notes' own list of the shows, which the feed
// already gives as liveItem: the notes are kept from the line after the
// last one that starts with a date ("2026年12月6日(日) 開場 14:30"), so a
// show is not read twice, with its venue a line apart.
func afterSchedule(info string) string {
	lines := strings.Split(info, "\n")
	last := -1
	for i, l := range lines {
		if leadingDateRe.MatchString(l) && !ticketLineRe.MatchString(l) {
			last = i
		}
	}
	return strings.Join(lines[last+1:], "\n")
}

var ticketLineRe = regexp.MustCompile(`先行|抽選|受付|発売|販売|~`)
