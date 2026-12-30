package wallart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"livedoki/internal/brand"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

var (
	posterLive  = regexp.MustCompile(`(?i)tour|concert|festival|oneman|recital|武道館|live(?:[^a-z]|$)|ツアー|フェス|コンサート|ライブ|公演|大夜祭|ワンマン`)              // i18n:ignore Japanese concert markers
	posterKV    = regexp.MustCompile(`(?i)poster|key[-_]?visual|main[-_]?visual|(?:^|[/_.-])kv[0-9_.-]|tour[0-9_-]|flyer|ポスター|キービジュアル|メインビジュアル`) // i18n:ignore Japanese image labels
	posterMain  = regexp.MustCompile(`(?i)tour|concert|oneman|ツアー|ワンマン|コンサート|キービジュアル`)                                                           // i18n:ignore Japanese headline markers
	posterGuest = regexp.MustCompile(`(?i)festival|\bfest\b|\bfes\b|フェス|出演|フィルムコンサート`)                                                           // i18n:ignore Japanese festival and guest appearances

	posterPrivate = regexp.MustCompile(`(?i)(?:^|[./_?&=-])(?:fc|fan[_-]?site|members?|membership|fan[_-]?club|login|sign[_-]?in|mypage|register|ticketing|tickets|checkout|purchase|shop|store)(?:$|[./_?&=-])` +
		`|daigakuimo\.com|nightowls\.|clubgnu\.com|/yurinchi(?:/|\?)|/oneroomparty[._/]|/app_ticket|^ticket\.`)
	posterTicket = regexp.MustCompile(`(?i)(?:^|\.)(?:pia\.jp|eplus\.jp|l-tike\.com|tixplus\.jp|ticketboard\.jp|ticketmaster\.com(?:\.[a-z]{2})?|ticketjam\.jp|ticketplus\.jp|livepocket\.jp|ticketlink\.co\.kr)$`)
	posterNoise  = regexp.MustCompile(`(?i)blu-?ray|dvd|video|movie|youtube|ytimg|/music/|timetable|line[-_]?up|discography|livestream|gallery|goods|merch|sponsor|fan[ _-]?club|pop[ _-]?up` +
		`|FC会員|会員限定|放送|グッズ|物販|特典|映像|上映|配信|通販|座席|チケット販売|リリース|写真集|タイムテーブル|ラインナップ`) // i18n:ignore Japanese exclusions
	posterDecor = regexp.MustCompile(`(?i)logo|banner|bnr|og[_-]?(?:img|image)|ogp|webclip|favicon|/list_img/|/cms_upload/artist/|ph_pick|ph_goods|icon|avatar|artist[_-]?(?:ph|image)|profile|/common/|placeholder|dummy|spinner|sprite|button` +
		`|(?:^|[/_.-])(?:bg|btn|ico|ttl|title|sns|nav|guest|vip|seat|map|notice|header|footer|menu|ticket|store|shop|fc|thumb|jacket|coverart|release|album|single|app)[/_.-]` +
		`|seatmap|facebook|instagram|twitter|tiktok|バナー`) // i18n:ignore Japanese banner label

	posterFile   = regexp.MustCompile(`(?i)\.(?:jpe?g|png|webp)$`)
	posterDetail = regexp.MustCompile(`(?i)/(?:live|schedule|news|tour|contents|pages|feature|special|concert|event)/[^/]+|/20[0-9]{2}/[0-9]{2}/|tour|festival|sai[0-9]{4}|/search/detail/`)
	posterList   = regexp.MustCompile(`(?i)/(?:live|tour|concert|schedule|schedule/list)/?$`)
)

func posterURL(base *url.URL, ref string) *url.URL {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "#") {
		return nil
	}
	u, err := url.Parse(ref)
	if err != nil {
		return nil
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	u.Fragment = ""
	if !publicLink(u.String()) || posterTicket.MatchString(strings.TrimSuffix(u.Hostname(), ".")) ||
		posterPrivate.MatchString(u.Hostname()+u.Path+"?"+u.RawQuery) {
		return nil
	}
	// This artist's publicly listed concert announcements live under
	// /ticket/detail/. Never follow a purchase or ticket-service link.
	if strings.Contains(strings.ToLower(u.Path)+"/", "/ticket/") && !(u.Hostname() == "www.hoshinogen.com" && u.Path == "/ticket/detail/") {
		return nil
	}
	return u
}

// PosterCandidates reads public concert listings, then at most one level of
// same-site detail pages. Artwork remains linked to the page containing it.
// The caller downloads selected images with the same shared, polite getter.
func PosterCandidates(ctx context.Context, get sources.Getter, ar domain.Artist, pages []string) ([]Candidate, error) {
	const pageLimit = 5
	var queue []*url.URL
	queued := map[string]bool{}
	addPage := func(u *url.URL) {
		if u == nil || len(queue) >= pageLimit || posterFile.MatchString(u.Path) || posterNoise.MatchString(u.Path) {
			return
		}
		key := *u
		q := key.Query()
		q.Del("_normalbrowse_")
		q.Del("lang")
		key.RawQuery = q.Encode()
		if queued[key.String()] {
			return
		}
		queued[key.String()] = true
		queue = append(queue, u)
	}
	// Leave room for a listing or an event linked from the official site.
	for _, page := range pages {
		addPage(posterURL(nil, page))
		if len(queue) >= 3 {
			break
		}
	}
	addPage(posterURL(nil, ar.OfficialURL))
	seeds := len(queue)
	var follow []posterDetailLink

	var out []Candidate
	var failures []error
	seen := map[string]bool{}
	for i := 0; i < pageLimit; i++ {
		if i == seeds {
			slices.SortStableFunc(follow, func(a, b posterDetailLink) int { return a.rank - b.rank })
			for _, link := range follow {
				addPage(link.url)
			}
		}
		if i >= len(queue) {
			break
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		page := queue[i]
		resp, err := get.Get(ctx, page.String())
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", page, err))
			continue
		}
		if resp == nil || resp.NotModified {
			continue
		}
		if resp.URL != "" {
			page = posterURL(nil, resp.URL)
			if page == nil {
				continue
			}
		}
		body := resp.Text
		if body == "" {
			body = string(resp.Body)
		}
		var images []Candidate
		var links []posterDetailLink
		if sources.IsSonyFeed(domain.SourceConfig{Kind: domain.SourceAPI, URL: page.String()}) {
			images, err = sonyPosters(page, body, ar)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", page, err))
				continue
			}
		} else {
			images, links = posterPage(page, body)
		}
		for _, c := range images {
			key, _, _ := strings.Cut(c.URL, "?")
			if strings.HasSuffix(key, "/image.php") {
				key = c.URL
			} else if len(path.Base(key)) >= 20 {
				// Some CMSes publish one poster under duplicate numeric directories.
				key = path.Base(key)
			}
			if seen[key] || c.URL == ar.AvatarURL {
				continue
			}
			seen[key] = true
			out = append(out, c)
			if len(out) >= MaxPosters+2 {
				return out, nil
			}
		}
		if len(out) >= MaxPosters {
			break
		}
		if i < seeds {
			follow = append(follow, links...)
		}
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if len(out) == 0 {
		return nil, errors.Join(failures...)
	}
	return out, nil
}

func posterAttr(n *html.Node, names ...string) string {
	for _, key := range names {
		for _, a := range n.Attr {
			if a.Key == key && a.Val != "" {
				return strings.TrimSpace(a.Val)
			}
		}
	}
	return ""
}

func posterLabel(n *html.Node) string {
	var parts []string
	for d := range n.Descendants() {
		switch {
		case d.Type == html.TextNode && d.Parent.Data != "script" && d.Parent.Data != "style":
			parts = append(parts, d.Data)
		case d.Type == html.ElementNode && d.Data == "img":
			parts = append(parts, posterAttr(d, "alt"))
		}
	}
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
}

type posterDetailLink struct {
	url  *url.URL
	rank int
}

// The only extra requests are listings and concert detail links on the
// original host. Avoid pagination, translated copies and ticket actions.
func posterLink(page *url.URL, n *html.Node, home bool) *posterDetailLink {
	u := posterURL(page, posterAttr(n, "href"))
	if u == nil || u.Hostname() != page.Hostname() ||
		strings.TrimRight(u.Path, "/") == strings.TrimRight(page.Path, "/") ||
		strings.Contains(u.Path, "/yearly/") || strings.Contains(u.Path, "/news/list/") {
		return nil
	}
	if home && posterList.MatchString(u.Path) {
		return &posterDetailLink{u, 1}
	}
	if !posterDetail.MatchString(u.Path) {
		return nil
	}
	label := posterLabel(n)
	if posterNoise.MatchString(u.Path+" "+label) || (!posterLive.MatchString(label) && !posterKV.MatchString(u.Path)) {
		return nil
	}
	rank := 2
	if posterMain.MatchString(label) {
		rank = 1
		if posterKV.MatchString(label) || strings.Contains(label, "開催決定") { // i18n:ignore Japanese announcement marker
			rank = 0
		}
	}
	return &posterDetailLink{u, rank}
}

func posterPortrait(n *html.Node) bool {
	// Studio exports large artwork as a lazy image with dimensions in
	// the file name, e.g. s-2000x2829_...jpg, beside square artist photos.
	ref := posterAttr(n, "data-sd-img-src")
	if ref == "" {
		return false
	}
	pair, _, _ := strings.Cut(strings.TrimPrefix(path.Base(ref), "s-"), "_")
	w, h, _ := strings.Cut(pair, "x")
	width, _ := strconv.Atoi(w)
	height, _ := strconv.Atoi(h)
	return width >= 320 && height > width
}

func posterPage(page *url.URL, body string) ([]Candidate, []posterDetailLink) {
	root, err := html.Parse(strings.NewReader(body))
	if err != nil {
		return nil, nil
	}
	var title string
	var visualAnnouncement bool
	var images, secondary []Candidate
	// Repeated artwork in multiple tour stops is normal. Different anonymous
	// images in an article are often seat maps or ticket tables.
	inline := make(map[string]Candidate)
	var links []posterDetailLink
	home := page.Path == "" || page.Path == "/"
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		var ref string
		switch n.Data {
		case "title":
			if n.Parent.Data == "head" {
				title, _, _ = strings.Cut(posterLabel(n), "OFFICIAL SITE")
				title = strings.TrimSpace(title)
			}
			continue
		case "a":
			if len(links) < 24 {
				if link := posterLink(page, n, home); link != nil {
					links = append(links, *link)
				}
			}
			continue
		case "h1", "h2", "h3":
			if heading := posterLabel(n); posterKV.MatchString(heading) && posterLive.MatchString(heading) {
				title = heading
				visualAnnouncement = true
			}
			continue
		case "video":
			ref = posterAttr(n, "poster")
			if !posterKV.MatchString(ref) {
				continue
			}
		case "img":
			ref = posterAttr(n, "data-sd-img-src", "data-src", "data-original", "src")
		case "div", "figure":
			ref = posterAttr(n, "data-src")
		case "meta":
			prop := posterAttr(n, "property", "name")
			if home || (prop != "og:image" && prop != "twitter:image") {
				continue
			}
			ref = posterAttr(n, "content")
		default:
			continue
		}
		u := posterURL(page, ref)
		if u == nil {
			continue
		}
		if n.Data == "meta" && page.Hostname() == "www.hoshinogen.com" && u.Hostname() == page.Hostname() &&
			u.Path == "/image.php" && u.Query().Get("tiid") != "" && posterLive.MatchString(title) {
			images = append(images, Candidate{URL: u.String(), Title: title, Page: page.String()})
			continue
		}
		if !posterFile.MatchString(u.Path) || brand.IsGenericShareImage(u.String()) {
			continue
		}
		alt := posterAttr(n, "alt", "title")
		desc := u.Hostname() + u.Path + " " + alt + " " + posterAttr(n, "class")
		if posterNoise.MatchString(desc) || posterDecor.MatchString(desc) {
			continue
		}
		var anchor string
		for a := n.Parent; a != nil; a = a.Parent {
			if a.Data == "a" {
				anchor = posterAttr(a, "href") + " " + posterLabel(a)
				break
			}
		}
		if posterNoise.MatchString(anchor) || (!home && posterNoise.MatchString(title)) {
			continue
		}
		c := Candidate{URL: u.String(), Page: page.String(), Title: title}
		if posterLive.MatchString(alt) {
			c.Title = alt
		}
		switch {
		case posterLive.MatchString(path.Base(u.Path) + " " + alt + " " + anchor):
			images = append(images, c)
		case !home && posterLive.MatchString(title+" "+page.Path):
			if posterKV.MatchString(desc) || visualAnnouncement || strings.Contains(u.Path, "/share/") || posterPortrait(n) {
				images = append(images, c)
			} else if strings.Contains(u.Path, "/contents/information/") {
				inline[u.Path] = c
			} else if n.Data == "meta" && posterDetail.MatchString(page.Path) {
				secondary = append(secondary, c)
			}
		}
	}
	if len(images) == 0 && len(inline) == 1 {
		for _, c := range inline {
			images = append(images, c)
		}
	}
	if len(images) == 0 {
		images = secondary
	}
	return images, links
}

// Sony's public LIVE feed carries an image per tour, or includes the
// artwork in the HTML notes. Use only the artist's own events first.
func sonyPosters(base *url.URL, body string, ar domain.Artist) ([]Candidate, error) {
	start, end := strings.IndexByte(body, '{'), strings.LastIndexByte(body, '}')
	if start < 0 || end < start {
		return nil, errors.New("Sony Music LIVE: invalid JSON")
	}
	var data struct {
		Items []struct {
			TourName, TourImage, TourInfo, Link string
		}
	}
	if err := json.Unmarshal([]byte(body[start:end+1]), &data); err != nil {
		return nil, err
	}
	var named, tours, own, support []Candidate
	seen := map[string]bool{}
	for _, item := range data.Items {
		page := posterURL(base, item.Link)
		title := strings.TrimSpace(strings.TrimPrefix(item.TourName, "[終了]")) // i18n:ignore Sony Music status prefix in source data
		if page == nil || title == "" || posterNoise.MatchString(title) {
			continue
		}
		ref := item.TourImage
		if ref == "" && strings.Contains(item.TourInfo, "<img") {
			root, err := html.Parse(strings.NewReader(item.TourInfo))
			if err != nil {
				continue
			}
			for n := range root.Descendants() {
				if n.Type == html.ElementNode && n.Data == "img" && !posterDecor.MatchString(posterAttr(n, "alt")) {
					ref = posterAttr(n, "src")
					break
				}
			}
		}
		u := posterURL(base, ref)
		if u == nil || !posterFile.MatchString(u.Path) || posterDecor.MatchString(path.Base(u.Path)) ||
			posterNoise.MatchString(u.Path) || !(strings.Contains(u.Path, "/live_image/") || strings.Contains(u.Path, "/images/")) {
			continue
		}
		// A single tour can be repeated for every city in the feed with
		// different file IDs. Prefer a mix of tours over city variants.
		key := strings.ToLower(title)
		if strings.HasPrefix(key, "【") {
			if _, tail, ok := strings.Cut(key, "】"); ok && tail != "" {
				key, _, _ = strings.Cut(tail, " in ")
			}
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		c := Candidate{URL: u.String(), Title: title, Page: page.String()}
		artistName := ar.Name != "" && strings.Contains(strings.ToLower(title), strings.ToLower(ar.Name))
		for _, alias := range ar.Aliases {
			if alias != "" && strings.Contains(strings.ToLower(title), strings.ToLower(alias)) {
				artistName = true
				break
			}
		}
		if posterGuest.MatchString(title) {
			support = append(support, c)
		} else if artistName && posterLive.MatchString(title) {
			named = append(named, c)
		} else if posterMain.MatchString(title) {
			tours = append(tours, c)
		} else if artistName {
			own = append(own, c)
		} else {
			support = append(support, c)
		}
	}
	// When the artist has its own poster, skip generic festival lineup
	// and timetable images that some feeds use as the event image.
	if len(named)+len(tours)+len(own) > 0 {
		return slices.Concat(named, tours, own), nil
	}
	return support, nil
}
