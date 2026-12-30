package views

import (
	"math"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/normalize"
	"livedoki/internal/theme"
)

type stageBgKind uint8

const (
	bgHoneycomb stageBgKind = iota
	bgPegboard
	bgBarricadeGrain
	bgStarfieldBlue
	bgGoldHaze
	bgPastelWash
	bgMorningBokeh
	bgAmberFilm
	bgStampPaper
	bgBroadcastGreen
	bgMidnightWaves
	bgBlueprintGrid
	bgSynthGrid
	bgRainDusk
	bgVinylArcs
	bgNotebookLines
	bgNotebookStationery
	bgYellowDots
	bgDuskWater
	bgSlateMist
	bgTealHoneycomb
	bgWovenLinen
	bgShadowLantern
	bgRecitalStaff
	bgDomeSpotlights
	bgTwilightHaze
	bgSunlitParchment
	bgGhostMist
)

type stageHeaderKind uint8

const (
	hdrRivetsTriple stageHeaderKind = iota
	hdrPegHook
	hdrBarricadeTape
	hdrNeonLaser
	hdrMustardSplash
	hdrWhiteLoops
	hdrLightFade
	hdrGoldLine
	hdrSplitBar
	hdrChannelTV
	hdrMinimalLine
	hdrNotebookNavy
	hdrYellowTiles
	hdrDuskSky
	hdrPixelDash
)

type stageCardKind uint8

const (
	cardTicketStub stageCardKind = iota
	cardBlisterPack
	cardBarricade
	cardNeonScreen
	cardEditorialBlack
	cardIridescentPill
	cardFrostedLight
	cardGoldInvite
	cardStampPaper
	cardRetroTV
	cardGalleryPrint
	cardCassette
	cardNotebookSlip
	cardYellowOffset
	cardSharpVoid
)

type artistEmblemKind uint8

const (
	emblemDefault artistEmblemKind = iota
	emblemMustardSplash
	emblemBulb
	emblemStarburst
	emblemSprayDot
	emblemBlueSpark
	emblemSparkle
	emblemLightPoint
	emblemGoldDiamond
	emblemStampRing
	emblemEgg
	emblemConstellation
	emblemReissue
	emblemNeonSlash
	emblemFoldedNote
	emblemMusicNotes
	emblemCrescent
	emblemBrushCircle
	emblemSlateCrest
	emblemDawnHorizon
	emblemBookmark
	emblemMapleLeaf
)

type artistTheme struct {
	id            string
	isDark        bool
	paper         ui.Color
	paperAlt      ui.Color
	ink           ui.Color
	muted         ui.Color
	subtle        ui.Color
	line          ui.Color
	lineStrong    ui.Color
	headerBg      ui.Color
	headerFg      ui.Color
	headerMuted   ui.Color
	headerAccent  ui.Color
	headerUpper   bool
	headerWeight  int
	headerTrack   float32
	cardBg        ui.Color
	cardBorder    ui.Color
	cardShadow    ui.Color
	cardInk       ui.Color
	cardMuted     ui.Color
	cardRadius    float32
	cardGradA     ui.Color
	cardGradB     ui.Color
	accent        ui.Color
	accent2       ui.Color
	accentFg      ui.Color
	dotColor      ui.Color
	errFg         ui.Color
	errBg         ui.Color
	warnFg        ui.Color
	warnBg        ui.Color
	okCol         ui.Color
	displayFont   string
	displayWeight int
	displayTrack  float32
	displayItalic bool
	displayGlow   ui.Color
	watermark     string
	watermarkFont string
	uiFont        string
	monoFont      string
	bgKind        stageBgKind
	headerKind    stageHeaderKind
	cardKind      stageCardKind
	emblem        artistEmblemKind
}

func makeSemanticPalette(t *artistTheme) {
	if t.isDark {
		t.errFg = ui.Hex("#F87171")
		t.errBg = ui.RGBA(239, 68, 68, 0.16)
		t.warnFg = ui.Hex("#FBBF24")
		t.warnBg = ui.RGBA(245, 158, 11, 0.16)
		t.okCol = ui.Hex("#34D399")
	} else {
		t.errFg = ui.Hex("#B42318")
		t.errBg = ui.RGBA(220, 38, 38, 0.10)
		t.warnFg = ui.Hex("#9A4D06")
		t.warnBg = ui.RGBA(217, 119, 6, 0.12)
		t.okCol = ui.Hex("#15803D")
	}
	if t.cardRadius == 0 && t.cardKind != cardGoldInvite && t.cardKind != cardSharpVoid {
		switch t.cardKind {
		case cardBlisterPack, cardIridescentPill:
			t.cardRadius = 20
		case cardRetroTV:
			t.cardRadius = 18
		case cardFrostedLight:
			t.cardRadius = 14
		case cardNeonScreen:
			t.cardRadius = 10
		case cardTicketStub, cardCassette:
			t.cardRadius = 8
		case cardYellowOffset:
			t.cardRadius = 4
		case cardNotebookSlip:
			t.cardRadius = 3
		case cardBarricade, cardEditorialBlack, cardStampPaper, cardGalleryPrint:
			t.cardRadius = 2
		}
	}
	if t.uiFont == "" {
		t.uiFont = "Hiragino Sans, SF Pro Text, sans-serif"
	}
	if t.monoFont == "" {
		t.monoFont = theme.FontMono
	}
	if t.displayWeight == 0 {
		t.displayWeight = 800
	}
	if t.headerWeight == 0 {
		t.headerWeight = t.displayWeight
	}
	if t.watermarkFont == "" {
		t.watermarkFont = t.displayFont
	}
	if t.cardGradA == (ui.Color{}) {
		t.cardGradA = t.accent2.Mix(ui.Hex("#121216"), 0.25)
	}
	if t.cardGradB == (ui.Color{}) {
		t.cardGradB = t.accent.Mix(ui.Hex("#0B0B0E"), 0.55)
	}
	// Guarantee high-contrast text against paper, card, header, and obsidian #records.
	t.ink = ensureContrast(t.ink, t.paper, 4.5)
	t.cardInk = ensureContrast(t.cardInk, t.cardBg, 4.5)
	t.headerFg = ensureContrast(t.headerFg, t.headerBg, 4.5)
	t.dotColor = ensureContrast(t.dotColor, theme.StageBg, 4.5)
	if t.accentFg == (ui.Color{}) {
		if theme.Contrast(ui.RGB(255, 255, 255), t.accent) >= theme.Contrast(ui.Hex("#141414"), t.accent) {
			t.accentFg = ui.RGB(255, 255, 255)
		} else {
			t.accentFg = ui.Hex("#141414")
		}
	}
}

func ensureContrast(fg, bg ui.Color, minRatio float64) ui.Color {
	if theme.Contrast(fg, bg) >= minRatio {
		return fg
	}
	target := ui.RGB(255, 255, 255)
	if theme.Luminance(bg) > 0.45 {
		target = ui.Hex("#141210")
	}
	out := fg
	for i := 0; i < 12 && theme.Contrast(out, bg) < minRatio; i++ {
		out = out.Mix(target, 0.2)
	}
	return out
}

// applyArtistTextStyle applies an artist's adapted font, weight, tracking, italic, and optional glow.
func applyArtistTextStyle(el ui.Element, t artistTheme, size float32, weight int, track float32, withGlow bool) ui.Element {
	if weight <= 0 {
		weight = t.displayWeight
	}
	el.Font(t.displayFont).FontSize(size).FontWeight(weight).LetterSpacing(track)
	if t.displayItalic {
		el.Italic()
	}
	if withGlow && t.displayGlow.A > 0 {
		el.TextShadow(0, 0, 14, t.displayGlow)
	}
	return el
}

func stageThemeFor(artistName string, fallbackCol ui.Color) artistTheme {
	key := normalize.Key(artistName)
	var t artistTheme
	switch key {
	// 1. ZUTOMAYO / ずっと真夜中でいいのに。 — Honey honeycomb paper + repair-counter ticket stub
	case "zutomayo", "ずっと真夜中でいいのに", "ずとまよ": // i18n:ignore artist identifier
		t = artistTheme{
			id: "zutomayo", isDark: false,
			paper: ui.Hex("#F4ECD8"), paperAlt: ui.Hex("#EFE3C8"),
			ink: ui.Hex("#1E1712"), muted: ui.Hex("#6A5A48"), subtle: ui.Hex("#8E7B64"),
			line: ui.Hex("#DDD0B4"), lineStrong: ui.Hex("#1E1712"),
			headerBg: ui.Hex("#F2B233"), headerFg: ui.Hex("#1E1712"), headerMuted: ui.Hex("#4B3A1E"), headerAccent: ui.Hex("#1E1712"),
			headerWeight: 900, headerTrack: -0.2,
			cardBg: ui.Hex("#FFFBF1"), cardBorder: ui.Hex("#1E1712"), cardShadow: ui.Hex("#1E1712"),
			cardInk: ui.Hex("#1E1712"), cardMuted: ui.Hex("#6A5A48"), cardRadius: 8,
			cardGradA: ui.Hex("#F2B233"), cardGradB: ui.Hex("#3B245C"),
			accent: ui.Hex("#B86B00"), accent2: ui.Hex("#F2B233"), accentFg: ui.Hex("#FFFBF1"), dotColor: ui.Hex("#F2B233"),
			displayFont: "Impact, Hiragino Sans, sans-serif", displayWeight: 900, displayTrack: -0.6,
			watermark: "ZUTOMAYO", watermarkFont: "Impact, sans-serif",
			monoFont: theme.FontMono,
			bgKind:   bgHoneycomb, headerKind: hdrRivetsTriple, cardKind: cardTicketStub, emblem: emblemBulb,
		}

	// 2. Vaundy — Green pegboard + signal orange header + glossy blister pack
	case "vaundy", "バウンディ":
		t = artistTheme{
			id: "vaundy", isDark: false,
			paper: ui.Hex("#64B580"), paperAlt: ui.Hex("#51A06D"),
			ink: ui.Hex("#101712"), muted: ui.Hex("#122618"), subtle: ui.Hex("#1B3624"),
			line: ui.RGBA(16, 36, 22, 0.26), lineStrong: ui.Hex("#1A1A17"),
			headerBg: ui.Hex("#E8561A"), headerFg: ui.Hex("#141210"), headerMuted: ui.Hex("#361808"), headerAccent: ui.Hex("#141210"),
			headerWeight: 900, headerTrack: -0.4,
			cardBg: ui.Hex("#F8FCF9"), cardBorder: ui.Hex("#1A1A17"), cardShadow: ui.RGBA(20, 40, 25, 0.34),
			cardInk: ui.Hex("#1A1A17"), cardMuted: ui.Hex("#4A594E"), cardRadius: 20,
			cardGradA: ui.Hex("#E8561A"), cardGradB: ui.Hex("#3D8B5B"),
			accent: ui.Hex("#C8410C"), accent2: ui.Hex("#E8561A"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#FF6E33"),
			displayFont: "Impact, Hiragino Sans, sans-serif", displayWeight: 900, displayTrack: -0.8,
			watermark: "VAUNDY", watermarkFont: "Impact, sans-serif",
			monoFont: "DIN Alternate, Menlo, monospace",
			bgKind:   bgPegboard, headerKind: hdrPegHook, cardKind: cardBlisterPack, emblem: emblemStarburst,
		}

	// 3. King Gnu — Tokyo barricade noir + caution tape
	case "kinggnu", "キングヌー":
		t = artistTheme{
			id: "kinggnu", isDark: true,
			paper: ui.Hex("#0B0B0B"), paperAlt: ui.Hex("#131312"),
			ink: ui.Hex("#ECE8DF"), muted: ui.Hex("#9B958C"), subtle: ui.Hex("#6E6962"),
			line: ui.Hex("#2A2927"), lineStrong: ui.Hex("#ECE8DF"),
			headerBg: ui.Hex("#080808"), headerFg: ui.Hex("#ECE8DF"), headerMuted: ui.Hex("#9E9890"), headerAccent: ui.Hex("#D7261E"),
			headerWeight: 800, headerTrack: 1.4,
			cardBg: ui.Hex("#111110"), cardBorder: ui.Hex("#ECE8DF"), cardShadow: ui.RGBA(236, 232, 223, 0.16),
			cardInk: ui.Hex("#ECE8DF"), cardMuted: ui.Hex("#9B958C"), cardRadius: 2,
			cardGradA: ui.Hex("#8B1C16"), cardGradB: ui.Hex("#151513"),
			accent: ui.Hex("#EF3B32"), accent2: ui.Hex("#D7261E"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#FF524A"),
			displayFont: "DIN Condensed, Hiragino Sans, sans-serif", displayWeight: 800, displayTrack: 1.2,
			watermark: "KING GNU", watermarkFont: "DIN Condensed, sans-serif",
			monoFont: "American Typewriter, Menlo, monospace",
			bgKind:   bgBarricadeGrain, headerKind: hdrBarricadeTape, cardKind: cardBarricade, emblem: emblemSprayDot,
		}

	// 4. Ado — Glowing blue screen in a dark closet
	case "ado", "アド":
		t = artistTheme{
			id: "ado", isDark: true,
			paper: ui.Hex("#060B1A"), paperAlt: ui.Hex("#0A1330"),
			ink: ui.Hex("#EAF0FF"), muted: ui.Hex("#93A0C4"), subtle: ui.Hex("#66749B"),
			line: ui.Hex("#1A2652"), lineStrong: ui.Hex("#5C7CFF"),
			headerBg: ui.Hex("#081232"), headerFg: ui.Hex("#F2F5FF"), headerMuted: ui.Hex("#9FB4FF"), headerAccent: ui.Hex("#5C7CFF"),
			headerWeight: 700, headerTrack: 0.4,
			cardBg: ui.Hex("#0A1330"), cardBorder: ui.Hex("#2E46B3"), cardShadow: ui.RGBA(92, 124, 255, 0.48),
			cardInk: ui.Hex("#EAF0FF"), cardMuted: ui.Hex("#93A0C4"), cardRadius: 10,
			cardGradA: ui.Hex("#2343E6"), cardGradB: ui.Hex("#08102A"),
			accent: ui.Hex("#7D97FF"), accent2: ui.Hex("#2343E6"), accentFg: ui.Hex("#060B1A"), dotColor: ui.Hex("#7A96FF"),
			displayFont: "Bodoni 72, Hiragino Mincho ProN, serif", displayWeight: 700, displayTrack: -0.2,
			displayGlow: ui.RGBA(92, 124, 255, 0.65),
			watermark:   "Ado", watermarkFont: "Bodoni 72, serif",
			monoFont: theme.FontMono,
			bgKind:   bgStarfieldBlue, headerKind: hdrNeonLaser, cardKind: cardNeonScreen, emblem: emblemBlueSpark,
		}

	// 5. Official髭男dism — Black sleeve, mustard splash behind thin uppercase wordmark & warm gold haze
	case "official髭男dism", "ヒゲダン", "officialhigedandism": // i18n:ignore artist identifier
		t = artistTheme{
			id: "higedan", isDark: false,
			paper: ui.Hex("#FBF6E6"), paperAlt: ui.Hex("#F5E9B8"),
			ink: ui.Hex("#141412"), muted: ui.Hex("#625C4C"), subtle: ui.Hex("#8B8370"),
			line: ui.Hex("#E3D5AE"), lineStrong: ui.Hex("#141412"),
			headerBg: ui.Hex("#0E0E0C"), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.Hex("#C5BCA6"), headerAccent: ui.Hex("#D4A21E"),
			headerUpper: true, headerWeight: 400, headerTrack: 2.2,
			cardBg: ui.Hex("#FFFDF6"), cardBorder: ui.Hex("#141412"), cardShadow: ui.RGBA(120, 90, 10, 0.34),
			cardInk: ui.Hex("#141412"), cardMuted: ui.Hex("#625C4C"), cardRadius: 2,
			cardGradA: ui.Hex("#D4A21E"), cardGradB: ui.Hex("#201D14"),
			accent: ui.Hex("#141412"), accent2: ui.Hex("#D4A21E"), accentFg: ui.Hex("#FFFDF6"), dotColor: ui.Hex("#E8B931"),
			displayFont: "Futura, Hiragino Sans, sans-serif", displayWeight: 800, displayTrack: -0.4,
			watermark: "HIGEDAN", watermarkFont: "Futura, sans-serif",
			monoFont: theme.FontMono,
			bgKind:   bgGoldHaze, headerKind: hdrMustardSplash, cardKind: cardEditorialBlack, emblem: emblemMustardSplash,
		}

	// 6. Mrs. GREEN APPLE — Apple green + white loops + pastel iridescence
	case "mrsgreenapple", "ミセス", "ミセスグリーンアップル":
		t = artistTheme{
			id: "mga", isDark: false,
			paper: ui.Hex("#FBFDF4"), paperAlt: ui.Hex("#F0F6E2"),
			ink: ui.Hex("#1D2A10"), muted: ui.Hex("#566547"), subtle: ui.Hex("#7B8B6A"),
			line: ui.Hex("#D7E5BC"), lineStrong: ui.Hex("#5E9E0E"),
			headerBg: ui.Hex("#9ED31E"), headerFg: ui.Hex("#1A280A"), headerMuted: ui.Hex("#2F4613"), headerAccent: ui.Hex("#FFFFFF"),
			headerWeight: 800, headerTrack: -0.3,
			cardBg: ui.Hex("#FFFFFF"), cardBorder: ui.Hex("#CFE0AE"), cardShadow: ui.RGBA(94, 158, 14, 0.22),
			cardInk: ui.Hex("#1D2A10"), cardMuted: ui.Hex("#566547"), cardRadius: 20,
			cardGradA: ui.Hex("#88C419"), cardGradB: ui.Hex("#E882B6"),
			accent: ui.Hex("#477D07"), accent2: ui.Hex("#FF9BC8"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#A6DA22"),
			displayFont: "SF Pro Rounded, Hiragino Maru Gothic ProN, sans-serif", displayWeight: 800, displayTrack: -0.6,
			watermark: "MGA", watermarkFont: "SF Pro Rounded, sans-serif",
			uiFont: "SF Pro Rounded, Hiragino Maru Gothic ProN, sans-serif",
			bgKind: bgPastelWash, headerKind: hdrWhiteLoops, cardKind: cardIridescentPill, emblem: emblemSparkle,
		}

	// 7. ヨルシカ — Quiet morning light leak & frosted glass
	case "ヨルシカ", "yorushika":
		t = artistTheme{
			id: "yorushika", isDark: false,
			paper: ui.Hex("#FAF9F5"), paperAlt: ui.Hex("#F2EFE8"),
			ink: ui.Hex("#303640"), muted: ui.Hex("#6C727D"), subtle: ui.Hex("#8E94A0"),
			line: ui.RGBA(110, 120, 136, 0.20), lineStrong: ui.Hex("#58677B"),
			headerBg: ui.RGBA(250, 249, 245, 0.90), headerFg: ui.Hex("#303640"), headerMuted: ui.Hex("#6C727D"), headerAccent: ui.Hex("#5F7188"),
			headerWeight: 400, headerTrack: 2.6,
			cardBg: ui.RGBA(255, 255, 255, 0.78), cardBorder: ui.RGBA(110, 120, 136, 0.24), cardShadow: ui.RGBA(214, 178, 140, 0.28),
			cardInk: ui.Hex("#303640"), cardMuted: ui.Hex("#6C727D"), cardRadius: 14,
			cardGradA: ui.Hex("#7F9CB8"), cardGradB: ui.Hex("#C7A78A"),
			accent: ui.Hex("#4E6178"), accent2: ui.Hex("#FFE2C4"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#95B2CC"),
			displayFont: "Didot, Hiragino Mincho ProN, serif", displayWeight: 300, displayTrack: 3.2,
			displayGlow: ui.RGBA(255, 226, 196, 0.75),
			watermark:   "YORUSHIKA", watermarkFont: "Didot, serif",
			bgKind: bgMorningBokeh, headerKind: hdrLightFade, cardKind: cardFrostedLight, emblem: emblemLightPoint,
		}

	// 8. 藤井風 — Black-and-gold invitation card in amber film light
	case "藤井風", "fujiikaze": // i18n:ignore artist identifier
		t = artistTheme{
			id: "fujiikaze", isDark: true,
			paper: ui.Hex("#0D0B08"), paperAlt: ui.Hex("#14110C"),
			ink: ui.Hex("#EADCC2"), muted: ui.Hex("#B39E81"), subtle: ui.Hex("#7D6E59"),
			line: ui.Hex("#2E261B"), lineStrong: ui.Hex("#C9A55C"),
			headerBg: ui.Hex("#0D0B08"), headerFg: ui.Hex("#D9B872"), headerMuted: ui.Hex("#A8957A"), headerAccent: ui.Hex("#C9A55C"),
			headerWeight: 500, headerTrack: 1.4,
			cardBg: ui.Hex("#120F0B"), cardBorder: ui.Hex("#3A3022"), cardShadow: ui.RGBA(176, 122, 69, 0.18),
			cardInk: ui.Hex("#EADCC2"), cardMuted: ui.Hex("#B39E81"), cardRadius: 0,
			cardGradA: ui.Hex("#B07A45"), cardGradB: ui.Hex("#1A140B"),
			accent: ui.Hex("#D9B872"), accent2: ui.Hex("#B07A45"), accentFg: ui.Hex("#0D0B08"), dotColor: ui.Hex("#D5B26A"),
			displayFont: "Didot, Hiragino Mincho ProN, serif", displayWeight: 400, displayTrack: 1.6, displayItalic: true,
			watermark: "FUJII KAZE", watermarkFont: "Didot, serif",
			bgKind: bgAmberFilm, headerKind: hdrGoldLine, cardKind: cardGoldInvite, emblem: emblemGoldDiamond,
		}

	// 9. RADWIMPS — Worn rubber stamp & ink spatter on ivory paper
	case "radwimps", "ラッドウィンプス":
		t = artistTheme{
			id: "radwimps", isDark: false,
			paper: ui.Hex("#EEEAE1"), paperAlt: ui.Hex("#E6E0D3"),
			ink: ui.Hex("#151412"), muted: ui.Hex("#5B564E"), subtle: ui.Hex("#827B70"),
			line: ui.Hex("#CBC3B4"), lineStrong: ui.Hex("#151412"),
			headerBg: ui.Hex("#EEEAE1"), headerFg: ui.Hex("#151412"), headerMuted: ui.Hex("#5B564E"), headerAccent: ui.Hex("#C8452A"),
			headerWeight: 700, headerTrack: 0.6,
			cardBg: ui.Hex("#F6F3EB"), cardBorder: ui.Hex("#151412"), cardShadow: ui.RGBA(21, 20, 18, 0.16),
			cardInk: ui.Hex("#151412"), cardMuted: ui.Hex("#5B564E"), cardRadius: 2,
			cardGradA: ui.Hex("#C8452A"), cardGradB: ui.Hex("#1F4E57"),
			accent: ui.Hex("#B2381F"), accent2: ui.Hex("#1F4E57"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#E86A4F"),
			displayFont: "Cochin, Hiragino Mincho ProN, serif", displayWeight: 700, displayTrack: -0.2,
			watermark: "RADWIMPS", watermarkFont: "Cochin, serif",
			monoFont: "American Typewriter, Menlo, monospace",
			bgKind:   bgStampPaper, headerKind: hdrSplitBar, cardKind: cardStampPaper, emblem: emblemStampRing,
		}

	// 10. 緑黄色社会 — Channel U green broadcast TV & egg motif
	case "緑黄色社会", "リョクシャカ", "ryokuoushokushakai", "ryokushaka": // i18n:ignore artist identifier
		t = artistTheme{
			id: "ryokushaka", isDark: false,
			paper: ui.Hex("#FBF7EA"), paperAlt: ui.Hex("#F2EBD5"),
			ink: ui.Hex("#1E2A1E"), muted: ui.Hex("#536350"), subtle: ui.Hex("#758471"),
			line: ui.Hex("#DFD7BA"), lineStrong: ui.Hex("#2E6E3A"),
			headerBg: ui.Hex("#287236"), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.RGBA(255, 255, 255, 0.84), headerAccent: ui.Hex("#F5C518"),
			headerWeight: 800, headerTrack: -0.3,
			cardBg: ui.Hex("#FFFDF6"), cardBorder: ui.Hex("#2E6E3A"), cardShadow: ui.Hex("#2E6E3A"),
			cardInk: ui.Hex("#1E2A1E"), cardMuted: ui.Hex("#536350"), cardRadius: 18,
			cardGradA: ui.Hex("#3E9B4F"), cardGradB: ui.Hex("#D9A80E"),
			accent: ui.Hex("#2B7D3C"), accent2: ui.Hex("#F5C518"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#56CE6C"),
			displayFont: "SF Pro Rounded, Hiragino Maru Gothic ProN, sans-serif", displayWeight: 800, displayTrack: -0.5,
			watermark: "RYOKUSHAKA", watermarkFont: "SF Pro Rounded, sans-serif",
			uiFont: "SF Pro Rounded, Hiragino Maru Gothic ProN, sans-serif",
			bgKind: bgBroadcastGreen, headerKind: hdrChannelTV, cardKind: cardRetroTV, emblem: emblemEgg,
		}

	// 11. なとり — Deep-sea void, pixel mosaic, sharp 0px cards & constellation
	case "なとり", "natori":
		t = artistTheme{
			id: "natori", isDark: true,
			paper: ui.Hex("#050608"), paperAlt: ui.Hex("#0B1120"),
			ink: ui.Hex("#E6ECF5"), muted: ui.Hex("#9AA7BE"), subtle: ui.Hex("#637089"),
			line: ui.Hex("#1B2333"), lineStrong: ui.Hex("#4E86E8"),
			headerBg: ui.Hex("#050608"), headerFg: ui.Hex("#F0F4FA"), headerMuted: ui.Hex("#8A96AB"), headerAccent: ui.Hex("#9CC2FF"),
			headerWeight: 800, headerTrack: 0.4,
			cardBg: ui.Hex("#0A0E17"), cardBorder: ui.Hex("#1B2333"), cardShadow: ui.RGBA(26, 63, 143, 0.36),
			cardInk: ui.Hex("#E6ECF5"), cardMuted: ui.Hex("#9AA7BE"), cardRadius: 0,
			cardGradA: ui.Hex("#1A3F8F"), cardGradB: ui.Hex("#070B14"),
			accent: ui.Hex("#9CC2FF"), accent2: ui.Hex("#1A3F8F"), accentFg: ui.Hex("#050608"), dotColor: ui.Hex("#6CA0F2"),
			displayFont: "Hiragino Mincho ProN, Didot, serif", displayWeight: 800, displayTrack: 0.4,
			watermark: "natori", watermarkFont: "Menlo, monospace",
			bgKind: bgMidnightWaves, headerKind: hdrPixelDash, cardKind: cardSharpVoid, emblem: emblemConstellation,
		}

	// 12. 米津玄師 — Prussian blue gallery print & blueprint cross-grid (REISSUE RECORDS)
	case "米津玄師", "kenshiyonezu", "ハチ": // i18n:ignore artist identifier
		t = artistTheme{
			id: "yonezu", isDark: false,
			paper: ui.Hex("#F2F4F7"), paperAlt: ui.Hex("#E7EBF0"),
			ink: ui.Hex("#142436"), muted: ui.Hex("#4E5F73"), subtle: ui.Hex("#768699"),
			line: ui.Hex("#D2D9E2"), lineStrong: ui.Hex("#16324F"),
			headerBg: ui.Hex("#16324F"), headerFg: ui.Hex("#F4F7FA"), headerMuted: ui.Hex("#AEC0D4"), headerAccent: ui.Hex("#E56B55"),
			headerWeight: 700, headerTrack: 1.8,
			cardBg: ui.Hex("#FFFEFB"), cardBorder: ui.Hex("#16324F"), cardShadow: ui.RGBA(22, 50, 79, 0.14),
			cardInk: ui.Hex("#142436"), cardMuted: ui.Hex("#4E5F73"), cardRadius: 2,
			cardGradA: ui.Hex("#1E4570"), cardGradB: ui.Hex("#9E3A2A"),
			accent: ui.Hex("#B83B24"), accent2: ui.Hex("#16324F"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#6CA8DE"),
			displayFont: "Optima, Hiragino Mincho ProN, serif", displayWeight: 700, displayTrack: 2.0,
			watermark: "REISSUE", watermarkFont: "Copperplate, Optima, serif",
			bgKind: bgBlueprintGrid, headerKind: hdrMinimalLine, cardKind: cardGalleryPrint, emblem: emblemReissue,
		}

	// 13. YOASOBI — Electric vermilion / magenta synth horizon (yoasobi-music.jp)
	case "yoasobi", "ヨアソビ":
		t = artistTheme{
			id: "yoasobi", isDark: true,
			paper: ui.Hex("#090814"), paperAlt: ui.Hex("#120D24"),
			ink: ui.Hex("#F7F2FA"), muted: ui.Hex("#B2A4C4"), subtle: ui.Hex("#7A6D8C"),
			line: ui.Hex("#271F40"), lineStrong: ui.Hex("#FF2E88"),
			headerBg: ui.Hex("#120A22"), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.Hex("#C5B4D9"), headerAccent: ui.Hex("#FF4500"),
			headerWeight: 800, headerTrack: 1.2,
			cardBg: ui.Hex("#120E24"), cardBorder: ui.Hex("#52265F"), cardShadow: ui.RGBA(255, 46, 136, 0.36),
			cardInk: ui.Hex("#F7F2FA"), cardMuted: ui.Hex("#B2A4C4"), cardRadius: 10,
			cardGradA: ui.Hex("#FF4500"), cardGradB: ui.Hex("#8B1C62"),
			accent: ui.Hex("#FF5533"), accent2: ui.Hex("#FF2E88"), accentFg: ui.Hex("#090814"), dotColor: ui.Hex("#FF5C8A"),
			displayFont: "Avenir Next Condensed, Hiragino Sans, sans-serif", displayWeight: 800, displayTrack: 1.0, displayItalic: true,
			watermark: "YOASOBI", watermarkFont: "Avenir Next Condensed, sans-serif",
			bgKind: bgSynthGrid, headerKind: hdrNeonLaser, cardKind: cardNeonScreen, emblem: emblemNeonSlash,
		}

	// 14. back number — Authentic "a letter" ruled notebook stationery with red margin line
	case "backnumber", "バックナンバー":
		t = artistTheme{
			id: "backnumber", isDark: false,
			paper: ui.Hex("#F6F3EC"), paperAlt: ui.Hex("#ECE6D9"),
			ink: ui.Hex("#1E2A44"), muted: ui.Hex("#59637D"), subtle: ui.Hex("#7F889E"),
			line: ui.Hex("#DDD6C8"), lineStrong: ui.Hex("#1E2A44"),
			headerBg: ui.Hex("#1E2A44"), headerFg: ui.Hex("#F6F3EC"), headerMuted: ui.Hex("#B8C1D6"), headerAccent: ui.Hex("#C9553F"),
			headerWeight: 600, headerTrack: 1.0,
			cardBg: ui.Hex("#FFFDF8"), cardBorder: ui.Hex("#DDD6C8"), cardShadow: ui.RGBA(30, 42, 68, 0.22),
			cardInk: ui.Hex("#1E2A44"), cardMuted: ui.Hex("#59637D"), cardRadius: 3,
			cardGradA: ui.Hex("#1E2A44"), cardGradB: ui.Hex("#6C8EBF"),
			accent: ui.Hex("#2D4D82"), accent2: ui.Hex("#C9553F"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#7CA0D6"),
			displayFont: "Avenir Next, Hiragino Mincho ProN, sans-serif", displayWeight: 600, displayTrack: 0.8,
			watermark: "back number", watermarkFont: "Avenir Next, sans-serif",
			bgKind: bgNotebookStationery, headerKind: hdrNotebookNavy, cardKind: cardNotebookSlip, emblem: emblemFoldedNote,
		}

	// 15. 星野源 — Authentic "YELLOW" lit dance-floor checkerboard & solid yellow offset cards
	case "星野源", "genhoshino": // i18n:ignore artist identifier
		t = artistTheme{
			id: "hoshinogen", isDark: false,
			paper: ui.Hex("#FFF8E1"), paperAlt: ui.Hex("#F5EAC2"),
			ink: ui.Hex("#1B1A17"), muted: ui.Hex("#655C4B"), subtle: ui.Hex("#8B806B"),
			line: ui.Hex("#EADFB8"), lineStrong: ui.Hex("#1B1A17"),
			headerBg: ui.Hex("#F6C21C"), headerFg: ui.Hex("#1B1A17"), headerMuted: ui.Hex("#4A3D14"), headerAccent: ui.Hex("#1B1A17"),
			headerWeight: 900, headerTrack: 0.4,
			cardBg: ui.Hex("#FFFFFF"), cardBorder: ui.Hex("#1B1A17"), cardShadow: ui.Hex("#F6C21C"),
			cardInk: ui.Hex("#1B1A17"), cardMuted: ui.Hex("#655C4B"), cardRadius: 4,
			cardGradA: ui.Hex("#F6C21C"), cardGradB: ui.Hex("#C73623"),
			accent: ui.Hex("#C73623"), accent2: ui.Hex("#F6C21C"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#F6C21C"),
			displayFont: "Futura, Hiragino Sans, sans-serif", displayWeight: 900, displayTrack: -0.4,
			watermark: "YELLOW", watermarkFont: "Futura, sans-serif",
			bgKind: bgYellowDots, headerKind: hdrYellowTiles, cardKind: cardYellowOffset, emblem: emblemMusicNotes,
		}

	// 16. Aimer — Twilight velvet & silver-blue moonbeam
	case "aimer", "エメ":
		t = artistTheme{
			id: "aimer", isDark: true,
			paper: ui.Hex("#0D1120"), paperAlt: ui.Hex("#141B30"),
			ink: ui.Hex("#E7EEF7"), muted: ui.Hex("#99ABC4"), subtle: ui.Hex("#677790"),
			line: ui.Hex("#232E4A"), lineStrong: ui.Hex("#8EB0D9"),
			headerBg: ui.Hex("#12182C"), headerFg: ui.Hex("#EDF3FA"), headerMuted: ui.Hex("#9EB0C8"), headerAccent: ui.Hex("#8EB0D9"),
			headerWeight: 600, headerTrack: 1.8,
			cardBg: ui.Hex("#131A2E"), cardBorder: ui.Hex("#2F3E63"), cardShadow: ui.RGBA(107, 142, 182, 0.24),
			cardInk: ui.Hex("#E7EEF7"), cardMuted: ui.Hex("#99ABC4"), cardRadius: 0,
			cardGradA: ui.Hex("#365380"), cardGradB: ui.Hex("#101729"),
			accent: ui.Hex("#9CC0EA"), accent2: ui.Hex("#6B8EB6"), accentFg: ui.Hex("#0D1120"), dotColor: ui.Hex("#8AB4E6"),
			displayFont: "Avenir Next Condensed, Hiragino Mincho ProN, sans-serif", displayWeight: 600, displayTrack: 1.8,
			watermark: "Aimer", watermarkFont: "Avenir Next Condensed, sans-serif",
			bgKind: bgStarfieldBlue, headerKind: hdrGoldLine, cardKind: cardGoldInvite, emblem: emblemCrescent,
		}

	// 17. 優里 — Dried-flower kraft & espresso split header
	case "優里", "yuuri": // i18n:ignore artist identifier
		t = artistTheme{
			id: "yuuri", isDark: false,
			paper: ui.Hex("#F5EDE2"), paperAlt: ui.Hex("#EBE0D0"),
			ink: ui.Hex("#2C1E16"), muted: ui.Hex("#6E594C"), subtle: ui.Hex("#927B6C"),
			line: ui.Hex("#D9CBB8"), lineStrong: ui.Hex("#5C3D2E"),
			headerBg: ui.Hex("#5C3D2E"), headerFg: ui.Hex("#FDF7F0"), headerMuted: ui.Hex("#E1CDBE"), headerAccent: ui.Hex("#E8AC63"),
			headerWeight: 700, headerTrack: 0.8,
			cardBg: ui.Hex("#FCF8F2"), cardBorder: ui.Hex("#5C3D2E"), cardShadow: ui.RGBA(92, 61, 46, 0.18),
			cardInk: ui.Hex("#2C1E16"), cardMuted: ui.Hex("#6E594C"), cardRadius: 2,
			cardGradA: ui.Hex("#8C5835"), cardGradB: ui.Hex("#3B2418"),
			accent: ui.Hex("#8F5519"), accent2: ui.Hex("#D99B52"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#E5A85E"),
			displayFont: "Baskerville, Hiragino Mincho ProN, serif", displayWeight: 700, displayTrack: 0.8,
			watermark: "YUURI", watermarkFont: "Baskerville, serif",
			bgKind: bgStampPaper, headerKind: hdrSplitBar, cardKind: cardStampPaper, emblem: emblemBrushCircle,
		}

	// 18. milet — Authentic milet.jp slate-teal #556D77 + Baskerville italic
	case "milet", "ミレイ":
		t = artistTheme{
			id: "milet", isDark: true,
			paper: ui.Hex("#10171B"), paperAlt: ui.Hex("#162026"),
			ink: ui.Hex("#EDF3F5"), muted: ui.Hex("#9CB2BC"), subtle: ui.Hex("#6B828C"),
			line: ui.Hex("#283942"), lineStrong: ui.Hex("#8BB3C2"),
			headerBg: ui.Hex("#141E24"), headerFg: ui.Hex("#F2F7F9"), headerMuted: ui.Hex("#9CB2BC"), headerAccent: ui.Hex("#8BB3C2"),
			headerWeight: 400, headerTrack: 1.2,
			cardBg: ui.Hex("#162026"), cardBorder: ui.Hex("#334A55"), cardShadow: ui.RGBA(85, 109, 119, 0.32),
			cardInk: ui.Hex("#EDF3F5"), cardMuted: ui.Hex("#9CB2BC"), cardRadius: 0,
			cardGradA: ui.Hex("#556D77"), cardGradB: ui.Hex("#131C21"),
			accent: ui.Hex("#95C0D0"), accent2: ui.Hex("#556D77"), accentFg: ui.Hex("#10171B"), dotColor: ui.Hex("#83B4C6"),
			displayFont: "Baskerville, Hiragino Mincho ProN, serif", displayWeight: 400, displayTrack: 1.0, displayItalic: true,
			watermark: "milet", watermarkFont: "Baskerville, serif",
			bgKind: bgSlateMist, headerKind: hdrGoldLine, cardKind: cardGoldInvite, emblem: emblemSlateCrest,
		}

	// 19. あたらよ — 3AM indigo & periwinkle dusk
	case "あたらよ", "atarayo":
		t = artistTheme{
			id: "atarayo", isDark: true,
			paper: ui.Hex("#0D0E1A"), paperAlt: ui.Hex("#14162A"),
			ink: ui.Hex("#EBECF7"), muted: ui.Hex("#9EA3C7"), subtle: ui.Hex("#6B7094"),
			line: ui.Hex("#242847"), lineStrong: ui.Hex("#818CF8"),
			headerBg: ui.Hex("#121324"), headerFg: ui.Hex("#F0F1FB"), headerMuted: ui.Hex("#A5AACE"), headerAccent: ui.Hex("#818CF8"),
			headerWeight: 400, headerTrack: 2.0,
			cardBg: ui.Hex("#141628"), cardBorder: ui.Hex("#303666"), cardShadow: ui.RGBA(129, 140, 248, 0.34),
			cardInk: ui.Hex("#EBECF7"), cardMuted: ui.Hex("#9EA3C7"), cardRadius: 10,
			cardGradA: ui.Hex("#4B55B8"), cardGradB: ui.Hex("#12142B"),
			accent: ui.Hex("#9EA7FF"), accent2: ui.Hex("#6366F1"), accentFg: ui.Hex("#0D0E1A"), dotColor: ui.Hex("#939CFF"),
			displayFont: "Hiragino Mincho ProN, Didot, serif", displayWeight: 300, displayTrack: 2.6,
			watermark: "ATARAYO", watermarkFont: "Didot, serif",
			bgKind: bgRainDusk, headerKind: hdrNeonLaser, cardKind: cardNeonScreen, emblem: emblemDawnHorizon,
		}

	// 20. 『ユイカ』 — Soft sketchbook blush & notebook lines (栞)
	case "ユイカ", "yuika":
		t = artistTheme{
			id: "yuika", isDark: false,
			paper: ui.Hex("#FDF7F7"), paperAlt: ui.Hex("#F7ECEE"),
			ink: ui.Hex("#382328"), muted: ui.Hex("#7B5D64"), subtle: ui.Hex("#9E8087"),
			line: ui.Hex("#EBD6DA"), lineStrong: ui.Hex("#C86D7C"),
			headerBg: ui.Hex("#E88D9A"), headerFg: ui.Hex("#2E161C"), headerMuted: ui.Hex("#562A34"), headerAccent: ui.Hex("#FFFFFF"),
			headerWeight: 600, headerTrack: 0.6,
			cardBg: ui.Hex("#FFFFFF"), cardBorder: ui.Hex("#E8CCD1"), cardShadow: ui.RGBA(200, 109, 124, 0.22),
			cardInk: ui.Hex("#382328"), cardMuted: ui.Hex("#7B5D64"), cardRadius: 20,
			cardGradA: ui.Hex("#E07C8D"), cardGradB: ui.Hex("#7D4B5E"),
			accent: ui.Hex("#AD4357"), accent2: ui.Hex("#F3B4BE"), accentFg: ui.Hex("#FFFFFF"), dotColor: ui.Hex("#F39AA9"),
			displayFont: "Bradley Hand, Hiragino Maru Gothic ProN, sans-serif", displayWeight: 600, displayTrack: 0.8,
			watermark: "YUIKA", watermarkFont: "Bradley Hand, sans-serif",
			uiFont: "SF Pro Rounded, Hiragino Maru Gothic ProN, sans-serif",
			bgKind: bgNotebookLines, headerKind: hdrWhiteLoops, cardKind: cardIridescentPill, emblem: emblemBookmark,
		}

	// 21. 美波 — Timesick Traveler dusk night sky, maple red & water reflection
	case "美波", "minami": // i18n:ignore artist identifier
		t = artistTheme{
			id: "minami", isDark: true,
			paper: ui.Hex("#0E1532"), paperAlt: ui.Hex("#151E42"),
			ink: ui.Hex("#F3F0EA"), muted: ui.Hex("#B8C1DA"), subtle: ui.Hex("#818CAD"),
			line: ui.Hex("#28325E"), lineStrong: ui.Hex("#F3A27A"),
			headerBg: ui.Hex("#0E1532"), headerFg: ui.Hex("#F3F0EA"), headerMuted: ui.Hex("#AAB3CE"), headerAccent: ui.Hex("#E2412E"),
			headerWeight: 600, headerTrack: 1.0,
			cardBg: ui.Hex("#151E42"), cardBorder: ui.Hex("#28325E"), cardShadow: ui.RGBA(243, 162, 122, 0.22),
			cardInk: ui.Hex("#F3F0EA"), cardMuted: ui.Hex("#B8C1DA"), cardRadius: 12,
			cardGradA: ui.Hex("#2B4B97"), cardGradB: ui.Hex("#A83B32"),
			accent: ui.Hex("#F3A27A"), accent2: ui.Hex("#E2412E"), accentFg: ui.Hex("#0E1532"), dotColor: ui.Hex("#F3A27A"),
			displayFont: "Hiragino Mincho ProN, Baskerville, serif", displayWeight: 600, displayTrack: 0.6,
			displayGlow: ui.RGBA(243, 162, 122, 0.35),
			watermark:   "minami", watermarkFont: "Snell Roundhand, Brush Script MT, cursive",
			bgKind: bgDuskWater, headerKind: hdrDuskSky, cardKind: cardNeonScreen, emblem: emblemMapleLeaf,
		}

	// Fallback deterministic custom artist world derived from fallbackCol.
	default:
		col := fallbackCol
		if col.A == 0 {
			col = theme.LiveCoral
		}
		dark := theme.Luminance(col) < 0.34
		if dark {
			t = artistTheme{
				id: "custom-dark", isDark: true,
				paper: col.Mix(ui.Hex("#0A0B0E"), 0.86), paperAlt: col.Mix(ui.Hex("#121318"), 0.80),
				ink: ui.Hex("#F2F0EB"), muted: ui.Hex("#A8A49E"), subtle: ui.Hex("#73706A"),
				line: ui.RGBA(255, 255, 255, 0.10), lineStrong: col.Mix(ui.RGB(255, 255, 255), 0.35),
				headerBg: col.Mix(ui.Hex("#08090C"), 0.72), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.RGBA(255, 255, 255, 0.72), headerAccent: theme.StageAccent(col),
				cardBg: ui.RGBA(22, 22, 28, 0.90), cardBorder: col.Mix(ui.Hex("#3A3A44"), 0.55), cardShadow: col.Alpha(0.28),
				cardInk: ui.Hex("#F2F0EB"), cardMuted: ui.Hex("#A8A49E"), cardRadius: 10,
				cardGradA: col.Mix(ui.Hex("#20202A"), 0.25), cardGradB: ui.Hex("#0C0C12"),
				accent: theme.StageAccent(col), accent2: col, dotColor: theme.StageAccent(col),
				displayFont: "Futura, Hiragino Sans, sans-serif", displayWeight: 800, displayTrack: -0.4,
				watermark: "LIVE", watermarkFont: "Futura, sans-serif",
				bgKind: bgAmberFilm, headerKind: hdrMinimalLine, cardKind: cardNeonScreen, emblem: emblemDefault,
			}
		} else {
			t = artistTheme{
				id: "custom-light", isDark: false,
				paper: col.Mix(ui.Hex("#FAF8F4"), 0.90), paperAlt: col.Mix(ui.Hex("#F2EDE4"), 0.84),
				ink: ui.Hex("#1D1B19"), muted: ui.Hex("#635E58"), subtle: ui.Hex("#8B847C"),
				line: col.Mix(ui.Hex("#D4CEC4"), 0.75), lineStrong: col.Mix(ui.Hex("#1D1B19"), 0.45),
				headerBg: col.Mix(ui.Hex("#1E1D1B"), 0.12), headerFg: ui.Hex("#FFFFFF"), headerMuted: ui.RGBA(255, 255, 255, 0.80), headerAccent: ui.Hex("#FFFFFF"),
				cardBg: ui.Hex("#FFFFFF"), cardBorder: col.Mix(ui.Hex("#1D1B19"), 0.45), cardShadow: col.Alpha(0.20),
				cardInk: ui.Hex("#1D1B19"), cardMuted: ui.Hex("#635E58"), cardRadius: 12,
				cardGradA: col, cardGradB: col.Mix(ui.Hex("#1C1A18"), 0.65),
				accent: col.Mix(ui.Hex("#1D1B19"), 0.25), accent2: col, dotColor: theme.StageAccent(col),
				displayFont: "Futura, Hiragino Sans, sans-serif", displayWeight: 800, displayTrack: -0.4,
				watermark: "LIVE", watermarkFont: "Futura, sans-serif",
				bgKind: bgGoldHaze, headerKind: hdrMinimalLine, cardKind: cardGalleryPrint, emblem: emblemDefault,
			}
		}
	}
	makeSemanticPalette(&t)
	return t
}

// drawArtistEmblem draws a crisp vector emblem inspired by each artist's official site / jpopfans motif.
func drawArtistEmblem(p *ui.Painter, r ui.Rect, t artistTheme) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	u := min(r.W, r.H) // unit size
	switch t.emblem {
	case emblemMustardSplash:
		// Official髭男dism mustard bear/paint-splash silhouette (two round ears + splash body + drip dot).
		col := ui.Hex("#D4A21E")
		p.Fill(ui.Rect{X: cx - u*0.42, Y: cy - u*0.40, W: u * 0.30, H: u * 0.30}, col, u*0.15)
		p.Fill(ui.Rect{X: cx + u*0.12, Y: cy - u*0.40, W: u * 0.30, H: u * 0.30}, col, u*0.15)
		p.Fill(ui.Rect{X: cx - u*0.40, Y: cy - u*0.24, W: u * 0.80, H: u * 0.64}, col, u*0.30)
		p.Fill(ui.Rect{X: cx + u*0.24, Y: cy + u*0.26, W: u * 0.16, H: u * 0.24}, col, u*0.08)
		p.Fill(ui.Rect{X: cx - u*0.30, Y: cy + u*0.32, W: u * 0.12, H: u * 0.16}, col, u*0.06)

	case emblemBulb:
		// ZUTOMAYO glowing bare hanging bulb.
		glow := ui.Hex("#F2B233").Alpha(0.35)
		p.FillRadialGradient(ui.Rect{X: cx - u*0.5, Y: cy - u*0.5, W: u, H: u}, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.45},
			Radius: u * 0.5,
			Stops: []ui.GradientStop{
				{Color: glow, At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, u*0.5)
		p.Line(cx, r.Y, cx, cy-u*0.26, max(1, u*0.08), ui.Hex("#1E1712"))
		p.Fill(ui.Rect{X: cx - u*0.13, Y: cy - u*0.26, W: u * 0.26, H: u * 0.13}, ui.Hex("#1E1712"), u*0.03)
		bulb := ui.Rect{X: cx - u*0.24, Y: cy - u*0.16, W: u * 0.48, H: u * 0.52}
		p.Fill(bulb, ui.Hex("#FFE07A"), u*0.24)
		p.Stroke(bulb, ui.Hex("#1E1712"), u*0.24, max(1, u*0.08))
		p.Fill(ui.Rect{X: cx - u*0.08, Y: cy + u*0.02, W: u * 0.16, H: u * 0.12}, ui.Hex("#FFFFFF").Alpha(0.8), u*0.06)

	case emblemStarburst:
		// Vaundy tilted 8-point green starburst sticker.
		p.Transform(ui.Rotation(12), cx, cy, func() {
			var sp ui.Path
			const pts = 16
			for i := 0; i < pts; i++ {
				ang := float64(i) * math.Pi / 8.0
				rad := u * 0.46
				if i%2 == 1 {
					rad = u * 0.24
				}
				x := cx + rad*float32(math.Cos(ang))
				y := cy + rad*float32(math.Sin(ang))
				if i == 0 {
					sp.MoveTo(x, y)
				} else {
					sp.LineTo(x, y)
				}
			}
			sp.Close()
			p.FillPath(&sp, ui.Hex("#5FAE7A"))
			p.StrokePath(&sp, max(0.8, u*0.05), ui.Hex("#1A1A17"))
		})

	case emblemSprayDot:
		// King Gnu signal-red spray-paint dot + mist halo + flecks.
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: u * 0.52,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#D7261E").Alpha(0.55), At: 0},
				{Color: ui.Hex("#D7261E").Alpha(0.18), At: 0.6},
				{Color: ui.Transparent, At: 1},
			},
		}, u*0.5)
		p.Fill(ui.Rect{X: cx - u*0.24, Y: cy - u*0.24, W: u * 0.48, H: u * 0.48}, ui.Hex("#D7261E"), u*0.24)
		p.Fill(ui.Rect{X: cx + u*0.26, Y: cy - u*0.30, W: u * 0.11, H: u * 0.11}, ui.Hex("#D7261E").Alpha(0.8), u*0.055)
		p.Fill(ui.Rect{X: cx - u*0.36, Y: cy + u*0.22, W: u * 0.09, H: u * 0.09}, ui.Hex("#D7261E").Alpha(0.65), u*0.045)

	case emblemBlueSpark:
		// Ado glowing 4-point blue star spark.
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: u * 0.52,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#5C7CFF").Alpha(0.55), At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, u*0.5)
		var sp ui.Path
		rad := u * 0.44
		sp.MoveTo(cx, cy-rad).LineTo(cx+rad*0.24, cy-rad*0.24).
			LineTo(cx+rad, cy).LineTo(cx+rad*0.24, cy+rad*0.24).
			LineTo(cx, cy+rad).LineTo(cx-rad*0.24, cy+rad*0.24).
			LineTo(cx-rad, cy).LineTo(cx-rad*0.24, cy-rad*0.24).Close()
		p.FillPath(&sp, ui.Hex("#9FB4FF"))

	case emblemSparkle:
		// Mrs. GREEN APPLE pastel pink sparkle + apple green accent dot.
		var sp ui.Path
		rad := u * 0.42
		sp.MoveTo(cx, cy-rad).LineTo(cx+rad*0.28, cy-rad*0.28).
			LineTo(cx+rad, cy).LineTo(cx+rad*0.28, cy+rad*0.28).
			LineTo(cx, cy+rad).LineTo(cx-rad*0.28, cy+rad*0.28).
			LineTo(cx-rad, cy).LineTo(cx-rad*0.28, cy-rad*0.28).Close()
		p.FillPath(&sp, ui.Hex("#FF9BC8"))
		p.Fill(ui.Rect{X: cx + u*0.22, Y: cy - u*0.36, W: u * 0.16, H: u * 0.16}, ui.Hex("#A6DA22"), u*0.08)

	case emblemLightPoint:
		// ヨルシカ soft warm peach radial point of light with subtle slate ring for light-ground legibility.
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: u * 0.5,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#FFD1A1").Alpha(0.95), At: 0},
				{Color: ui.Hex("#FFE2C4").Alpha(0.65), At: 0.45},
				{Color: ui.Hex("#FFE2C4").Alpha(0.0), At: 1},
			},
		}, u*0.5)
		p.Stroke(ui.Rect{X: cx - u*0.26, Y: cy - u*0.26, W: u * 0.52, H: u * 0.52}, ui.Hex("#5F7188").Alpha(0.65), u*0.26, max(1, u*0.07))
		p.Fill(ui.Rect{X: cx - u*0.14, Y: cy - u*0.14, W: u * 0.28, H: u * 0.28}, ui.Hex("#5F7188").Alpha(0.85), u*0.14)

	case emblemGoldDiamond:
		// 藤井風 rotated 45° gold hairline + solid inner diamond.
		p.Transform(ui.Rotation(45), cx, cy, func() {
			p.Stroke(ui.Rect{X: cx - u*0.28, Y: cy - u*0.28, W: u * 0.56, H: u * 0.56}, ui.Hex("#C9A55C"), 0, max(1, u*0.07))
			p.Fill(ui.Rect{X: cx - u*0.13, Y: cy - u*0.13, W: u * 0.26, H: u * 0.26}, ui.Hex("#D9B872"), 0)
		})

	case emblemStampRing:
		// RADWIMPS tilted dashed rubber-stamp seal.
		p.Transform(ui.Rotation(-12), cx, cy, func() {
			ring := ui.Rect{X: cx - u*0.38, Y: cy - u*0.38, W: u * 0.76, H: u * 0.76}
			p.StrokeDashed(ring, ui.Hex("#C8452A"), u*0.38, max(1.2, u*0.09))
			p.Fill(ui.Rect{X: cx - u*0.12, Y: cy - u*0.12, W: u * 0.24, H: u * 0.24}, ui.Hex("#1F4E57"), u*0.12)
		})

	case emblemEgg:
		// 緑黄色社会 yolk-yellow 『あたまご』 oval egg with deep green border.
		egg := ui.Rect{X: cx - u*0.30, Y: cy - u*0.38, W: u * 0.60, H: u * 0.76}
		p.Fill(egg, ui.Hex("#F5C518"), u*0.34)
		p.Stroke(egg, ui.Hex("#2E6E3A"), u*0.34, max(1.1, u*0.09))
		p.Fill(ui.Rect{X: cx - u*0.11, Y: cy - u*0.18, W: u * 0.14, H: u * 0.14}, ui.RGBA(255, 255, 255, 0.7), u*0.07)

	case emblemConstellation:
		// なとり 3-dot connected constellation + tiny pixel square.
		c1 := ui.Hex("#9CC2FF")
		p1x, p1y := cx-u*0.32, cy+u*0.24
		p2x, p2y := cx+u*0.02, cy-u*0.26
		p3x, p3y := cx+u*0.34, cy+u*0.08
		p.Line(p1x, p1y, p2x, p2y, max(0.9, u*0.06), c1.Alpha(0.72))
		p.Line(p2x, p2y, p3x, p3y, max(0.9, u*0.06), c1.Alpha(0.72))
		p.Fill(ui.Rect{X: p1x - u*0.08, Y: p1y - u*0.08, W: u * 0.16, H: u * 0.16}, c1, u*0.08)
		p.Fill(ui.Rect{X: p2x - u*0.10, Y: p2y - u*0.10, W: u * 0.20, H: u * 0.20}, ui.RGB(255, 255, 255), u*0.10)
		p.Fill(ui.Rect{X: p3x - u*0.08, Y: p3y - u*0.08, W: u * 0.16, H: u * 0.16}, ui.Hex("#4E86E8"), 0)

	case emblemReissue:
		// 米津玄師 REISSUE geometric diamond + vermilion dot.
		frameCol := t.lineStrong
		if r.W <= 18 {
			frameCol = ui.Hex("#AEC0D4")
		}
		p.Transform(ui.Rotation(45), cx, cy, func() {
			p.Stroke(ui.Rect{X: cx - u*0.30, Y: cy - u*0.30, W: u * 0.60, H: u * 0.60}, frameCol, 0, max(1.1, u*0.08))
		})
		p.Fill(ui.Rect{X: cx - u*0.14, Y: cy - u*0.14, W: u * 0.28, H: u * 0.28}, ui.Hex("#E55A3E"), u*0.14)

	case emblemNeonSlash:
		// YOASOBI tilted dual electric slash bars.
		p.Transform(ui.Rotation(-22), cx, cy, func() {
			p.Fill(ui.Rect{X: cx - u*0.26, Y: cy - u*0.38, W: u * 0.18, H: u * 0.76}, ui.Hex("#FF4500"), u*0.04)
			p.Fill(ui.Rect{X: cx + u*0.06, Y: cy - u*0.32, W: u * 0.18, H: u * 0.64}, ui.Hex("#FF2E88"), u*0.04)
		})

	case emblemFoldedNote:
		// back number "a letter" folded writing-paper sheet.
		sheet := ui.Rect{X: cx - u*0.30, Y: cy - u*0.38, W: u * 0.60, H: u * 0.76}
		p.Fill(sheet, ui.Hex("#FFFDF8"), u*0.04)
		p.Stroke(sheet, ui.Hex("#1E2A44"), u*0.04, max(1, u*0.07))
		p.Line(cx-u*0.18, cy-u*0.10, cx+u*0.18, cy-u*0.10, max(0.8, u*0.05), ui.Hex("#C9553F").Alpha(0.75))
		p.Line(cx-u*0.18, cy+u*0.06, cx+u*0.14, cy+u*0.06, max(0.8, u*0.05), ui.Hex("#6C8EBF"))
		p.Line(cx-u*0.18, cy+u*0.20, cx+u*0.08, cy+u*0.20, max(0.8, u*0.05), ui.Hex("#6C8EBF"))

	case emblemMusicNotes:
		// 星野源 bold beamed eighth-note pair (♪).
		c1 := ui.Hex("#1B1A17")
		if theme.Luminance(t.headerBg) < 0.25 && r.W <= 18 {
			c1 = ui.Hex("#F6C21C")
		}
		p.Fill(ui.Rect{X: cx - u*0.34, Y: cy + u*0.10, W: u * 0.26, H: u * 0.20}, c1, u*0.10)
		p.Fill(ui.Rect{X: cx + u*0.08, Y: cy + u*0.02, W: u * 0.26, H: u * 0.20}, c1, u*0.10)
		p.Line(cx-u*0.10, cy+u*0.14, cx-u*0.10, cy-u*0.32, max(1.2, u*0.09), c1)
		p.Line(cx+u*0.32, cy+u*0.06, cx+u*0.32, cy-u*0.38, max(1.2, u*0.09), c1)
		p.Line(cx-u*0.12, cy-u*0.32, cx+u*0.34, cy-u*0.38, max(2, u*0.13), c1)

	case emblemCrescent:
		// Aimer silver-blue crescent moon + tiny star speck.
		p.Fill(ui.Rect{X: cx - u*0.30, Y: cy - u*0.32, W: u * 0.60, H: u * 0.64}, ui.Hex("#A8C8EE"), u*0.31)
		cut := t.paper
		if r.W <= 18 {
			cut = ui.Hex("#101422")
		}
		p.Fill(ui.Rect{X: cx - u*0.12, Y: cy - u*0.36, W: u * 0.50, H: u * 0.56}, cut, u*0.26)
		p.Fill(ui.Rect{X: cx + u*0.18, Y: cy - u*0.24, W: u * 0.14, H: u * 0.14}, ui.RGB(255, 255, 255), u*0.07)

	case emblemBrushCircle:
		// 優里 warm amber open brush ring.
		var arc ui.Path
		const steps = 18
		rad := u * 0.34
		for i := 0; i <= steps; i++ {
			ang := -0.4 + float64(i)/float64(steps)*math.Pi*1.75
			x := cx + rad*float32(math.Cos(ang))
			y := cy + rad*float32(math.Sin(ang))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		p.StrokePath(&arc, max(1.8, u*0.14), ui.Hex("#D99B52"))

	case emblemSlateCrest:
		// milet misty slate-teal double diamond crest.
		p.Transform(ui.Rotation(45), cx, cy, func() {
			p.Stroke(ui.Rect{X: cx - u*0.30, Y: cy - u*0.30, W: u * 0.60, H: u * 0.60}, ui.Hex("#8BB3C2"), 0, max(1, u*0.07))
			p.Stroke(ui.Rect{X: cx - u*0.16, Y: cy - u*0.16, W: u * 0.32, H: u * 0.32}, ui.Hex("#EDF3F5"), 0, max(0.9, u*0.06))
		})

	case emblemDawnHorizon:
		// あたらよ 3AM horizon glow + periwinkle half-sun.
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.65},
			Radius: u * 0.45,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#818CF8").Alpha(0.55), At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, 0)
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: cy + u*0.16}, 0, func() {
			p.Fill(ui.Rect{X: cx - u*0.24, Y: cy - u*0.06, W: u * 0.48, H: u * 0.48}, ui.Hex("#A5AEFF"), u*0.24)
		})
		p.Line(cx-u*0.42, cy+u*0.16, cx+u*0.42, cy+u*0.16, max(1.1, u*0.07), ui.Hex("#EBECF7"))

	case emblemBookmark:
		// 『ユイカ』 notched ribbon bookmark (栞).
		var bm ui.Path
		bm.MoveTo(cx-u*0.20, cy-u*0.38).LineTo(cx+u*0.20, cy-u*0.38).
			LineTo(cx+u*0.20, cy+u*0.36).LineTo(cx, cy+u*0.18).
			LineTo(cx-u*0.20, cy+u*0.36).Close()
		p.FillPath(&bm, ui.Hex("#D47284"))

	case emblemMapleLeaf:
		// 美波 dusk maple-red stylized leaf + soft reflection speck.
		p.Transform(ui.Rotation(-18), cx, cy, func() {
			var lf ui.Path
			lf.MoveTo(cx, cy-u*0.40).LineTo(cx+u*0.28, cy-u*0.04).
				LineTo(cx+u*0.16, cy+u*0.22).LineTo(cx, cy+u*0.12).
				LineTo(cx-u*0.16, cy+u*0.22).LineTo(cx-u*0.28, cy-u*0.04).Close()
			p.FillPath(&lf, ui.Hex("#E2412E"))
		})
		p.Fill(ui.Rect{X: cx - u*0.10, Y: cy + u*0.28, W: u * 0.20, H: u * 0.08}, ui.Hex("#F3A27A").Alpha(0.75), u*0.04)

	default:
		p.Fill(ui.Rect{X: cx - u*0.22, Y: cy - u*0.22, W: u * 0.44, H: u * 0.44}, t.dotColor, u*0.22)
	}
}

// Procedural fixed background painters (bounded primitives; never >4096px ui.Path).

func drawThemeBackground(p *ui.Painter, r ui.Rect, t artistTheme) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	p.Clip(r, 0, func() {
		p.Fill(r, t.paper, 0)
		switch t.bgKind {
		case bgHoneycomb:
			p.FillGradient(r, ui.LinearGradient{
				Angle: 160,
				Stops: []ui.GradientStop{
					{Color: t.paperAlt.Alpha(0.55), At: 0},
					{Color: ui.Transparent, At: 0.55},
					{Color: ui.Hex("#C98A12").Alpha(0.08), At: 1},
				},
			}, 0)
			hexCol := ui.Hex("#C98A12").Alpha(0.14)
			const rad = float32(22)
			dx := float32(rad * 1.5)
			dy := float32(rad * 1.73205)
			maxCols := min(int(r.W/dx)+2, 56)
			maxRows := min(int(r.H/dy)+2, 42)
			for col := 0; col <= maxCols; col++ {
				cx := r.X + float32(col)*dx
				offY := float32(0)
				if col%2 == 1 {
					offY = dy / 2
				}
				for row := 0; row <= maxRows; row++ {
					cy := r.Y + float32(row)*dy + offY
					var hp ui.Path
					for i := 0; i <= 3; i++ {
						ang := float64(i) * math.Pi / 3.0
						vx := cx + rad*float32(math.Cos(ang))
						vy := cy + rad*float32(math.Sin(ang))
						if i == 0 {
							hp.MoveTo(vx, vy)
						} else {
							hp.LineTo(vx, vy)
						}
					}
					p.StrokePath(&hp, 0.9, hexCol)
				}
			}

		case bgPegboard:
			p.FillGradient(r, ui.LinearGradient{
				Angle: 160,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#6DB987"), At: 0},
					{Color: ui.Hex("#5FAE7A"), At: 0.5},
					{Color: ui.Hex("#4D9A69"), At: 1},
				},
			}, 0)
			holeCol := ui.RGBA(20, 50, 30, 0.17)
			const step = float32(26)
			for y := r.Y + 13; y < r.Y+r.H; y += step {
				for x := r.X + 13; x < r.X+r.W; x += step {
					p.Fill(ui.Rect{X: x - 2.2, Y: y - 2.2, W: 4.4, H: 4.4}, holeCol, 2.2)
				}
			}

		case bgBarricadeGrain:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.14, Y: 0.10},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: t.accent2.Alpha(0.20), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			dotC := ui.RGBA(236, 232, 223, 0.04)
			for y := r.Y + 10; y < r.Y+r.H; y += 22 {
				for x := r.X + 10; x < r.X+r.W; x += 22 {
					p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, dotC, 0)
				}
			}

		case bgStarfieldBlue:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.5, Y: 0.02},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: t.accent2.Alpha(0.42), At: 0},
					{Color: t.accent2.Alpha(0.10), At: 0.52},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			drawSparks(p, r, t.accent.Alpha(0.36), 20)

		case bgGoldHaze:
			// Official髭男dism warm champagne-gold radial haze matching jpopfans.vercel.app/higedan.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.16, Y: 0.08},
				Radius: r.W * 0.62,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#E8C93A").Alpha(0.45), At: 0},
					{Color: ui.Hex("#F5E9B8").Alpha(0.26), At: 0.52},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.88, Y: 0.34},
				Radius: r.W * 0.46,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#D4A21E").Alpha(0.20), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgPastelWash:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.86, Y: 0.12},
				Radius: r.W * 0.48,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FF9BC8").Alpha(0.20), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.14, Y: 0.42},
				Radius: r.W * 0.48,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#8FD8FF").Alpha(0.20), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.62, Y: 0.88},
				Radius: r.W * 0.46,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#B9A6FF").Alpha(0.18), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgMorningBokeh:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.82, Y: 0.08},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FFE2C4").Alpha(0.56), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.14, Y: 0.82},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#D6E6F2").Alpha(0.44), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			bokehs := [][4]float32{
				{0.82, 0.20, 88, 0.18},
				{0.70, 0.36, 48, 0.14},
				{0.18, 0.70, 74, 0.16},
				{0.30, 0.20, 38, 0.14},
			}
			for _, bk := range bokehs {
				cx, cy, rad := r.X+r.W*bk[0], r.Y+r.H*bk[1], bk[2]
				col := ui.Hex("#FFE2C4").Alpha(bk[3])
				if bk[0] < 0.5 {
					col = ui.Hex("#D6E6F2").Alpha(bk[3])
				}
				p.FillRadialGradient(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, ui.RadialGradient{
					Center: ui.Point{X: 0.5, Y: 0.5},
					Radius: rad,
					Stops: []ui.GradientStop{
						{Color: col, At: 0},
						{Color: col.Alpha(bk[3] * 0.35), At: 0.7},
						{Color: ui.Transparent, At: 1},
					},
				}, rad)
			}

		case bgAmberFilm:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.5, Y: 0.0},
				Radius: r.W * 0.58,
				Stops: []ui.GradientStop{
					{Color: t.accent2.Alpha(0.36), At: 0},
					{Color: t.accent2.Alpha(0.10), At: 0.45},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgStampPaper:
			p.FillGradient(r, ui.LinearGradient{
				Angle: 160,
				Stops: []ui.GradientStop{
					{Color: ui.RGBA(255, 255, 255, 0.22), At: 0},
					{Color: ui.Transparent, At: 0.5},
					{Color: t.lineStrong.Alpha(0.06), At: 1},
				},
			}, 0)
			grainC := t.ink.Alpha(0.04)
			for y := r.Y + 8; y < r.Y+r.H; y += 18 {
				for x := r.X + 8; x < r.X+r.W; x += 26 {
					p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, grainC, 0)
				}
			}

		case bgBroadcastGreen:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.88, Y: 0.12},
				Radius: r.W * 0.45,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#F5C518").Alpha(0.22), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.12, Y: 0.88},
				Radius: r.W * 0.48,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#3E9B4F").Alpha(0.16), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgMidnightWaves:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.5, Y: 0.96},
				Radius: r.W * 0.62,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#1A3F8F").Alpha(0.46), At: 0},
					{Color: ui.Hex("#0B1D4A").Alpha(0.18), At: 0.5},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			drawSparks(p, r, ui.Hex("#E8F0FF").Alpha(0.32), 14)
			// Subtle pixel mosaic squares on the right edge (natori deep-sea motif).
			sqCol := ui.Hex("#4E86E8").Alpha(0.12)
			for i := 0; i < 12; i++ {
				px := r.X + r.W - 44 - float32((i%4)*18)
				py := r.Y + 42 + float32((i/4)*18)
				p.Fill(ui.Rect{X: px, Y: py, W: 10, H: 10}, sqCol.Alpha(0.06+float32(i%3)*0.04), 0)
			}
			// Faint constellation line right side.
			c1 := ui.Hex("#9CC2FF").Alpha(0.24)
			p.Line(r.X+r.W-170, r.Y+120, r.X+r.W-110, r.Y+76, 1, c1)
			p.Line(r.X+r.W-110, r.Y+76, r.X+r.W-52, r.Y+112, 1, c1)
			for _, pt := range [][2]float32{{170, 120}, {110, 76}, {52, 112}} {
				p.Fill(ui.Rect{X: r.X + r.W - pt[0] - 2.5, Y: r.Y + pt[1] - 2.5, W: 5, H: 5}, c1.Alpha(0.65), 2.5)
			}
			// Geometric wave lines near bottom.
			for wi := 0; wi < 3; wi++ {
				var wp ui.Path
				baseY := r.Y + r.H*0.80 + float32(wi)*18
				steps := 16
				for i := 0; i <= steps; i++ {
					frac := float32(i) / float32(steps)
					x := r.X + frac*r.W
					y := baseY + float32(math.Sin(float64(frac*5.5+float32(wi)*1.3)))*12
					if i == 0 {
						wp.MoveTo(x, y)
					} else {
						wp.LineTo(x, y)
					}
				}
				p.StrokePath(&wp, 1.1, ui.Hex("#78A9FF").Alpha(0.16-float32(wi)*0.03))
			}

		case bgBlueprintGrid:
			gridC := t.lineStrong.Alpha(0.08)
			for x := r.X; x < r.X+r.W; x += 36 {
				p.Line(x, r.Y, x, r.Y+r.H, 0.75, gridC)
			}
			for y := r.Y; y < r.Y+r.H; y += 36 {
				p.Line(r.X, y, r.X+r.W, y, 0.75, gridC)
			}

		case bgSynthGrid:
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.16, Y: 0.16},
				Radius: r.W * 0.55,
				Stops: []ui.GradientStop{
					{Color: t.accent2.Alpha(0.24), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.86, Y: 0.82},
				Radius: r.W * 0.55,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FF4500").Alpha(0.22), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			hl := t.accent2.Alpha(0.12)
			for i := 0; i < 6; i++ {
				y := r.Y + r.H*(0.72+float32(i)*0.045)
				p.Line(r.X, y, r.X+r.W, y, 0.8, hl)
			}

		case bgRainDusk:
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: t.accent2.Alpha(0.16), At: 0},
					{Color: ui.Transparent, At: 0.46},
					{Color: ui.RGBA(0, 0, 0, 0.22), At: 1},
				},
			}, 0)

		case bgVinylArcs:
			p.FillGradient(r, ui.LinearGradient{
				Angle: 160,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FFCC29").Alpha(0.18), At: 0},
					{Color: ui.Transparent, At: 0.5},
				},
			}, 0)
			arcC := t.ink.Alpha(0.06)
			cx, cy := r.X+r.W-60, r.Y+140
			for _, rad := range []float32{140, 190, 240, 290} {
				p.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, arcC, rad, 1)
			}

		case bgNotebookLines:
			ruleC := t.accent2.Alpha(0.18)
			for y := r.Y + 28; y < r.Y+r.H; y += 28 {
				p.Line(r.X, y, r.X+r.W, y, 0.8, ruleC)
			}
			p.Line(r.X+42, r.Y, r.X+42, r.Y+r.H, 1, t.accent.Alpha(0.14))

		case bgNotebookStationery:
			// back number "a letter" ruled notebook paper: 32pt horizontal navy rules + 46pt red margin line.
			ruleC := ui.RGBA(30, 42, 68, 0.09)
			for y := r.Y + 32; y < r.Y+r.H; y += 32 {
				p.Line(r.X, y, r.X+r.W, y, 1, ruleC)
			}
			p.Line(r.X+46, r.Y, r.X+46, r.Y+r.H, 1.2, ui.RGBA(201, 85, 63, 0.36))

		case bgYellowDots:
			// 星野源 "YELLOW" subtle staggered 22pt polka-dot dance-floor pattern.
			dotC := ui.RGBA(27, 26, 23, 0.08)
			const step = float32(22)
			row := 0
			for y := r.Y + 11; y < r.Y+r.H; y += step {
				off := float32(0)
				if row%2 == 1 {
					off = step / 2
				}
				for x := r.X + 11 + off; x < r.X+r.W; x += step {
					p.Fill(ui.Rect{X: x - 1.5, Y: y - 1.5, W: 3, H: 3}, dotC, 1.5)
				}
				row++
			}

		case bgDuskWater:
			// 美波 Timesick Traveler night sky + dusk coral horizon + drifting maple leaves & snow + water shimmer.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.72, Y: 0.16},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#F3A27A").Alpha(0.24), At: 0},
					{Color: ui.Hex("#2B4B97").Alpha(0.22), At: 0.45},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.18, Y: 0.85},
				Radius: r.W * 0.58,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#2B4B97").Alpha(0.32), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			// Subtle water-reflection horizontal shimmer lines near bottom.
			shim := ui.Hex("#F3A27A").Alpha(0.11)
			for i := 0; i < 5; i++ {
				y := r.Y + r.H*(0.76+float32(i)*0.045)
				span := r.W * (0.36 - float32(i)*0.04)
				sx := r.X + r.W*0.52 - span*0.5
				p.Line(sx, y, sx+span, y, 1, shim)
			}
			// Drifting snow specks & tiny maple-red leaf diamonds.
			for i := 0; i < 16; i++ {
				fx := float32((i*67+13)%97) / 97.0
				fy := float32((i*37+19)%83) / 83.0
				x, y := r.X+fx*r.W, r.Y+fy*r.H
				if i%4 == 0 {
					p.Transform(ui.Rotation(float32(i*25)), x, y, func() {
						p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, ui.Hex("#E2412E").Alpha(0.30), 1)
					})
				} else {
					p.Fill(ui.Rect{X: x - 1.5, Y: y - 1.5, W: 3, H: 3}, ui.RGBA(243, 240, 234, 0.24), 1.5)
				}
			}

		case bgSlateMist:
			// milet.jp #556D77 charcoal-slate misty radial glow.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.78, Y: 0.14},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#556D77").Alpha(0.38), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.18, Y: 0.72},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#8BB3C2").Alpha(0.14), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgTealHoneycomb:
			// アピクラ電機: warm ivory paper with teal-jade & antique-gold honeycomb cells.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.12, Y: 0.10},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#4B8E82").Alpha(0.14), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.88, Y: 0.86},
				Radius: r.W * 0.50,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#C8B872").Alpha(0.16), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			tealHex := ui.Hex("#4B8E82").Alpha(0.14)
			goldHex := ui.Hex("#C8B872").Alpha(0.16)
			const rad = float32(22)
			dx := float32(rad * 1.5)
			dy := float32(rad * 1.73205)
			maxCols := min(int(r.W/dx)+2, 56)
			maxRows := min(int(r.H/dy)+2, 42)
			for col := 0; col <= maxCols; col++ {
				cx := r.X + float32(col)*dx
				offY := float32(0)
				if col%2 == 1 {
					offY = dy / 2
				}
				for row := 0; row <= maxRows; row++ {
					cy := r.Y + float32(row)*dy + offY
					var hp ui.Path
					for i := 0; i <= 3; i++ {
						ang := float64(i) * math.Pi / 3.0
						vx := cx + rad*float32(math.Cos(ang))
						vy := cy + rad*float32(math.Sin(ang))
						if i == 0 {
							hp.MoveTo(vx, vy)
						} else {
							hp.LineTo(vx, vy)
						}
					}
					hc := tealHex
					if (col+row*3)%5 == 0 {
						hc = goldHex
					}
					p.StrokePath(&hp, 0.9, hc)
				}
			}

		case bgWovenLinen:
			// 文禍伝雷: soft Nara sage-linen weave with warm apricot-gold diagonal glow.
			p.FillGradient(r, ui.LinearGradient{
				Angle: 145,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#D8B282").Alpha(0.14), At: 0},
					{Color: ui.Transparent, At: 0.45},
					{Color: ui.Hex("#4E7443").Alpha(0.08), At: 1},
				},
			}, 0)
			weaveC := ui.Hex("#4E7443").Alpha(0.055)
			const step = float32(6)
			for y := r.Y; y < r.Y+r.H; y += step {
				p.Line(r.X, y, r.X+r.W, y, 0.7, weaveC)
			}
			for x := r.X; x < r.X+r.W; x += step {
				p.Line(x, r.Y, x, r.Y+r.H, 0.7, weaveC)
			}

		case bgShadowLantern:
			// Mrs. GREEN APPLE SHADOWS: pale emerald fog wash with soft cyan moonlight motes.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.84, Y: 0.14},
				Radius: r.W * 0.54,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#6EE9F0").Alpha(0.15), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.14, Y: 0.78},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#006341").Alpha(0.10), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			drawSparks(p, r, ui.Hex("#4DC7CE").Alpha(0.22), 14)

		case bgRecitalStaff:
			// ヨルシカ 盗作 再演: Prussian-navy & vermilion corner washes over faint 5-line musical staves.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.86, Y: 0.14},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#37587E").Alpha(0.09), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.12, Y: 0.86},
				Radius: r.W * 0.48,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#AA3B2D").Alpha(0.06), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			staffC := ui.Hex("#37587E").Alpha(0.065)
			for gy := r.Y + 28; gy < r.Y+r.H; gy += 76 {
				for li := 0; li < 5; li++ {
					y := gy + float32(li)*5
					if y < r.Y+r.H {
						p.Line(r.X, y, r.X+r.W, y, 0.7, staffC)
					}
				}
			}

		case bgDomeSpotlights:
			// Official髭男dism DOME TOUR: diagonal stadium spotlights & concentric dome arch strokes.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.14, Y: 0.06},
				Radius: r.W * 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#EBD32E").Alpha(0.14), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.88, Y: 0.18},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#C82032").Alpha(0.07), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			archC := ui.Hex("#161616").Alpha(0.045)
			cx, cy := r.X+r.W*0.5, r.Y+r.H+160
			for _, rad := range []float32{220, 310, 400} {
				p.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: rad * 2, H: rad * 2}, archC, rad, 1)
			}

		case bgTwilightHaze:
			// Aimer NORANEKO: twilight indigo & warm amber haze with subtle star pinpoints.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.82, Y: 0.18},
				Radius: r.W * 0.54,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#1E4F7A").Alpha(0.11), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.16, Y: 0.76},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#B58B4B").Alpha(0.11), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			drawSparks(p, r, ui.Hex("#7FA8C4").Alpha(0.24), 12)

		case bgSunlitParchment:
			// 藤井風 Prema: warm sunlit olive-sand diagonal wash with soft sun glow.
			p.FillGradient(r, ui.LinearGradient{
				Angle: 145,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#D4C498").Alpha(0.18), At: 0},
					{Color: ui.Transparent, At: 0.5},
					{Color: ui.Hex("#977756").Alpha(0.08), At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.82, Y: 0.12},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#E5D7A8").Alpha(0.22), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)

		case bgGhostMist:
			// 米津玄師 GHOST: drifting nocturnal slate-ice radials & faint pale motes.
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.20, Y: 0.14},
				Radius: r.W * 0.54,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#7FA6CC").Alpha(0.18), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.82, Y: 0.80},
				Radius: r.W * 0.52,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#243447").Alpha(0.08), At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 0)
			drawSparks(p, r, ui.Hex("#7FA6CC").Alpha(0.20), 10)
		}
	})
}

func drawSparks(p *ui.Painter, r ui.Rect, col ui.Color, count int) {
	for i := 0; i < count; i++ {
		fx := float32(((i*73 + 17) % 97)) / 97.0
		fy := float32(((i*41 + 29) % 83)) / 83.0
		x := r.X + fx*r.W
		y := r.Y + fy*r.H
		rad := float32(2 + (i % 4))
		if i%3 == 0 {
			var sp ui.Path
			sp.MoveTo(x, y-rad*1.8).LineTo(x+rad*0.45, y-rad*0.45).
				LineTo(x+rad*1.8, y).LineTo(x+rad*0.45, y+rad*0.45).
				LineTo(x, y+rad*1.8).LineTo(x-rad*0.45, y+rad*0.45).
				LineTo(x-rad*1.8, y).LineTo(x-rad*0.45, y-rad*0.45).Close()
			p.FillPath(&sp, col)
		} else {
			p.Fill(ui.Rect{X: x - rad*0.5, Y: y - rad*0.5, W: rad, H: rad}, col.Alpha(0.65), rad*0.5)
		}
	}
}

// Header motif painters.

func drawThemeHeaderBg(p *ui.Painter, r ui.Rect, t artistTheme) {
	p.Fill(r, t.headerBg, 0)
	switch t.headerKind {
	case hdrRivetsTriple:
		rv := t.headerFg.Alpha(0.32)
		p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + 8, W: 4, H: 4}, rv, 2)
		p.Fill(ui.Rect{X: r.X + r.W - 12, Y: r.Y + 8, W: 4, H: 4}, rv, 2)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 9, W: r.W, H: 2}, t.headerAccent, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 7, W: r.W, H: 4}, t.headerBg, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 3, W: r.W, H: 3}, t.headerAccent, 0)

	case hdrPegHook:
		slotW := float32(72)
		slot := ui.Rect{X: r.X + (r.W-slotW)/2, Y: r.Y + 5, W: slotW, H: 7}
		p.Fill(slot, t.paper, 3.5)
		p.Stroke(slot, ui.RGBA(20, 40, 25, 0.30), 3.5, 1)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, ui.Hex("#1A1A17"), 0)

	case hdrBarricadeTape:
		tapeH := float32(7)
		tapeY := r.Y + r.H - tapeH
		p.Clip(ui.Rect{X: r.X, Y: tapeY, W: r.W, H: tapeH}, 0, func() {
			p.Fill(ui.Rect{X: r.X, Y: tapeY, W: r.W, H: tapeH}, ui.Hex("#ECE8DF"), 0)
			for x := r.X - 16; x < r.X+r.W+16; x += 20 {
				var stripe ui.Path
				stripe.MoveTo(x, tapeY+tapeH).LineTo(x+10, tapeY+tapeH).
					LineTo(x+17, tapeY).LineTo(x+7, tapeY).Close()
				p.FillPath(&stripe, t.headerAccent)
			}
		})

	case hdrNeonLaser:
		p.Shadow(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, 0, 0, 4, 16, 0, t.headerAccent.Alpha(0.75))
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1.5, W: r.W, H: 1.5}, t.headerAccent, 0)

	case hdrMustardSplash:
		// Crisp black sleeve bottom rule; vivid mustard bear/splash paints directly behind the wordmark.
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ui.Hex("#2A2824"), 0)

	case hdrWhiteLoops:
		loopC := ui.RGBA(255, 255, 255, 0.34)
		var l1 ui.Path
		l1.MoveTo(r.X+120, r.Y+r.H+8).CubeTo(r.X+180, r.Y-18, r.X+290, r.Y+58, r.X+350, r.Y-10)
		p.StrokePath(&l1, 3.5, loopC)
		var l2 ui.Path
		l2.MoveTo(r.X+r.W-260, r.Y-6).CubeTo(r.X+r.W-180, r.Y+56, r.X+r.W-110, r.Y-14, r.X+r.W-40, r.Y+48)
		p.StrokePath(&l2, 2.5, loopC)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ui.RGBA(255, 255, 255, 0.45), 0)

	case hdrLightFade:
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: 0},
				{Color: t.lineStrong.Alpha(0.45), At: 0.3},
				{Color: ui.Hex("#FFE2C4").Alpha(0.8), At: 0.7},
				{Color: ui.Transparent, At: 1},
			},
		}, 0)

	case hdrGoldLine:
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, t.headerAccent.Alpha(0.85), 0)

	case hdrSplitBar:
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 5.5, W: r.W, H: 1.5}, t.lineStrong, 0)
		half := r.W / 2
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 4, W: half, H: 4}, t.accent2, 0)
		p.Fill(ui.Rect{X: r.X + half, Y: r.Y + r.H - 4, W: r.W - half, H: 4}, t.accent, 0)

	case hdrChannelTV:
		scanC := ui.RGBA(0, 0, 0, 0.08)
		for y := r.Y; y < r.Y+r.H-5; y += 3 {
			p.Line(r.X, y, r.X+r.W, y, 1, scanC)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 5, W: r.W, H: 5}, t.headerAccent, 0)

	case hdrNotebookNavy:
		// back number navy ruled-notebook band + vertical margin line.
		ruleC := ui.RGBA(246, 243, 236, 0.09)
		for y := r.Y + 16; y < r.Y+r.H; y += 16 {
			p.Line(r.X, y, r.X+r.W, y, 0.8, ruleC)
		}
		p.Line(r.X+46, r.Y, r.X+46, r.Y+r.H, 1.2, ui.Hex("#C9553F").Alpha(0.55))
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1.5, W: r.W, H: 1.5}, ui.Hex("#6C8EBF").Alpha(0.55), 0)

	case hdrYellowTiles:
		// 星野源 YELLOW checkerboard dance-floor tile grid.
		const tileW, tileH = float32(60), float32(26)
		p.Clip(r, 0, func() {
			row := 0
			for y := r.Y; y < r.Y+r.H; y += tileH {
				col := 0
				for x := r.X; x < r.X+r.W; x += tileW {
					tc := ui.Hex("#F6C21C")
					if (row+col)%2 == 1 {
						tc = ui.Hex("#F9D04A")
					}
					p.Fill(ui.Rect{X: x, Y: y, W: tileW, H: tileH}, tc, 0)
					p.Stroke(ui.Rect{X: x, Y: y, W: tileW, H: tileH}, ui.RGBA(27, 26, 23, 0.14), 0, 0.7)
					col++
				}
				row++
			}
		})
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, ui.Hex("#1B1A17"), 0)

	case hdrDuskSky:
		// 美波 frosted night-sky band + 2px maple-red bottom edge.
		p.FillGradient(r, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: ui.Hex("#2B4B97").Alpha(0.24), At: 0},
				{Color: ui.Transparent, At: 0.6},
				{Color: ui.Hex("#F3A27A").Alpha(0.18), At: 1},
			},
		}, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, ui.Hex("#E2412E"), 0)

	case hdrPixelDash:
		// なとり void band with pixel-dashed bottom rule.
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ui.Hex("#1B2333"), 0)
		dashC := ui.Hex("#9CC2FF").Alpha(0.65)
		for x := r.X + 24; x < r.X+160; x += 8 {
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - 2, W: 4, H: 2}, dashC, 0)
		}

	default:
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, t.headerAccent, 0)
	}
}

// Bespoke floating card chrome painters (.lx-card / .lh-c).

func drawThemeCardChrome(p *ui.Painter, r ui.Rect, t artistTheme, hovered bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	rad := t.cardRadius
	switch t.cardKind {
	case cardTicketStub:
		off := float32(4)
		if hovered {
			off = 6
		}
		p.Fill(ui.Rect{X: r.X + off, Y: r.Y + off, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 24, H: r.H}, t.paperAlt.Alpha(0.75), 0)
			for y := r.Y + 12; y < r.Y+r.H-6; y += 16 {
				p.Fill(ui.Rect{X: r.X + 9, Y: y - 2.6, W: 5.2, H: 5.2}, t.paper, 2.6)
				p.Stroke(ui.Rect{X: r.X + 9, Y: y - 2.6, W: 5.2, H: 5.2}, t.cardBorder.Alpha(0.22), 2.6, 0.7)
			}
			for y := r.Y + 6; y < r.Y+r.H-4; y += 8 {
				p.Line(r.X+24, y, r.X+24, min(y+4, r.Y+r.H-4), 1, t.cardBorder.Alpha(0.35))
			}
		})
		p.Stroke(r, t.cardBorder, rad, 2)

	case cardBlisterPack:
		offX, offY := float32(5), float32(6)
		if hovered {
			offX, offY = 7, 8
		}
		p.Fill(ui.Rect{X: r.X + offX, Y: r.Y + offY, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			var s1 ui.Path
			s1.MoveTo(r.X+r.W*0.08, r.Y).LineTo(r.X+r.W*0.13, r.Y).
				LineTo(r.X+r.W*0.04, r.Y+r.H).LineTo(r.X-r.W*0.01, r.Y+r.H).Close()
			p.FillPath(&s1, ui.RGBA(255, 255, 255, 0.78))
			var s2 ui.Path
			s2.MoveTo(r.X+r.W*0.16, r.Y).LineTo(r.X+r.W*0.18, r.Y).
				LineTo(r.X+r.W*0.09, r.Y+r.H).LineTo(r.X+r.W*0.07, r.Y+r.H).Close()
			p.FillPath(&s2, ui.RGBA(255, 255, 255, 0.48))
		})
		p.Stroke(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, ui.RGBA(0, 0, 0, 0.08), max(rad-4, 4), 1)
		p.Stroke(r, t.cardBorder, rad, 2)

	case cardBarricade:
		off := float32(5)
		if hovered {
			off = 7
		}
		p.Fill(ui.Rect{X: r.X + off, Y: r.Y + off, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 1.5)
		// Tilted barricade caution tape strip stuck to top-left corner.
		tape := ui.Rect{X: r.X - 8, Y: r.Y + 4, W: 54, H: 10}
		p.Transform(ui.Rotation(-14), r.X+19, r.Y+9, func() {
			p.Clip(tape, 0, func() {
				p.Fill(tape, ui.Hex("#ECE8DF"), 0)
				for x := tape.X - 8; x < tape.X+tape.W+8; x += 12 {
					var st ui.Path
					st.MoveTo(x, tape.Y+tape.H).LineTo(x+6, tape.Y+tape.H).
						LineTo(x+11, tape.Y).LineTo(x+5, tape.Y).Close()
					p.FillPath(&st, t.accent2)
				}
			})
		})

	case cardNeonScreen:
		blur := float32(24)
		if hovered {
			blur = 32
		}
		p.Shadow(r, rad, 0, 2, blur, -6, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: t.accent.Alpha(0.14), At: 0},
					{Color: ui.Transparent, At: 0.42},
				},
			}, 0)
		})
		bc := t.cardBorder
		if hovered {
			bc = t.accent
		}
		p.Stroke(r, bc, rad, 1.2)

	case cardEditorialBlack:
		// Pure Official髭男dism editorial card matching jpopfans.vercel.app/higedan:
		// crisp #FFFDF6 fill, 1px solid #141412 border, radius 2, soft warm-gold shadow (no left stripe).
		blur := float32(26)
		if hovered {
			blur = 32
		}
		p.Shadow(r, rad, 0, 12, blur, -14, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 1)

	case cardIridescentPill:
		p.Shadow(r, rad, 0, 10, 26, -12, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 4.5}, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#A6DA22"), At: 0},
					{Color: ui.Hex("#8FD8FF"), At: 0.30},
					{Color: ui.Hex("#B9A6FF"), At: 0.62},
					{Color: ui.Hex("#FF9BC8"), At: 1},
				},
			}, 0)
		})
		bc := t.cardBorder
		if hovered {
			bc = t.accent2
		}
		p.Stroke(r, bc, rad, 1.5)

	case cardFrostedLight:
		p.Shadow(r, rad, 0, 10, 30, -10, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, ui.RGBA(255, 255, 255, 0.72), max(rad-1, 2), 1)
		p.Stroke(r, t.cardBorder, rad, 1)

	case cardGoldInvite:
		p.Fill(r, t.cardBg, 0)
		bc := t.cardBorder
		if hovered {
			bc = t.accent.Alpha(0.75)
		}
		p.Stroke(r, bc, 0, 1)
		const in = float32(7)
		const arm = float32(13)
		br := t.accent
		p.Line(r.X+in, r.Y+in, r.X+in+arm, r.Y+in, 1, br)
		p.Line(r.X+in, r.Y+in, r.X+in, r.Y+in+arm, 1, br)
		p.Line(r.X+r.W-in, r.Y+in, r.X+r.W-in-arm, r.Y+in, 1, br)
		p.Line(r.X+r.W-in, r.Y+in, r.X+r.W-in, r.Y+in+arm, 1, br)
		p.Line(r.X+in, r.Y+r.H-in, r.X+in+arm, r.Y+r.H-in, 1, br)
		p.Line(r.X+in, r.Y+r.H-in, r.X+in, r.Y+r.H-in-arm, 1, br)
		p.Line(r.X+r.W-in, r.Y+r.H-in, r.X+r.W-in-arm, r.Y+r.H-in, 1, br)
		p.Line(r.X+r.W-in, r.Y+r.H-in, r.X+r.W-in, r.Y+r.H-in-arm, 1, br)

	case cardStampPaper:
		off := float32(3)
		if hovered {
			off = 5
		}
		p.Fill(ui.Rect{X: r.X + off, Y: r.Y + off, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			ring := ui.Rect{X: r.X + r.W - 44, Y: r.Y - 12, W: 52, H: 52}
			p.StrokeDashed(ring, t.accent.Alpha(0.18), 26, 1.5)
			// Subtle ink-spatter dots in top-right corner.
			sp := t.ink.Alpha(0.14)
			p.Fill(ui.Rect{X: r.X + r.W - 22, Y: r.Y + 12, W: 3, H: 3}, sp, 1.5)
			p.Fill(ui.Rect{X: r.X + r.W - 34, Y: r.Y + 20, W: 2, H: 2}, sp, 1)
			p.Fill(ui.Rect{X: r.X + r.W - 16, Y: r.Y + 26, W: 2.5, H: 2.5}, sp, 1.25)
		})
		p.Stroke(r, t.cardBorder, rad, 1.5)

	case cardRetroTV:
		drop := float32(6)
		if hovered {
			drop = 8
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + drop, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 2)

	case cardGalleryPrint:
		p.Shadow(r, rad, 0, 8, 22, -14, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 1.2)
		p.Stroke(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, t.cardBorder.Alpha(0.20), max(rad-1, 0), 0.75)

	case cardCassette:
		p.Shadow(r, rad, 0, 8, 22, -10, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Clip(r, rad, func() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 3}, t.accent2, 0)
		})
		p.Stroke(r, t.cardBorder, rad, 1.4)
		sc := t.cardMuted.Alpha(0.45)
		p.Fill(ui.Rect{X: r.X + 7, Y: r.Y + 7, W: 3, H: 3}, sc, 1.5)
		p.Fill(ui.Rect{X: r.X + r.W - 10, Y: r.Y + 7, W: 3, H: 3}, sc, 1.5)

	case cardNotebookSlip:
		// back number "a letter" writing-paper slip with 1px border & navy drop shadow.
		p.Fill(ui.Rect{X: r.X, Y: r.Y + 1, W: r.W, H: r.H}, t.cardBorder, rad)
		p.Shadow(r, rad, 0, 12, 24, -14, t.cardShadow)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 1)

	case cardYellowOffset:
		// 星野源 "YELLOW" crisp black-bordered card with solid #F6C21C 6px offset shadow.
		off := float32(6)
		if hovered {
			off = 8
		}
		p.Fill(ui.Rect{X: r.X + off, Y: r.Y + off, W: r.W, H: r.H}, t.cardShadow, rad)
		p.Fill(r, t.cardBg, rad)
		p.Stroke(r, t.cardBorder, rad, 2)

	case cardSharpVoid:
		// なとり sharp 0px deep-sea card with crisp hover rim.
		p.Fill(r, t.cardBg, 0)
		bc := t.cardBorder
		if hovered {
			bc = t.accent
		}
		p.Stroke(r, bc, 0, 1)
	}
}

func cardContentPadding(t artistTheme) (top, right, bottom, left float32) {
	switch t.cardKind {
	case cardTicketStub:
		return 18, 20, 18, 38
	case cardGoldInvite:
		return 20, 24, 20, 24
	case cardBarricade:
		return 22, 20, 18, 20
	default:
		return 18, 20, 18, 20
	}
}
