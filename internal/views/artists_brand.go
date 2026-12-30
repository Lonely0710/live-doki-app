package views

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/catalog"
	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/theme"
)

var (
	embeddedURLRe = regexp.MustCompile(`https?://[^\s)\]>\"'<>、。；，]+`)

	ignoredTourHosts = []string{
		"pia.jp", "eplus.jp", "l-tike.com", "ticket.melon.com", "ticketboard.jp",
		"tixplus.jp", "ticketlink.co.kr", "ticketmaster.com", "damai.cn",
		"diskgarage.com", "gip-web.co.jp", "wess.jp", "sonymusic-lcg.com",
		"sakuticket.zendesk.com", "notion.site", "stationhead.com",
		"google.com", "platinumaps.jp", "sonymusicshop.jp", "books.rakuten.co.jp",
		"tower.jp", "lnk.to", "natalie.mu", "realsound.jp", "thefirsttimes.jp",
		"livepocket.jp", "ig-arena.jp", "xebioarena.com", "go.link",
		"twitter.com", "x.com", "instagram.com", "youtube.com", "youtu.be",
		"tiktok.com", "facebook.com", "line.me", "goo.gl", "bit.ly", "t.co",
		"sonymusic.co.jp", "universal-music.co.jp",
	}

	tourMicrositeHints = []string{
		"/feature/", "/special/", "/tour/", "/pwt", "kickoff", "us_tour",
		"bunka-denrai", "apicula", "noraneko", "shadows", "oneroomparty",
	}

	tourMicrositeHostPrefixes = []string{
		"event.", "hehn.", "clubgnu.", "15th-", "sp.universal-music.co.jp",
	}

	festivalKeywords = []string{
		"festival", "rock in japan", "countdown japan", "summer sonic",
		"fuji rock", "japan jam", "radio crazy", "sound planet",
		"sweet love shower", "rising sun", "viva la rock", "rockinon",
		"フェス", "fes.", "fes ",
	}
)

func isFestivalTour(t catalog.Tour) bool {
	if len(t.Events) > 0 {
		allFest := true
		for _, ev := range t.Events {
			if ev.Type != domain.TypeFestival {
				allFest = false
				break
			}
		}
		if allFest {
			return true
		}
	}
	ln := strings.ToLower(t.Name)
	for _, kw := range festivalKeywords {
		if strings.Contains(ln, kw) {
			return true
		}
	}
	return false
}

func tourBrandKey(name string) string {
	k := normalize.Key(name)
	if k == "" {
		k = strings.ToLower(strings.TrimSpace(name))
	}
	return "tour:" + k
}

func hostMatchesAny(rawURL string, hosts []string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return true
	}
	h := strings.ToLower(u.Host)
	for _, sub := range hosts {
		if strings.Contains(h, sub) {
			return true
		}
	}
	return false
}

func sameHost(a, b string) bool {
	ua, ea := url.Parse(a)
	ub, eb := url.Parse(b)
	if ea != nil || eb != nil || ua.Host == "" || ub.Host == "" {
		return false
	}
	ha := strings.TrimPrefix(strings.ToLower(ua.Host), "www.")
	hb := strings.TrimPrefix(strings.ToLower(ub.Host), "www.")
	return ha == hb
}

func cleanExtractedURL(raw string) string {
	raw = strings.TrimRight(raw, ".,;:!?)」』】）")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	lp := strings.ToLower(u.Path)
	if strings.HasSuffix(lp, ".css") || strings.HasSuffix(lp, ".js") || strings.HasSuffix(lp, ".json") || strings.HasSuffix(lp, ".xml") {
		return ""
	}
	return u.String()
}

func isTourMicrositeURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return false
	}
	lh := strings.ToLower(u.Host)
	for _, p := range tourMicrositeHostPrefixes {
		if strings.HasPrefix(lh, p) {
			return true
		}
	}
	lu := strings.ToLower(rawURL)
	for _, h := range tourMicrositeHints {
		if strings.Contains(lu, h) {
			return true
		}
	}
	return false
}

// tourOfficialURL picks the best public official URL for a tour or festival
// from its announcements (preferring dedicated tour microsites embedded in
// announcements, or an external festival homepage).
func tourOfficialURL(snap *catalog.Snapshot, artistOfficialURL string, t catalog.Tour) string {
	if snap == nil {
		return ""
	}
	fest := isFestivalTour(t)
	var fallback string
	seenAnn := map[string]bool{}
	inspectAnn := func(annID string) string {
		if seenAnn[annID] {
			return ""
		}
		seenAnn[annID] = true
		ann, ok := snap.Announcement(annID)
		if !ok {
			return ""
		}
		for _, m := range embeddedURLRe.FindAllString(ann.RawText, -1) {
			u := cleanExtractedURL(m)
			if u == "" || hostMatchesAny(u, ignoredTourHosts) {
				continue
			}
			if fest {
				if artistOfficialURL != "" && sameHost(u, artistOfficialURL) {
					continue
				}
				return u
			}
			if isTourMicrositeURL(u) {
				return u
			}
		}
		if fallback == "" && ann.URL != "" && !hostMatchesAny(ann.URL, ignoredTourHosts) {
			fallback = ann.URL
		}
		return ""
	}
	for _, ev := range t.Events {
		for _, id := range ev.AnnouncementIDs {
			if u := inspectAnn(id); u != "" {
				return u
			}
		}
	}
	for _, r := range t.Rounds {
		for _, id := range r.AnnouncementIDs {
			if u := inspectAnn(id); u != "" {
				return u
			}
		}
		if fallback == "" && r.SourceURL != "" && !hostMatchesAny(r.SourceURL, ignoredTourHosts) {
			fallback = r.SourceURL
		}
	}
	return fallback
}

// collectTourBrandTargets gathers artist official homepages plus named
// tour/festival official URLs, prioritizing the selected artist, pinned
// artists, and active (non-ended) tours so brands.json updates visibly first.
func (a *App) collectTourBrandTargets() []brand.Target {
	var targets []brand.Target
	seen := map[string]bool{}
	add := func(id, rawURL string) {
		if id == "" || rawURL == "" || seen[id] {
			return
		}
		seen[id] = true
		targets = append(targets, brand.Target{ID: id, OfficialURL: rawURL})
	}
	artistURL := map[string]string{}
	for _, ar := range a.opt.Config.Artists {
		if ar.OfficialURL != "" {
			artistURL[avatar.ArtistID(ar)] = ar.OfficialURL
		}
	}
	snap := a.opt.Catalog.Snapshot()
	if snap == nil {
		for _, ar := range a.opt.Config.Artists {
			add(avatar.ArtistID(ar), ar.OfficialURL)
		}
		return targets
	}
	sums := a.cache.rawArtistSummaries(snap, a.today())
	addArtistTours := func(s catalog.ArtistSummary, activeOnly bool) {
		baseURL := artistURL[s.Artist.ID]
		if baseURL == "" {
			baseURL = s.Artist.OfficialURL
		}
		if activeOnly && baseURL != "" {
			add(s.Artist.ID, baseURL)
		}
		for _, t := range s.Tours {
			if t.Name == "" {
				continue
			}
			ended := a.endedTour(t)
			if activeOnly && ended {
				continue
			}
			if !activeOnly && !ended {
				continue
			}
			if u := tourOfficialURL(snap, baseURL, t); u != "" {
				add(tourBrandKey(t.Name), u)
			}
		}
	}
	// Pass 1: selected artist active tours & homepage.
	for _, s := range sums {
		if s.Artist.ID == a.artistID {
			addArtistTours(s, true)
			addArtistTours(s, false)
			break
		}
	}
	// Pass 2: pinned artists active tours & homepages.
	for _, s := range sums {
		if s.Artist.ID != a.artistID && a.pins[s.Artist.ID] {
			addArtistTours(s, true)
		}
	}
	// Pass 3: remaining artists active tours & homepages.
	for _, s := range sums {
		if s.Artist.ID != a.artistID && !a.pins[s.Artist.ID] {
			addArtistTours(s, true)
		}
	}
	// Pass 4: ended tours.
	for _, s := range sums {
		if s.Artist.ID != a.artistID {
			addArtistTours(s, false)
		}
	}
	// Ensure configured artists without catalog tours still get fetched.
	for _, ar := range a.opt.Config.Artists {
		add(avatar.ArtistID(ar), ar.OfficialURL)
	}
	return targets
}

// festivalThemeFor returns a curated non-honeycomb theme for major Japanese
// and Asian music festivals when their site cannot be polled directly (e.g.
// HTTP 403) or has no declared theme-color.
func festivalThemeFor(name string) (artistTheme, bool) {
	ln := strings.ToLower(name)
	switch {
	case strings.Contains(ln, "rock in japan"):
		t := buildTourThemeFromColor("fest-rij", ui.Hex("#D92B2B"))
		t.headerKind = hdrSplitBar
		t.accent2 = ui.Hex("#F5C518")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "sound planet"):
		t := buildTourThemeFromColor("fest-sp", ui.Hex("#2F5BE0"))
		t.accent2 = ui.Hex("#63B3FF")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "countdown japan"):
		t := buildTourThemeFromColor("fest-cdj", ui.Hex("#1E2438"))
		t.accent = ui.Hex("#E84A5F")
		t.accent2 = ui.Hex("#5B8DEF")
		t.headerAccent = ui.Hex("#E84A5F")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "summer sonic"):
		t := buildTourThemeFromColor("fest-ss", ui.Hex("#0E9AA7"))
		t.accent2 = ui.Hex("#F6CD61")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "fuji rock"):
		t := buildTourThemeFromColor("fest-fr", ui.Hex("#2E7D32"))
		t.accent2 = ui.Hex("#81C784")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "japan jam"):
		t := buildTourThemeFromColor("fest-jj", ui.Hex("#E67E22"))
		t.accent2 = ui.Hex("#F7DC6F")
		makeSemanticPalette(&t)
		return t, true
	case strings.Contains(ln, "radio crazy"):
		t := buildTourThemeFromColor("fest-rc", ui.Hex("#C62828"))
		t.accent2 = ui.Hex("#212121")
		makeSemanticPalette(&t)
		return t, true
	}
	return artistTheme{}, false
}

// buildTourThemeFromColor builds a clean, non-honeycomb tour/festival theme
// derived from an official site's theme color or dominant key-visual color.
func buildTourThemeFromColor(id string, col ui.Color) artistTheme {
	if col.A == 0 {
		col = theme.LiveCoral
	}
	dark := theme.Luminance(col) < 0.34
	var t artistTheme
	if dark {
		t = artistTheme{
			id: id, isDark: true,
			paper: col.Mix(ui.Hex("#0E1015"), 0.86), paperAlt: col.Mix(ui.Hex("#161922"), 0.78),
			ink: ui.Hex("#F4F2EE"), muted: ui.Hex("#B2ADA6"), subtle: ui.Hex("#7D7973"),
			line: col.Mix(ui.RGBA(255, 255, 255, 0.24), 0.70), lineStrong: col.Mix(ui.RGB(255, 255, 255), 0.38),
			headerBg: col.Mix(ui.Hex("#101218"), 0.45), headerFg: ui.Hex("#FFFFFF"),
			headerMuted: ui.RGBA(255, 255, 255, 0.76), headerAccent: theme.StageAccent(col),
			headerWeight: 700, headerTrack: 0.2,
			cardBg: ui.RGBA(22, 24, 32, 0.90), cardBorder: col.Mix(ui.Hex("#3E4250"), 0.55), cardShadow: col.Alpha(0.24),
			cardInk: ui.Hex("#F4F2EE"), cardMuted: ui.Hex("#B2ADA6"), cardRadius: 8,
			cardGradA: col.Mix(ui.Hex("#202430"), 0.28), cardGradB: ui.Hex("#101218"),
			accent: theme.StageAccent(col), accent2: col, accentFg: ui.Hex("#FFFFFF"), dotColor: theme.StageAccent(col),
			displayFont: "SF Pro Display, Hiragino Sans, sans-serif", displayWeight: 700, displayTrack: -0.2,
			bgKind: bgSlateMist, headerKind: hdrMinimalLine, cardKind: cardNeonScreen, emblem: emblemDefault,
		}
	} else {
		headerBg := col.Mix(ui.Hex("#1E1D1B"), 0.14)
		headerFg := ui.Hex("#FFFFFF")
		headerMuted := ui.RGBA(255, 255, 255, 0.80)
		if theme.Luminance(headerBg) > 0.58 {
			headerFg = ui.Hex("#1D1B19")
			headerMuted = ui.RGBA(29, 27, 25, 0.72)
		}
		t = artistTheme{
			id: id, isDark: false,
			paper: col.Mix(ui.Hex("#FBF9F5"), 0.90), paperAlt: col.Mix(ui.Hex("#F2ECE3"), 0.82),
			ink: ui.Hex("#1D1B19"), muted: ui.Hex("#635E58"), subtle: ui.Hex("#8B847C"),
			line: col.Mix(ui.Hex("#D5CFC5"), 0.65), lineStrong: col.Mix(ui.Hex("#1D1B19"), 0.45),
			headerBg: headerBg, headerFg: headerFg,
			headerMuted: headerMuted, headerAccent: col.Mix(ui.Hex("#1D1B19"), 0.22),
			headerWeight: 700, headerTrack: 0.1,
			cardBg: ui.Hex("#FFFFFF"), cardBorder: col.Mix(ui.Hex("#1D1B19"), 0.40), cardShadow: col.Alpha(0.16),
			cardInk: ui.Hex("#1D1B19"), cardMuted: ui.Hex("#635E58"), cardRadius: 8,
			cardGradA: col, cardGradB: col.Mix(ui.Hex("#1C1A18"), 0.60),
			accent: col.Mix(ui.Hex("#1D1B19"), 0.24), accent2: col, accentFg: ui.Hex("#FFFFFF"), dotColor: theme.StageAccent(col),
			displayFont: "SF Pro Display, Hiragino Sans, sans-serif", displayWeight: 700, displayTrack: -0.2,
			bgKind: bgStampPaper, headerKind: hdrMinimalLine, cardKind: cardGalleryPrint, emblem: emblemDefault,
		}
	}
	makeSemanticPalette(&t)
	return t
}

// specialTourThemeFor returns audited, official-microsite-matched visual worlds
// for named tours whose aesthetics differ from the artist base theme. Each tour
// inherits the artist's displayFont/displayWeight/displayTrack/emblem unless
// deliberately styled otherwise (e.g., 文禍伝雷 Nara Mincho serif).
// Note: アピクラ電機 intentionally uses ZUTOMAYO's original honey-gold honeycomb
// base theme (Impact 900, #F2B233 banner, bgHoneycomb).
func specialTourThemeFor(name string, base artistTheme) (artistTheme, bool) {
	ln := strings.ToLower(name)
	inherit := func(t *artistTheme) {
		if t.displayFont == "" {
			t.displayFont = base.displayFont
			t.displayWeight = base.displayWeight
			t.displayTrack = base.displayTrack
		}
		if t.emblem == emblemDefault {
			t.emblem = base.emblem
		}
		makeSemanticPalette(t)
	}
	switch {
	// 1. ZUTOMAYO 文禍伝雷 — Nara moss green + woven linen + apricot gold
	case strings.Contains(name, "文禍伝雷") || strings.Contains(ln, "bunka-denrai") || strings.Contains(ln, "bunkadenrai"): // i18n:ignore tour identifier
		t := artistTheme{
			id: "tour-bunkadenrai", isDark: false,
			paper: ui.Hex("#EEF3E7"), paperAlt: ui.Hex("#E3ECDA"),
			ink: ui.Hex("#1E281C"), muted: ui.Hex("#556652"), subtle: ui.Hex("#7B8B77"),
			line: ui.RGBA(62, 94, 56, 0.20), lineStrong: ui.Hex("#4E7443"),
			headerBg: ui.Hex("#3E5E38"), headerFg: ui.Hex("#F4EDDB"), headerMuted: ui.RGBA(244, 237, 219, 0.76), headerAccent: ui.Hex("#D8B282"),
			headerWeight: 700, headerTrack: 0.4,
			cardBg: ui.Hex("#FAFCF7"), cardBorder: ui.RGBA(62, 94, 56, 0.22), cardShadow: ui.RGBA(38, 51, 34, 0.14),
			cardInk: ui.Hex("#1E281C"), cardMuted: ui.Hex("#556652"), cardRadius: 8,
			cardGradA: ui.Hex("#4E7443"), cardGradB: ui.Hex("#263322"),
			accent: ui.Hex("#4E7443"), accent2: ui.Hex("#D8B282"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#7C976C"),
			displayFont: "Hiragino Mincho ProN, Baskerville, serif", displayWeight: 700, displayTrack: 0.4,
			bgKind: bgWovenLinen, headerKind: hdrGoldLine, cardKind: cardGalleryPrint, emblem: emblemDefault,
		}
		makeSemanticPalette(&t)
		return t, true

	// 2. ヨルシカ 一人称 — Epistolary letter paper + mist-blue rule
	case strings.Contains(name, "一人称") || strings.Contains(ln, "ichininsho"): // i18n:ignore tour identifier
		t := artistTheme{
			id: "tour-ichininsho", isDark: false,
			paper: ui.Hex("#F7F5F0"), paperAlt: ui.Hex("#EFEBE1"),
			ink: ui.Hex("#2E2A25"), muted: ui.Hex("#6B645B"), subtle: ui.Hex("#8E867B"),
			line: ui.RGBA(147, 172, 177, 0.34), lineStrong: ui.Hex("#93ACB1"),
			headerBg: ui.Hex("#E3DFD5"), headerFg: ui.Hex("#2E2A25"), headerMuted: ui.RGBA(46, 42, 37, 0.68), headerAccent: ui.Hex("#93ACB1"),
			headerWeight: 600, headerTrack: 0.4,
			cardBg: ui.Hex("#FFFEFB"), cardBorder: ui.RGBA(157, 131, 102, 0.22), cardShadow: ui.RGBA(46, 42, 37, 0.08),
			cardInk: ui.Hex("#2E2A25"), cardMuted: ui.Hex("#6B645B"), cardRadius: 8,
			cardGradA: ui.Hex("#93ACB1"), cardGradB: ui.Hex("#5E8D8E"),
			accent: ui.Hex("#93ACB1"), accent2: ui.Hex("#9D8366"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#5E8D8E"),
			bgKind: bgMorningBokeh, headerKind: hdrLightFade, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 3. ヨルシカ 盗作 再演 — Prussian navy + vermilion rule
	case strings.Contains(name, "盗作") || strings.Contains(ln, "tousaku"): // i18n:ignore tour identifier
		t := artistTheme{
			id: "tour-tousaku", isDark: false,
			paper: ui.Hex("#EFF2F6"), paperAlt: ui.Hex("#E3E8F0"),
			ink: ui.Hex("#1E2836"), muted: ui.Hex("#536173"), subtle: ui.Hex("#788698"),
			line: ui.RGBA(55, 88, 126, 0.20), lineStrong: ui.Hex("#37587E"),
			headerBg: ui.Hex("#37587E"), headerFg: ui.Hex("#F4F1EA"), headerMuted: ui.RGBA(244, 241, 234, 0.76), headerAccent: ui.Hex("#AA3B2D"),
			headerWeight: 600, headerTrack: 0.4,
			cardBg: ui.Hex("#FAFBFD"), cardBorder: ui.RGBA(55, 88, 126, 0.20), cardShadow: ui.RGBA(30, 40, 54, 0.12),
			cardInk: ui.Hex("#1E2836"), cardMuted: ui.Hex("#536173"), cardRadius: 8,
			cardGradA: ui.Hex("#37587E"), cardGradB: ui.Hex("#20344D"),
			accent: ui.Hex("#37587E"), accent2: ui.Hex("#AA3B2D"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#37587E"),
			bgKind: bgRecitalStaff, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 4. Official髭男dism DOME TOUR 2027-2028 — Obsidian + crimson/gold split rule
	case strings.Contains(ln, "dometour") && (strings.Contains(ln, "2027") || strings.Contains(ln, "higedan")) || (strings.Contains(ln, "dome tour") && strings.Contains(ln, "2027")):
		t := artistTheme{
			id: "tour-higedan-dome", isDark: false,
			paper: ui.Hex("#F5F4F1"), paperAlt: ui.Hex("#EAE7E0"),
			ink: ui.Hex("#1A1A1A"), muted: ui.Hex("#5A5652"), subtle: ui.Hex("#827D78"),
			line: ui.RGBA(22, 22, 22, 0.14), lineStrong: ui.Hex("#161616"),
			headerBg: ui.Hex("#161616"), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.RGBA(255, 255, 255, 0.72), headerAccent: ui.Hex("#EBD32E"),
			headerWeight: 800, headerTrack: 0.4,
			cardBg: ui.Hex("#FFFFFF"), cardBorder: ui.RGBA(22, 22, 22, 0.14), cardShadow: ui.RGBA(22, 22, 22, 0.10),
			cardInk: ui.Hex("#1A1A1A"), cardMuted: ui.Hex("#5A5652"), cardRadius: 8,
			cardGradA: ui.Hex("#C82032"), cardGradB: ui.Hex("#161616"),
			accent: ui.Hex("#C82032"), accent2: ui.Hex("#E62235"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#EBD32E"),
			bgKind: bgDomeSpotlights, headerKind: hdrSplitBar, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 5. Official髭男dism FOUR-RE:ISM / one-man tour 2026 — Mustard gold + espresso
	case strings.Contains(ln, "four-re:ism") || strings.Contains(ln, "fourreism") || strings.Contains(ln, "one-man tour 2026"):
		t := artistTheme{
			id: "tour-higedan-hall", isDark: false,
			paper: ui.Hex("#FBF7E8"), paperAlt: ui.Hex("#F3EBD0"),
			ink: ui.Hex("#3A270F"), muted: ui.Hex("#6B5436"), subtle: ui.Hex("#8E7755"),
			line: ui.RGBA(156, 123, 0, 0.22), lineStrong: ui.Hex("#9C7B00"),
			headerBg: ui.Hex("#CCA700"), headerFg: ui.Hex("#3A270F"), headerMuted: ui.RGBA(58, 39, 15, 0.74), headerAccent: ui.Hex("#3A270F"),
			headerWeight: 800, headerTrack: 0.3,
			cardBg: ui.Hex("#FFFDF6"), cardBorder: ui.RGBA(156, 123, 0, 0.22), cardShadow: ui.RGBA(58, 39, 15, 0.10),
			cardInk: ui.Hex("#3A270F"), cardMuted: ui.Hex("#6B5436"), cardRadius: 8,
			cardGradA: ui.Hex("#CCA700"), cardGradB: ui.Hex("#6B4E16"),
			accent: ui.Hex("#9C7B00"), accent2: ui.Hex("#EBD32E"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#CCA700"),
			bgKind: bgGoldHaze, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 6. Mrs. GREEN APPLE SHADOWS — Shadow emerald + aqua neon line
	case strings.Contains(ln, "shadows") && (strings.Contains(ln, "ringo") || strings.Contains(ln, "mrs") || strings.Contains(ln, "green apple")):
		t := artistTheme{
			id: "tour-mga-shadows", isDark: false,
			paper: ui.Hex("#EEF5F3"), paperAlt: ui.Hex("#E1ECE9"),
			ink: ui.Hex("#0F2420"), muted: ui.Hex("#47645E"), subtle: ui.Hex("#6C8A83"),
			line: ui.RGBA(0, 99, 65, 0.18), lineStrong: ui.Hex("#006341"),
			headerBg: ui.Hex("#0D1C19"), headerFg: ui.Hex("#EAFBF7"), headerMuted: ui.RGBA(234, 251, 247, 0.70), headerAccent: ui.Hex("#6EE9F0"),
			headerWeight: 700, headerTrack: 0.4,
			cardBg: ui.Hex("#F9FCFB"), cardBorder: ui.RGBA(0, 99, 65, 0.20), cardShadow: ui.RGBA(13, 28, 25, 0.12),
			cardInk: ui.Hex("#0F2420"), cardMuted: ui.Hex("#47645E"), cardRadius: 8,
			cardGradA: ui.Hex("#006341"), cardGradB: ui.Hex("#0D1C19"),
			accent: ui.Hex("#006341"), accent2: ui.Hex("#6EE9F0"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#6EE9F0"),
			bgKind: bgShadowLantern, headerKind: hdrNeonLaser, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 7. back number one room party vol.8 — Sky blue + notebook paper
	case strings.Contains(ln, "one room party") || strings.Contains(ln, "oneroomparty"):
		t := artistTheme{
			id: "tour-bn-orp8", isDark: false,
			paper: ui.Hex("#F0F6FA"), paperAlt: ui.Hex("#E3EEF5"),
			ink: ui.Hex("#1E3442"), muted: ui.Hex("#506978"), subtle: ui.Hex("#768E9C"),
			line: ui.RGBA(79, 131, 155, 0.22), lineStrong: ui.Hex("#4F839B"),
			headerBg: ui.Hex("#5A9FC0"), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.RGBA(255, 255, 255, 0.82), headerAccent: ui.Hex("#4F839B"),
			headerWeight: 700, headerTrack: 0.2,
			cardBg: ui.Hex("#FAFDFF"), cardBorder: ui.RGBA(79, 131, 155, 0.22), cardShadow: ui.RGBA(30, 52, 66, 0.10),
			cardInk: ui.Hex("#1E3442"), cardMuted: ui.Hex("#506978"), cardRadius: 8,
			cardGradA: ui.Hex("#6BB4D6"), cardGradB: ui.Hex("#4F839B"),
			accent: ui.Hex("#4F839B"), accent2: ui.Hex("#6BB4D6"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#6BB4D6"),
			bgKind: bgNotebookStationery, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 8. King Gnu KICKOFF / US TOUR — Matte noir + crimson barricade tape
	case strings.Contains(ln, "kickoff") || (strings.Contains(ln, "king gnu") && strings.Contains(ln, "us tour")):
		t := base
		t.id = "tour-kinggnu-sp"
		t.headerBg = ui.Hex("#111110")
		t.headerAccent = ui.Hex("#CD0200")
		t.headerKind = hdrBarricadeTape
		makeSemanticPalette(&t)
		return t, true

	// 9. Aimer NORANEKO — Starlit indigo + warm cream & amber
	case strings.Contains(ln, "noraneko"):
		t := artistTheme{
			id: "tour-aimer-noraneko", isDark: false,
			paper: ui.Hex("#F3F5F8"), paperAlt: ui.Hex("#E7ECF2"),
			ink: ui.Hex("#1B2838"), muted: ui.Hex("#516275"), subtle: ui.Hex("#78889A"),
			line: ui.RGBA(30, 79, 122, 0.18), lineStrong: ui.Hex("#1E4F7A"),
			headerBg: ui.Hex("#1E4F7A"), headerFg: ui.Hex("#F0D9BC"), headerMuted: ui.RGBA(240, 217, 188, 0.78), headerAccent: ui.Hex("#B58B4B"),
			headerWeight: 700, headerTrack: 0.3,
			cardBg: ui.Hex("#FCFDFE"), cardBorder: ui.RGBA(30, 79, 122, 0.18), cardShadow: ui.RGBA(27, 40, 56, 0.12),
			cardInk: ui.Hex("#1B2838"), cardMuted: ui.Hex("#516275"), cardRadius: 8,
			cardGradA: ui.Hex("#1E6EA8"), cardGradB: ui.Hex("#1E4F7A"),
			accent: ui.Hex("#1E6EA8"), accent2: ui.Hex("#B58B4B"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#7FA8C4"),
			bgKind: bgTwilightHaze, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 10. 藤井風 Prema World Tour / Pre: Prema Tour — Warm olive-sand + espresso & bronze
	case strings.Contains(ln, "prema"):
		t := artistTheme{
			id: "tour-fujiikaze-prema", isDark: false,
			paper: ui.Hex("#F3F1E6"), paperAlt: ui.Hex("#E8E5D4"),
			ink: ui.Hex("#1D1914"), muted: ui.Hex("#5E574D"), subtle: ui.Hex("#827B70"),
			line: ui.RGBA(138, 106, 74, 0.22), lineStrong: ui.Hex("#8A6A4A"),
			headerBg: ui.Hex("#C8C5A8"), headerFg: ui.Hex("#1D1914"), headerMuted: ui.RGBA(29, 25, 20, 0.72), headerAccent: ui.Hex("#977756"),
			headerWeight: 700, headerTrack: 0.2,
			cardBg: ui.Hex("#FAF9F2"), cardBorder: ui.RGBA(138, 106, 74, 0.22), cardShadow: ui.RGBA(29, 25, 20, 0.10),
			cardInk: ui.Hex("#1D1914"), cardMuted: ui.Hex("#5E574D"), cardRadius: 8,
			cardGradA: ui.Hex("#977756"), cardGradB: ui.Hex("#5B5B55"),
			accent: ui.Hex("#8A6A4A"), accent2: ui.Hex("#C8C5A8"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#977756"),
			bgKind: bgSunlitParchment, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 11. 米津玄師 GHOST — Misty slate-blue + pale ice
	case strings.Contains(ln, "ghost") && (strings.Contains(name, "米津") || strings.Contains(ln, "yonezu") || strings.Contains(ln, "tour")): // i18n:ignore tour identifier
		t := artistTheme{
			id: "tour-yonezu-ghost", isDark: false,
			paper: ui.Hex("#F1F4F8"), paperAlt: ui.Hex("#E4EAF2"),
			ink: ui.Hex("#1C2733"), muted: ui.Hex("#516172"), subtle: ui.Hex("#78889A"),
			line: ui.RGBA(58, 86, 115, 0.18), lineStrong: ui.Hex("#3A5673"),
			headerBg: ui.Hex("#243447"), headerFg: ui.Hex("#DCE7F2"), headerMuted: ui.RGBA(220, 231, 242, 0.74), headerAccent: ui.Hex("#7FA6CC"),
			headerWeight: 700, headerTrack: 0.4,
			cardBg: ui.Hex("#FAFBFD"), cardBorder: ui.RGBA(58, 86, 115, 0.18), cardShadow: ui.RGBA(28, 39, 51, 0.12),
			cardInk: ui.Hex("#1C2733"), cardMuted: ui.Hex("#516172"), cardRadius: 8,
			cardGradA: ui.Hex("#3A5673"), cardGradB: ui.Hex("#243447"),
			accent: ui.Hex("#3A5673"), accent2: ui.Hex("#7FA6CC"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#7FA6CC"),
			bgKind: bgGhostMist, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true

	// 12. 米津玄師 JUNK — Charcoal atelier + warm paper & rust
	case strings.Contains(ln, "junk") && (strings.Contains(name, "米津") || strings.Contains(ln, "yonezu") || strings.Contains(ln, "tour")): // i18n:ignore tour identifier
		t := artistTheme{
			id: "tour-yonezu-junk", isDark: false,
			paper: ui.Hex("#F4F0EA"), paperAlt: ui.Hex("#EAE3DA"),
			ink: ui.Hex("#23201E"), muted: ui.Hex("#5F5750"), subtle: ui.Hex("#857C74"),
			line: ui.RGBA(35, 32, 30, 0.16), lineStrong: ui.Hex("#23201E"),
			headerBg: ui.Hex("#23201E"), headerFg: ui.Hex("#F2ECE4"), headerMuted: ui.RGBA(242, 236, 228, 0.72), headerAccent: ui.Hex("#C84A32"),
			headerWeight: 700, headerTrack: 0.4,
			cardBg: ui.Hex("#FCFBF8"), cardBorder: ui.RGBA(35, 32, 30, 0.16), cardShadow: ui.RGBA(35, 32, 30, 0.10),
			cardInk: ui.Hex("#23201E"), cardMuted: ui.Hex("#5F5750"), cardRadius: 8,
			cardGradA: ui.Hex("#B8402A"), cardGradB: ui.Hex("#23201E"),
			accent: ui.Hex("#B8402A"), accent2: ui.Hex("#C84A32"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#C84A32"),
			bgKind: bgStampPaper, headerKind: hdrGoldLine, cardKind: cardGalleryPrint,
		}
		inherit(&t)
		return t, true
	}
	return artistTheme{}, false
}

// resolveTourTheme assigns authentic special microsite themes first, then the
// flagship honeycomb world to the active primary tour. Secondary tours and
// festivals use fetched official colors, curated festival palettes, or a calm
// consistent light non-honeycomb theme.
func resolveTourTheme(artistName string, artistCol ui.Color, base artistTheme, t catalog.Tour, isPrimary bool, tourBV *stageBrandVisual) (artistTheme, bool) {
	fest := isFestivalTour(t)
	if st, ok := specialTourThemeFor(t.Name, base); ok {
		return st, fest
	}
	if isPrimary && !fest {
		return base, false
	}
	if fest {
		curated, ok := festivalThemeFor(t.Name)
		if tourBV != nil && tourBV.hasThemeColor {
			ft := buildTourThemeFromColor(tourBrandKey(t.Name), tourBV.themeColor)
			if ok {
				ft.headerKind = curated.headerKind
				ft.accent2 = curated.accent2
			}
			return ft, true
		}
		if ok {
			return curated, true
		}
		return buildTourThemeFromColor(tourBrandKey(t.Name), artistCol.Mix(ui.Hex("#4A5D7A"), 0.45)), true
	}
	if tourBV != nil && tourBV.hasThemeColor {
		return buildTourThemeFromColor(tourBrandKey(t.Name), tourBV.themeColor), false
	}
	// Secondary or past non-festival tour: avoid duplicating honeycomb and keep light/dark polarity consistent.
	sec := base
	if sec.bgKind == bgHoneycomb || sec.bgKind == bgTealHoneycomb {
		sec = buildTourThemeFromColor("sec-"+base.id, ui.Hex("#B8AA96"))
		sec.displayFont = base.displayFont
		sec.displayWeight = base.displayWeight
		sec.emblem = base.emblem
	}
	return sec, false
}

// drawTourBannerBg paints a tour header background cleanly clipped to the
// outer container's rounded corners and omits corner-hugging rivets on
// hdrRivetsTriple so no dots appear inside the rounded top corners.
func drawTourBannerBg(p *ui.Painter, r ui.Rect, t artistTheme, topRadius float32, roundBottom bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	paintInner := func() {
		if t.headerKind == hdrRivetsTriple {
			p.Fill(r, t.headerBg, 0)
			if !roundBottom {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 9, W: r.W, H: 2}, t.headerAccent, 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 7, W: r.W, H: 4}, t.headerBg, 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 3, W: r.W, H: 3}, t.headerAccent, 0)
			}
			return
		}
		drawThemeHeaderBg(p, r, t)
	}
	if roundBottom {
		p.Clip(r, topRadius, paintInner)
		return
	}
	p.Clip(r, 0, func() {
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + topRadius}, topRadius, paintInner)
	})
}

// drawTourBannerTitle renders the left side of every tour banner using crisp
// display typography so the title and date span stay readable across widths.
func drawTourBannerTitle(c *ui.Context, name, span string, st artistTheme) {
	ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
		ui.Text(c, name).Lang("ja").Font(st.displayFont).FontSize(theme.FontTitleSm).
			FontWeight(st.displayWeight).TextColor(st.headerFg).SingleLine()
		if span != "" {
			ui.Text(c, span).FontSize(theme.FontMicro).TextColor(st.headerMuted).SingleLine()
		}
	})
}

// drawTourBannerNameplate overlays the tour's official visual mark on the right
// side of the banner (just left of the count pill) with a soft horizontal
// gradient mask blending it cleanly into st.headerBg:
//  1. Dedicated tour nameplate (tourBV.titleSVG / titleLightBmp / titleDarkBmp)
//  2. Tour/festival official logo (tourBV.logo*)
//  3. Tour-specific official poster strip (tourBV.tourHeroBmp)
//  4. Artist official logo (non-festivals) or subtle display watermark
func tourBannerPadBottom(kind stageHeaderKind, expanded bool) float32 {
	switch kind {
	case hdrRivetsTriple:
		if expanded {
			return 11
		}
		return 4
	case hdrBarricadeTape:
		return 9
	case hdrSplitBar, hdrChannelTV:
		return 7
	default:
		return 4
	}
}

func drawTourBannerNameplate(c *ui.Context, tourBV, artistBV *stageBrandVisual, name string, st artistTheme, isFest, expanded bool) {
	padBottom := tourBannerPadBottom(st.headerKind, expanded)
	maxW, maxH := float32(236), float32(42)
	if padBottom >= 7 {
		maxH = 38
	}
	onDark := theme.Luminance(st.headerBg) < 0.45

	scaleFit := func(sw, sh float32) (float32, float32, bool) {
		if sw <= 0 || sh <= 0 {
			return 0, 0, false
		}
		w := maxH * sw / sh
		h := maxH
		if w > maxW {
			h = maxW * sh / sw
			w = maxW
		}
		return w, h, h >= 12
	}
	pickLogo := func(bv *stageBrandVisual) (svg *ui.SVG, mono bool, bmp *ui.Bitmap, bw, bh float32) {
		if bv == nil || bv.logoIsLabel {
			return nil, false, nil, 0, 0
		}
		if onDark {
			svg, mono = bv.logoLightSVG, bv.logoLightMono
			bmp, bw, bh = bv.logoLightBmp, bv.logoLightW, bv.logoLightH
			if svg == nil && bmp == nil {
				svg, mono = bv.logoDarkSVG, bv.logoDarkMono
				bmp, bw, bh = bv.logoDarkBmp, bv.logoDarkW, bv.logoDarkH
			}
			return
		}
		svg, mono = bv.logoDarkSVG, bv.logoDarkMono
		bmp, bw, bh = bv.logoDarkBmp, bv.logoDarkW, bv.logoDarkH
		if svg == nil && bmp == nil {
			svg, mono = bv.logoLightSVG, bv.logoLightMono
			bmp, bw, bh = bv.logoLightBmp, bv.logoLightW, bv.logoLightH
		}
		return
	}

	hasTitle := tourBV != nil && (tourBV.titleSVG != nil || tourBV.titleLightBmp != nil || tourBV.titleDarkBmp != nil)
	tSvg, tMono, tBmp, tBW, tBH := pickLogo(tourBV)
	hasTourLogo := tSvg != nil || tBmp != nil
	hasPosterStrip := tourBV != nil && tourBV.tourHeroBmp != nil
	var aSvg *ui.SVG
	var aMono bool
	var aBmp *ui.Bitmap
	var aBW, aBH float32
	if !isFest {
		aSvg, aMono, aBmp, aBW, aBH = pickLogo(artistBV)
	}
	hasArtistLogo := aSvg != nil || aBmp != nil
	hasWatermark := st.watermark != ""

	if !hasTitle && !hasTourLogo && !hasPosterStrip && !hasArtistLogo && !hasWatermark {
		return
	}

	isStrip := !hasTitle && !hasTourLogo && hasPosterStrip
	ui.Box(c).Absolute().Top(2).Bottom(padBottom).Right(96).Width(260).Clip().PassThrough().ZIndex(-1).Children(func() {
		if isStrip {
			stripH := maxH
			bw, bh := tourBV.tourHeroBmp.Size()
			sw := stripH * float32(bw) / max(float32(bh), 1)
			sw = max(72, min(244, sw))
			ui.Row(c).Fill().Justify(ui.End).AlignItems(ui.Center).PassThrough().Children(func() {
				ui.Box(c).Size(sw, stripH).Clip().PassThrough().Children(func() {
					ui.Image(c, tourBV.tourHeroBmp).Fit(ui.Contain).Fill().Opacity(0.94).PassThrough()
					ui.Box(c).Absolute().Fill().PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
						p.FillGradient(r, ui.LinearGradient{
							Angle: 90,
							Stops: []ui.GradientStop{
								{Color: st.headerBg, At: 0},
								{Color: ui.Transparent, At: 0.16},
								{Color: ui.Transparent, At: 0.84},
								{Color: st.headerBg, At: 1},
							},
						}, 0)
					})
				})
			})
			return
		}
		ui.Row(c).Fill().Padding(0, 6, 0, 18).Justify(ui.End).AlignItems(ui.Center).PassThrough().Children(func() {
			switch {
			case hasTitle && tourBV.titleSVG != nil:
				sw, sh := tourBV.titleSVG.Size()
				if w, h, ok := scaleFit(sw, sh); ok {
					ui.Image(c, tourBV.titleSVG).Fit(ui.Contain).Size(w, h).Shrink(0).Label(name)
				}
			case hasTitle:
				var bmp *ui.Bitmap
				if onDark {
					bmp = tourBV.titleLightBmp
					if bmp == nil {
						bmp = tourBV.titleDarkBmp
					}
				} else {
					bmp = tourBV.titleDarkBmp
					if bmp == nil {
						bmp = tourBV.titleLightBmp
					}
				}
				if w, h, ok := scaleFit(tourBV.titleW, tourBV.titleH); ok && bmp != nil {
					ui.Image(c, bmp).Fit(ui.Contain).Size(w, h).Shrink(0).Label(name)
				}
			case hasTourLogo && tSvg != nil:
				sw, sh := tSvg.Size()
				if w, h, ok := scaleFit(sw, sh); ok {
					if tMono {
						ui.Icon(c, tSvg).Size(w, h).TextColor(st.headerFg).Opacity(0.95).Shrink(0).Label(name)
					} else {
						ui.Image(c, tSvg).Fit(ui.Contain).Size(w, h).Shrink(0).Label(name)
					}
				}
			case hasTourLogo:
				if w, h, ok := scaleFit(tBW, tBH); ok && tBmp != nil {
					ui.Image(c, tBmp).Fit(ui.Contain).Size(w, h).Shrink(0).Label(name)
				}
			case hasArtistLogo && aSvg != nil:
				sw, sh := aSvg.Size()
				if w, h, ok := scaleFit(sw, sh); ok {
					if aMono {
						ui.Icon(c, aSvg).Size(w, h).TextColor(st.headerFg).Opacity(0.75).Shrink(0).Label(name)
					} else {
						ui.Image(c, aSvg).Fit(ui.Contain).Size(w, h).Opacity(0.75).Shrink(0).Label(name)
					}
				}
			case hasArtistLogo:
				if w, h, ok := scaleFit(aBW, aBH); ok && aBmp != nil {
					ui.Image(c, aBmp).Fit(ui.Contain).Size(w, h).Opacity(0.75).Shrink(0).Label(name)
				}
			case hasWatermark:
				ui.Text(c, st.watermark).Font(st.watermarkFont).FontSize(26).Bold().
					TextColor(st.headerFg.Alpha(0.14)).SingleLine().Shrink(0)
			}
		})
		ui.Box(c).Absolute().Fill().PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: st.headerBg, At: 0},
					{Color: ui.Transparent, At: 0.06},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
		})
	})
}
