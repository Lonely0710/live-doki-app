// Package brand politely fetches each artist's public official visual
// resources (logo SVG/PNG, site icon, key visual og:image, and theme color)
// from the artist's configured OfficialURL. No assets are bundled into the
// repository; fetched images live only in the user's local cache.
package brand

import (
	"bytes"
	"html"
	"image"
	"image/color"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Candidates are the public visual asset URLs discovered on an artist's
// official homepage or tour/festival microsite HTML.
type Candidates struct {
	HeroURL       string
	LogoURL       string
	LogoAltURL    string
	IconURL       string
	IconURLs      []string
	TourTitleURL  string
	TourIconURLs  []string
	TourHeroURL   string
	CSSURLs       []string
	ThemeColor    color.RGBA
	HasThemeColor bool
}

var (
	metaTagRe    = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	linkTagRe    = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	imgTagRe     = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	cssRuleRe    = regexp.MustCompile(`(?s)([^{}]+)\{([^{}]+)\}`)
	cssBgHexRe   = regexp.MustCompile(`(?i)background(?:-color)?\s*:\s*[^;{}]*?(#[0-9a-f]{6}|#[0-9a-f]{3})\b`)
	cssBgURLRe   = regexp.MustCompile(`(?i)background(?:-image)?\s*:[^;{}]*url\(["']?([^"')]+)["']?\)`)
	attrRe       = regexp.MustCompile(`(?is)([a-zA-Z0-9_:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)
	svgHexRe     = regexp.MustCompile(`#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})\b`)
	svgTagRe     = regexp.MustCompile(`(?is)<(?:path|rect|circle|ellipse|polygon|polyline|line|text)\b[^>]*>`)
	svgRGBRe     = regexp.MustCompile(`(?i)rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)
	svgNamedRe   = regexp.MustCompile(`(?i)(?:fill|stroke)\s*[:=]\s*["']?(red|blue|green|yellow|orange|purple|pink|cyan|magenta|navy|teal|gold|amber|coral|crimson|indigo|violet|lime|brown)\b`)
	excludedLogo = []string{
		"logo--fc", "logo_fc", "logo-fc", "fanclub", "fc_logo", "fclogo",
		"yellow-magazine", "umj-parent", "sonymusic.co.jp/common",
		"sns", "footer", "copyright", "jasrac", "line", "twitter", "x_logo",
		"instagram", "youtube", "spotify", "apple", "tiktok", "facebook",
		"hamburger", "close", "banner", "bnr", "title_news", "title_discography",
		"title_live", "title_bio", "title_movie", "title_goods", "title_media",
		"loading", "spinner", "arrow", "btn", "button", "ico_", "icon_",
		"collab-goods", "collabo_item", "goods", "merch", "/mart/", "/food/",
		"workshop", "pagetop", "bnr_", "raijyo", "stamp_rally",
		"suntory", "sponsor", "partner", "logo_brothers", "store_logo",
		"mart_logo", "logo_wess", "logo_maro",
	}
	excludedHero = []string{
		"fb_um_logo", "facebook.com/tr", "sonymusic.co.jp/common",
		"webclip", "favicon", "apple-touch-icon", "umj-parent",
		"seat_map", "seatmap", "rr_logo_icon",
	}
	excludedTourTitles = []string{
		"ttl_goods", "ttl_about", "ttl_ticket", "ttl_schedule", "ttl_prologue",
		"ttl_movie", "ttl_contact", "ttl_information", "ttl_matsuri", "ttl_popup",
		"ttl_collab",
	}
	excludedCSS = []string{
		"slick", "reset", "app.css", "common.css", "fonts.googleapis", "typekit",
	}
)

func parseAttrs(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
		k := strings.ToLower(m[1])
		v := m[2]
		if v == "" {
			v = m[3]
		}
		if v == "" {
			v = m[4]
		}
		out[k] = html.UnescapeString(strings.TrimSpace(v))
	}
	return out
}

func resolveURL(base *url.URL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(strings.ToLower(raw), "data:") {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

func containsAny(s string, subs []string) bool {
	ls := strings.ToLower(s)
	for _, sub := range subs {
		if strings.Contains(ls, sub) {
			return true
		}
	}
	return false
}

func isSVGURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.HasSuffix(strings.ToLower(raw), ".svg")
	}
	return strings.HasSuffix(strings.ToLower(u.Path), ".svg")
}

func isWhiteVariant(s string) bool {
	ls := strings.ToLower(s)
	return strings.Contains(ls, "white") || strings.Contains(ls, "_w.") || strings.Contains(ls, "_wh.") ||
		strings.Contains(ls, "-w.") || strings.Contains(ls, "_w_") || strings.Contains(ls, "-wh.")
}

func isBlackVariant(s string) bool {
	ls := strings.ToLower(s)
	return strings.Contains(ls, "black") || strings.Contains(ls, "_b.") || strings.Contains(ls, "_bk.") ||
		strings.Contains(ls, "-b.") || strings.Contains(ls, "_b_") || strings.Contains(ls, "dark")
}

// Extract parses an artist's official homepage HTML and picks the best
// public logo, alternate logo variant, site icon, og:image hero, and non-gray theme color.
func Extract(pageURL string, htmlBytes []byte) Candidates {
	var c Candidates
	base, _ := url.Parse(pageURL)
	src := string(htmlBytes)

	// 1. Meta tags: og:image / twitter:image / theme-color.
	var ogHero, twHero string
	for _, tag := range metaTagRe.FindAllString(src, -1) {
		attrs := parseAttrs(tag)
		prop := strings.ToLower(attrs["property"])
		name := strings.ToLower(attrs["name"])
		content := attrs["content"]
		if content == "" {
			continue
		}
		if prop == "og:image" || name == "og:image" {
			if u := resolveURL(base, content); u != "" && !containsAny(u, excludedHero) && ogHero == "" {
				ogHero = u
			}
		} else if name == "twitter:image" || prop == "twitter:image" {
			if u := resolveURL(base, content); u != "" && !containsAny(u, excludedHero) && twHero == "" {
				twHero = u
			}
		} else if name == "theme-color" && !c.HasThemeColor {
			if col, ok := parseHexColor(content); ok && !isNeutralGray(col) {
				c.ThemeColor = col
				c.HasThemeColor = true
			}
		}
	}
	if ogHero != "" {
		c.HeroURL = ogHero
	} else {
		c.HeroURL = twHero
	}

	// 2. Link tags: collect all valid icons sorted by descending score, plus page-specific stylesheets.
	type scoredURL struct {
		url   string
		score int
	}
	var iconCands []scoredURL
	seenIcons := map[string]bool{}
	seenCSS := map[string]bool{}
	pageSlug := pagePathSlug(pageURL)
	normSlug := strings.ReplaceAll(strings.ReplaceAll(pageSlug, "-", ""), "_", "")
	for _, tag := range linkTagRe.FindAllString(src, -1) {
		attrs := parseAttrs(tag)
		rel := strings.ToLower(attrs["rel"])
		u := resolveURL(base, attrs["href"])
		if u == "" {
			continue
		}
		lu := strings.ToLower(u)
		if strings.Contains(rel, "stylesheet") {
			if containsAny(lu, excludedCSS) || seenCSS[u] {
				continue
			}
			normURL := strings.ReplaceAll(strings.ReplaceAll(lu, "-", ""), "_", "")
			isFeaturePath := strings.Contains(lu, "/special/") || strings.Contains(lu, "/feature/") || strings.Contains(lu, "/tour/") || strings.Contains(lu, "/pwt/")
			isStyleFile := strings.Contains(urlPathLower(u), "style.css") || strings.Contains(urlPathLower(u), "style_v2.css")
			if (normSlug != "" && strings.Contains(normURL, normSlug)) || isFeaturePath || (isFeaturePath && isStyleFile) {
				seenCSS[u] = true
				c.CSSURLs = append(c.CSSURLs, u)
			}
			continue
		}
		if !strings.Contains(rel, "icon") {
			continue
		}
		if containsAny(u, []string{"sonymusic.co.jp/common", "facebook.com"}) || seenIcons[u] {
			continue
		}
		score := 1
		switch {
		case strings.Contains(rel, "apple-touch-icon"):
			score = 100
		case strings.Contains(lu, "webclip"):
			score = 90
		case strings.Contains(lu, "android-icon") || strings.Contains(lu, "android-chrome"):
			score = 80
		case strings.Contains(lu, ".png"):
			score = 50
		case strings.Contains(lu, ".svg"):
			score = 40
		case strings.HasSuffix(lu, ".ico") || strings.Contains(lu, ".ico?"):
			score = 20
		}
		if sz := attrs["sizes"]; strings.Contains(sz, "180") || strings.Contains(sz, "192") || strings.Contains(sz, "512") {
			score += 10
		}
		seenIcons[u] = true
		iconCands = append(iconCands, scoredURL{url: u, score: score})
	}
	for i := 0; i < len(iconCands); i++ {
		for j := i + 1; j < len(iconCands); j++ {
			if iconCands[j].score > iconCands[i].score {
				iconCands[i], iconCands[j] = iconCands[j], iconCands[i]
			}
		}
	}
	for _, ic := range iconCands {
		c.IconURLs = append(c.IconURLs, ic.url)
	}
	if len(c.IconURLs) > 0 {
		c.IconURL = c.IconURLs[0]
	}

	// 3. Img tags: official wordmark/logo candidates and tour microsite assets.
	type logoCand struct {
		url   string
		score int
		white bool
		black bool
	}
	seen := map[string]bool{}
	seenTourIcons := map[string]bool{}
	var logos []logoCand
	var tourIcons []scoredURL
	bestTitleScore := -1
	bestHeroScore := -1
	for _, tag := range imgTagRe.FindAllString(src, -1) {
		attrs := parseAttrs(tag)
		raw := attrs["src"]
		if raw == "" {
			continue
		}
		u := resolveURL(base, raw)
		if u == "" {
			continue
		}
		lu := strings.ToLower(u)
		pathPart := urlPathLower(u)

		// Discover tour/special microsite nameplate, icon emblem, and KV hero.
		if strings.Contains(lu, "/special/") || strings.Contains(lu, "/feature/") || strings.Contains(lu, "/tour/") || strings.Contains(lu, "/pwt/") || strings.Contains(lu, "/assets/images/live/") || strings.Contains(lu, "kv_hanko") || strings.Contains(lu, "kv_legacy") || strings.Contains(lu, "apicula-denki_kv") {
			// Skip navigation, social, and merch/food items.
			if !containsAny(lu, []string{"icon_nav_", "icon_yt", "icon_tw", "icon_in", "collab-goods", "collabo_item", "/food/", "/mart/", "pagetop", "close", "pager_"}) {
				// Tour nameplate / title graphic.
				if !containsAny(lu, excludedLogo) && !containsAny(pathPart, excludedTourTitles) && !strings.Contains(pathPart, "_sp.") && !strings.Contains(pathPart, "_sp_") {
					tScore := -1
					switch {
					case strings.Contains(pathPart, "_title.svg") || strings.Contains(pathPart, "/title.svg"):
						tScore = 100
					case strings.Contains(pathPart, "/ttl_") && isSVGURL(u):
						tScore = 90
					case strings.Contains(pathPart, "title_hall") || strings.Contains(pathPart, "ttl_tour_") || strings.Contains(pathPart, "ttl_prema"):
						tScore = 82
					case strings.Contains(pathPart, "ph_logo") || strings.Contains(pathPart, "logo_live") || strings.Contains(pathPart, "concert-logo"):
						tScore = 76
					case strings.HasSuffix(pathPart, "/logo.svg") || strings.HasSuffix(pathPart, "/logo.png") || strings.HasSuffix(pathPart, "/logo.webp"):
						tScore = 74
					case strings.Contains(pathPart, "kv_legacy"):
						tScore = 70
					case strings.Contains(pathPart, "_title.png") || strings.Contains(pathPart, "/title.png"):
						tScore = 60
					}
					if tScore > bestTitleScore {
						bestTitleScore = tScore
						c.TourTitleURL = u
					}
				}
				// Tour emblem / seal / sprite icon.
				if !seenTourIcons[u] {
					tiScore := -1
					switch {
					case strings.Contains(pathPart, "kv_hanko") || strings.Contains(pathPart, "hanko"):
						tiScore = 100
					case strings.Contains(pathPart, "goods_coming_soon"):
						tiScore = 95
					case strings.Contains(pathPart, "thermo_bee"):
						tiScore = 90
					case strings.Contains(pathPart, "link_maturi"):
						tiScore = 80
					case strings.Contains(pathPart, "kv_uniguri") || strings.Contains(pathPart, "emblem") || strings.Contains(pathPart, "stamp"):
						tiScore = 70
					case strings.Contains(pathPart, "kv_zt."):
						tiScore = 60
					}
					if tiScore > 0 {
						seenTourIcons[u] = true
						tourIcons = append(tourIcons, scoredURL{url: u, score: tiScore})
					}
				}
			}
		}
		// Tour-specific key visual hero (skip popup/side-event posters).
		if !containsAny(lu, excludedHero) && !containsAny(lu, []string{"collab-goods", "/food/", "/mart/", "icon_nav_", "popup"}) {
			hScore := -1
			switch {
			case strings.Contains(pathPart, "_kv.") || strings.Contains(pathPart, "natourkv"):
				hScore = 100
			case strings.Contains(pathPart, "top_thum"):
				hScore = 90
			case strings.Contains(pathPart, "bg_green"):
				hScore = 85
			case strings.Contains(pathPart, "kvsns"):
				hScore = 75
			}
			if hScore > bestHeroScore {
				bestHeroScore = hScore
				c.TourHeroURL = u
			}
		}

		if seen[u] {
			continue
		}
		hay := strings.ToLower(u + " " + attrs["class"] + " " + attrs["id"] + " " + attrs["alt"])
		isRasterPhoto := strings.HasSuffix(pathPart, ".jpg") || strings.HasSuffix(pathPart, ".jpeg") || strings.HasSuffix(pathPart, ".webp")
		if isRasterPhoto {
			// Require URL path itself to identify a logo for JPEG/WebP assets so merch photos never leak in via alt text.
			if !strings.Contains(pathPart, "logo") && !strings.Contains(pathPart, "sitetitle") {
				continue
			}
		} else if !strings.Contains(hay, "logo") && !strings.Contains(hay, "sitetitle") {
			continue
		}
		if containsAny(u, excludedLogo) || containsAny(attrs["class"], excludedLogo) {
			continue
		}
		seen[u] = true
		score := 10
		if isSVGURL(u) {
			score += 50
		} else if strings.Contains(lu, ".png") {
			score += 20
		}
		if strings.Contains(lu, "sitetitle") || strings.Contains(strings.ToLower(attrs["alt"]), "official") {
			score += 15
		}
		if strings.Contains(lu, "/common/logo") || strings.Contains(lu, "/img/logo") {
			score += 10
		}
		logos = append(logos, logoCand{
			url:   u,
			score: score,
			white: isWhiteVariant(u),
			black: isBlackVariant(u),
		})
	}
	for i := 0; i < len(tourIcons); i++ {
		for j := i + 1; j < len(tourIcons); j++ {
			if tourIcons[j].score > tourIcons[i].score {
				tourIcons[i], tourIcons[j] = tourIcons[j], tourIcons[i]
			}
		}
	}
	for _, ti := range tourIcons {
		c.TourIconURLs = append(c.TourIconURLs, ti.url)
	}
	if len(logos) > 0 {
		// Sort deterministically by descending score.
		for i := 0; i < len(logos); i++ {
			for j := i + 1; j < len(logos); j++ {
				if logos[j].score > logos[i].score {
					logos[i], logos[j] = logos[j], logos[i]
				}
			}
		}
		primary := logos[0]
		c.LogoURL = primary.url
		// Prefer opposite polarity (white vs dark) as alternate logo.
		for _, cand := range logos[1:] {
			if (primary.white && !cand.white) || (primary.black && !cand.black) ||
				(!primary.white && !primary.black && (cand.white || cand.black)) {
				c.LogoAltURL = cand.url
				break
			}
		}
		if c.LogoAltURL == "" && len(logos) > 1 && logos[1].score >= primary.score-5 {
			c.LogoAltURL = logos[1].url
		}
	}
	return c
}

func parseHexColor(s string) (color.RGBA, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.RGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, true
}

func isNeutralGray(c color.RGBA) bool {
	hi := max(c.R, max(c.G, c.B))
	lo := min(c.R, min(c.G, c.B))
	return int(hi-lo) < 18
}

// AnalyzeRasterLogo measures opaque pixels of a raster logo to tell whether
// it is predominantly light and whether it is monochrome (safe to invert/tint).
func AnalyzeRasterLogo(img image.Image) (isLight bool, isMono bool) {
	if img == nil {
		return false, false
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return false, false
	}
	stepX := max(1, w/100)
	stepY := max(1, h/100)
	var sumLum, sumSpread float64
	var count int
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x4000 {
				continue
			}
			// Un-premultiply approximate RGB.
			r := float64(r16) / float64(a16) * 255.0
			g := float64(g16) / float64(a16) * 255.0
			bl := float64(b16) / float64(a16) * 255.0
			lum := (0.299*r + 0.587*g + 0.114*bl) / 255.0
			spread := math.Max(r, math.Max(g, bl)) - math.Min(r, math.Min(g, bl))
			sumLum += lum
			sumSpread += spread
			count++
		}
	}
	if count == 0 {
		return false, true
	}
	return sumLum/float64(count) >= 0.55, sumSpread/float64(count) < 28
}

// InvertMonochrome returns a pure-white alpha-preserving copy of a dark
// monochrome logo so it reads crisply on dark namecards and dark headers.
// When img is opaque (no transparent pixels, e.g. dark ink on a white box),
// luminance is converted into alpha so bright white backgrounds become transparent.
func InvertMonochrome(img image.Image) image.Image {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	opaqueBox := true
	for y := b.Min.Y; y < b.Max.Y && opaqueBox; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a16 := img.At(x, y).RGBA(); a16 < 0xf000 {
				opaqueBox = false
				break
			}
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if opaqueBox {
				lum := (0.299*float64(r16) + 0.587*float64(g16) + 0.114*float64(b16)) / 65535.0
				// Key out bright white background; preserve crisp dark text as white.
				inv := (0.88 - lum) / 0.88
				if inv <= 0.04 {
					continue
				}
				if inv > 1 {
					inv = 1
				}
				dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(inv * 255)})
				continue
			}
			a := uint8(a16 >> 8)
			if a == 0 {
				continue
			}
			dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{R: 255, G: 255, B: 255, A: a})
		}
	}
	return dst
}

// SVGIsLight estimates whether a multi-color SVG is primarily designed for dark
// backgrounds (e.g. white lettering paired with a bright accent color).
func SVGIsLight(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	s := string(bytes.ToLower(data))
	var sum float64
	var n int
	for _, m := range svgHexRe.FindAllStringSubmatch(s, -1) {
		if c, ok := parseHexColor(m[1]); ok {
			sum += (0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)) / 255.0
			n++
		}
	}
	if n == 0 {
		return false
	}
	return sum/float64(n) >= 0.55
}

func urlPathLower(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.ToLower(raw)
	}
	return strings.ToLower(u.Path)
}

func pagePathSlug(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	p := strings.Trim(u.Path, "/")
	if p == "" {
		return ""
	}
	parts := strings.Split(p, "/")
	return strings.ToLower(parts[len(parts)-1])
}

// ExtractCSSThemeColor inspects a microsite stylesheet for the primary
// background color of the page wrapper (preferring .<slug> over body/html/:root,
// then microsite highlight selectors like .inBox/.mainTxt/.hallNavi/main/#ttlHall).
func ExtractCSSThemeColor(css []byte, pageSlug string) (color.RGBA, bool) {
	if len(css) == 0 {
		return color.RGBA{}, false
	}
	normSlug := strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(pageSlug), "-", ""), "_", "")
	var rootFallback, highlightFallback color.RGBA
	hasRoot, hasHighlight := false, false
	for _, m := range cssRuleRe.FindAllSubmatch(css, -1) {
		selRaw := strings.ToLower(string(m[1]))
		body := string(m[2])
		bgMatches := cssBgHexRe.FindAllStringSubmatch(body, -1)
		if len(bgMatches) == 0 {
			continue
		}
		for _, rawSel := range strings.Split(selRaw, ",") {
			sel := strings.TrimSpace(rawSel)
			if sel == "" {
				continue
			}
			normSel := strings.ReplaceAll(strings.ReplaceAll(sel, "-", ""), "_", "")
			isSlug := normSlug != "" && (normSel == "."+normSlug || strings.HasSuffix(normSel, " ."+normSlug))
			isRoot := sel == "body" || sel == "html" || sel == ":root"
			isHighlight := sel == ".inbox" || sel == ".maintxt" || sel == ".hallnavi" || sel == "main" || sel == "#ttlhall"
			if !isSlug && !isRoot && !isHighlight {
				continue
			}
			for _, bm := range bgMatches {
				col, ok := parseHexColor(bm[1])
				if !ok || isNeutralGray(col) {
					continue
				}
				if isSlug {
					return col, true
				}
				if isRoot && !hasRoot {
					rootFallback = col
					hasRoot = true
				} else if isHighlight && !hasHighlight {
					highlightFallback = col
					hasHighlight = true
				}
			}
		}
	}
	if hasRoot {
		return rootFallback, true
	}
	return highlightFallback, hasHighlight
}

// ExtractCSSBackgroundURL returns the highest-scoring official background image
// URL declared inside a microsite stylesheet (resolved relative to cssURL).
func ExtractCSSBackgroundURL(cssURL string, css []byte) string {
	if len(css) == 0 {
		return ""
	}
	base, _ := url.Parse(cssURL)
	excluded := []string{
		"_sp.", "_sp_", "icon", "arrow", "btn", "close", "frame",
		"about_top", "about_btm", "bg_item", "logo", "banner", "bnr", "popup",
	}
	bestURL := ""
	bestScore := 0
	for _, m := range cssBgURLRe.FindAllSubmatch(css, -1) {
		raw := string(m[1])
		u := resolveURL(base, raw)
		if u == "" {
			continue
		}
		lu := strings.ToLower(u)
		pathPart := urlPathLower(u)
		if !strings.HasSuffix(pathPart, ".jpg") && !strings.HasSuffix(pathPart, ".jpeg") &&
			!strings.HasSuffix(pathPart, ".png") && !strings.HasSuffix(pathPart, ".webp") {
			continue
		}
		if containsAny(lu, excluded) {
			continue
		}
		score := 0
		switch {
		case strings.Contains(pathPart, "bg_green") || strings.Contains(pathPart, "common_bgi") ||
			strings.Contains(pathPart, "wallpaper") || strings.Contains(pathPart, "texture"):
			score = 100
		case strings.Contains(pathPart, "_bg.") || strings.Contains(pathPart, "/bg_") || strings.Contains(pathPart, "bgi"):
			score = 80
		case strings.Contains(pathPart, "haze-blob"):
			score = 60
		}
		if score > bestScore {
			bestScore = score
			bestURL = u
		}
	}
	return bestURL
}

// SVGIsMonochrome reports whether an SVG uses only grayscale/black/white colors
// (meaning it can safely be tinted with ui.Icon without losing brand colors).
// Outlined/semi-transparent SVGs that mix fill and stroke (or fill-opacity)
// return false so their hollow strokes are never flattened solid.
func SVGIsMonochrome(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	s := string(bytes.ToLower(data))
	if bytes.Contains([]byte(s), []byte("fill-opacity")) {
		return false
	}
	for _, tag := range svgTagRe.FindAllString(s, -1) {
		attrs := parseAttrs(tag)
		f, st := attrs["fill"], attrs["stroke"]
		if f != "" && f != "none" && st != "" && st != "none" {
			return false
		}
	}
	if svgNamedRe.MatchString(s) {
		return false
	}
	for _, m := range svgHexRe.FindAllStringSubmatch(s, -1) {
		if c, ok := parseHexColor(m[1]); ok && !isNeutralGray(c) {
			return false
		}
	}
	for _, m := range svgRGBRe.FindAllStringSubmatch(s, -1) {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		bl, _ := strconv.Atoi(m[3])
		if !isNeutralGray(color.RGBA{R: uint8(r), G: uint8(g), B: uint8(bl), A: 255}) {
			return false
		}
	}
	return true
}

// IsUsableHero checks whether an og:image has sufficient resolution and is not
// a plain solid-white logo box.
func IsUsableHero(img image.Image) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 500 || h < 260 {
		return false
	}
	stepX := max(1, w/40)
	stepY := max(1, h/24)
	var white, total int
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			lum := (0.299*float64(r16) + 0.587*float64(g16) + 0.114*float64(b16)) / 65535.0
			if lum > 0.92 {
				white++
			}
			total++
		}
	}
	if total == 0 {
		return false
	}
	return float64(white)/float64(total) <= 0.75
}
