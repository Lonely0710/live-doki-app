package sources

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/locales"
)

// Website reads an official site.
//
// With Follow, the page is a list. Otherwise it is a single announcement
// or contains inline items. Tour pages may be linked from either level.
type Website struct{}

const maxFeatures = 4

func (Website) Fetch(ctx context.Context, src domain.SourceConfig, env Env) (Result, error) {
	prev := env.Previous
	if prev == nil {
		prev = &SiteState{}
	}
	next := &SiteState{Pages: make(map[string]PageCheck)}
	s := siteScan{src: src, env: env, prev: prev, next: next, now: env.now()}
	next.Checked = s.now
	var err error
	if src.Feature != "" {
		s.feature, err = regexp.Compile(src.Feature)
		if err != nil {
			return Result{}, fmt.Errorf("%s", locales.SiteBadFeature(err.Error()))
		}
	}
	etag, modified := prev.ETag, prev.Modified
	if env.ReviewList || env.ForceDetails || needsBody(s.now, prev.ReadAt) {
		etag, modified = "", ""
	}
	resp, err := s.get(ctx, src.URL, etag, modified)
	if err != nil {
		return Result{}, err
	}
	limit := src.Article.MaxPerSync
	if limit <= 0 {
		limit = 5
	}
	if resp.NotModified {
		if etag == "" && modified == "" {
			return Result{}, fmt.Errorf("%s", locales.SiteNoMarker())
		}
		next.Details, next.Features = prev.Details, prev.Features
		next.Health = prev.Health
		next.ETag, next.Modified, next.ReadAt = prev.ETag, prev.Modified, prev.ReadAt
	} else {
		base := resp.URL
		if base == "" {
			base = src.URL
		}
		next.ETag, next.Modified, next.ReadAt = resp.ETag, resp.LastModified, s.now
		var links []Link
		if src.Follow != "" || s.feature != nil {
			titleMarker := ""
			if src.Article.Item == "" {
				titleMarker = src.Article.ItemTitle
			}
			links = linksWithTitle(resp.Text, base, titleMarker)
		}
		next.Features = s.featureLinks(links)
		switch {
		case src.Article.Item != "":
			s.readInline(resp.Text, base)
		case src.Follow == "":
			a := s.page(src.URL, resp.Text, src.Name)
			if strings.TrimSpace(a.RawText) == "" || !strings.Contains(resp.Text, src.Article.BodyStart) {
				s.result.Warnings = append(s.result.Warnings, locales.SiteNoMarker())
			} else {
				s.result.Announcements = []domain.PublicAnnouncement{a}
			}
		default:
			pattern, err := regexp.Compile(src.Follow)
			if err != nil {
				return Result{}, fmt.Errorf("%s", locales.SiteBadFollow(err.Error()))
			}
			next.Details = s.detailLinks(links, pattern)
		}
	}
	// Publish inline announcements before following any slow tour sites.
	if env.OnPage != nil {
		for _, a := range s.result.Announcements {
			env.OnPage(a)
		}
		s.delivered = len(s.result.Announcements) > 0
		s.result.Announcements = nil
	}
	// A previously discovered tour can carry the next deadline even if
	// its parent article has rolled off the list. Count it against the
	// same feature budget and never fetch it twice.
	remaining := maxFeatures
	if s.feature != nil {
		var urgent []pageJob
		for u, p := range prev.Pages {
			if p.Feature && env.Reviews[u].Due(p.Checked, s.now) && s.feature.MatchString(u) {
				urgent = append(urgent, pageJob{Link: Link{URL: u, Text: p.Label}, old: p, urgent: true})
			}
		}
		if len(urgent) > 0 {
			sortJobs(urgent)
			if err := s.fetchJobs(ctx, urgent, true, remaining); err != nil {
				return s.result, err
			}
			remaining = max(0, remaining-len(urgent))
		}
	}
	if s.feature != nil && src.Article.ItemTitle != "" && src.Article.Item == "" {
		if err := s.fetchCollapsed(ctx, limit, &remaining); err != nil {
			return s.result, err
		}
	} else {
		if err := s.fetchJobs(ctx, s.jobs(next.Details, false, limit), false, limit); err != nil {
			return s.result, err
		}
		if s.feature != nil {
			if err := s.fetchFeatures(ctx, &remaining); err != nil {
				return s.result, err
			}
		}
	}
	if len(s.result.Warnings) > 0 {
		next.ETag, next.Modified = "", ""
	}
	s.result.Site = next
	s.result.NotModified = resp.NotModified && !s.delivered && len(s.result.Announcements) == 0 && len(s.result.Warnings) == 0
	return s.result, nil
}

func (s *siteScan) page(u, body, fallback string) domain.PublicAnnouncement {
	src, now := s.src, s.env.now()
	opt := src.Article
	if opt.Item != "" {
		opt = domain.ArticleOptions{}
	}
	// Tour landing pages may embed a complete news archive above the
	// schedule. Its post dates, merch and resale windows are not shows.
	if src.ID == "official-radwimps" && strings.Contains(body, `<section id="schedule"`) {
		opt.BodyStart, opt.BodyEnd = `<section id="schedule"`, `<section id="ticket"`
	}
	text, hints, _ := article(withTicketLinks(body, u), opt)
	if src.ID == "official-radwimps" && strings.HasPrefix(text, "class=") {
		_, text, _ = strings.Cut(text, "\n")
	}
	raw := htmlTitle(body)
	title := pageTitle(raw, src.Artist)
	if src.ID == "official-yuika-sogo" {
		if first, _, ok := strings.Cut(text, "\n"); ok && strings.Contains(first, "ユイカ") {
			title = first
		}
	}
	if src.ID == "official-yuika-kyodo" {
		title = strings.TrimSuffix(title, "の公演詳細") // i18n:ignore Japanese source text
	}
	if title == "" {
		title = linkTitle(fallback)
	}
	if title == "" {
		title = strings.TrimSpace(raw)
	}
	// Break ties between undated detail pages by URL, not network order.
	// A linked tour feature is read after its parent list. Keep that
	// ordering so an older list cannot override the detailed schedule.
	when := s.env.BatchStarted
	if when.IsZero() || s.feature != nil && s.feature.MatchString(u) {
		when = now
	}
	if d, ok := urlDate(u); ok {
		when = d
	}
	if src.Artist != "" {
		hints = []string{src.Artist}
	}
	return domain.PublicAnnouncement{
		SourceID: src.ID, URL: u, Title: title, RawText: text, ArtistHints: hints,
		FetchedAt: now, PublishedAt: when, Schedule: src.Artist != "",
	}
}

// Link is an <a> of a page: its absolute address, its text, an optional
// normalized series key extracted from ItemTitle inside the link, and an
// optional YYYY-MM-DD date from a surrounding calendar cell.
type Link struct {
	URL    string
	Text   string
	Series string `json:"Series,omitempty"`
	Date   string `json:"Date,omitempty"`
}

var (
	anchorRe      = regexp.MustCompile(`(?is)<a\b[^>]*?\bhref\s*=\s*["']([^"'#]+)[^"']*["'][^>]*>(.*?)</a>`)
	calHeaderYMRe = regexp.MustCompile(`\b(20\d{2})\.(0[1-9]|1[0-2])\b`)
	calCellDateRe = regexp.MustCompile(`(?is)<div\b[^>]*class\s*=\s*["'][^"']*\bcell\b[^"']*["'][^>]*>.*?<span\b[^>]*class\s*=\s*["'][^"']*\bdate\b[^"']*["'][^>]*>\s*(\d{1,2})\s*</span>`)
)

// calendarCellDates maps each anchor byte offset inside page to a YYYY-MM-DD
// string when the page is a monthly calendar grid (e.g. "2026.12" heading
// plus "<div class="cell"><span class="date">2</span>...").
func calendarCellDates(page string) (year, month int, cells [][2]int, days []int) {
	hm := calHeaderYMRe.FindStringSubmatch(page)
	if hm == nil {
		return 0, 0, nil, nil
	}
	y, _ := strconv.Atoi(hm[1])
	mo, _ := strconv.Atoi(hm[2])
	matches := calCellDateRe.FindAllStringSubmatchIndex(page, -1)
	if len(matches) < 7 {
		return 0, 0, nil, nil
	}
	for _, idx := range matches {
		d, _ := strconv.Atoi(strings.TrimSpace(page[idx[2]:idx[3]]))
		if d >= 1 && d <= 31 {
			cells = append(cells, [2]int{idx[0], idx[1]})
			days = append(days, d)
		}
	}
	return y, mo, cells, days
}

// Preserve an explicit ticket action's target even when the only visible
// text is a button label. This records the public link without visiting it.
var ticketAction = regexp.MustCompile(`(?i)チケット(?:の|を)?(?:購入|申込|申し込|受付|予約)|(?:先行|抽選)受付はこちら|buy tickets`) // i18n:ignore Japanese ticket CTA regex

func withTicketLinks(body, base string) string {
	if !ticketAction.MatchString(body) {
		return body
	}
	return anchorRe.ReplaceAllStringFunc(body, func(anchor string) string {
		if !ticketAction.MatchString(anchor) {
			return anchor
		}
		links := Links(anchor, base)
		if len(links) != 1 || !ticketAction.MatchString(links[0].Text) || strings.Contains(links[0].Text, links[0].URL) {
			return anchor
		}
		return anchor + " " + html.EscapeString(links[0].URL) + " "
	})
}

// Links returns the links of a page in order, resolved against base.
func Links(page, base string) []Link {
	return linksWithTitle(page, base, "")
}

func linksWithTitle(page, base, titleMarker string) []Link {
	b, err := url.Parse(base)
	if err != nil {
		return nil
	}
	var calY, calM int
	var calCells [][2]int
	var calDays []int
	if titleMarker != "" {
		calY, calM, calCells, calDays = calendarCellDates(page)
	}
	cellCursor := 0
	var out []Link
	for _, idx := range anchorRe.FindAllStringSubmatchIndex(page, -1) {
		rawHref := page[idx[2]:idx[3]]
		rawInner := page[idx[4]:idx[5]]
		ref, err := url.Parse(strings.TrimSpace(html.UnescapeString(rawHref)))
		if err != nil {
			continue
		}
		u := b.ResolveReference(ref)
		if u.Scheme != "https" && u.Scheme != "http" {
			continue
		}
		text := strings.Join(strings.Fields(HTMLText(rawInner)), " ")
		var series, date string
		if titleMarker != "" {
			if rawTitle := itemField(rawInner, titleMarker); rawTitle != "" {
				series = seriesKey(rawTitle)
			}
			if _, _, _, ok := linkDate(text); !ok && len(calCells) > 0 {
				anchorStart := idx[0]
				for cellCursor+1 < len(calCells) && calCells[cellCursor+1][0] < anchorStart {
					cellCursor++
				}
				if calCells[cellCursor][0] < anchorStart && anchorStart-calCells[cellCursor][1] < 4000 {
					date = fmt.Sprintf("%04d-%02d-%02d", calY, calM, calDays[cellCursor])
				}
			}
		}
		out = append(out, Link{URL: u.String(), Text: text, Series: series, Date: date})
	}
	return out
}

var (
	urlDateRe   = regexp.MustCompile(`/(20\d\d)[/-](\d{1,2})[/-](\d{1,2})(?:[/?#]|$)`)
	pipeSepRe   = regexp.MustCompile(`\s*[|｜]\s*`)
	dashTailRe  = regexp.MustCompile(`\s+[\-–—]\s*(.+)$`)
	dashHeadRe  = regexp.MustCompile(`^(.+?)\s*[\-–—]\s+`)
	siteWordsRe = regexp.MustCompile(`(?i)^official\s*(?:web\s*)?(?:site|home ?page|fan ?club|hp)\b|^official$|\bofficial$|オフィシャル$|公式$|official\s*(?:web\s*)?(?:site|home ?page)|official\s*fan ?club(?:\s*「.*」)?$|オフィシャル(?:サイト|ファンクラブ)|公式(?:サイト|ホームページ)|web ?site|^(news|topics|live|schedule|tour|info)$|universal music|sony music`) // i18n:ignore Japanese nav link regex
)

func isSitePart(s, artist string) bool {
	s = strings.TrimSpace(s)
	return s == "" || siteWordsRe.MatchString(s) || strings.EqualFold(s, artist)
}

// urlDate reads the date in a post's address, as /2026/10/15/: the day it
// was posted, which dates its shows written without a year.
func urlDate(u string) (time.Time, bool) {
	m := urlDateRe.FindStringSubmatch(u)
	if m == nil {
		return time.Time{}, false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	if mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	return time.Date(y, time.Month(mo), d, 12, 0, 0, 0, domain.Tokyo), true
}

// pageTitle drops the site's name from a page title: "米津玄師 2026 TOUR /
// GHOST | 米津玄師 official site" is the tour's name. Subtitles containing
// " - " (e.g. `"Sing like a Stray Cat" - hiss -`) and year ranges such as
// "2027 - 2028" are kept intact unless the separated edge is the site/artist name.
func pageTitle(t, artist string) string {
	for _, p := range pipeSepRe.Split(t, -1) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		for {
			if m := dashTailRe.FindStringSubmatchIndex(p); m != nil && isSitePart(p[m[2]:m[3]], artist) {
				p = strings.TrimSpace(p[:m[0]])
				continue
			}
			if m := dashHeadRe.FindStringSubmatchIndex(p); m != nil && isSitePart(p[m[2]:m[3]], artist) {
				p = strings.TrimSpace(p[m[1]:])
				continue
			}
			break
		}
		if isSitePart(p, artist) {
			continue
		}
		return p
	}
	return "" // only the site's name: the link's text is better
}

var (
	linkDateHeadRe = regexp.MustCompile(`^\d{1,4}[./]\d{1,2}(?:[./]\d{1,2})?\s*(?:\([^)]*\))?\s+`)
	linkDateTailRe = regexp.MustCompile(`\s+\d{4}[./]\d{1,2}[./]\d{1,2}(?:\s+[A-Za-z/]+)?$`)
)

// linkTitle is a list link's text without the dates and the category
// around it: "10.14 『ユイカ』TOUR「Anemone」…スタート! 2026.10.14 LIVE/EVENT".
func linkTitle(t string) string {
	t = strings.TrimSpace(t)
	t = linkDateTailRe.ReplaceAllString(t, "")
	t = linkDateHeadRe.ReplaceAllString(t, "")
	return strings.TrimSpace(t)
}

// readInline reads a list page whose announcements are inline instead of
// linked: every Item marker begins one announcement, which carries its own
// title (ItemTitle) and date (ItemDate), and whose body is the chunk's
// BodyStart…BodyEnd. Such a site has no address per post, so the page stays
// the link a reader opens and each item gets an anchor of its own date and
// title — the identity several announcements on one page need.
func (s *siteScan) readInline(page, base string) {
	src, now := s.src, s.now
	chunks := strings.Split(page, src.Article.Item)
	if len(chunks) < 2 {
		s.result.Warnings = append(s.result.Warnings, locales.SiteNoItems())
		return
	}
	s.next.Health.Candidates = len(chunks) - 1
	missingTitle, missingBody := false, false
	max := src.Article.MaxPerSync
	if max <= 0 {
		max = 5
	}
	var out []domain.PublicAnnouncement
	seen := map[string]bool{}
	for _, chunk := range chunks[1:] {
		title := itemField(chunk, src.Article.ItemTitle)
		if title == "" {
			missingTitle = true
			continue
		}
		if !wanted(title, src.Article) {
			continue
		}
		if len(out) == max {
			break
		}
		text, hints, ok := article(withTicketLinks(chunk, base), src.Article)
		if !ok || strings.TrimSpace(text) == "" {
			missingBody = true
			continue
		}
		when := now
		if d, ok := itemDate(chunk, src.Article.ItemDate); ok {
			when = d
		}
		anchor := normalize.ID("i-", when.Format("2006-01-02"), title)
		if src.Layer == domain.LayerLive {
			// The row date identifies the show, not the publication.
			when = now
		}
		if seen[anchor] {
			continue
		}
		seen[anchor] = true
		if src.Artist != "" {
			hints = []string{src.Artist}
		}
		out = append(out, domain.PublicAnnouncement{
			SourceID: src.ID, URL: base, Anchor: anchor, Title: title, RawText: text,
			ArtistHints: hints, FetchedAt: now, PublishedAt: when, Schedule: src.Artist != "",
		})
	}
	s.result.Announcements = out
	s.next.Health.Selected = len(out)
	if missingTitle {
		s.result.Warnings = append(s.result.Warnings, locales.SiteMissingTitles())
	}
	if missingBody {
		s.result.Warnings = append(s.result.Warnings, locales.RssNoMarker(base))
	}
}

// itemField is the text an item writes right after marker, up to its closing
// tag: <p class="tit">…</p>.
func itemField(chunk, marker string) string {
	if marker == "" {
		return ""
	}
	i := strings.Index(chunk, marker)
	if i < 0 {
		return ""
	}
	s := chunk[i+len(marker):]
	if j := strings.IndexByte(s, '<'); j >= 0 {
		s = s[:j]
	}
	return strings.TrimSpace(html.UnescapeString(s))
}

var itemDateRe = regexp.MustCompile(`^(\d{4})\s*[年./-]\s*(\d{1,2})\s*[月./-]\s*(\d{1,2})`) // i18n:ignore Japanese date regex

// itemDate reads an item's own date, written as 2026.11.02 or 2026年11月2日.
func itemDate(chunk, marker string) (time.Time, bool) {
	m := itemDateRe.FindStringSubmatch(itemField(chunk, marker))
	if m == nil {
		return time.Time{}, false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	if mo < 1 || mo > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	return time.Date(y, time.Month(mo), d, 12, 0, 0, 0, domain.Tokyo), true
}
