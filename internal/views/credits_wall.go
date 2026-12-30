package views

import (
	"log"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/assets/credits"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

const (
	creditsWallVinyl   = iota // A · 黑胶封底谢幕单
	creditsWallSticker        // C · 唱片店贴纸墙
	creditsWallGlass          // D · 液态玻璃陈列柜
	creditsWallPoster         // E · 音乐节阵容海报
	creditsWallCount
)

const (
	creditsRepoURL      = "https://github.com/Lonely0710/live-doki-app"
	creditsLicenseURL   = "https://github.com/Lonely0710/live-doki-app/blob/main/LICENSE"
	creditsAuthorURL    = "https://github.com/Lonely0710"
	creditsAuthorName   = "Lonely Yang" // i18n:ignore
	creditsRepoLabel    = "GitHub"      // i18n:ignore
	creditsLicenseLabel = "MIT License" // i18n:ignore
)

type creditMarks struct {
	mygo        *ui.Bitmap
	kubai       *ui.Bitmap
	jelly       *ui.Bitmap
	gsi         *ui.Bitmap
	dataOfJapan *ui.Bitmap
	sony        *ui.Bitmap
	deezer      *ui.Bitmap
	awesomeMyGo *ui.Bitmap
	fanPages    *ui.Bitmap
	zutomayo    *ui.Bitmap
	xLogo       *ui.SVG
	github      *ui.SVG
	goLogo      *ui.SVG
}

func decodeCreditBitmap(name string) *ui.Bitmap {
	b := credits.File(name)
	if len(b) == 0 {
		return nil
	}
	bmp, err := ui.DecodeBitmap(b)
	if err != nil {
		log.Printf("credit icon %s: %v", name, err)
		return nil
	}
	return bmp
}

func parseCreditSVG(name string) *ui.SVG {
	b := credits.File(name)
	if len(b) == 0 {
		return nil
	}
	svg, err := ui.ParseSVG(b)
	if err != nil {
		log.Printf("credit svg %s: %v", name, err)
		return nil
	}
	return svg
}

var loadCreditMarks = sync.OnceValue(func() creditMarks {
	return creditMarks{
		mygo:        decodeCreditBitmap("mygo.png"),
		kubai:       decodeCreditBitmap("kubai.png"),
		jelly:       decodeCreditBitmap("jelly.png"),
		gsi:         decodeCreditBitmap("gsi.png"),
		dataOfJapan: decodeCreditBitmap("dataofjapan.png"),
		sony:        decodeCreditBitmap("sony-mark.png"),
		deezer:      decodeCreditBitmap("deezer.png"),
		awesomeMyGo: decodeCreditBitmap("awesome-mygo.png"),
		fanPages:    decodeCreditBitmap("fan-pages.png"),
		zutomayo:    decodeCreditBitmap("zutomayo.jpg"),
		xLogo:       parseCreditSVG("x.svg"),
		github:      parseCreditSVG("github.svg"),
		goLogo:      parseCreditSVG("go.svg"),
	}
})

type creditEntry struct {
	key    string
	name   string
	role   string
	desc   string
	url    string
	accent ui.Color
}

func creditItems() map[string]creditEntry {
	return map[string]creditEntry{
		"mygo": {
			key:    "mygo",
			name:   "MyGo", // i18n:ignore
			role:   locales.SettingsCreditUi(),
			desc:   locales.SettingsCreditMygoDesc(),
			url:    "https://github.com/egoist/mygo",
			accent: ui.Hex("#5E6B85"),
		},
		"go": {
			key:    "go",
			name:   "Go", // i18n:ignore
			role:   locales.SettingsCreditLang(),
			desc:   locales.SettingsCreditGoDesc(),
			url:    "https://go.dev",
			accent: ui.Hex("#00ADD8"),
		},
		"kubai": {
			key:    "kubai",
			name:   "Kubai Icons", // i18n:ignore
			role:   locales.SettingsCreditMotionIcons(),
			url:    "https://github.com/kubai087/kubai-icons",
			accent: ui.Hex("#6B5CE7"),
		},
		"jelly": {
			key:    "jelly",
			name:   "Jelly Icons", // i18n:ignore
			role:   locales.SettingsCreditNavIcons(),
			url:    "https://madeofjelly.com",
			accent: ui.Hex("#FF5C77"),
		},
		"editorial": {
			key:    "editorial",
			name:   "PP Editorial New", // i18n:ignore
			role:   locales.SettingsCreditBrandFont(),
			url:    "https://pangrampangram.com",
			accent: ui.Hex("#2E2A28"),
		},
		"gsi": {
			key:    "gsi",
			name:   locales.MapSource(),
			role:   locales.SettingsMapData(),
			url:    "https://www.gsi.go.jp/kankyochiri/gm_jpn.html",
			accent: ui.Hex("#4BA63A"),
		},
		"land": {
			key:    "land",
			name:   "dataofjapan/land", // i18n:ignore
			role:   locales.SettingsCreditMapGeo(),
			url:    "https://github.com/dataofjapan/land",
			accent: ui.Hex("#9B6CD9"),
		},
		"sony": {
			key:    "sony",
			name:   "Sony Music", // i18n:ignore
			role:   locales.SettingsCreditPublicApi(),
			url:    "https://www.sonymusic.co.jp",
			accent: ui.Hex("#D45A2D"),
		},
		"deezer": {
			key:    "deezer",
			name:   "Deezer API", // i18n:ignore
			role:   locales.SettingsAvatars(),
			url:    "https://www.deezer.com",
			accent: ui.Hex("#A238FF"),
		},
		"awesome-mygo": {
			key:    "awesome-mygo",
			name:   "Awesome MyGo", // i18n:ignore
			role:   locales.SettingsCreditAwesomeMygo(),
			url:    "https://awesomemygo.dev/apps/live-calendar",
			accent: ui.Hex("#0EA5E9"),
		},
	}
}

func (a *App) shuffleCreditsWall() {
	a.creditsWallStyle = (a.creditsWallStyle + 1 + rand.IntN(creditsWallCount-1)) % creditsWallCount
}

func (a *App) settingsCreditsTab(c *ui.Context) {
	if !a.creditsWallOn {
		if a.creditsWallSeen {
			a.shuffleCreditsWall()
		}
		a.creditsWallSeen = true
		a.creditsWallOn = true
	}
	if a.creditsWallStyle < 0 || a.creditsWallStyle >= creditsWallCount {
		a.creditsWallStyle = creditsWallVinyl
	}
	marks := loadCreditMarks()
	items := creditItems()

	settingsPaneHeader(c, locales.SettingsGroupCredits(), nil)

	switch a.creditsWallStyle {
	case creditsWallSticker:
		a.creditsWallStickerView(c, marks, items)
	case creditsWallGlass:
		a.creditsWallGlassView(c, marks, items)
	case creditsWallPoster:
		a.creditsWallPosterView(c, marks, items)
	default:
		a.creditsWallVinylView(c, marks, items)
	}
}

// ---------------------------------------------------------------------------
// Shared mark & action helpers
// ---------------------------------------------------------------------------

// Pair the author and project links with the two aligned acknowledgments.
func creditByline(c *ui.Context, marks creditMarks, author, links func()) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(6).Children(func() {
		ui.Column(c).AlignItems(ui.Start).Gap(4).Children(func() {
			author()
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(links)
		})
		creditSpecialThanks(c, marks)
	})
}

func creditSpecialThanks(c *ui.Context, marks creditMarks) {
	caption := func(text string) {
		ui.Row(c).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			ui.Text(c, text).FontSize(theme.FontCaption).TextAlign(ui.End).
				TextColor(theme.TextSecondary).Shrink(1).MinWidth(0)
		})
	}
	ui.Grid(c).ColumnTracks(ui.FitContent(), ui.FitContent()).Shrink(1).MinWidth(0).Children(func() {
		caption(locales.SettingsCreditArtistInspiration())
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			creditLink(c, "fan-pages", "Fan Pages", "https://jpopfans.vercel.app/#harha", marks.fanPages, theme.RadiusSM) // i18n:ignore
			creditLink(c, "fan-pages-author", "@lurulu159", "https://x.com/lurulu159", marks.xLogo, 0)                    // i18n:ignore
		})
		caption(locales.SettingsCreditMascot())
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			creditLink(c, "zutomayo", "ZUTOMAYO", "https://zutomayo.net/", marks.zutomayo, theme.RadiusFull) // i18n:ignore
		})
	})
}

func creditLink(c *ui.Context, key, label, url string, mark ui.ImageSource, radius float32) {
	b := ui.ButtonBase(c.Key(key)).Row().AlignItems(ui.Center).Gap(6).Padding(0, 8).
		Height(float32(btnMD)).Shrink(0).Radius(theme.RadiusFull).Label(label).Tooltip(url)
	hot := b.Hovered() || b.FocusVisible()
	color := theme.InkCharcoal
	if hot {
		b.Background(theme.GlassHover)
		color = theme.CoralText
	}
	if b.Children(func() {
		if logo, ok := mark.(*ui.SVG); ok {
			ui.Image(c, logo).Fit(ui.Contain).Size(15, 15).Shrink(0)
		} else {
			ui.Box(c).Size(22, 22).Radius(radius).Clip().Children(func() {
				ui.Image(c, mark).Fit(ui.Cover).Size(22, 22)
			})
		}
		ui.Text(c, label).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).TextColor(color).SingleLine()
		icons.DrawHot(c, icons.StageOpen, 12, color, hot).Shrink(0)
	}).Clicked() {
		c.OpenURL(url)
	}
}

// creditMarkRaw draws each brand logo directly without any outer frame/mount.
func creditMarkRaw(c *ui.Context, marks creditMarks, key string, size float32) {
	switch key {
	case "mygo":
		if marks.mygo != nil {
			rad := size * 0.28
			ui.Box(c).Size(size, size).Radius(rad).Clip().Center().Shrink(0).Children(func() {
				ui.Image(c, marks.mygo).Fit(ui.Cover).Size(size, size)
			})
		}
	case "go":
		if marks.goLogo != nil {
			w := size * 1.65
			h := size * 0.90
			ui.Box(c).Size(w, h).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.goLogo).Fit(ui.Contain).Size(w, h)
			})
		}
	case "kubai":
		if marks.kubai != nil {
			sz := size * 1.16
			ui.Box(c).Size(sz, sz).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.kubai).Fit(ui.Contain).Size(sz, sz)
			})
		}
	case "jelly":
		if marks.jelly != nil {
			ui.Box(c).Size(size, size).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.jelly).Fit(ui.Contain).Size(size, size)
			})
		}
	case "editorial":
		rad := size * 0.28
		fontSize := size * 0.44
		ui.Box(c).Size(size, size).Radius(rad).Background(ui.Hex("#2E2A28")).Center().Shrink(0).Children(func() {
			ui.Text(c, "PP").Font(theme.FontBrand).FontSize(fontSize).TextColor(ui.Hex("#FFFDFB")).SingleLine() // i18n:ignore
		})
	case "gsi":
		if marks.gsi != nil {
			ui.Box(c).Size(size, size).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.gsi).Fit(ui.Contain).Size(size, size)
			})
		}
	case "land":
		if marks.dataOfJapan != nil {
			rad := size * 0.28
			ui.Box(c).Size(size, size).Radius(rad).Clip().Center().Shrink(0).Children(func() {
				ui.Image(c, marks.dataOfJapan).Fit(ui.Contain).Size(size, size)
			})
		}
	case "sony":
		if marks.sony != nil {
			w := size * 1.50
			h := size * 0.56
			ui.Box(c).Size(w, h).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.sony).Fit(ui.Contain).Size(w, h)
			})
		}
	case "deezer":
		if marks.deezer != nil {
			ui.Box(c).Size(size, size).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.deezer).Fit(ui.Contain).Size(size, size)
			})
		}
	case "awesome-mygo":
		if marks.awesomeMyGo != nil {
			ui.Box(c).Size(size, size).Center().Shrink(0).Children(func() {
				ui.Image(c, marks.awesomeMyGo).Fit(ui.Contain).Size(size, size)
			})
		}
	}
}

// creditMarkMounted draws a logo inside a subtle rounded ivory mount box.
// Kubai Icons, Jelly Icons, and PP Editorial New are intentionally kept frameless
// per user preference.
func creditMarkMounted(c *ui.Context, marks creditMarks, key string, boxSize, iconSize float32) {
	switch key {
	case "kubai", "jelly", "editorial", "awesome-mygo":
		creditMarkRaw(c, marks, key, boxSize*0.86)
		return
	}
	rad := boxSize * 0.29
	if rad > 12 {
		rad = 12
	}
	ui.Box(c).Size(boxSize, boxSize).Radius(rad).Background(ui.Hex("#FFFFFF")).
		Border(1, theme.InkCharcoal.Alpha(0.06)).
		Shadow(0, 1, 3, 0, ui.RGBA(46, 40, 36, 0.05)).
		Center().Shrink(0).Children(func() {
		creditMarkRaw(c, marks, key, iconSize)
	})
}

func (a *App) creditAuthorAvatar(c *ui.Context, size float32) {
	ui.Box(c).Size(size, size).Radius(size/2).Clip().
		Border(1.5, theme.LiveCoral.Alpha(0.28)).
		Center().Shrink(0).Children(func() {
		if bmp := a.iconThumb(appicons.Default); bmp != nil {
			ui.Image(c, bmp).Fit(ui.Cover).Size(size, size)
		}
	})
}

func (a *App) creditAuthorButton(c *ui.Context, key string, avatarSize float32, textSize float32, bold bool) {
	b := ui.ButtonBase(c.Key(key)).Row().Gap(8).Padding(3, 8, 3, 3).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).
		Label(creditsAuthorName).Tooltip(locales.SettingsCreditAuthor())
	if b.Hovered() || b.FocusVisible() {
		b.Background(theme.GlassHover)
	}
	if b.Children(func() {
		a.creditAuthorAvatar(c, avatarSize)
		t := ui.Text(c, creditsAuthorName).FontSize(textSize).TextColor(theme.InkCharcoal).SingleLine()
		if bold {
			t.FontWeight(theme.WeightBold)
		} else {
			t.FontWeight(theme.WeightMedium)
		}
	}).Clicked() {
		c.OpenURL(creditsAuthorURL)
	}
}

func creditLicensePill(c *ui.Context, key string) {
	licBtn := ui.ButtonBase(c.Key(key)).Height(float32(btnMD)).Padding(0, 12).
		Radius(theme.RadiusFull).Background(theme.StatusSuccess.Alpha(0.12)).
		AlignItems(ui.Center).Shrink(0).
		Label(creditsLicenseLabel).Tooltip(locales.SettingsCreditLicense())
	if licBtn.Hovered() || licBtn.FocusVisible() {
		licBtn.Background(theme.StatusSuccess.Alpha(0.20))
	}
	if licBtn.Children(func() {
		ui.Text(c, creditsLicenseLabel).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
			TextColor(theme.StatusSuccess.Mix(theme.InkCharcoal, 0.35)).SingleLine()
	}).Clicked() {
		c.OpenURL(creditsLicenseURL)
	}
}

func creditGitHubPill(c *ui.Context, key string, marks creditMarks) {
	gh := ui.ButtonBase(c.Key(key)).Row().Height(float32(btnMD)).Padding(0, 12, 0, 10).Gap(6).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).
		Label(creditsRepoLabel).Tooltip(creditsRepoURL)
	stylePillVariant(gh, btnSecondary, false, false)
	hot := gh.Hovered() || gh.FocusVisible()
	icCol := theme.TextSecondary
	if hot {
		icCol = theme.CoralText
	}
	if gh.Children(func() {
		if marks.github != nil {
			ui.Image(c, marks.github).Fit(ui.Contain).Size(15, 15).Shrink(0)
		}
		ui.Text(c, creditsRepoLabel).FontSize(theme.FontBody).TextColor(theme.InkCharcoal).SingleLine()
		icons.DrawHot(c, icons.StageOpen, 13, icCol, hot).Shrink(0)
	}).Clicked() {
		c.OpenURL(creditsRepoURL)
	}
}

func creditEyebrow(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(10.5).FontWeight(theme.WeightSemi).LetterSpacing(1.1).
		TextColor(theme.TextSecondary.Alpha(0.82)).SingleLine()
}

func (a *App) creditGlassCardSurface(b ui.Element, accent ui.Color, hot, pressed bool) {
	baseA := float32(0.92)
	tintA := float32(0.085)
	if a.usesGlassVisual() {
		baseA = 0.80
		tintA = 0.115
	}
	switch {
	case pressed:
		b.Background(theme.CardSurface).Border(1, accent.Alpha(0.32))
	case hot:
		b.Background(ui.RGBA(255, 255, 255, 0.96)).Border(1, accent.Alpha(0.34)).
			InsetShadow(0, 0, 0, 0.9, ui.RGBA(255, 255, 255, 0.92)).
			Shadow(0, 6, 18, -4, accent.Alpha(0.18))
	default:
		b.LinearGradient(ui.LinearGradient{
			Angle: 135,
			Stops: []ui.GradientStop{
				{Color: accent.Mix(ui.Hex("#FFFFFF"), 1-tintA).Alpha(baseA), At: 0},
				{Color: ui.RGBA(255, 254, 251, baseA+0.06), At: 0.56},
				{Color: ui.RGBA(255, 254, 251, baseA+0.08), At: 1},
			},
		}).Border(1, theme.PaperRim).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
			Shadow(0, 2, 10, -2, ui.RGBA(46, 40, 36, 0.05))
	}
}

// ---------------------------------------------------------------------------
// Style A · 黑胶封底谢幕单 (Vinyl Sleeve Credits)
// ---------------------------------------------------------------------------

func (a *App) creditsWallVinylView(c *ui.Context, marks creditMarks, items map[string]creditEntry) {
	ui.Column(c).FillWidth().Gap(16).Children(func() {
		// Maker Masthead: LiveDoki wordmark + clean Lonely Yang (no 作者, no repo slug).
		a.settingsCard(c).FillWidth().Padding(14, 18).Children(func() {
			creditByline(c, marks, func() {
				ab := ui.ButtonBase(c.Key("vinyl:author")).Row().Gap(12).Padding(4, 10, 4, 4).
					Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(1).MinWidth(0).
					Label(creditsAuthorName).Tooltip(locales.SettingsCreditAuthor())
				if ab.Hovered() || ab.FocusVisible() {
					ab.Background(theme.GlassHover)
				}
				if ab.Children(func() {
					a.creditAuthorAvatar(c, 42)
					ui.Column(c).Gap(2).MinWidth(0).Children(func() {
						brandWordmarkSized(c, 22, -0.8)
						ui.Text(c, creditsAuthorName).FontSize(theme.FontCaption).
							FontWeight(theme.WeightMedium).TextColor(theme.TextSecondary).SingleLine()
					})
				}).Clicked() {
					c.OpenURL(creditsAuthorURL)
				}
			}, func() {
				creditLicensePill(c, "vinyl:license")
				creditGitHubPill(c, "vinyl:repo", marks)
			})
		})

		// HEADLINERS (pure English label, no 核心引擎).
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			creditEyebrow(c, "HEADLINERS") // i18n:ignore
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
				for _, key := range []string{"mygo", "go"} {
					a.vinylHeroCard(c, marks, items[key])
				}
			})
		})

		// ARTWORK & TYPE (Kubai & Jelly frameless).
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			creditEyebrow(c, "ARTWORK & TYPE") // i18n:ignore
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
				for _, key := range []string{"kubai", "jelly", "editorial"} {
					a.vinylMediumCard(c, marks, items[key])
				}
			})
		})

		// DATA & COMMUNITY (3 + 2 balanced rows).
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			creditEyebrow(c, "DATA & COMMUNITY") // i18n:ignore
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
					for _, key := range []string{"gsi", "land", "sony"} {
						a.vinylCompactCard(c, marks, items[key])
					}
				})
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
					for _, key := range []string{"deezer", "awesome-mygo"} {
						a.vinylCompactCard(c, marks, items[key])
					}
				})
			})
		})
	})
}

func (a *App) vinylHeroCard(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("vinyl:"+it.key)).Row().Grow(1).Shrink(1).MinWidth(0).Height(96).
		Padding(16, 16).Gap(14).Radius(theme.RadiusLG).AlignItems(ui.Center).
		Label(it.name).Tooltip(it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.creditGlassCardSurface(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.6)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		creditMarkMounted(c, marks, it.key, 48, 28)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, it.name).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).
					TextColor(nameCol).SingleLine().Grow(1).Shrink(1).MinWidth(0)
				icons.DrawHot(c, icons.StageOpen, 13, arrowCol, hot).Shrink(0)
			})
			ui.Text(c, it.role).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
				TextColor(theme.InkCharcoal.Alpha(0.76)).SingleLine()
			ui.Text(c, it.desc).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

func (a *App) vinylMediumCard(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("vinyl:"+it.key)).Column().Grow(1).Shrink(1).MinWidth(0).Height(96).
		Padding(14, 15).Radius(theme.RadiusLG).Justify(ui.SpaceBetween).AlignItems(ui.Stretch).
		Label(it.name).Tooltip(it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.creditGlassCardSurface(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.6)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
			creditMarkMounted(c, marks, it.key, 36, 24)
			ui.Spacer(c)
			icons.DrawHot(c, icons.StageOpen, 13, arrowCol, hot).Margin(2, 0, 0, 0).Shrink(0)
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, it.name).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).
				TextColor(nameCol).SingleLine()
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

// creditCompactName trims parenthetical attribution suffixes for narrow cards
// (keeping the full localized name in tooltips and spacious layouts).
func creditCompactName(name string) string {
	for _, sep := range []string{"（", " ("} {
		if base, _, ok := strings.Cut(name, sep); ok {
			return strings.TrimSpace(base)
		}
	}
	return name
}

func (a *App) vinylCompactCard(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("vinyl:"+it.key)).Column().Grow(1).Shrink(1).MinWidth(0).Height(84).
		Padding(12, 12).Radius(theme.RadiusLG).Justify(ui.SpaceBetween).AlignItems(ui.Stretch).
		Label(it.name).Tooltip(it.name + "\n" + it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.creditGlassCardSurface(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.55)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
			creditMarkMounted(c, marks, it.key, 30, 20)
			ui.Spacer(c)
			icons.DrawHot(c, icons.StageOpen, 12, arrowCol, hot).Margin(1, 0, 0, 0).Shrink(0)
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, creditCompactName(it.name)).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
				TextColor(nameCol).SingleLine()
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

// ---------------------------------------------------------------------------
// Style C · 唱片店贴纸墙 (Record Store Sticker Wall)
// ---------------------------------------------------------------------------

type stickerSpec struct {
	key  string
	tilt float32
	big  bool
}

func (a *App) creditsWallStickerView(c *ui.Context, marks creditMarks, items map[string]creditEntry) {
	isGlass := a.usesGlassVisual()
	board := ui.Column(c).FillWidth().Radius(theme.RadiusXL).Padding(26, 22, 24, 22).
		Gap(18).AlignItems(ui.Center).Clip()
	board.Border(1, theme.PaperRim).
		InsetShadow(0, 0, 0, 0.85, ui.RGBA(255, 255, 255, 0.72)).
		Shadow(0, 4, 18, -4, ui.RGBA(46, 40, 36, 0.06))
	board.Draw(func(p *ui.Painter, r ui.Rect) {
		base := ui.Hex("#FCF7EE")
		if isGlass {
			base = ui.RGBA(252, 247, 238, 0.78)
		}
		p.Fill(r, base, theme.RadiusXL)
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.18, Y: 0.14},
			Radius: max(r.W, r.H) * 0.55,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(232, 90, 58, 0.09), At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, theme.RadiusXL)
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.86, Y: 0.84},
			Radius: max(r.W, r.H) * 0.52,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(0, 173, 216, 0.08), At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, theme.RadiusXL)
	}).Children(func() {
		// Centered header: pill + Thank You + clean [avatar] Lonely Yang (no repo slug).
		ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Padding(3, 10).Radius(theme.RadiusFull).
				Background(theme.LiveCoral.Alpha(0.11)).Center().Children(func() {
				ui.Text(c, "WITH GRATITUDE").FontSize(10).FontWeight(theme.WeightBold). // i18n:ignore
													LetterSpacing(1.2).TextColor(theme.CoralText).SingleLine()
			})
			ui.Text(c, "Thank You").Font(theme.FontBrand).FontSize(30). // i18n:ignore
											LetterSpacing(-0.8).TextColor(theme.InkCharcoal).SingleLine()
			a.creditAuthorButton(c, "sticker:author", 20, theme.FontCaption, false)
			creditSpecialThanks(c, marks)
		})

		rows := [][]stickerSpec{
			{
				{key: "mygo", tilt: -1.4, big: true},
				{key: "go", tilt: 1.3, big: true},
			},
			{
				{key: "kubai", tilt: -1.5},
				{key: "jelly", tilt: 1.2},
				{key: "editorial", tilt: -1.0},
			},
			{
				{key: "gsi", tilt: -1.0},
				{key: "land", tilt: 1.4},
				{key: "sony", tilt: -0.9},
			},
			{
				{key: "deezer", tilt: -1.2},
				{key: "awesome-mygo", tilt: 1.3},
			},
		}
		ui.Column(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			for _, row := range rows {
				ui.Row(c).FillWidth().Gap(12).Justify(ui.Center).AlignItems(ui.Center).Wrap().Children(func() {
					for _, sp := range row {
						a.stickerPlaque(c, marks, items[sp.key], sp)
					}
				})
			}
		})

		ui.Row(c).Gap(10).Justify(ui.Center).AlignItems(ui.Center).Padding(4, 0, 0, 0).Children(func() {
			creditLicensePill(c, "sticker:license")
			creditGitHubPill(c, "sticker:repo", marks)
		})
	})
}

func (a *App) stickerPlaque(c *ui.Context, marks creditMarks, it creditEntry, sp stickerSpec) {
	padV, padH := float32(10), float32(13)
	gap := float32(9)
	nameSize := float32(theme.FontCaption)
	if sp.big {
		padV, padH = 12, 18
		gap = 12
		nameSize = theme.FontTitleSm
	}
	b := ui.ButtonBase(c.Key("sticker:"+it.key)).Row().Padding(padV, padH).Gap(gap).
		Radius(14).AlignItems(ui.Center).Shrink(0).
		Label(it.name).Tooltip(it.url)
	hot := b.Hovered() || b.FocusVisible()
	angle := sp.tilt
	if hot || c.Preferences().ReduceMotion {
		angle = 0
	}
	curAngle := b.Animate("tilt", angle, 180*time.Millisecond)
	if c.Preferences().ReduceMotion {
		curAngle = 0
	}
	b.Rotate(curAngle)
	b.LinearGradient(ui.LinearGradient{
		Angle: 145,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FFFFFF"), At: 0},
			{Color: ui.Hex("#FFFFFF"), At: 0.62},
			{Color: it.accent.Mix(ui.Hex("#FFFFFF"), 0.89), At: 1},
		},
	})
	if hot {
		b.Border(1, it.accent.Alpha(0.32)).
			Shadow(0, 8, 20, -4, ui.RGBA(46, 40, 36, 0.14))
	} else {
		b.Border(1, ui.RGBA(46, 40, 36, 0.08)).
			Shadow(0, 4, 12, -2, ui.RGBA(46, 40, 36, 0.09))
	}
	nameCol := theme.InkCharcoal
	if hot {
		nameCol = theme.CoralText
	}
	if b.Children(func() {
		// Kubai & Jelly are strictly frameless on Sticker Wall; PP Editorial New keeps its PP mark.
		switch {
		case sp.big:
			creditMarkMounted(c, marks, it.key, 38, 24)
		case it.key == "kubai" || it.key == "jelly":
			creditMarkRaw(c, marks, it.key, 26)
		case it.key == "editorial" || it.key == "awesome-mygo":
			creditMarkRaw(c, marks, it.key, 28)
		default:
			creditMarkMounted(c, marks, it.key, 28, 19)
		}
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, it.name).FontSize(nameSize).FontWeight(theme.WeightBold).
				TextColor(nameCol).SingleLine()
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

// ---------------------------------------------------------------------------
// Style D · 液态玻璃陈列柜 (Liquid Glass Vitrine)
// ---------------------------------------------------------------------------

func (a *App) creditsWallGlassView(c *ui.Context, marks creditMarks, items map[string]creditEntry) {
	isGlass := a.usesGlassVisual()
	cabinet := ui.Column(c).FillWidth().Radius(24).Padding(16).Gap(12).Clip()
	cabinet.Border(1, ui.RGBA(46, 40, 36, 0.045)).
		InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.52)).
		Shadow(0, 6, 22, -6, ui.RGBA(46, 40, 36, 0.055))
	cabinet.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isGlass {
			p.Fill(r, ui.Hex("#FAF7F1"), 24)
			return
		}
		p.Fill(r, ui.RGBA(248, 244, 238, 0.72), 24)
		auras := []struct {
			cx, cy float32
			col    ui.Color
		}{
			{0.16, 0.34, ui.RGBA(94, 107, 133, 0.14)},
			{0.52, 0.24, ui.RGBA(107, 92, 231, 0.11)},
			{0.84, 0.28, ui.RGBA(255, 92, 119, 0.11)},
			{0.80, 0.68, ui.RGBA(162, 56, 255, 0.10)},
			{0.24, 0.80, ui.RGBA(0, 173, 216, 0.11)},
		}
		rad := max(r.W, r.H) * 0.42
		for _, au := range auras {
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: au.cx, Y: au.cy},
				Radius: rad,
				Stops: []ui.GradientStop{
					{Color: au.col, At: 0},
					{Color: ui.Transparent, At: 1},
				},
			}, 24)
		}
	}).Children(func() {
		topBar := ui.Column(c).FillWidth().Padding(12, 14).Radius(18)
		a.styleVitrineSubPane(topBar)
		topBar.Children(func() {
			creditByline(c, marks, func() {
				a.creditAuthorButton(c, "glass:author", 32, theme.FontBody, true)
			}, func() {
				creditLicensePill(c, "glass:license")
				creditGitHubPill(c, "glass:repo", marks)
			})
		})

		// Asymmetric 2-column bento: left CORE ENGINE rail + right 2x2 luminous grid.
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Stretch).Children(func() {
			engineBox := ui.Column(c).Width(244).Shrink(0).Padding(12).Gap(10).Radius(18)
			a.styleVitrineSubPane(engineBox)
			engineBox.Children(func() {
				creditEyebrow(c, "CORE ENGINE") // i18n:ignore
				ui.Column(c).Grow(1).FillWidth().Gap(10).Children(func() {
					a.glassEngineCard(c, marks, items["mygo"])
					a.glassEngineCard(c, marks, items["go"])
				})
			})

			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(12).Children(func() {
				ui.Row(c).FillWidth().Grow(1).Gap(12).AlignItems(ui.Stretch).Children(func() {
					a.glassFeatureTile(c, marks, items["kubai"])
					a.glassFeatureTile(c, marks, items["jelly"])
				})
				ui.Row(c).FillWidth().Grow(1).Gap(12).AlignItems(ui.Stretch).Children(func() {
					a.glassFeatureTile(c, marks, items["editorial"])
					a.glassFeatureTile(c, marks, items["deezer"])
				})
			})
		})

		// Bottom 2x2 frosted grid (all icons frameless, full GSI attribution fits cleanly).
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
				a.glassBottomStripCard(c, marks, items["gsi"])
				a.glassBottomStripCard(c, marks, items["land"])
			})
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
				a.glassBottomStripCard(c, marks, items["sony"])
				a.glassBottomStripCard(c, marks, items["awesome-mygo"])
			})
		})
	})
}

func (a *App) styleVitrineSubPane(el ui.Element) {
	if a.usesGlassVisual() {
		el.Background(ui.RGBA(255, 255, 255, 0.56)).
			Border(1, ui.RGBA(255, 255, 255, 0.56)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.65)).
			Shadow(0, 3, 12, -3, ui.RGBA(46, 40, 36, 0.045))
		return
	}
	el.Background(ui.Hex("#FFFEFB")).
		Border(1, ui.RGBA(46, 40, 36, 0.045)).
		Shadow(0, 2, 8, -2, ui.RGBA(46, 40, 36, 0.04))
}

func (a *App) glassEngineCard(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("glass:"+it.key)).Column().FillWidth().Grow(1).MinHeight(92).
		Padding(14, 14).Radius(16).Justify(ui.SpaceBetween).AlignItems(ui.Stretch).
		Label(it.name).Tooltip(it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.styleVitrineTile(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.6)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
			// Frameless logo directly on glass.
			creditMarkRaw(c, marks, it.key, 32)
			ui.Spacer(c)
			icons.DrawHot(c, icons.StageOpen, 13, arrowCol, hot).Shrink(0)
		})
		// Title left, role subtitle right (per Image 3 annotation).
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, it.name).FontSize(theme.FontBody + 1).FontWeight(theme.WeightBold).
				TextColor(nameCol).SingleLine()
			ui.Spacer(c)
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

func (a *App) glassFeatureTile(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("glass:"+it.key)).Column().Grow(1).Shrink(1).MinWidth(0).MinHeight(112).
		Padding(14, 15).Radius(18).Justify(ui.SpaceBetween).AlignItems(ui.Stretch).
		Label(it.name).Tooltip(it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.styleVitrineTile(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.6)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
			// Frameless icon directly on frosted glass card.
			creditMarkRaw(c, marks, it.key, 30)
			ui.Spacer(c)
			icons.DrawHot(c, icons.StageOpen, 13, arrowCol, hot).Shrink(0)
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, it.name).FontSize(theme.FontBody).FontWeight(theme.WeightSemi).
				TextColor(nameCol).SingleLine()
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

func (a *App) glassBottomStripCard(c *ui.Context, marks creditMarks, it creditEntry) {
	b := ui.ButtonBase(c.Key("glass:"+it.key)).Row().Grow(1).Shrink(1).MinWidth(0).Height(58).
		Padding(10, 12).Gap(10).Radius(16).AlignItems(ui.Center).
		Label(it.name).Tooltip(it.name + "\n" + it.url)
	hot := b.Hovered() || b.FocusVisible()
	a.styleVitrineTile(b, it.accent, hot, b.Pressed())
	nameCol := theme.InkCharcoal
	arrowCol := theme.TextSecondary.Alpha(0.55)
	if hot {
		nameCol = theme.CoralText
		arrowCol = theme.CoralText
	}
	if b.Children(func() {
		// Frameless logo directly on frosted glass card.
		creditMarkRaw(c, marks, it.key, 22)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, it.name).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
				TextColor(nameCol).SingleLine()
			ui.Text(c, it.role).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
		})
		icons.DrawHot(c, icons.StageOpen, 12, arrowCol, hot).Shrink(0)
	}).Clicked() {
		c.OpenURL(it.url)
	}
}

func (a *App) styleVitrineTile(b ui.Element, accent ui.Color, hot, pressed bool) {
	isGlass := a.usesGlassVisual()
	switch {
	case pressed:
		b.Background(ui.RGBA(255, 255, 255, 0.90)).Border(1, accent.Alpha(0.32))
	case hot:
		b.Background(ui.RGBA(255, 255, 255, 0.94)).Border(1, accent.Alpha(0.34)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.95)).
			Shadow(0, 6, 18, -4, accent.Alpha(0.18))
	case isGlass:
		b.LinearGradient(ui.LinearGradient{
			Angle: 140,
			Stops: []ui.GradientStop{
				{Color: accent.Mix(ui.Hex("#FFFFFF"), 0.90).Alpha(0.76), At: 0},
				{Color: ui.RGBA(255, 255, 255, 0.72), At: 0.6},
				{Color: ui.RGBA(255, 255, 255, 0.80), At: 1},
			},
		}).Border(1, ui.RGBA(255, 255, 255, 0.56)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.65)).
			Shadow(0, 3, 12, -3, ui.RGBA(46, 40, 36, 0.045))
	default:
		b.Background(ui.Hex("#FFFEFB")).Border(1, ui.RGBA(46, 40, 36, 0.045)).
			Shadow(0, 1, 4, 0, ui.RGBA(46, 40, 36, 0.035))
	}
}

// ---------------------------------------------------------------------------
// Style E · 音乐节阵容海报 (Festival Lineup Poster)
// ---------------------------------------------------------------------------

func (a *App) creditsWallPosterView(c *ui.Context, marks creditMarks, items map[string]creditEntry) {
	isGlass := a.usesGlassVisual()
	outer := ui.Box(c).FillWidth().Radius(theme.RadiusXL).Padding(12).Clip()
	outer.Border(1, theme.PaperRim).
		InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
		Shadow(0, 4, 18, -4, ui.RGBA(46, 40, 36, 0.06))
	outer.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := ui.Hex("#FFFDF9")
		if isGlass {
			bg = ui.RGBA(255, 253, 249, 0.92)
		}
		p.Fill(r, bg, theme.RadiusXL)
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.04},
			Radius: max(r.W, r.H) * 0.52,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(232, 90, 58, 0.09), At: 0},
				{Color: ui.Transparent, At: 1},
			},
		}, theme.RadiusXL)
	}).Children(func() {
		ui.Column(c).FillWidth().Radius(13).Border(1, theme.LiveCoral.Alpha(0.16)).
			Padding(26, 24, 18, 24).Gap(18).AlignItems(ui.Center).Children(func() {
			// Poster masthead.
			ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "OPEN SOURCE & PUBLIC DATA LINEUP").FontSize(10).FontWeight(theme.WeightBold). // i18n:ignore
																LetterSpacing(1.6).TextColor(theme.CoralText).SingleLine()
				brandWordmarkSized(c, 32, -1.0)
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "VOL. "+a.opt.Version).Font(theme.FontMono).FontSize(10.5). // i18n:ignore
														LetterSpacing(1.2).TextColor(theme.TextSecondary).SingleLine()
					ui.Text(c, "CREDITS EDITION").Font(theme.FontMono).FontSize(10.5). // i18n:ignore
														LetterSpacing(1.2).TextColor(theme.TextSecondary).SingleLine()
				})
			})

			ui.Box(c).FillWidth().Height(1).Background(theme.InkCharcoal.Alpha(0.08))

			// Tier 1: HEADLINERS.
			a.posterTier(c, "HEADLINERS", func() { // i18n:ignore
				for _, key := range []string{"mygo", "go"} {
					a.posterLineupItem(c, marks, items[key], 28, 18, theme.WeightBold)
				}
			})

			// Tier 2: VISUAL & TYPOGRAPHY.
			a.posterTier(c, "VISUAL & TYPOGRAPHY", func() { // i18n:ignore
				for _, key := range []string{"kubai", "jelly", "editorial"} {
					a.posterLineupItem(c, marks, items[key], 22, 14, theme.WeightSemi)
				}
			})

			// Tier 3: MAPS, APIS & COMMUNITY (explicit 3 + 2 centered rows).
			ui.Column(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "MAPS, APIS & COMMUNITY").FontSize(10).FontWeight(theme.WeightSemi).LetterSpacing(1.4). // i18n:ignore
																	TextColor(theme.TextSecondary.Alpha(0.75)).SingleLine()
				ui.Row(c).FillWidth().Gap(18).Justify(ui.Center).AlignItems(ui.Center).Wrap().Children(func() {
					for _, key := range []string{"gsi", "land", "sony"} {
						a.posterLineupItem(c, marks, items[key], 18, 12, theme.WeightMedium)
					}
				})
				ui.Row(c).FillWidth().Gap(18).Justify(ui.Center).AlignItems(ui.Center).Wrap().Children(func() {
					for _, key := range []string{"deezer", "awesome-mygo"} {
						a.posterLineupItem(c, marks, items[key], 18, 12, theme.WeightMedium)
					}
				})
			})

			ui.Box(c).FillWidth().Height(1).Background(theme.InkCharcoal.Alpha(0.08))

			creditByline(c, marks, func() {
				a.creditAuthorButton(c, "poster:author", 26, theme.FontCaption, false)
			}, func() {
				mitShieldBadge(c, "poster:mit", creditsLicenseURL)
				creditGitHubPill(c, "poster:repo", marks)
			})
		})
	})
}

func (a *App) posterTier(c *ui.Context, label string, items func()) {
	ui.Column(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(10).FontWeight(theme.WeightSemi).LetterSpacing(1.4).
			TextColor(theme.TextSecondary.Alpha(0.75)).SingleLine()
		ui.Row(c).FillWidth().Gap(18).Justify(ui.Center).AlignItems(ui.Center).Wrap().Children(items)
	})
}

func (a *App) posterLineupItem(c *ui.Context, marks creditMarks, it creditEntry, iconSize, fontSize float32, weight int) {
	b := ui.ButtonBase(c.Key("poster:"+it.key)).Row().Gap(8).Padding(4, 8).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).
		Label(it.name).Tooltip(it.role + "\n" + it.url)
	hot := b.Hovered() || b.FocusVisible()
	if hot {
		b.Background(theme.LiveCoral.Alpha(0.08))
	}
	nameCol := theme.InkCharcoal
	if hot {
		nameCol = theme.CoralText
	}
	if b.Children(func() {
		creditMarkRaw(c, marks, it.key, iconSize)
		ui.Text(c, it.name).FontSize(fontSize).FontWeight(weight).
			TextColor(nameCol).SingleLine()
	}).Clicked() {
		c.OpenURL(it.url)
	}
}
