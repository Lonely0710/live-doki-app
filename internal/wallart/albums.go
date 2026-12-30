package wallart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/sources"
)

// Match the artist as well as the configured site. Label directories are
// shared, and a name search alone can return another artist's releases.
type discography struct {
	artist string
	folder string
	pages  []string
}

var discographies = map[string]discography{
	"higedan.com": {"Official髭男dism", "", []string{"https://higedan.com/discography/"}}, // i18n:ignore artist name
	"mrsgreenapple.com": {"Mrs. GREEN APPLE", "", []string{
		"https://mrsgreenapple.com/discography/kind/3/",
		"https://mrsgreenapple.com/discography/kind/3/?page=2",
		"https://mrsgreenapple.com/discography/kind/3/?page=3",
	}},
	"radwimps.jp":     {"RADWIMPS", "", []string{"https://radwimps.jp/music/album/"}},
	"backnumber.info": {"back number", "", []string{"https://backnumber.info/discography/kind/1/"}},
	"ryokushaka.com":  {"緑黄色社会", "ryokusyaka", nil}, // i18n:ignore artist name
	// Official release links from the artist's Sony announcements. Their
	// Sony discography has no entries. Read only the public artwork metadata.
	"yoasobi-music.jp": {"YOASOBI", "", []string{
		"https://yoasobi.lnk.to/0626_THEBOOKfor_PKG",
		"https://orcd.co/yoasobi_yorunikakeru", "https://orcd.co/gunjo", "https://orcd.co/yuusha_0929",
		"https://orcd.co/yoasobi-players", "https://orcd.co/haruka",
	}},
	"fujiikaze.com":  {"藤井風", "", []string{"https://fujiikaze.com/music/"}},            // i18n:ignore artist name
	"hoshinogen.com": {"星野源", "", []string{"https://www.hoshinogen.com/works/?cat=6"}}, // i18n:ignore artist name
	"vaundy.jp":      {"Vaundy", "", []string{"https://vaundy.jp/discography/"}},
	// Use Ado's public label catalogue exclusively.
	"ado-dokidokihimitsukichi-daigakuimo.com": {"Ado", "", []string{
		"https://www.universal-music.co.jp/ado/discography/cat/album/",
		"https://www.universal-music.co.jp/ado/discography/cat/album/page/2/",
	}},
	"yuuriweb.com": {"優里", "yuri", nil}, // i18n:ignore artist name
	"aimer-web.jp": {"Aimer", "aimer", nil},
	"zutomayo.net": {"ZUTOMAYO", "", []string{"https://zutomayo.net/release/"}},
	// Full albums and EPs are interleaved with singles in this archive.
	"yorushika.com": {"ヨルシカ", "", []string{
		"https://yorushika.com/discography/kind/1/",
		"https://yorushika.com/discography/kind/1/?page=5",
		"https://yorushika.com/discography/kind/1/?page=6",
	}},
	"atarayo-jp.com": {"あたらよ", "", []string{
		"https://atarayo-jp.com/discography/album", "https://atarayo-jp.com/discography/mini-album",
	}},
	"sonymusic.co.jp":    {"なとり", "natori", nil},
	"yuika-official.jp":  {"『ユイカ』", "", []string{"https://yuika-official.jp/mob/news/diarKiji.php?site=YI&cd=YI_DISCOGRAPHY"}},
	"milet.jp":           {"milet", "milet_music", nil},
	"kinggnu.jp":         {"King Gnu", "", []string{"https://kinggnu.jp/music/"}},
	"373official.com":    {"美波", "", []string{"https://www.373official.com/pages/937734/discography"}},     // i18n:ignore artist name
	"reissuerecords.net": {"米津玄師", "", []string{"https://reissuerecords.net/discography_category/album/"}}, // i18n:ignore artist name
}

type release struct {
	Candidate
	priority int
}

func catalogHost(ar domain.Artist) string {
	u, err := url.Parse(ar.OfficialURL)
	if err != nil || !publicLink(ar.OfficialURL) {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	cat, ok := discographies[host]
	if !ok || (host == "sonymusic.co.jp" && !strings.HasPrefix(u.Path+"/", "/artist/"+cat.folder+"/")) {
		return ""
	}
	matches := func(s string) bool { return normalize.Key(s) == normalize.Key(cat.artist) }
	if !matches(ar.Name) && !slices.ContainsFunc(ar.Aliases, matches) {
		return ""
	}
	return host
}

// AlbumCandidates returns distinct releases in preference order with a few
// alternatives in case a cover is unavailable or too large to decode.
func AlbumCandidates(ctx context.Context, get sources.Getter, ar domain.Artist) ([]Candidate, error) {
	host := catalogHost(ar)
	cat, ok := discographies[host]
	if !ok {
		return nil, nil
	}
	if cat.folder != "" {
		cat.pages = []string{"https://www.sonymusic.co.jp/json/v2/artist/" + cat.folder + "/discography/start/0/count/100"}
	}
	var all []release
	var failures []error
	for _, page := range cat.pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		r, err := get.Get(ctx, page)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", page, err))
			continue
		}
		if r == nil {
			continue
		}
		body := r.Text
		if body == "" {
			body = string(r.Body)
		}
		var found []release
		if cat.folder != "" {
			found, err = sonyReleases(body, cat)
		} else {
			found, err = siteReleases(body, host, page)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", page, err))
			continue
		}
		all = append(all, found...)
	}
	slices.SortStableFunc(all, func(a, b release) int { return a.priority - b.priority })
	seen := map[string]bool{}
	var out []Candidate
	for _, r := range all {
		key := normalize.Key(r.Title)
		if seen[r.URL] || (key != "" && seen[key]) || !publicLink(r.URL) || r.URL == ar.AvatarURL {
			continue
		}
		seen[r.URL], seen[key] = true, true
		out = append(out, r.Candidate)
		if len(out) >= MaxAlbums+4 {
			break
		}
	}
	if len(out) == 0 {
		return nil, errors.Join(failures...)
	}
	return out, ctx.Err()
}

var (
	artBackground = regexp.MustCompile(`(?i)background-image:\s*url\(\s*["']?([^\s'")]+)`)
	artEdition    = regexp.MustCompile(`(?i)[\[【（(](?:初回|通常|限定|期間|完全|CD|MAGICAL|Picture|アナログ).*\z`) // i18n:ignore Japanese editions
	artQuoted     = regexp.MustCompile(`[「『]([^」』]+)[」』]`)
	artPrefix     = regexp.MustCompile(`(?i)^(?:<span>[^<]*</span>|(?:\d+(?:st|nd|rd|th)|DIGITAL|CD|LIVE)\s*(?:(?:MINI|FULL) )?(?:ALBUM|SINGLE(?: / EP)?))\s*`)
	artMini       = regexp.MustCompile(`(?i)mini album|ミニアルバム|\bep\b`)
	artNonRecord  = regexp.MustCompile(`(?i)blu-?ray|dvd|movie|書簡型小説|映像|FC会員|COMPLETE BOX|VINYL|ALBUM (?:LP|CT)`) // i18n:ignore Japanese product categories
)

func albumRelease(c Candidate, kind string) (release, bool) {
	t := strings.TrimSpace(c.Title)
	if artNonRecord.MatchString(kind + " " + artEdition.ReplaceAllString(t, "")) {
		return release{}, false
	}
	priority := 4
	label := strings.ToLower(kind + " " + t)
	switch {
	case artMini.MatchString(label):
		priority = 2
	case strings.Contains(label, "album"), strings.Contains(label, "アルバム"):
		priority = 0
	}
	if artEdition.MatchString(t) && !strings.Contains(t, "通常盤") { // i18n:ignore standard edition
		priority++
	}
	if m := artQuoted.FindStringSubmatch(t); m != nil {
		t = m[1]
	} else {
		t = artPrefix.ReplaceAllString(artEdition.ReplaceAllString(t, ""), "")
	}
	c.Title = strings.TrimSpace(t)
	return release{c, priority}, true
}

func sonyReleases(body string, cat discography) ([]release, error) {
	var data struct {
		Items []struct {
			ArtistFolder, ArtistName, Title, Type string
			Number                                string `json:"representative_goods_number"`
			Cover                                 string `json:"image_original"`
		}
	}
	// Sony's feed is JSONP. Never evaluate the callback.
	if i, j := strings.IndexByte(body, '{'), strings.LastIndexByte(body, '}'); i >= 0 && j > i {
		body = body[i : j+1]
	}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return nil, err
	}
	var out []release
	for _, item := range data.Items {
		if item.ArtistFolder != cat.folder || normalize.Key(item.ArtistName) != normalize.Key(cat.artist) || item.Number == "" || item.Title == "" {
			continue
		}
		switch item.Type {
		case "アルバム", "ミニアルバム", "シングル", "配信限定": // i18n:ignore Sony format values
		default:
			continue
		}
		img := strings.Replace(item.Cover, "http://", "https://", 1)
		if !strings.HasPrefix(img, "https://www.sonymusic.co.jp/adm_image/") || !strings.Contains(img, "/jacket_image/") {
			continue
		}
		link := "https://www.sonymusic.co.jp/artist/" + cat.folder + "/discography/" + url.PathEscape(item.Number)
		if r, ok := albumRelease(Candidate{URL: img, Title: item.Title, Page: link}, item.Type); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func albumParent(n *html.Node, tag, class string) *html.Node {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == tag && (class == "" || slices.Contains(strings.Fields(albumAttr(p, "class")), class)) {
			return p
		}
	}
	return nil
}

func albumAttr(n *html.Node, key string) string {
	if n != nil {
		for _, a := range n.Attr {
			if a.Key == key {
				return strings.TrimSpace(a.Val)
			}
		}
	}
	return ""
}

func albumPart(n *html.Node, tag, class string) *html.Node {
	if n != nil {
		for d := range n.Descendants() {
			if d.Data == tag && (class == "" || slices.Contains(strings.Fields(albumAttr(d, "class")), class)) {
				return d
			}
		}
	}
	return nil
}

func albumLabel(n *html.Node, tag, class string) string {
	d := albumPart(n, tag, class)
	if d == nil {
		return ""
	}
	var parts []string
	for t := range d.ChildNodes() {
		if t.Type == html.TextNode {
			parts = append(parts, t.Data)
		}
	}
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
}

func siteReleases(body, host, page string) ([]release, error) {
	doc, err := html.ParseWithOptions(strings.NewReader(body), html.ParseOptionEnableScripting(false))
	if err != nil {
		return nil, err
	}
	base, _ := url.Parse(page)
	var out []release
	if host == "yoasobi-music.jp" {
		return yoasobiRelease(doc, page), nil
	}
	for n := range doc.Descendants() {
		if n.Data != "img" {
			continue
		}
		src, title, kind := albumAttr(n, "src"), albumAttr(n, "alt"), ""
		a := albumParent(n, "a", "")
		href := albumAttr(a, "href")
		switch host {
		case "higedan.com", "mrsgreenapple.com", "backnumber.info", "yorushika.com", "vaundy.jp":
			if m := artBackground.FindStringSubmatch(albumAttr(n, "style")); m != nil {
				src = m[1]
			}
			if !strings.HasPrefix(src, "https://s3-aop.plusmember.jp/prod/public/") || !strings.Contains(src, "/contents/discography/") {
				continue
			}
			kind = albumAttr(albumParent(n, "li", ""), "class")
			if host == "mrsgreenapple.com" || host == "backnumber.info" {
				kind = "album"
			}
		case "radwimps.jp":
			if !strings.Contains(src, "/wp-content/uploads/") || !strings.Contains(href, "/music/") {
				continue
			}
			title, kind = albumLabel(a, "p", "title"), "album"
		case "fujiikaze.com":
			if !strings.Contains(src, "/wp-content/uploads/") || !strings.Contains(href, "/music/") {
				continue
			}
			title, kind = albumLabel(a, "span", "fk-music-archive__text"), albumLabel(a, "span", "--category")
		case "hoshinogen.com":
			if !strings.Contains(src, "image.php?wiid=") {
				continue
			}
			kind = "album"
		case "ado-dokidokihimitsukichi-daigakuimo.com":
			if !strings.Contains(href, "/ado/products/") || !strings.HasPrefix(src, "https://content-jp.umgi.net/products/") {
				continue
			}
			product := albumParent(n, "div", "article--product")
			title, kind = albumLabel(albumPart(product, "p", "prod-name"), "a", ""), "album"
		case "zutomayo.net":
			if !strings.HasPrefix(href, "/release/") || (!strings.Contains(src, "/share/release/") && !strings.Contains(src, "/upload/DISCOGRAPHY/")) {
				continue
			}
			title = albumLabel(albumParent(n, "div", "ztmy-disco-inner"), "h3", "ztmy-disco-ttl")
		case "atarayo-jp.com":
			if !strings.HasPrefix(href, "/musics/") {
				continue
			}
			kind = "album"
		case "yuika-official.jp":
			if !strings.Contains(src, "/YI_DISCOGRAPHY_") {
				continue
			}
		case "kinggnu.jp":
			if !strings.HasPrefix(src, "img/") || href == "" || strings.Contains(strings.ToLower(title), "tour") {
				continue
			}
			if strings.Contains(href, "album") {
				kind = "album"
			}
		case "373official.com":
			if !strings.HasPrefix(src, "https://assets.studio-site.com/") || !strings.Contains(href, "/discography/") {
				continue
			}
		case "reissuerecords.net":
			if !strings.Contains(src, "/wp-content/uploads/") || !strings.Contains(href, "/discography/") {
				continue
			}
			title, kind = albumLabel(albumParent(n, "article", ""), "h1", ""), "album"
		default:
			continue
		}
		if src == "" || (title == "" && host != "yuika-official.jp") {
			continue
		}
		img, err := base.Parse(src)
		if err != nil || !publicLink(img.String()) || !albumImageHost(img.Hostname(), base.Hostname()) {
			continue
		}
		if r, ok := albumRelease(Candidate{URL: img.String(), Title: title, Page: page}, kind); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// The label sites use their own domains, plus a small set of public
// image CDNs. Ignore unrelated embedded images and third-party links.
func albumImageHost(host, site string) bool {
	switch host {
	case site, "s3-aop.plusmember.jp", "content-jp.umgi.net", "assets.studio-site.com",
		"src-radwimps.s3.ap-northeast-1.amazonaws.com", "etbr-cms-site.s3.ap-northeast-1.amazonaws.com",
		"s3-reissue.s3.ap-northeast-1.amazonaws.com":
		return true
	}
	return false
}

// The Open Graph images on these pages can be landscape banners.
// Extract only the square artwork displayed on the release itself.
func yoasobiRelease(doc *html.Node, page string) []release {
	var title, description, cover string
	for n := range doc.Descendants() {
		switch n.Data {
		case "meta":
			switch albumAttr(n, "property") {
			case "og:title":
				title = albumAttr(n, "content")
			case "og:description":
				description = albumAttr(n, "content")
			}
		case "img":
			if albumAttr(n, "class") == "cover__artwork-img" {
				cover = albumAttr(n, "src")
			}
		case "div":
			if strings.HasPrefix(albumAttr(n, "class"), "song-player-bg ") {
				if match := artBackground.FindStringSubmatch(albumAttr(n, "style")); match != nil {
					cover = match[1]
				}
			}
		}
	}
	switch {
	case strings.HasPrefix(cover, "https://linkstorage.linkfire.com/medialinks/images/") && description == "Listen to content by YOASOBI.":
		if m := artQuoted.FindStringSubmatch(title); m != nil {
			title = m[1]
		}
	case strings.HasPrefix(cover, "https://imagestore.ffm.to/link/") && strings.HasPrefix(title, "YOASOBI - "):
		title = strings.TrimPrefix(title, "YOASOBI - ")
	default:
		return nil
	}
	if title == "" {
		return nil
	}
	return []release{{Candidate: Candidate{URL: cover, Title: title, Page: page}}}
}
