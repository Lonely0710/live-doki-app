package views

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

const (
	settingsTabGeneral = iota
	settingsTabAppearance
	settingsTabArtists
	settingsTabData
	settingsTabShortcuts
	settingsTabCredits
	settingsTabCount
)

type settingsCategory struct {
	id    string
	icon  icons.Name
	label func() string
}

var settingsCategories = []settingsCategory{
	{"general", icons.SettingsGeneral, locales.SettingsGroupGeneral},
	{"appearance", icons.SettingsAppearance, locales.SettingsGroupAppearance},
	{"artists", icons.SettingsArtists, locales.SettingsTabArtists},
	{"data", icons.SettingsData, locales.SettingsGroupData},
	{"shortcuts", icons.SettingsShortcuts, locales.SettingsGroupShortcuts},
	{"credits", icons.SettingsCredits, locales.SettingsGroupCredits},
}

const settingsNavVerticalRadius = float32(26) // concentric: inner pill 20pt + bezel padding 6pt

// settingsNavWidth returns a tailored macOS Liquid Glass floating rail width
// sized cleanly to the active locale's Settings category labels.
func settingsNavWidth() float32 {
	switch lang() {
	case "en":
		return 154
	case "ja":
		return 168
	default:
		return 144
	}
}

// settingsPage renders the bespoke animated heading for the active Settings
// tab above a left Liquid Glass floating navigation bar + scrolled cards.
func (a *App) settingsPage(c *ui.Context) {
	if a.settingsTab < 0 || a.settingsTab >= settingsTabCount {
		a.settingsTab = settingsTabGeneral
	}
	sheetW := a.sheetWidth(c)
	wide := sheetW >= 900
	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Children(func() {
		ui.Box(c).FillWidth().Padding(14, 20, 6, 20).Children(func() {
			a.settingsHeading(c)
		})
		if wide {
			navW := settingsNavWidth()
			const contentMaxW = float32(760)
			totalW := navW + contentMaxW
			leftPad := max(float32(20), (sheetW-totalW)/2)
			ui.Row(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
				ui.Column(c).FillHeight().Justify(ui.Start).Padding(24, 0, 24, leftPad).Shrink(0).Children(func() {
					a.settingsFloatingNav(c, true)
				})
				ui.Box(c).Grow(1).Shrink(1).MinWidth(0).MinHeight(0).FillHeight().Children(func() {
					a.settingsContent(c, true)
				})
			})
			return
		}
		ui.Box(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Children(func() {
			a.settingsContent(c, false)
			ui.Row(c).Absolute().Top(8).Left(0).Right(0).Center().PassThrough().Children(func() {
				a.settingsFloatingNav(c, false)
			})
		})
	})
}

// settingsFloatingNav renders the in-sheet Liquid Glass floating category
// switcher anchored on the left (wide windows) or floating over scrolled cards
// (narrow windows). Its width, row height, icon size, font size, and horizontal
// rhythm match the main App sidebar 1:1.
func (a *App) settingsFloatingNav(c *ui.Context, vertical bool) {
	tabPadding := float32(11)
	if !vertical && a.sheetWidth(c) < 660 {
		tabPadding = 6
	}
	group := ui.RadioGroup(c, func() {
		for i, cat := range settingsCategories {
			label := cat.label()
			on := a.settingsTab == i
			btn := ui.RadioBase(c.Key("stab:"+cat.id), &a.settingsTab, i).
				Radius(theme.RadiusFull).AlignItems(ui.Center).Shrink(0).Label(label)
			iconSize := float32(16)
			fontSize := float32(theme.FontCaption)
			if vertical {
				btn.Row().FillWidth().Height(40).Padding(0, 12, 0, 11).Gap(9).Justify(ui.Start)
				iconSize = 19
				fontSize = theme.FontBody
			} else {
				btn.Row().Height(30).Padding(0, tabPadding).Gap(6).Justify(ui.Center)
			}
			hot := btn.Hovered() || btn.FocusVisible()
			icCol := ui.Hex("#59606D")
			txtCol := theme.InkCharcoal
			if on || hot {
				icCol = theme.LiveCoral
			}
			if on {
				txtCol = theme.NavSelectedText
			}
			a.styleTopbarNavItem(btn, on)
			btn.Children(func() {
				icons.DrawNav(c, btn, cat.icon, iconSize, icCol, on).Shrink(0)
				t := ui.Text(c, label).FontSize(fontSize).TextColor(txtCol).SingleLine()
				if on && vertical {
					t.FontWeight(theme.WeightBold)
				} else {
					t.FontWeight(theme.WeightMedium)
				}
			})
		}
	}).Label(locales.SettingsCategoriesLabel())

	if vertical {
		group.Column().Width(settingsNavWidth()).Padding(6).Gap(3).Radius(settingsNavVerticalRadius).AlignItems(ui.Stretch)
	} else {
		group.Row().Padding(4).Gap(2).Radius(theme.RadiusFull).AlignItems(ui.Center)
	}
	if a.usesGlassVisual() {
		group.Material(theme.FloatingControlMaterial()).
			InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
			Border(1, theme.FloatingEdge).
			Shadow(0, 8, 24, -4, ui.RGBA(46, 40, 36, 0.09)).Clip()
	} else {
		group.Background(theme.CloudWhite).
			Border(1, theme.PaperRim).
			Shadow(0, 4, 14, -2, theme.ShadowPop)
	}
}

func settingsVersionBadge(c *ui.Context, ver string) {
	pillTagSM(c, "v"+ver, theme.TextSecondary)
}

func (a *App) settingsContent(c *ui.Context, wide bool) {
	if a.settingsTab < 0 || a.settingsTab >= settingsTabCount {
		a.settingsTab = settingsTabGeneral
	}
	if a.settingsTab != settingsTabCredits {
		a.creditsWallOn = false
	}
	padX := float32(28)
	padTop := float32(24)
	sectionGap := float32(18)
	if _, h := c.Size(); (!wide && h < 720) || (a.settingsTab == settingsTabData && h < 860) {
		sectionGap = 12
	}
	align := ui.Start
	if !wide {
		padX = 18
		padTop = 52
		align = ui.Center
	}
	sc := ui.Scroll(c.Key("settings-scroll:" + fmt.Sprint(a.settingsTab))).Grow(1).Shrink(1).Transition(pageTransition())
	if !wide {
		sc.ScrollbarInsets(48, 0, 0)
		sc = scrollEdgeFade(sc, false)
	}
	sc.Children(func() {
		ui.Column(c).FillWidth().AlignItems(align).Children(func() {
			ui.Column(c.Key("settings-tab-body:"+fmt.Sprint(a.settingsTab))).FillWidth().MaxWidth(760).
				Padding(padTop, padX, 32, padX).Gap(sectionGap).Children(func() {
				switch a.settingsTab {
				case settingsTabAppearance:
					a.settingsAppearanceTab(c)
				case settingsTabArtists:
					a.settingsArtistsTab(c)
				case settingsTabData:
					a.settingsDataTab(c)
				case settingsTabShortcuts:
					a.settingsShortcutsTab(c)
				case settingsTabCredits:
					a.settingsCreditsTab(c)
				default:
					a.settingsGeneralTab(c)
				}
			})
		})
	})
}

func settingsPaneHeader(c *ui.Context, title string, trailing func()) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(theme.FontTitleMd).FontWeight(theme.WeightBold).LineHeight(theme.LineTight).
			Grow(1).Shrink(1).MinWidth(0)
		if trailing != nil {
			trailing()
		}
	})
}

// settingsCard is the frosted rounded container shared across all Settings tabs.
func (a *App) settingsCard(c *ui.Context) ui.Element {
	bg := theme.CloudWhite
	if a.usesGlassVisual() {
		bg = ui.RGBA(255, 254, 251, 0.88)
	}
	return ui.Column(c).Background(bg).
		Border(1, theme.PaperRim).
		InsetShadow(0, 0, 0, 0.8, theme.GlassInnerRim).
		Shadow(0, 2, 10, -2, ui.RGBA(46, 40, 36, 0.045)).
		Radius(theme.RadiusLG)
}

// settingsSectionCard is a frameless section heading over a divider-free
// frosted card matching macOS Tahoe Settings density.
func (a *App) settingsSectionCard(c *ui.Context, title string, rows ...func()) {
	sectionGroup(c, title, nil, func() {
		a.settingsCard(c).FillWidth().Padding(4, 0).Clip().Children(func() {
			for _, fn := range rows {
				fn()
			}
		})
	})
}

// settingRow renders a single clean text-first control row without dividers.
func settingRow(c *ui.Context, title string, control func()) {
	ui.Row(c).FillWidth().MinHeight(46).Padding(9, 18).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(theme.FontBody).FontWeight(theme.WeightMedium).
			TextColor(theme.InkCharcoal).Grow(1).Shrink(1).MinWidth(0).SingleLine()
		if control != nil {
			ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
		}
	})
}

// settingValueRow renders a clean single-line row with its metadata value
// aligned on the right edge (optionally followed by a badge or copy button).
func settingValueRow(c *ui.Context, title, value string, trailing func()) {
	ui.Row(c).FillWidth().MinHeight(46).Padding(9, 18).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(theme.FontBody).FontWeight(theme.WeightMedium).
			TextColor(theme.InkCharcoal).Grow(1).Shrink(1).MinWidth(0).SingleLine()
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
			if value != "" {
				codeText(c, value, theme.FontCaption).TextColor(theme.TextSecondary)
			}
			if trailing != nil {
				trailing()
			}
		})
	})
}

func statusPill(c *ui.Context, text string, col ui.Color) {
	pillTagMD(c, text, col, "", true)
}

func (a *App) settingsGeneralTab(c *ui.Context) {
	settingsPaneHeader(c, locales.SettingsGroupGeneral(), nil)
	// Leave both weekdays enough room even in languages with longer names.
	width := float32(124)
	for _, day := range []string{locales.WeekdayLongSun(), locales.WeekdayLongMon()} {
		w, _ := c.MeasureText(0, ui.Span{Text: day, Size: theme.FontCaption, Weight: theme.WeightMedium})
		width = max(width, 2*w+56)
	}
	a.settingsSectionCard(c, locales.SettingsSectionCalendar(),
		func() {
			settingRow(c, locales.LangTitle(), func() {
				a.pillSelectIcon(c, &a.langChoice, languageIDs(), languageLabel, locales.LangTitle(), width, icons.SettingDown).Width(width).
					OnChange(func() { a.ChooseLocale(a.langChoice) })
			})
		},
		func() {
			settingRow(c, locales.SettingsWeekStart(), func() {
				a.weekStartChoice(c).Width(width)
			})
		},
		func() {
			settingRow(c, locales.SettingsDeadlines(), func() {
				if a.notifyOff && a.reminderDays > 0 {
					statusPill(c, locales.SettingsStatusUnavailable(), theme.StatusWarning)
				}
				choice := strconv.Itoa(a.reminderDays)
				a.pillSelectIcon(c, &choice, []string{"0", "1", "3", "7"}, reminderLabel,
					locales.SettingsDeadlines(), width, icons.SettingDown).Width(width).OnChange(func() {
					if days, err := strconv.Atoi(choice); err == nil {
						a.setReminderDays(days)
					}
				})
			})
			if a.notifyOff && a.reminderDays > 0 {
				ui.Text(c, locales.SettingsDeadlinesUnavailable()).FontSize(theme.FontCaption).
					TextColor(theme.TextSecondary).Padding(0, 18, 10)
			}
		},
		func() {
			settingValueRow(c, locales.SettingsTimezone(), locales.SettingsTimezoneValue(), func() {
				statusPill(c, "JST", theme.StatusInfo)
			})
		},
	)
	a.settingsSectionCard(c, locales.SettingsSectionSystem(),
		func() {
			if !isDarwin {
				settingValueRow(c, locales.SettingsTrayLabel(), locales.SettingsTrayValue(), nil)
				return
			}
			settingRow(c, locales.SettingsMenuBarLabel(), func() {
				keycapCaption(c, locales.SettingsMenuBarValue, quitShortcut)
			})
		},
		func() {
			settingRow(c, locales.SettingsVersion(), func() {
				settingsVersionBadge(c, a.opt.Version)
				if a.opt.CheckForUpdates != nil {
					if pillButton(c.Key("settings-check-updates"), locales.UpdaterMenuItem(), btnSecondary, btnSM, "", false).Clicked() {
						a.opt.CheckForUpdates()
					}
				}
			})
		},
		func() { settingPathRow(c, "install-path", locales.SettingsInstallLocation(), "", a.opt.InstallPath) },
	)
}

func (a *App) settingsAppearanceTab(c *ui.Context) {
	settingsPaneHeader(c, locales.SettingsGroupAppearance(), nil)
	a.appIconGrid(c)
	matStatus := locales.SettingsMaterialSolid()
	matColor := theme.TextSecondary
	switch {
	case a.usesNativeGlass():
		matStatus = locales.SettingsMaterialNative()
		matColor = theme.StatusSuccess
	case a.usesGlassVisual():
		matStatus = locales.SettingsMaterialFallback()
		matColor = theme.StatusInfo
	case a.reduceTransparency:
		matStatus = locales.SettingsMaterialReduced()
		matColor = theme.StatusWarning
	}
	matSel := 0
	if a.wantsPaper() {
		matSel = 1
	}
	a.settingsSectionCard(c, locales.SettingsSectionMaterial(),
		func() {
			ui.Row(c).FillWidth().MinHeight(48).Padding(9, 18).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, locales.SettingsMaterialLabel()).FontSize(theme.FontBody).
						FontWeight(theme.WeightMedium).TextColor(theme.InkCharcoal).SingleLine()
					pillTagSM(c, matStatus, matColor)
				})
				seg := segmentedChoice(c, &matSel,
					[]string{locales.SettingsMaterialModeGlass(), locales.SettingsMaterialModePaper()},
					locales.SettingsMaterialLabel(), nil)
				if a.reduceTransparency {
					seg.Disabled(true).DimDisabled(false).Opacity(theme.DisabledOpacity)
				}
				next := config.MaterialGlass
				if matSel == 1 {
					next = config.MaterialPaper
				}
				if !a.reduceTransparency && next != a.materialPref && !(a.materialPref == config.MaterialAuto && next == config.MaterialGlass) {
					a.SetMaterialMode(next)
				}
			})
		},
	)
}

func (a *App) settingsArtistsTab(c *ui.Context) {
	settingsPaneHeader(c, locales.SettingsTabArtists(), nil)
	avatars := locales.SettingsAvatarsValue()
	switch a.opt.Config.Avatars {
	case config.AvatarsOff:
		avatars = locales.SettingsAvatarsOff()
	case config.AvatarsQQ:
		avatars = locales.SettingsAvatarsQq()
	case config.AvatarsITunes:
		avatars = locales.SettingsAvatarsItunes()
	}
	a.settingsSectionCard(c, "",
		func() { settingValueRow(c, locales.SettingsAvatars(), avatars, nil) },
		func() { settingValueRow(c, locales.SettingsThemeColor(), locales.SettingsThemeColorValue(), nil) },
		func() { settingValueRow(c, locales.SettingsDefaultAvatar(), locales.SettingsDefaultAvatarValue(), nil) },
		func() { settingPathRow(c, "pins-path", locales.SettingsPins(), "", a.opt.PinsPath) },
	)
}

func (a *App) settingsDataTab(c *ui.Context) {
	a.requestImageCacheStats()
	settingsPaneHeader(c, locales.SettingsGroupData(), func() {
		if actionButton(c, locales.CommonSyncNow(), false, icons.Sync, a.opt.Scheduler.Running()).Clicked() {
			a.Refresh()
		}
	})
	a.settingsImageCache(c)
	root := a.dataFolder()
	a.settingsSectionCard(c, locales.SettingsSectionStorage(),
		func() { settingPathRow(c, "data-folder", locales.SettingsDataFolder(), root, root) },
		func() { settingPathRow(c, "cfg-path", locales.SettingsConfigFile(), root, a.opt.Config.Path) },
		func() { settingPathRow(c, "cache-path", locales.SettingsDataStorage(), root, a.opt.CachePath) },
		func() { settingPathRow(c, "avatar-path", locales.SettingsAvatarCache(), root, a.opt.AvatarCachePath) },
		func() { settingValueRow(c, locales.SettingsMapData(), locales.MapSource(), nil) },
	)
	ui.Column(c).FillWidth().Gap(8).Padding(2, 4, 0).Children(func() {
		p := ui.ToggleBase(c.Key("data-principles"), &a.principlesOpen).Expanded(a.principlesOpen).AlignSelf(ui.Start)
		prog := p.Animate("chev", b2f(a.principlesOpen), 180*time.Millisecond)
		pillDisclosure(c, p, prog, "", locales.SettingsPrinciples(), a.principlesOpen)
		if a.principlesOpen {
			ui.Column(c.Key("data-principles-body")).Gap(6).Padding(4, 0, 4, 12).Margin(2, 0, 0, 2).
				BorderWidth(0, 0, 0, 2).BorderColor(theme.LiveCoral.Alpha(0.35)).
				Transition(collapseTransition()).Children(func() {
				for _, s := range []string{
					locales.SettingsPrincipleRobots(),
					locales.SettingsPrincipleAvatars(),
					locales.SettingsPrincipleTba(),
					locales.SettingsPrincipleChanges(),
					locales.SettingsPrincipleSources(),
				} {
					codeText(c, s, theme.FontCaption).TextColor(theme.TextSecondary)
				}
			})
		}
	})
}

func (a *App) settingsShortcutsTab(c *ui.Context) {
	settingsPaneHeader(c, locales.SettingsGroupShortcuts(), nil)
	a.settingsSectionCard(c, locales.SettingsSectionShortcutsNav(),
		func() {
			settingRow(c, locales.SettingsShortcutSidebar(), func() { keycapRow(c, sidebarShortcut) })
		},
		func() {
			settingRow(c, locales.SettingsShortcutInspector(), func() { keycapRow(c, inspectorShortcut) })
		},
		func() {
			settingRow(c, locales.SettingsShortcutToday(), func() { keycapRow(c, todayShortcut) })
		},
		func() {
			settingRow(c, locales.SettingsShortcutStep(), func() {
				keycapRow(c, platformText("⌘ ← / ⌘ →", "Ctrl+← / Ctrl+→"))
			})
		},
		func() {
			settingRow(c, locales.SettingsShortcutViews(), func() {
				keycapRow(c, platformText("⌘ 1 – 4", "Ctrl+1 – 4"))
			})
		},
		func() {
			settingRow(c, locales.SettingsShortcutClose(), func() { keycapRow(c, "Esc") })
		},
	)
	a.settingsSectionCard(c, locales.SettingsSectionShortcutsApp(),
		func() {
			settingRow(c, locales.SettingsShortcutSearch(), func() {
				keycapRow(c, platformText("⌘ F", "Ctrl+F"))
			})
		},
		func() {
			settingRow(c, locales.SettingsShortcutSync(), func() { keycapRow(c, syncShortcut) })
		},
		func() {
			settingRow(c, locales.SettingsShortcutSettings(), func() { keycapRow(c, settingsShortcut) })
		},
		func() {
			settingRow(c, platformText(locales.SettingsShortcutQuit(), locales.SettingsShortcutCloseWindow()), func() {
				keycapRow(c, platformText(quitShortcut, "Alt+F4"))
			})
		},
	)
}

func reminderLabel(id string) string {
	days, _ := strconv.Atoi(id)
	if days == 0 {
		return locales.SettingsDeadlinesOff()
	}
	return locales.SettingsDeadlinesValue(days)
}

// weekStartChoice is the first column of the calendar's week: 周日 or 周一.
// The choice redraws the month and week grids, and is written down for the
// next launch through Options.SetWeekStart.
func (a *App) weekStartChoice(c *ui.Context) ui.Element {
	choices := []time.Weekday{time.Sunday, time.Monday}
	sel := 1
	if theme.WeekStart == time.Sunday {
		sel = 0
	}
	el := segmentedChoiceFill(c, &sel, []string{locales.WeekdayLongSun(), locales.WeekdayLongMon()}, locales.SettingsWeekStart())
	if w := choices[sel]; w != theme.WeekStart {
		theme.WeekStart = w
		if a.opt.SetWeekStart != nil {
			if err := a.opt.SetWeekStart(w); err != nil {
				log.Printf("prefs.json: %v", err)
			}
		}
		a.opt.Post(func() {}) // one more frame, laid out for the new first column
	}
	return el
}
