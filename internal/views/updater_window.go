package views

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/buildinfo"
	"livedoki/internal/icons"
	"livedoki/internal/nativeglass"
	"livedoki/internal/theme"
	"livedoki/internal/updater"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

const (
	updateHeaderH       = 40
	updateTrafficLightX = 16
	updateTrafficLightY = 13
	updateIconSize      = 64
)

// UpdateWindowSize returns the content dimensions (DIPs) for st.
func UpdateWindowSize(st updater.State) (width, height int) {
	switch st.Phase {
	case updater.PhaseAvailable:
		if len(st.Notes) > 0 {
			return 540, 418
		}
		return 480, 216
	case updater.PhaseError:
		if st.ErrorDetail != "" {
			return 460, 238
		}
		return 460, 184
	case updater.PhaseReady:
		return 472, 184
	default:
		return 460, 184
	}
}

// UpdateView renders LiveDoki's native Liquid Glass software update window.
type UpdateView struct {
	sess               *updater.Session
	appIconKey         string
	iconBmp            *ui.Bitmap
	materialPref       string
	reduceTransparency bool
	nativeGlass        bool

	prompt      int
	answered    int
	checked     bool
	notesScroll ui.ScrollState

	lastSize [2]int
	onResize func(w, h int)
}

// NewUpdateView creates a native update window view bound to sess.
func NewUpdateView(sess *updater.Session, appIconKey, materialPref string, nativeGlass, reduceTransparency bool) *UpdateView {
	v := &UpdateView{
		sess:               sess,
		appIconKey:         appicons.Normalize(appIconKey),
		materialPref:       materialPref,
		nativeGlass:        nativeGlass,
		reduceTransparency: reduceTransparency,
		prompt:             -1,
		answered:           -1,
	}
	v.loadIcon()
	return v
}

// SetMaterial updates material preference and Reduce Transparency live.
func (v *UpdateView) SetMaterial(materialPref string, reduceTransparency bool) {
	v.materialPref = materialPref
	v.reduceTransparency = reduceTransparency
}

// SetAppIcon updates the displayed app icon live.
func (v *UpdateView) SetAppIcon(key string) {
	norm := appicons.Normalize(key)
	if norm == v.appIconKey && v.iconBmp != nil {
		return
	}
	v.appIconKey = norm
	v.loadIcon()
}

func (v *UpdateView) loadIcon() {
	v.iconBmp, _ = ui.DecodeBitmap(appicons.Thumb(v.appIconKey))
}

func (v *UpdateView) wantsPaper() bool {
	return v.reduceTransparency || v.materialPref == config.MaterialPaper
}

func (v *UpdateView) usesNativeGlass(c *ui.Context) bool {
	return !v.wantsPaper() && (v.nativeGlass || c.Vibrancy())
}

// View builds one frame of the software update window.
func (v *UpdateView) View(c *ui.Context) {
	st, _ := v.sess.Current()
	if st.Prompt != v.prompt {
		v.prompt = st.Prompt
		v.checked = st.AutomaticDownloads
		v.answered = -1
	}

	c.SetTheme(theme.Spotlight())
	useGlass := !v.wantsPaper()
	native := v.usesNativeGlass(c)

	if native {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(theme.WindowBackdrop)
	}

	if v.onResize != nil {
		w, h := UpdateWindowSize(st)
		sz := [2]int{w, h}
		if sz != v.lastSize {
			v.lastSize = sz
			v.onResize(w, h)
		}
	}

	v.handleShortcuts(c, st)

	root := ui.Column(c).Fill()
	if native {
		root.Gradient(ui.RGBA(255, 254, 251, 0.30), ui.RGBA(244, 239, 230, 0.16), 180).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim)
	} else if useGlass {
		root.Material(theme.FloatingPanelMaterial()).
			InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim)
	}

	root.Children(func() {
		v.header(c)
		ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Padding(4, 24, 20).Gap(14).Children(func() {
			if st.Phase == updater.PhaseAvailable {
				v.availableBody(c, st, useGlass)
			} else {
				v.statusBody(c, st, useGlass)
			}
			v.footer(c, st, useGlass)
		})
	})
}

func (v *UpdateView) header(c *ui.Context) {
	bar := c.TitleBar()
	sidePad := float32(20)
	if bar.Left > 0 {
		sidePad = max(sidePad, bar.Left+8)
	}
	if bar.Right > 0 {
		sidePad = max(sidePad, bar.Right+8)
	}
	ui.Row(c).Height(updateHeaderH).FillWidth().Shrink(0).
		Padding(0, sidePad).AlignItems(ui.Center).Justify(ui.Center).DragWindow().Children(func() {
		ui.Text(c, locales.UpdaterTitle()).
			FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
			TextColor(theme.TextSecondary).SingleLine()
	})
}

func (v *UpdateView) iconWithBadge(c *ui.Context, st updater.State) {
	ui.Box(c).Size(updateIconSize, updateIconSize).Shrink(0).Children(func() {
		tile := ui.Box(c).Size(updateIconSize, updateIconSize).Radius(16).Clip().
			InsetShadow(0, 0, 0, 0.75, theme.GlassInnerRim).
			Shadow(0, 6, 16, -3, ui.RGBA(46, 42, 40, 0.18))
		tile.Children(func() {
			if v.iconBmp != nil {
				ui.Image(c, v.iconBmp).Fit(ui.Cover).Size(updateIconSize, updateIconSize)
			}
		})

		var badgeCol ui.Color
		var badgeIcon icons.Name
		var rotate float32
		switch st.Phase {
		case updater.PhaseUpToDate, updater.PhaseReady:
			badgeCol = theme.StatusSuccess
			badgeIcon = icons.Checked
		case updater.PhaseAvailable:
			badgeCol = theme.LiveCoral
			badgeIcon = icons.Arrow
			rotate = -90
		case updater.PhaseUnavailable:
			badgeCol = theme.StatusWarning
			badgeIcon = icons.Info
		case updater.PhaseError:
			badgeCol = theme.StatusError
			badgeIcon = icons.Review
		default:
			return
		}
		badge := ui.Box(c).Absolute().Bottom(-3).Right(-3).Size(22, 22).Radius(theme.RadiusFull).
			Background(badgeCol).Border(2, theme.CloudWhite).
			Shadow(0, 2, 6, 0, ui.RGBA(46, 42, 40, 0.20)).Center()
		badge.Children(func() {
			if st.Phase == updater.PhaseUpToDate || st.Phase == updater.PhaseReady {
				// Crisp checkmark inside the colored badge (icons.Checked itself is a filled circle).
				ui.Box(c).Size(11, 11).Draw(func(p *ui.Painter, r ui.Rect) {
					var path ui.Path
					path.MoveTo(r.X+r.W*0.14, r.Y+r.H*0.52)
					path.LineTo(r.X+r.W*0.40, r.Y+r.H*0.78)
					path.LineTo(r.X+r.W*0.86, r.Y+r.H*0.24)
					p.StrokePath(&path, 2.0, theme.CloudWhite)
				})
				return
			}
			ic := icons.Draw(c, badgeIcon, 12, theme.CloudWhite)
			if rotate != 0 {
				ic.Rotate(rotate)
			}
		})
	})
}

func (v *UpdateView) statusBody(c *ui.Context, st updater.State, useGlass bool) {
	ui.Row(c).Grow(1).Shrink(1).MinHeight(0).Gap(18).AlignItems(ui.Start).Padding(4, 0, 0, 0).Children(func() {
		v.iconWithBadge(c, st)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
			switch st.Phase {
			case updater.PhaseChecking:
				ui.Text(c, locales.UpdaterChecking()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
				updateVersionRow(c, st.CurrentVersion, "")
				updateProgressBar(c, "checking-bar", -1)
			case updater.PhaseUpToDate:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, locales.UpdaterUpToDate()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
					pillTagSM(c, locales.UpdaterUpToDateBadge(), theme.StatusSuccess)
				})
				updaterBrandText(c, locales.UpdaterUpToDateBody(buildinfo.Name, "v"+st.CurrentVersion), theme.FontBody)
			case updater.PhaseDownloading:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, locales.UpdaterDownloading()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight).Grow(1).Shrink(1).MinWidth(0)
					if st.NewVersion != "" {
						versionPill(c, "v"+st.NewVersion, true)
					}
				})
				progress := float64(-1)
				if st.Total > 0 {
					progress = min(max(float64(st.Downloaded)/float64(st.Total), 0), 1)
				}
				updateProgressBar(c, "download-bar", progress)
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					if st.Total > 0 {
						done := updater.FormatMegabytes(st.Downloaded)
						total := updater.FormatMegabytes(st.Total)
						ui.Text(c, locales.UpdaterProgressMb(done, total)).
							Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
						ui.Spacer(c)
						pct := int(math.Round(progress * 100))
						ui.Text(c, fmt.Sprintf("%d%%", pct)).
							Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(theme.CoralText).SingleLine()
					} else {
						ui.Text(c, locales.UpdaterConnecting()).
							FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
					}
				})
			case updater.PhaseInstalling:
				ui.Text(c, locales.UpdaterInstalling()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
				ui.Text(c, locales.UpdaterInstallingBody()).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).LineHeight(theme.LineBody)
				updateProgressBar(c, "install-bar", -1)
			case updater.PhaseReady:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, locales.UpdaterReady()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
					pillTagSM(c, locales.UpdaterReadyBadge(), theme.StatusSuccess)
					if st.NewVersion != "" {
						versionPill(c, "v"+st.NewVersion, true)
					}
				})
				updaterBrandText(c, locales.UpdaterReadyBody(buildinfo.Name, "v"+st.NewVersion), theme.FontBody)
			case updater.PhaseUnavailable:
				ui.Text(c, locales.UpdaterUnavailable()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
				msg := locales.UpdaterUnavailableReadonly(buildinfo.Name)
				if st.DevBuild {
					msg = locales.UpdaterUnavailableDev()
				}
				updaterBrandText(c, msg, theme.FontBody)
			case updater.PhaseError:
				ui.Text(c, locales.UpdaterError()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight)
				msg := locales.UpdaterErrorCheck()
				if st.ErrorKind == updater.ErrorInstall {
					msg = locales.UpdaterErrorInstall()
				}
				ui.Text(c, msg).FontSize(theme.FontBody).TextColor(theme.TextSecondary).LineHeight(theme.LineBody)
				if st.ErrorDetail != "" {
					boxBG := theme.CloudWhite
					if useGlass {
						boxBG = ui.RGBA(255, 254, 251, 0.68)
					}
					ui.Box(c).FillWidth().Padding(8, 10).Radius(10).Background(boxBG).
						Border(1, theme.PaperRim).Children(func() {
						ui.Text(c, st.ErrorDetail).Font(theme.FontMono).FontSize(theme.FontMicro).
							TextColor(theme.TextSecondary).LineHeight(theme.LineBody).Selectable()
					})
				}
			}
		})
	})
}

func (v *UpdateView) availableBody(c *ui.Context, st updater.State, useGlass bool) {
	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Gap(12).Children(func() {
		ui.Row(c).Gap(16).AlignItems(ui.Start).Shrink(0).Children(func() {
			v.iconWithBadge(c, st)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(6).Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, locales.UpdaterAvailable()).FontSize(theme.FontTitleSm).FontWeight(theme.WeightBold).LineHeight(theme.LineTight).Shrink(0)
					ui.Spacer(c)
					if !st.ReleaseDate.IsZero() {
						ui.Text(c, st.ReleaseDate.Format("2006-01-02")).
							Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.TextSecondary).SingleLine()
					}
				})
				updateVersionRow(c, st.CurrentVersion, st.NewVersion)
				updaterBrandText(c, locales.UpdaterAvailableBody(buildinfo.Name, "v"+st.NewVersion), theme.FontCaption)
			})
		})

		if len(st.Notes) > 0 {
			ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Gap(6).Children(func() {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Padding(0, 2).Shrink(0).Children(func() {
					icons.Draw(c, icons.UpdateLog, theme.IconSM, theme.CoralText).Shrink(0)
					ui.Text(c, locales.UpdaterReleaseNotes()).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).TextColor(theme.TextSecondary).SingleLine()
				})
				cardBG := theme.CloudWhite
				if useGlass {
					cardBG = ui.RGBA(255, 254, 251, 0.72)
				}
				notesCard := ui.Box(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Radius(14).
					Background(cardBG).Border(1, theme.PaperRim).
					InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
					Shadow(0, 2, 10, -2, theme.ShadowSubtle).Clip()
				notesCard.Children(func() {
					scrollOnMove(c, ui.Scroll(c.Key("updater-notes-scroll")).Fill(), &v.notesScroll).Children(func() {
						ui.Column(c).FillWidth().Padding(12, 14).Gap(6).Children(func() {
							renderUpdateMarkdown(c, st.Notes, false, 0)
						})
					})
				})
			})
		}

		// Auto-download toggle matching filterCheckbox styling.
		cb := ui.CheckboxBase(c.Key("updater-auto-download"), &v.checked).
			Row().Gap(7).AlignItems(ui.Center).AlignSelf(ui.Start).
			Radius(theme.RadiusSM).Padding(3, 6, 3, 2).
			Label(locales.UpdaterAutoDownload())
		hot := cb.Hovered() || cb.FocusVisible()
		if cb.Hovered() {
			cb.Background(theme.GlassHover)
		}
		cb.Children(func() {
			if v.checked {
				icons.DrawHot(c, icons.Checked, theme.IconMD, theme.Action, hot).Shrink(0)
			} else {
				ui.Box(c).Size(14, 14).Margin(0, 1.5).Border(1.4, theme.TextSecondary).Radius(4).Shrink(0)
			}
			ui.Text(c, locales.UpdaterAutoDownload()).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).SingleLine()
		})
	})
}

func (v *UpdateView) footer(c *ui.Context, st updater.State, useGlass bool) {
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		switch st.Phase {
		case updater.PhaseChecking, updater.PhaseDownloading:
			ui.Spacer(c)
			if updatePillButton(c, "cancel", locales.CommonCancel(), btnSecondary, useGlass, false).Clicked() {
				v.respond(st, updater.ActionCancel)
			}
		case updater.PhaseInstalling:
			ui.Spacer(c)
			updatePillButton(c, "cancel", locales.CommonCancel(), btnSecondary, useGlass, true)
		case updater.PhaseUpToDate, updater.PhaseUnavailable:
			ui.Spacer(c)
			if updatePillButton(c, "ok", locales.UpdaterOk(), btnPrimary, useGlass, false).MinWidth(86).Clicked() {
				v.respond(st, updater.ActionOK)
			}
		case updater.PhaseAvailable:
			if updatePillButton(c, "skip", locales.UpdaterSkip(), btnGhost, useGlass, false).Clicked() {
				v.respond(st, updater.ActionSkip)
			}
			ui.Spacer(c)
			if updatePillButton(c, "later", locales.UpdaterRemindLater(), btnSecondary, useGlass, false).Clicked() {
				v.respond(st, updater.ActionLater)
			}
			if updatePillButton(c, "install", locales.UpdaterInstallRelaunch(), btnPrimary, useGlass, false).Clicked() {
				v.respond(st, updater.ActionInstall)
			}
		case updater.PhaseReady:
			ui.Spacer(c)
			if updatePillButton(c, "later", locales.UpdaterLater(), btnSecondary, useGlass, false).Clicked() {
				v.respond(st, updater.ActionLater)
			}
			if updatePillButton(c, "relaunch", locales.UpdaterRelaunch(), btnPrimary, useGlass, false).Clicked() {
				v.respond(st, updater.ActionRelaunch)
			}
		case updater.PhaseError:
			ui.Spacer(c)
			if st.CanRetry {
				if updatePillButton(c, "retry", locales.UpdaterRetry(), btnSecondary, useGlass, false).Clicked() {
					v.respond(st, updater.ActionRetry)
				}
			}
			if updatePillButton(c, "ok", locales.UpdaterOk(), btnPrimary, useGlass, false).MinWidth(86).Clicked() {
				v.respond(st, updater.ActionOK)
			}
		}
	})
}

func (v *UpdateView) handleShortcuts(c *ui.Context, st updater.State) {
	if v.answered == st.Prompt {
		return
	}
	if c.Shortcut(0, ui.KeyEscape) {
		switch st.Phase {
		case updater.PhaseChecking, updater.PhaseDownloading:
			v.respond(st, updater.ActionCancel)
		case updater.PhaseAvailable, updater.PhaseReady:
			v.respond(st, updater.ActionLater)
		case updater.PhaseUpToDate, updater.PhaseUnavailable, updater.PhaseError:
			v.respond(st, updater.ActionOK)
		}
		return
	}
	if c.Shortcut(0, ui.KeyEnter) {
		switch st.Phase {
		case updater.PhaseAvailable:
			v.respond(st, updater.ActionInstall)
		case updater.PhaseReady:
			v.respond(st, updater.ActionRelaunch)
		case updater.PhaseUpToDate, updater.PhaseUnavailable, updater.PhaseError:
			v.respond(st, updater.ActionOK)
		}
	}
}

func (v *UpdateView) respond(st updater.State, action updater.Action) {
	if v.answered == st.Prompt {
		return
	}
	v.answered = st.Prompt
	v.sess.Respond(st.Prompt, action, v.checked)
}

func updaterBrandText(c *ui.Context, text string, size float32) ui.Element {
	parts := strings.Split(text, buildinfo.Name)
	spans := make([]ui.Span, 0, len(parts)*3)
	brandSize := size + 1.5
	prefix, suffix, hasDoki := strings.Cut(buildinfo.Name, "Doki")
	for i, part := range parts {
		if part != "" {
			spans = append(spans, ui.Span{Text: part})
		}
		if i == len(parts)-1 {
			continue
		}
		if !hasDoki {
			spans = append(spans, ui.Span{
				Text:          buildinfo.Name,
				Font:          theme.FontBrand,
				Size:          brandSize,
				Color:         theme.InkCharcoal,
				LetterSpacing: -0.5,
			})
			continue
		}
		if prefix != "" {
			spans = append(spans, ui.Span{
				Text:          prefix,
				Font:          theme.FontBrand,
				Size:          brandSize,
				Color:         theme.InkCharcoal,
				LetterSpacing: -0.5,
			})
		}
		spans = append(spans, ui.Span{
			Text:          "Doki",
			Font:          theme.FontBrand,
			Size:          brandSize,
			Color:         theme.LiveCoral,
			LetterSpacing: -0.5,
		})
		if suffix != "" {
			spans = append(spans, ui.Span{
				Text:          suffix,
				Font:          theme.FontBrand,
				Size:          brandSize,
				Color:         theme.InkCharcoal,
				LetterSpacing: -0.5,
			})
		}
	}
	return ui.RichText(c, spans...).FontSize(size).TextColor(theme.TextSecondary).LineHeight(theme.LineBody)
}

func updateVersionRow(c *ui.Context, current, next string) {
	ui.Row(c).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
		if next == "" {
			ui.Text(c, locales.UpdaterCurrentVersion()).FontSize(theme.FontCaption).TextColor(theme.TextSecondary).SingleLine()
			if current != "" {
				versionPill(c, "v"+current, false)
			}
			return
		}
		if current != "" {
			versionPill(c, "v"+current, false)
			icons.Draw(c, icons.Arrow, theme.IconXS, theme.TextSecondary).Shrink(0)
		}
		versionPill(c, "v"+next, true)
	})
}

func versionPill(c *ui.Context, text string, highlight bool) ui.Element {
	bg := theme.GlassTrackFill
	fg := theme.TextSecondary
	if highlight {
		bg = theme.LiveCoral.Alpha(0.14)
		fg = theme.CoralText
	}
	return ui.Box(c).Height(20).Padding(0, 8).Radius(theme.RadiusFull).Background(bg).Center().Shrink(0).Children(func() {
		ui.Text(c, text).Font(theme.FontMono).FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
	})
}

func updatePillButton(c *ui.Context, key, label string, variant btnVariant, useGlass, disabled bool) ui.Element {
	b := ui.ButtonBase(c.Key("upd-btn:"+key)).Height(float32(btnMD)).Padding(0, 14).Gap(6).
		Radius(theme.RadiusFull).AlignItems(ui.Center).Justify(ui.Center).
		Label(label).Disabled(disabled).Shrink(0)
	switch variant {
	case btnPrimary:
		b.Background(theme.Action).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.24)).
			Shadow(0, 2, 10, -2, theme.LiveCoral.Alpha(0.38))
		if !disabled {
			switch {
			case b.Pressed():
				b.Background(theme.Action.Mix(theme.InkCharcoal, 0.16))
			case b.Hovered():
				b.Background(theme.Action.Mix(theme.InkCharcoal, 0.08))
			}
		}
	case btnSecondary:
		if useGlass {
			b.Background(ui.RGBA(255, 255, 255, 0.62)).
				Border(1, theme.PaperRim).
				InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
				Shadow(0, 1, 3, 0, theme.ShadowSubtle)
			if !disabled {
				switch {
				case b.Pressed():
					b.Background(ui.RGBA(255, 255, 255, 0.42))
				case b.Hovered():
					b.Background(ui.RGBA(255, 255, 255, 0.88)).Border(1, theme.Hairline)
				}
			}
		} else {
			stylePillVariant(b, btnSecondary, false, disabled)
		}
	default: // btnGhost
		stylePillVariant(b, btnGhost, false, disabled)
	}
	if disabled {
		b.Opacity(theme.DisabledOpacity)
	}
	fg := theme.InkCharcoal
	weight := theme.WeightRegular
	switch variant {
	case btnPrimary:
		fg = theme.CloudWhite
		weight = theme.WeightMedium
	case btnGhost:
		fg = theme.TextSecondary
		if !disabled && (b.Hovered() || b.FocusVisible()) {
			fg = theme.InkCharcoal
		}
	}
	return b.Children(func() {
		ui.Text(c, label).FontSize(theme.FontBody).FontWeight(weight).TextColor(fg).SingleLine()
	})
}

func updateProgressBar(c *ui.Context, key string, value float64) {
	track := ui.Box(c.Key(key)).FillWidth().Height(7).Radius(theme.RadiusFull).Clip()
	indeterminate := value < 0
	var phase float32
	if indeterminate {
		if c.Preferences().ReduceMotion {
			phase = 0.25
		} else {
			phase = track.Loop("indeterminate:"+key, 1500*time.Millisecond, ui.Linear)
		}
	} else {
		clamped := float32(min(max(value, 0), 1))
		phase = track.AnimateTo("progress:"+key, clamped, ui.Animation{
			Duration: 200 * time.Millisecond,
			Ease:     ui.EaseOut,
		})
	}
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		rad := r.H / 2
		p.Fill(r, theme.GlassTrackFill, rad)
		p.Stroke(r, ui.RGBA(46, 42, 40, 0.06), 0.75, rad)
		grad := ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: theme.LiveCoral, At: 0},
				{Color: ui.Hex("#F27A54"), At: 0.65},
				{Color: theme.WarmSpotlight.Mix(theme.LiveCoral, 0.40), At: 1},
			},
		}
		if indeterminate {
			segW := r.W * 0.36
			travel := r.W - segW
			// Smooth sinusoidal oscillation across the track.
			t := float64(phase) * 2 * math.Pi
			pos := float32((1 - math.Cos(t)) / 2)
			seg := ui.Rect{X: r.X + travel*pos, Y: r.Y, W: segW, H: r.H}
			p.Shadow(seg, rad, 0, 1, 8, -1, theme.LiveCoral.Alpha(0.32))
			p.FillGradient(seg, grad, rad)
			p.Fill(ui.Rect{X: seg.X + 2, Y: seg.Y + 0.8, W: max(seg.W-4, 0), H: max(seg.H*0.36, 1)}, ui.RGBA(255, 255, 255, 0.32), rad)
			return
		}
		fillW := r.W * phase
		if fillW < 1 {
			return
		}
		fill := ui.Rect{X: r.X, Y: r.Y, W: max(fillW, r.H), H: r.H}
		if fill.W > r.W {
			fill.W = r.W
		}
		p.Shadow(fill, rad, 0, 1, 8, -1, theme.LiveCoral.Alpha(0.30))
		p.FillGradient(fill, grad, rad)
		p.Fill(ui.Rect{X: fill.X + 2, Y: fill.Y + 0.8, W: max(fill.W-4, 0), H: max(fill.H*0.36, 1)}, ui.RGBA(255, 255, 255, 0.30), rad)
	})
}

func renderUpdateMarkdown(c *ui.Context, blocks []updater.Block, tight bool, depth int) {
	for i, b := range blocks {
		var topGap float32
		switch {
		case i == 0 || tight:
		case b.Kind == updater.BlockHeading:
			topGap = 6
		case blocks[i-1].Kind == updater.BlockHeading:
			topGap = 1
		default:
			topGap = 3
		}
		el := renderUpdateBlock(c, b, depth)
		if topGap > 0 {
			el.Margin(topGap, 0, 0, 0)
		}
	}
}

func renderUpdateBlock(c *ui.Context, b updater.Block, depth int) ui.Element {
	switch b.Kind {
	case updater.BlockHeading:
		size := float32(theme.FontBody)
		if b.Level <= 2 {
			size = theme.FontTitleSm - 1
		}
		return renderUpdateParagraph(c, b.Inlines).FontSize(size).FontWeight(theme.WeightSemi).TextColor(theme.InkCharcoal)
	case updater.BlockList:
		return ui.Column(c).FillWidth().Gap(3).Children(func() {
			for i, item := range b.Items {
				ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Start).Children(func() {
					marker := "•"
					if b.Ordered {
						marker = strconv.Itoa(i+1) + "."
					} else if depth > 0 {
						marker = "◦"
					}
					ui.Text(c, marker).FontSize(theme.FontCaption).TextColor(theme.CoralText).
						Width(12).TextAlign(ui.Center).Shrink(0).Padding(1, 0, 0, 0)
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
						renderUpdateMarkdown(c, item, true, depth+1)
					})
				})
			}
		})
	case updater.BlockQuote:
		return ui.Column(c).FillWidth().BorderWidth(0, 0, 0, 2).BorderColor(theme.LiveCoral.Alpha(0.45)).
			Padding(2, 0, 2, 10).TextColor(theme.TextSecondary).Children(func() {
			renderUpdateMarkdown(c, b.Blocks, false, depth)
		})
	case updater.BlockCode:
		return ui.ScrollHorizontal(c).FillWidth().Background(theme.GlassTrackFill).Radius(theme.RadiusSM).Children(func() {
			ui.Text(c, b.Text).Font(theme.FontMono).FontSize(theme.FontMicro).TextColor(theme.InkCharcoal).
				NoWrap().Padding(6, 10).Selectable()
		})
	case updater.BlockRule:
		return ui.Box(c).FillWidth().Height(1).Background(theme.Hairline).Margin(4, 0)
	default:
		return renderUpdateParagraph(c, b.Inlines).FontSize(theme.FontCaption).TextColor(theme.InkCharcoal).LineHeight(theme.LineBody)
	}
}

func renderUpdateParagraph(c *ui.Context, inlines []updater.Inline) ui.Element {
	return ui.RichText(c).Children(func() {
		renderUpdateInlines(c, inlines)
	}).Selectable()
}

func renderUpdateInlines(c *ui.Context, inlines []updater.Inline) {
	for _, in := range inlines {
		switch in.Kind {
		case updater.InlineText:
			ui.Text(c, in.Text)
		case updater.InlineCodeSpan:
			ui.Text(c, in.Text).Font(theme.FontMono).FontSize(theme.FontMicro).
				TextColor(theme.InkCharcoal).TextBackground(theme.MistGray.Alpha(0.45))
		case updater.InlineEmphasis:
			ui.RichText(c).Italic().Children(func() { renderUpdateInlines(c, in.Children) })
		case updater.InlineStrong:
			ui.RichText(c).FontWeight(theme.WeightSemi).Children(func() { renderUpdateInlines(c, in.Children) })
		case updater.InlineLink:
			ui.Link(c, "", in.URL).TextColor(theme.CoralText).Children(func() { renderUpdateInlines(c, in.Children) })
		}
	}
}

// UpdateWindowHost owns the single native Liquid Glass update window on the main thread.
type UpdateWindowHost struct {
	mu                 sync.Mutex
	win                *mygo.Window
	view               *UpdateView
	sess               *updater.Session
	appIcon            string
	materialPref       string
	reduceTransparency bool
	// CenterOver, when set, centers the update window over this screen rect
	// instead of the display center (used by preview capture tools).
	onOpened func(*mygo.Window, *UpdateView)
}

// NewUpdateWindowHost creates a host matching the app's current icon and material state.
func NewUpdateWindowHost(appIcon, materialPref string, reduceTransparency bool) *UpdateWindowHost {
	return &UpdateWindowHost{
		appIcon:            appicons.Normalize(appIcon),
		materialPref:       materialPref,
		reduceTransparency: reduceTransparency,
	}
}

// SetMaterial updates the material mode and Reduce Transparency preference live.
func (h *UpdateWindowHost) SetMaterial(materialPref string, reduceTransparency bool) {
	h.mu.Lock()
	h.materialPref = materialPref
	h.reduceTransparency = reduceTransparency
	win, view := h.win, h.view
	h.mu.Unlock()
	if win == nil || view == nil {
		return
	}
	mygo.RunOnMain(func() {
		view.SetMaterial(materialPref, reduceTransparency)
		if runtime.GOOS == "darwin" {
			if nativeglass.Supported() && !reduceTransparency && materialPref != config.MaterialPaper {
				win.SetVibrancy(mygo.VibrancyGlass)
			} else {
				win.SetVibrancy("")
			}
		}
		win.Invalidate()
	})
}

// SetAppIcon updates the icon displayed in any open update window live.
func (h *UpdateWindowHost) SetAppIcon(key string) {
	h.mu.Lock()
	h.appIcon = appicons.Normalize(key)
	win, view := h.win, h.view
	h.mu.Unlock()
	if win == nil || view == nil {
		return
	}
	mygo.RunOnMain(func() {
		view.SetAppIcon(key)
		win.Invalidate()
	})
}

// LocaleChanged updates the open update window title and contents for the new locale.
func (h *UpdateWindowHost) LocaleChanged() {
	h.mu.Lock()
	win := h.win
	h.mu.Unlock()
	if win == nil {
		return
	}
	mygo.RunOnMain(func() {
		win.SetTitle(locales.UpdaterTitle())
		win.Invalidate()
	})
}

// Open creates and shows the Liquid Glass update window for sess.
func (h *UpdateWindowHost) Open(sess *updater.Session) {
	mygo.RunOnMain(func() {
		h.mu.Lock()
		icon := h.appIcon
		mat := h.materialPref
		rt := h.reduceTransparency
		prev := h.win
		cb := h.onOpened
		h.mu.Unlock()
		if prev != nil {
			prev.Close()
		}

		st, changed := sess.Current()
		w, ht := UpdateWindowSize(st)
		glassOK := runtime.GOOS == "darwin" && nativeglass.Supported()
		useGlass := glassOK && !rt && mat != config.MaterialPaper

		view := NewUpdateView(sess, icon, mat, glassOK, rt)
		opts := mygo.WindowOptions{
			Title:             locales.UpdaterTitle(),
			Width:             w,
			Height:            ht,
			UseContentSize:    true,
			Hidden:            true,
			DisableResize:     true,
			DisableMinimize:   true,
			DisableMaximize:   true,
			DisableFullScreen: true,
			BackgroundColor:   "#F4EFE6",
			Content:           ui.View(view.View),
		}
		if runtime.GOOS == "darwin" {
			opts.TitleBarStyle = mygo.TitleBarHiddenInset
			opts.TitleBarHeight = updateHeaderH
			opts.TrafficLightPosition = &mygo.Point{X: updateTrafficLightX, Y: updateTrafficLightY}
			opts.Transparent = true
			if useGlass {
				opts.Vibrancy = mygo.VibrancyGlass
			}
		}

		win := mygo.NewWindow(opts)
		if runtime.GOOS == "darwin" {
			nativeglass.PinLightAppearance(win)
		}
		win.SetMenu(mygo.NewMenu(nil))
		view.lastSize = [2]int{w, ht}
		view.onResize = func(nw, nh int) {
			go mygo.RunOnMain(func() {
				h.mu.Lock()
				active := h.win == win
				h.mu.Unlock()
				if !active {
					return
				}
				win.SetContentSize(nw, nh)
				win.Center()
			})
		}

		h.mu.Lock()
		h.win = win
		h.view = view
		h.sess = sess
		h.mu.Unlock()

		win.OnClosed(func() {
			sess.Close()
			h.mu.Lock()
			if h.win == win {
				h.win = nil
				h.view = nil
				h.sess = nil
			}
			h.mu.Unlock()
		})

		go func() {
			ch := changed
			for {
				select {
				case <-ch:
					_, ch = sess.Current()
					win.Invalidate()
				case <-sess.Done():
					mygo.RunOnMain(func() {
						h.mu.Lock()
						active := h.win == win
						h.mu.Unlock()
						if active {
							win.Close()
						}
					})
					return
				}
			}
		}()

		showUpdateWindowPolitely(win, sess.User())
		if cb != nil {
			cb(win, view)
		}
	})
}

// Focus brings the active update window for sess to the front.
func (h *UpdateWindowHost) Focus(sess *updater.Session) {
	mygo.RunOnMain(func() {
		h.mu.Lock()
		win := h.win
		matches := h.sess == sess
		h.mu.Unlock()
		if win != nil && matches {
			win.Show()
			win.Focus()
		}
	})
}

func showUpdateWindowPolitely(win *mygo.Window, user bool) {
	if user || mygo.App.IsActive() {
		win.Show()
		win.Focus()
		return
	}
	if runtime.GOOS != "darwin" {
		win.ShowInactive()
		return
	}
	var mu sync.Mutex
	var offs []func()
	done := false
	end := func(show bool) {
		mu.Lock()
		if done {
			mu.Unlock()
			return
		}
		done = true
		for _, off := range offs {
			off()
		}
		mu.Unlock()
		if show && !win.IsVisible() {
			win.Show()
			win.Focus()
		}
	}
	mu.Lock()
	offs = append(offs,
		mygo.App.OnDidBecomeActive(func() { end(true) }),
		win.OnClosed(func() { end(false) }),
	)
	mu.Unlock()
	if mygo.App.IsActive() {
		end(true)
	}
}
