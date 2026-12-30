// LiveDoki — 日本音乐 Live 日历（macOS / Windows 原生，MyGo + Go）。
package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/appicon"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/buildinfo"
	"livedoki/internal/cache"
	"livedoki/internal/domain"
	"livedoki/internal/nativeglass"
	"livedoki/internal/theme"
	"livedoki/internal/updater"
	"livedoki/internal/views"
	"livedoki/locales"
)

// trayIcon is the black-and-transparent menu bar icon; macOS tints it.
//
//go:embed resources/tray.png
var trayIcon []byte

// trayIconWindows is the coral icon for the Windows notification area,
// where template icons are not tinted.
//
//go:embed resources/tray-win.png
var trayIconWindows []byte

// editorialFont is the wordmark's face, PP Editorial New Ultrabold: the
// licensed commercial serif of Pangram Pangram, embedded so the wordmark
// looks the same on a machine that has never installed it.
//
//go:embed resources/PPEditorialNew-Ultrabold.otf
var editorialFont []byte

func main() {
	// Keep MyGo's window state with an existing profile. Otherwise MyGo
	// would create a new, empty profile that hides the old one on restart.
	if p, err := config.UserPath(); err == nil {
		if dir := filepath.Dir(p); filepath.Base(dir) != buildinfo.Name {
			mygo.App.SetPath(mygo.PathUserData, dir)
		}
	}

	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		// A broken sources.yaml must not stop the app: run on the
		// built-in defaults and say so on the 数据源 page.
		log.Printf("sources.yaml: %v; using the built-in defaults", cfgErr)
		cfg = config.Default()
	}
	localePref, localeErr := config.LoadLocale()
	if localeErr != nil {
		log.Printf("locale.json: %v; following the system language", localeErr)
	}
	pins, pinErr := config.LoadPins()
	if pinErr != nil {
		log.Printf("pins.json: %v", pinErr)
	}
	// 每周起始日：prefs.json 里记着用户的选择，默认周一。
	prefs, prefsErr := config.LoadPrefs()
	if prefsErr != nil {
		log.Printf("prefs.json: %v; the week starts on Monday", prefsErr)
	}
	theme.WeekStart = prefs.Weekday()
	installPath, _, installErr := buildinfo.InstallLocation()
	if installErr != nil {
		log.Printf("install location: %v", installErr)
	}
	pinsPath, _ := config.PinsPath()
	cachePath, cacheErr := config.CachePath()
	if cacheErr != nil {
		log.Printf("cache: %v", cacheErr)
	}
	notified, notifiedErr := config.LoadNotified()
	if notifiedErr != nil {
		log.Printf("notified.json: %v", notifiedErr)
		notified = map[string]string{}
	}
	if err := ui.RegisterFont(editorialFont, theme.FontBrand); err != nil {
		log.Printf("%s: %v", theme.FontBrand, err)
	}
	avatarPath, avatarErr := config.AvatarCachePath()
	wallPath, wallErr := config.WallArtCachePath()
	if wallErr != nil {
		log.Printf("wall-art.json: %v", wallErr)
	}
	avatarStore := avatar.NewStore()
	if avatarErr != nil {
		log.Printf("avatars.json: %v", avatarErr)
		avatarPath = ""
	} else if cached, err := cache.LoadAvatars(avatarPath); err != nil {
		log.Printf("avatars.json: %v", err)
	} else {
		avatarStore.Restore(cached)
	}
	brandPath, brandErr := config.BrandCachePath()
	brandStore := brand.NewStore()
	if brandErr != nil {
		log.Printf("brands.json: %v", brandErr)
		brandPath = ""
	} else if cached, err := cache.LoadBrands(brandPath); err != nil {
		log.Printf("brands.json: %v", err)
	} else {
		brandStore.Restore(cached)
	}
	var win *mygo.Window
	var app *views.App
	var syncWindowMaterial func(pref string, reduceTransparency bool)
	materialPref := prefs.Material
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// A click on a deadline notification brings the window back and opens
	// the deadline's entry. The ID survives a quit, so it may name a
	// deadline of an earlier run too: if the click starts the app, the
	// window comes later and the entry waits in pendingEntry.
	pendingEntry := ""
	openEntry := func(entry string) {
		if win == nil || app == nil {
			return
		}
		showWindow(win)
		win.Update(func() { app.OpenEntry(entry) })
	}
	mygo.App.OnNotificationClick(func(id string) {
		entry := views.EntryIDFromNotification(id)
		if entry == "" {
			return
		}
		if win == nil || app == nil {
			pendingEntry = entry
			return
		}
		openEntry(entry)
	})
	mygo.App.WhenReady(func() {
		// Resolve the language before constructing views.New so restored
		// announcements are parsed once in the active UI locale.
		mygo.App.SetLocale(localePref)
		resolvedLocale := mygo.App.Locale()
		reduceTransparency := mygo.Theme.Preferences().ReduceTransparency
		updateHost := views.NewUpdateWindowHost(prefs.AppIcon, materialPref, reduceTransparency)
		mygo.Updater.SetSource(updater.NewSource())
		updateMgr := updater.New(updater.Options{
			OpenWindow:  updateHost.Open,
			FocusWindow: updateHost.Focus,
		})
		getters := avatar.NewGetters(cfg.Avatars)
		app = views.New(views.Options{
			LaunchAnimation: pendingEntry == "" && !mygo.Theme.Preferences().ReduceMotion,
			Config:          cfg,
			ConfigErr:       cfgErr,
			Version:         buildinfo.Version,
			Pinned:          pins,
			SavePins:        config.SavePins,
			// 每周起始日（周日 / 周一）：改了之后写进 prefs.json，下次启动照旧。
			SetWeekStart:    config.SaveWeekStart,
			ReminderDays:    prefs.ReminderDays,
			SetReminderDays: config.SaveReminderDays,
			// 界面材质（液态玻璃 / 暖纸实底）：立即生效并写进 prefs.json。
			MaterialPref: materialPref,
			SetMaterial: func(mode string) {
				materialPref = mode
				if err := config.SaveMaterial(mode); err != nil {
					log.Printf("prefs.json: %v", err)
				}
				rt := mygo.Theme.Preferences().ReduceTransparency
				if syncWindowMaterial != nil {
					syncWindowMaterial(mode, rt)
				}
				updateHost.SetMaterial(mode, rt)
				if win != nil {
					win.Invalidate()
				}
			},
			// App 图标：立即生效，并写进系统（macOS 的 .app、Windows 的快捷方式），
			// 退出后也是这个；选择记在 prefs.json，启动时再核对一遍。
			AppIcon: prefs.AppIcon,
			SetAppIcon: func(key string, done func(error)) {
				if err := config.SaveAppIcon(key); err != nil {
					log.Printf("prefs.json: %v", err)
				}
				updateHost.SetAppIcon(key)
				appicon.Apply(key, done)
			},
			CheckForUpdates: updateMgr.CheckForUpdates,
			Locale:          resolvedLocale,
			LocalePref:      localePref,
			SetLocale:       mygo.App.SetLocale,
			SaveLocale:      config.SaveLocale,
			// 上次同步的公告快照：启动时先显示，之后每次同步完成再写回。
			CachePath:       cachePath,
			WallCachePath:   wallPath,
			BrandCachePath:  brandPath,
			InstallPath:     installPath,
			AvatarCachePath: avatarPath,
			PinsPath:        pinsPath,
			// 抽选截止提醒：系统通知；同一截止只提醒一次（notified.json）。
			Notified:     notified,
			SaveNotified: config.SaveNotified,
			Notify: func(r views.Reminder) error {
				if !mygo.NotificationsSupported() {
					return errors.New(locales.NotifyUnavailable())
				}
				n := mygo.NewNotification(mygo.NotificationOptions{
					ID: r.ID, Title: r.Title, Subtitle: r.Subtitle, Body: r.Body, Group: "deadlines",
				})
				return n.Show()
			},
			// 删除数据源时写回 sources.yaml（内置配置则写到用户配置目录）。
			RemoveSource: func(id string) (string, error) {
				p, err := config.RemoveSource(cfg.Path, id)
				if err == nil {
					cfg.Path = p
				}
				return p, err
			},
			AddSource: func(src domain.SourceConfig) (string, error) {
				p, err := config.AddSource(cfg.Path, src)
				if err == nil {
					cfg.Path = p
				}
				return p, err
			},
			// 艺人头像与主题色：后台从公开 API 获取——Deezer 的艺人照片，查不到或
			// 连不上（大陆网络）时用 iTunes 的专辑封面；avatars: off 可关闭。
			// 公开图片缓存在 avatars.json，启动先用缓存，条件请求只替换有变化的图。
			Avatars:       avatarStore,
			AvatarGetters: getters,
			SaveAvatars: func(m map[string]avatar.Avatar) error {
				if avatarPath == "" {
					return nil
				}
				return cache.SaveAvatars(avatarPath, m)
			},
			Brands:      brandStore,
			BrandGetter: getters.Pictures,
			SaveBrands: func(m map[string]brand.Asset) error {
				if brandPath == "" {
					return nil
				}
				return cache.SaveBrands(brandPath, m)
			},
			// Results of background syncs come back on the main thread.
			Post: func(fn func()) {
				if win != nil {
					win.Update(fn)
				}
			},
		})
		opts := mygo.WindowOptions{
			Title:           buildinfo.Name,
			Width:           theme.WindowWidth,
			Height:          theme.WindowHeight,
			MinWidth:        theme.MinWidth,
			MinHeight:       theme.MinHeight,
			TitleBarStyle:   mygo.TitleBarHidden,
			TitleBarHeight:  theme.TitleBarHeight,
			BackgroundColor: "#F4EFE6",
			StateKey:        "main",
			Content:         ui.View(app.View),
		}
		if runtime.GOOS == "darwin" {
			// Real behind-window translucency beneath the native Liquid Glass
			// sidebar and toolbar pills; cleared when Reduce Transparency is on,
			// when warm paper mode is chosen, or on macOS without NSGlassEffectView.
			opts.Transparent = true
			if !reduceTransparency && materialPref != config.MaterialPaper {
				opts.Vibrancy = mygo.VibrancyHUD
			}
			opts.TitleBarStyle = mygo.TitleBarHiddenInset
			opts.TrafficLightPosition = &mygo.Point{X: theme.TrafficLightX, Y: theme.TrafficLightY}
		}
		win = mygo.NewWindow(opts)
		// Restoring a tray window should never resume the opening sequence.
		win.OnHide(app.FinishLaunch)
		win.OnMinimize(app.FinishLaunch)
		glassHost := nativeglass.Attach(win)
		syncWindowMaterial = func(pref string, rt bool) {
			active := runtime.GOOS == "darwin" && glassHost.Available() && !rt && pref != config.MaterialPaper
			if runtime.GOOS == "darwin" && glassHost.Available() {
				if active {
					win.SetVibrancy(mygo.VibrancyHUD)
				} else {
					win.SetVibrancy("")
				}
			}
			glassHost.SetVisible(active)
		}
		if runtime.GOOS == "darwin" && !glassHost.Available() {
			win.SetVibrancy("")
		} else {
			syncWindowMaterial(materialPref, reduceTransparency)
		}
		app.AttachGlassHost(glassHost.Available(), reduceTransparency, glassHost.Sync, win.Invalidate)
		offTheme := mygo.Theme.OnUpdated(func() {
			rt := mygo.Theme.Preferences().ReduceTransparency
			syncWindowMaterial(materialPref, rt)
			updateHost.SetMaterial(materialPref, rt)
			win.Update(func() { app.SetReduceTransparency(rt) })
		})
		win.OnClosed(func() {
			offTheme()
			glassHost.Close()
		})
		win.Invalidate()
		// The chosen app icon, written back if an update or a reinstall
		// put the built-in one in its place.
		appicon.Reconcile(prefs.AppIcon, func(err error) {
			if err != nil && !errors.Is(err, appicon.ErrNotInstalled) {
				log.Printf("app icon: %v", err)
			}
		})
		// Refresh due sources on launch and on their individual schedules.
		app.Start(ctx)
		updateMgr.Start()
		setupMenuBar(app, win, updateMgr.CheckForUpdates)
		mygo.App.OnLocaleChanged(func(tag string) {
			app.LocaleChanged(tag)
			updateHost.LocaleChanged()
			if tray != nil {
				tray.SetMenu(trayMenu(app, win, updateMgr.CheckForUpdates))
				tray.SetToolTip(locales.TrayTooltip())
			}
		})
		if entry := pendingEntry; entry != "" {
			pendingEntry = ""
			openEntry(entry)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// tray is the menu bar / notification-area icon; it must stay referenced
// for as long as the application runs.
var tray *mygo.Tray

func showWindow(win *mygo.Window) {
	win.Show()
	win.Focus()
	mygo.App.Focus()
}

// trayMenu is the menu bar menu, in the language the app shows now.
func trayMenu(app *views.App, win *mygo.Window, checkUpdates func()) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.TrayOpen(), Click: func(*mygo.MenuItem, *mygo.Window) { showWindow(win) }},
		{Label: locales.CommonSyncNow(), Click: func(*mygo.MenuItem, *mygo.Window) { app.Refresh() }},
		{Type: mygo.MenuItemSeparator},
		{Label: locales.UpdaterMenuItem(), Click: func(*mygo.MenuItem, *mygo.Window) {
			if checkUpdates != nil {
				checkUpdates()
			}
		}},
		{Type: mygo.MenuItemSeparator},
		{Label: locales.TrayQuit(), Role: mygo.RoleQuit, Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}

// setupMenuBar adds the tray icon and keeps the app alive when the window is
// closed: closing hides the window, and the sync, the deadlines and the tray
// stay. The tray's first item brings it back; 退出 is the only way to quit.
func setupMenuBar(app *views.App, win *mygo.Window, checkUpdates func()) {
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	icon := trayIcon
	if runtime.GOOS == "windows" {
		icon = trayIconWindows
	}
	t, err := mygo.NewTray(mygo.TrayOptions{
		Icon:           icon,
		IconIsTemplate: runtime.GOOS == "darwin",
		ToolTip:        locales.TrayTooltip(),
		Menu:           trayMenu(app, win, checkUpdates),
	})
	if err != nil {
		log.Printf("menu bar: %v", err)
	}
	tray = t
	win.OnClose(func(e *mygo.CloseEvent) {
		if quitting {
			return
		}
		e.PreventDefault()
		win.Hide()
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			showWindow(win)
		}
	})
}
