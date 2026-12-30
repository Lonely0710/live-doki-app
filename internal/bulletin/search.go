package bulletin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/parser"
	"livedoki/internal/sources"
)

// Search the public real-time results by tour name. Retain neither the
// result page nor other users' posts. Never follow shorteners or use a
// post's timestamp, text or preview metadata as a performance time.
const realtime = "https://search.yahoo.co.jp/realtime/search?p="

var (
	noise          = regexp.MustCompile(`(?i)グッズ|物販|通販|会場販売|会場受取|official goods|merchandise|上映会|ビューイング|配信|アーカイブ|ありがとうございました|公演が終了|セットリスト|キャンペーン|入金締切|moving poster|key visual|コンセプトムービー|art director`) // i18n:ignore post categories
	scheduleSignal = regexp.MustCompile(`(?i)開催|出演|公演日|開場|開演|日程|特設|チケット|先行|タイムテーブル|ticket|tour dates|schedule|show times`)                                                                             // i18n:ignore post categories
	articleParam   = regexp.MustCompile(`^(?:id|article_id|news_id|live_id|p|cd)$`)
	articleID      = regexp.MustCompile(`^[A-Za-z0-9_-]{1,60}$`)
	highlights     = strings.NewReplacer("\tSTART\t", "", "\tEND\t", "")
	quotedBilling  = regexp.MustCompile(`^([^「『]{0,35})[「『]([^」』]{4,80})[」』](?:への?出演|出演|国内|の?開催|の?チケット|一般発売|に関する|の?追加|オフィシャル|先行|の?お知らせ)`) // i18n:ignore Japanese announcement
	dateRange      = regexp.MustCompile(`(20[0-9]{2})\s*-\s*(20[0-9]{2})`)
	sponsor        = regexp.MustCompile(`(?i)^.{1,30} presents\s+`)
	fourYear       = regexp.MustCompile(`20[0-9]{2}$`)
	nextData       = regexp.MustCompile(`(?is)<script\b[^>]*\bid=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`)
	destination    = regexp.MustCompile(`^/(?:live|lives|special|schedule|feature|events?|tour|news|posts|concert|contents/tour|20\d\d/\d\d/\d\d)/[a-zA-Z0-9_-]+(?:/[a-zA-Z0-9_-]+){0,3}(?:\.html?)?/?$`)
	restricted     = regexp.MustCompile(`(?i)(?:^|[/_-])(?:fc|fanclub|members?|login|tickets?|shop|entry|mypage|redirect)(?:[/_.-]|$)`)
	siteMeta       = regexp.MustCompile(`(?i)<meta\s[^>]*(?:name|property)=["']twitter:site["'][^>]*content=["']@?([A-Za-z0-9_]{1,15})["']`)
)

type indexedPost struct {
	ID, URL, ScreenName, DisplayTextBody string
	CreatedAt                            int64
	URLs                                 []struct{ ExpandedURL string }
	QuotedTweet                          *indexedPost
}
type resultsPage struct {
	Props struct {
		PageProps struct {
			PageData struct {
				Query       string
				Status      int
				SearchError struct{ ErrorType string }
				BestTweet   *indexedPost
				Timeline    *struct{ Entry []indexedPost }
			}
		}
	}
}

type Lookup struct {
	Parent domain.PublicAnnouncement
	Result domain.SocialLookup
}

type searchPlan struct {
	parent            domain.PublicAnnouncement
	title, query      string
	events            []parser.Event
	missing, upcoming bool
}

func planSearch(a domain.PublicAnnouncement, events []parser.Event, artist domain.Artist, today domain.Date) (searchPlan, bool) {
	p := searchPlan{parent: a}
	for _, e := range events {
		if e.Status == domain.StatusCancelled || e.Status == domain.StatusPostponed {
			continue
		}
		p.events = append(p.events, e)
		if !e.Date.Before(today) {
			p.upcoming = true
			if e.StartAt == nil {
				p.missing = true
			}
		}
	}
	if len(p.events) == 0 {
		return p, false
	}
	p.title = strings.Join(strings.Fields(p.events[0].Tour), " ")
	if p.title == "" {
		p.title = strings.Join(strings.Fields(a.Title), " ")
	}
	for _, e := range p.events {
		if e.Tour != "" && normalize.Key(e.Tour) != normalize.Key(p.title) {
			return p, false
		}
	}
	if m := quotedBilling.FindStringSubmatch(p.title); m != nil {
		p.title = m[2]
		if strings.TrimSpace(m[1]) != "" && normalize.Key(m[1]) != normalize.Key(artist.Name) {
			p.title = m[1] + p.title
		}
	}
	p.title = sponsor.ReplaceAllString(p.title, "")
	p.title = dateRange.ReplaceAllString(p.title, "$1-$2")
	title := normalize.Key(p.title)
	if title == "" || title == normalize.Key(artist.Name) || title == normalize.Key(p.events[0].Venue) {
		return p, false
	}
	p.query = p.title
	if !strings.Contains(title, normalize.Key(artist.Name)) && !slices.ContainsFunc(artist.Aliases, func(alias string) bool {
		k := normalize.Key(alias)
		return k != "" && strings.Contains(title, k)
	}) {
		p.query = artist.Name + " " + p.query
	}
	// Only public billing text belongs in a query.
	if strings.Contains(p.query, "://") || utf8.RuneCountInString(p.query) > 100 || utf8.RuneCountInString(title) < 4 {
		return p, false
	}
	return p, true
}

// Search the highest-priority announcements first. The same tour, including
// matinees and multi-city dates, consumes just one request per batch.
func selectPlans(in []searchPlan) []searchPlan {
	slices.SortStableFunc(in, func(a, b searchPlan) int {
		if a.missing != b.missing {
			if a.missing {
				return -1
			}
			return 1
		}
		if a.upcoming != b.upcoming {
			if a.upcoming {
				return -1
			}
			return 1
		}
		if len(a.events) != len(b.events) {
			return len(b.events) - len(a.events)
		}
		if a.parent.PublishedAt.Equal(b.parent.PublishedAt) {
			return strings.Compare(a.parent.ID, b.parent.ID)
		}
		return b.parent.PublishedAt.Compare(a.parent.PublishedAt)
	})
	var out []searchPlan
	for _, p := range in {
		if len(out) > 0 && !p.missing {
			break
		}
		out = append(out, p)
	}
	return out
}

func officialDetail(raw, home string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Port() != "" || u.User != nil || u.RawPath != "" || !destination.MatchString(u.Path) || restricted.MatchString(u.Path) {
		return ""
	}
	base, err := url.Parse(home)
	if err != nil || base.Scheme != "https" || !strings.EqualFold(base.Host, u.Host) || base.User != nil {
		return ""
	}
	if root := strings.TrimSuffix(base.Path, "/"); root != "" && !strings.HasPrefix(u.Path, root+"/") {
		return ""
	}
	// Strip tracking without turning e.g. news/in.html?id=123 into an
	// unrelated listing. Do not follow unknown navigation parameters.
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return ""
	}
	for key, values := range q {
		if strings.HasPrefix(key, "utm_") || key == "fbclid" || key == "ref_src" {
			q.Del(key)
			continue
		}
		if !articleParam.MatchString(key) || len(values) != 1 || !articleID.MatchString(values[0]) {
			return ""
		}
	}
	u.RawQuery = q.Encode()
	u.ForceQuery = false
	u.Fragment = ""
	return u.String()
}

// Highlight markers split names in the search results. Stay inside a
// single post, including when a quotation has a different author.
func matchesPost(p searchPlan, artist domain.Artist, body string) bool {
	body = highlights.Replace(body)
	text := normalize.Key(body)
	title := normalize.Key(p.title)
	if title == "" || text == "" {
		return false
	}
	if strings.Contains(text, title) {
		return true
	}
	// The official account can put its name in a hashtag, the tour on
	// the next line and the year in the date list. Require all three.
	name := normalize.Key(artist.Name)
	if name == "" || !strings.HasPrefix(title, name) || !strings.Contains(text, name) {
		return false
	}
	billing := strings.TrimPrefix(title, name)
	year := fourYear.FindString(billing)
	billing = strings.TrimSuffix(billing, year)
	return year != "" && utf8.RuneCountInString(billing) >= 7 && strings.Contains(text, billing) && strings.Contains(text, year)
}

func (r reader) search(p searchPlan, artist domain.Artist) (domain.SocialLookup, error) {
	result := domain.SocialLookup{Query: p.query, CheckedAt: r.now}
	address := realtime + url.QueryEscape(p.query)
	page, err := r.page(address)
	if err != nil {
		return result, err
	}
	m := nextData.FindStringSubmatch(page.Text)
	var root resultsPage
	if m == nil || json.Unmarshal([]byte(m[1]), &root) != nil {
		return result, fmt.Errorf("%s %w", address, errNoMatch)
	}
	data := root.Props.PageProps.PageData
	if data.Status != 200 || (data.SearchError.ErrorType != "" && data.SearchError.ErrorType != "zeromatch") || data.Timeline == nil || normalize.Key(data.Query) != normalize.Key(p.query) {
		return result, fmt.Errorf("%s %w", address, errNoMatch)
	}
	if data.SearchError.ErrorType == "zeromatch" {
		return result, nil
	}
	consider := func(v *indexedPost) {
		if v == nil || v.CreatedAt <= 0 || !matchesPost(p, artist, v.DisplayTextBody) {
			return
		}
		var post string
		for _, handle := range artist.XAccounts {
			if strings.EqualFold(v.ScreenName, handle) {
				post = socialLink(v.URL, handle, "", false)
				break
			}
		}
		if post == "" || !strings.HasSuffix(post, "/status/"+v.ID) {
			return
		}
		var target string
		for _, link := range v.URLs {
			if u := officialDetail(link.ExpandedURL, artist.OfficialURL); u != "" {
				if target != "" && normalize.URL(target) != normalize.URL(u) {
					return
				}
				target = u
			}
		}
		body := highlights.Replace(v.DisplayTextBody)
		if noise.MatchString(body) || target == "" && !scheduleSignal.MatchString(body) {
			return
		}
		at := time.Unix(v.CreatedAt, 0).UTC()
		if at.After(r.now.Add(5 * time.Minute)) {
			return
		}
		// Prefer a direct route to the official page, then the original
		// announcement. Ties must not depend on ranking or repost order.
		if result.Post != "" {
			if (result.Target != "") != (target != "") {
				if target == "" {
					return
				}
			} else if at.After(result.PublishedAt) || at.Equal(result.PublishedAt) && post >= result.Post {
				return
			}
		}
		result.Post, result.Target, result.PublishedAt = post, target, at
	}
	visit := func(v *indexedPost) {
		if v != nil {
			consider(v)
			consider(v.QuotedTweet)
		}
	}
	visit(data.BestTweet)
	for i := range data.Timeline.Entry {
		visit(&data.Timeline.Entry[i])
	}
	return result, nil
}

// Public schedule links are verified on the artist's own site. Require
// one local performance per date and venue; a gate time alone is insufficient.
func (r reader) corroborate(p searchPlan, lookup domain.SocialLookup, out *Result) error {
	if !p.missing || lookup.Target == "" || normalize.URL(lookup.Target) == normalize.URL(p.parent.URL) {
		return nil
	}
	var page *sources.Response
	var err error
	if g, ok := r.get.(interface {
		GetReference(context.Context, string) (*sources.Response, error)
	}); ok {
		page, err = g.GetReference(r.ctx, lookup.Target)
	} else {
		page, err = r.page(lookup.Target)
	}
	if err != nil {
		return err
	}
	if page == nil || page.Text == "" {
		return fmt.Errorf("%s %w", lookup.Target, errNoMatch)
	}
	text := normalize.Text(sources.HTMLText(page.Text))
	if !strings.Contains(normalize.Key(text), normalize.Key(p.title)) {
		return nil
	}
	for i, e := range p.events {
		if e.StartAt != nil || e.Venue == "" || e.Prefecture == "" || e.Date.Before(domain.DateOf(r.now, domain.Tokyo)) {
			continue
		}
		single := true
		for j, other := range p.events {
			if i != j && other.Date == e.Date && normalize.Key(other.Venue) == normalize.Key(e.Venue) {
				single = false
			}
		}
		if !single {
			continue
		}
		row, doors, show := sources.DatedShowLine(text, e.Venue, e.Date)
		open, start := stamp(e.Date, doors, domain.Tokyo), stamp(e.Date, show, domain.Tokyo)
		if open == nil || start == nil || !open.Before(*start) {
			continue
		}
		c := domain.ScheduleCheck{Date: e.Date, Venue: e.Venue, URL: lookup.Target, Text: e.Venue + "\n" + row, Open: open, Start: start, FetchedAt: r.now}
		out.Checks = append(out.Checks, Check{p.parent, c})
	}
	return nil
}
