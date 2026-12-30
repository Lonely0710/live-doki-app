package bulletin

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

// Public event indexes carry links to announcements on X, Instagram and
// Facebook even when the platforms themselves require a login. Never visit
// arbitrary links from a contributor. The index is not a source of clocks.
const publicIndex = "https://www.eventernote.com"

// Use public artist/venue directories, not event IDs, personal feeds or
// search-result pages. The schedule determines which detail URLs to open.
var directories = map[string]string{
	"official-yoasobi":    "/actors/YOASOBI/56723/events",
	"official-milet":      "/places/5397/events",
	"official-ryokushaka": "/places/7668/events",
	"official-yonezu":     "/places/9888/events",
}

var (
	listingRE = regexp.MustCompile(`(?is)<div class="date">\s*<p[^>]*>(\d{4}-\d\d-\d\d)[^<]*.{0,900}?<h4><a href="(/events/\d+)">([^<]+)</a></h4>.{0,300}?<a href="/places/\d+">([^<]+)</a>`)
	relatedRE = regexp.MustCompile(`(?is)>関連リンク</td>\s*<td>(.*?)</td>`) // i18n:ignore Japanese field
	actorRE   = regexp.MustCompile(`<a href="/actors/[^"]+">([^<]+)</a>`)
	postRE    = regexp.MustCompile(`(?i)^/(\w{1,15})/status/([0-9]{10,22})/?$`)
	shareRE   = regexp.MustCompile(`^/share/p/[a-zA-Z0-9_-]{6,30}/?$`)
	igRE      = regexp.MustCompile(`^/([\w.]+)/(p|reel)/[A-Za-z0-9_-]+/?$`)
)

type references struct {
	page, text string
	links      []string
}

func (v *references) add(raw string) {
	if raw != "" && !slices.Contains(v.links, raw) {
		v.links = append(v.links, raw)
	}
}

func (v references) trace() string {
	links := slices.Clone(v.links)
	slices.Sort(links)
	return strings.Join(append([]string{v.page}, links...), "\n")
}

// Restrict status links to exact official handles. An opaque Facebook
// share URL is a lead only, never treated as proof of its author's identity.
func socialLink(raw, handle, ig string, allowShare bool) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawPath != "" {
		return ""
	}
	switch strings.ToLower(u.Host) {
	case "x.com", "twitter.com", "www.x.com", "www.twitter.com":
		if m := postRE.FindStringSubmatch(u.Path); m != nil && strings.EqualFold(m[1], handle) {
			return "https://x.com/" + handle + "/status/" + m[2]
		}
	case "www.instagram.com", "instagram.com":
		if m := igRE.FindStringSubmatch(u.Path); m != nil && strings.EqualFold(m[1], ig) {
			return "https://www.instagram.com" + strings.TrimSuffix(u.Path, "/")
		}
	case "www.facebook.com":
		if allowShare && shareRE.MatchString(u.Path) {
			return "https://www.facebook.com" + strings.TrimSuffix(u.Path, "/") + "/"
		}
	}
	return ""
}

func eventLabel(s string) string {
	s, _, _ = strings.Cut(normalize.Text(s), "(")
	return normalize.Key(s)
}

// Search once per tour through the scheduler's shared request cache.
// Require the exact day, billing, building and artist on the detail page.
// Do not promote the index's generic OPEN/START columns or predicted times.
func (r reader) references(t task, query, venue string) (references, error) {
	var v references
	path := directories[t.a.SourceID]
	if path == "" || strings.TrimSpace(query) == "" {
		return v, errNoMatch
	}
	index := publicIndex + path
	p, err := r.page(index)
	if err != nil {
		return v, err
	}
	date := t.e.Date.String()
	for _, m := range listingRE.FindAllStringSubmatch(p.Text, -1) {
		if m[1] != date || !strings.HasPrefix(normalize.Key(m[3]), normalize.Key(query)) || eventLabel(m[4]) != normalize.Key(venue) {
			continue
		}
		if v.page != "" && v.page != publicIndex+m[2] {
			return references{}, errNoMatch
		}
		v.page = publicIndex + m[2]
	}
	if v.page == "" {
		return v, fmt.Errorf("%s %w", index, errNoMatch)
	}
	detail, err := r.page(v.page)
	if err != nil {
		return references{}, err
	}
	s := flat(detail.Text)
	if !strings.Contains(s, "開催日時 "+date+" ") || !strings.Contains(normalize.Key(s), normalize.Key(query)) || // i18n:ignore Japanese field
		!strings.Contains(normalize.Key(s), normalize.Key("開催場所"+venue)) || // i18n:ignore Japanese field
		!slices.ContainsFunc(actorRE.FindAllStringSubmatch(detail.Text, -1), func(m []string) bool { return eventLabel(m[1]) == normalize.Key(t.artist) }) {
		return references{}, errNoMatch
	}
	v.text = s
	section := relatedRE.FindStringSubmatch(detail.Text)
	if section == nil {
		return v, nil
	}
	for _, m := range anchorRE.FindAllStringSubmatch(section[1], -1) {
		for _, account := range r.artist.XAccounts {
			v.add(socialLink(m[1], account, "", false))
		}
		if strings.Contains(t.a.RawText, "https://japanjam.jp/") {
			v.add(socialLink(m[1], "rockinon_fes", "jfes_official", false))
		}
		v.add(socialLink(m[1], "", "", strings.Contains(t.a.RawText, "https://www.facebook.com/bigart.tw/")))
		for _, base := range []string{"https://www.yoasobi-music.jp/live/", "https://www.yoasobi-music.jp/special/", "https://www.theo2.co.uk/events/detail/"} {
			if u, ok := trusted(base, m[1]); ok && strings.HasPrefix(m[1], base) {
				v.add(u)
			}
		}
	}
	return v, nil
}

func followUp(t task) bool {
	switch t.a.SourceID {
	case "official-yoasobi":
		return t.e.Prefecture != "" && strings.Contains(t.a.Title, "YOASOBI") && strings.Contains(t.a.Title, "TOUR")
	case "official-yonezu":
		return t.e.Venue == "Mexico City SPORTS PALACE" || t.e.Venue == "London THE O2 ARENA"
	case "official-milet":
		return t.e.Venue == "台北 Taipei Arena" && strings.Contains(t.a.RawText, "https://www.facebook.com/bigart.tw/") // i18n:ignore venue
	case "official-ryokushaka":
		return strings.Contains(t.a.Title, "JAPAN JAM") && strings.Contains(t.a.RawText, "https://japanjam.jp/")
	}
	return false
}

func (r reader) followUp(t task) (Result, error) {
	c := domain.ScheduleCheck{Date: t.e.Date, Venue: t.e.Venue, FetchedAt: r.now}
	var err error
	var res Result
	switch t.a.SourceID {
	case "official-yoasobi":
		err = r.japanTour(t, &c, &res)
	case "official-yonezu":
		if t.e.Venue == "Mexico City SPORTS PALACE" {
			err = r.mexico(t, &c)
		} else {
			err = r.london(t, &c, &res)
		}
	case "official-milet":
		err = r.taipei(t, &c)
	case "official-ryokushaka":
		err = r.jam(t, &c, &res)
	}
	if err != nil || c.URL == "" || c.Text == "" {
		if err == nil {
			err = errNoMatch
		}
		return res, fmt.Errorf("%s %s %s %w", t.artist, t.e.Date, t.e.Venue, err)
	}
	c.DateOnly = c.Start == nil
	res.Checks = []Check{{t.a, c}}
	return res, nil
}
