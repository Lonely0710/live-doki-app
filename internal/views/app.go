// Package views builds the interface of LiveDoki with MyGo.
//
// The App holds all UI state; View builds the window from it on every frame
// (immediate mode). The UI never fetches anything while it builds: syncs
// run in the background through the crawler and the views read the
// catalog's latest immutable snapshot.
package views

import (
	"context"
	"log"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/buildinfo"
	"livedoki/internal/cache"
	"livedoki/internal/catalog"
	"livedoki/internal/crawler"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/nativeglass"
	"livedoki/internal/sources"
	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

// Section is the page the sidebar chose.
type Section int

const (
	SectionCalendar Section = iota
	SectionArtists
	SectionSources
	SectionSettings
	SectionMap
)

// Mode is the calendar's view; its order is the toolbar's segmented control.
type Mode int

const (
	ModeMonth Mode = iota
	ModeWeek
	ModeDay
	ModeAgenda
)

func modeLabel(m Mode) string {
	switch m {
	case ModeWeek:
		return locales.ModeWeek()
	case ModeDay:
		return locales.ModeDay()
	case ModeAgenda:
		return locales.ModeAgenda()
	}
	return locales.ModeMonth()
}

// Search date scopes.
const (
	ScopeAll = iota
	ScopeUpcoming
	ScopePast
)

func scopeLabel(scope int) string {
	switch scope {
	case ScopeUpcoming:
		return locales.ScopeToday()
	case ScopePast:
		return locales.ScopePast()
	}
	return locales.ScopeAll()
}

func scopeLabels() []string {
	return []string{scopeLabel(ScopeAll), scopeLabel(ScopeUpcoming), scopeLabel(ScopePast)}
}

// Options wires the App to its environment; the zero value works offline
// with the demo source.
type Options struct {
	LaunchAnimation bool // only the primary window on a normal cold start
	Now             func() time.Time
	Go              func(func()) // runs background work; default: a goroutine
	Post            func(func()) // runs fn on the UI thread (mygo Window.Update)
	Config          config.Config
	Catalog         *catalog.Catalog
	Scheduler       *crawler.Scheduler
	Version         string

	// Locale is the language the UI shows, as resolved from the system or
	// the user's choice; "" is the source language, zh-Hans. LocalePref is
	// the choice saved by the user ("" follows the system). SetLocale applies
	// a choice through MyGo; SaveLocale keeps it for the next launch.
	Locale     string
	LocalePref string
	SetLocale  func(string)
	SaveLocale func(string) error

	// ConfigErr is the error of a sources.yaml that failed to load; the app
	// then runs on the built-in defaults and shows this on the sources page.
	ConfigErr error

	// Avatars holds the artists' pictures and theme colors; AvatarGetters
	// finds them when Start runs (none: no lookups, as in tests).
	Avatars       *avatar.Store
	AvatarGetters avatar.Getters
	// SaveAvatars writes the pictures to the disk cache; nil keeps them in
	// memory only (tests).
	SaveAvatars func(map[string]avatar.Avatar) error

	// RemoveSource deletes a source from the configuration file and
	// returns the file it wrote; nil keeps deletions in memory (tests).
	RemoveSource func(id string) (path string, err error)

	// AddSource writes a source to the configuration file and returns the
	// file it wrote; nil keeps additions in memory (tests).
	AddSource func(src domain.SourceConfig) (path string, err error)

	// Pinned lists the artists shown first; SavePins writes the list and
	// nil keeps pinning in memory (tests).
	Pinned   []string
	SavePins func(ids []string) error

	// SetWeekStart saves the first column of the calendar's week, which
	// theme.WeekStart holds; nil keeps the choice in memory (tests).
	SetWeekStart func(time.Weekday) error

	// Nil uses the original three-day window. Zero disables notifications.
	ReminderDays    *int
	SetReminderDays func(int) error

	// MaterialPref is the saved material choice ("", "glass", or "paper").
	// SetMaterial persists and applies a change live.
	MaterialPref string
	SetMaterial  func(string)

	// AppIcon is the key of the app icon chosen in 设置
	// (resources/appicons). SetAppIcon applies a choice and keeps it;
	// done gets whether the system's copy of the icon could be written,
	// maybe on another goroutine. nil keeps the choice in memory (tests).
	AppIcon    string
	SetAppIcon func(key string, done func(error))

	// CheckForUpdates triggers the native Liquid Glass software update check.
	CheckForUpdates func()

	// CachePath is the JSON snapshot of the announcements from the last
	// sync: loaded before the first frame and rewritten after each sync.
	// Empty disables the cache (tests).
	CachePath string
	// WallCachePath enables the background music wall library.
	WallCachePath, BrandCachePath string

	// Resolve paths at startup. Data files can live outside the install folder.
	InstallPath, AvatarCachePath, PinsPath string

	// Notify shows a system notification of a deadline; nil disables the
	// reminders (tests). Notified holds the deadlines already announced by
	// their notification ID, and SaveNotified writes the map.
	// Brands holds public official-site logos, icons, and key visuals fetched
	// politely from each artist's configured OfficialURL.
	Brands      *brand.Store
	BrandGetter sources.Getter
	SaveBrands  func(map[string]brand.Asset) error

	Notify       func(Reminder) error
	Notified     map[string]string
	SaveNotified func(map[string]string) error

	// NativeGlass enables macOS 26+ AppKit NSGlassEffectView chrome panes.
	// ReduceTransparency disables translucent glass materials in favor of
	// solid opaque surfaces. SyncGlass receives committed bounds each frame;
	// Invalidate requests a follow-up settle frame after layout transitions.
	NativeGlass        bool
	ReduceTransparency bool
	SyncGlass          func([]nativeglass.Surface)
	Invalidate         func()
}

// App is the state of the main window.
type App struct {
	launch *launchScene
	opt    Options
	snap   *catalog.Snapshot

	section          Section
	mode             int // Mode, as an int for ui.Segmented
	cursor           domain.Date
	selected         domain.Date
	entryID          string // selected entry; "" shows the selected day
	query            string
	inspector        bool
	sideHide         bool    // the sidebar is collapsed into the top bar
	sideShown        float32 // how far the sidebar is shown this frame, 0 to 1
	deadlinesOpen    bool    // whether the collapsed topbar deadlines popover is open
	lang             string  // the language the UI shows
	langChoice       string  // the user's choice; "" follows the system
	sideWidth        float32 // expanded sidebar width, dragged by its edge
	inspectWidth     float32 // inspector width, dragged by its edge
	settingsTab      int     // active category tab in two-pane Settings
	creditsWallStyle int     // active Credits Honor Wall layout (A/C/D/E)
	creditsWallOn    bool    // whether the Credits tab is currently being viewed
	creditsWallSeen  bool    // whether the Credits tab has been entered at least once
	calDir           int     // calendar period transition direction (-1 back, +1 forward, 0 cross-fade)
	inspDir          int     // inspector drill transition direction (-1 back, +1 drill in, 0 cross-fade)

	filterOpen  bool
	kindOn      [5]bool // by domain.Kinds
	sourceOff   map[string]*bool
	onlyChanged bool
	onlyReview  bool
	scope       int
	region      string // allRegions or a japanRegions label
	city        string // allCities or a region capital label

	mapScope    int     // MapUpcoming, MapAll or MapPast
	mapPref     string  // the map's chosen prefecture, mapUnknown, or "" for all Japan
	mapPrefView int     // 0 = by date, 1 = by venue
	mapCam      mapView // the map's camera

	showChanges           bool
	showSources           bool
	scrollHours           bool
	artistsListScroll     ui.ScrollState
	artistDetailScroll    ui.ScrollState
	deadlinesScroll       ui.ScrollState
	agendaScroll          ui.ScrollState
	artistID              string
	pins                  map[string]bool
	pinsVer               uint64
	cache                 viewCache
	srcOn                 map[string]*bool
	rawOpen               map[string]*bool
	tourOpen              map[string]*bool     // the artist page's tours, by artist and name
	tourPick              map[string]string    // the artist page's tour filter, by artist ID; "" shows all
	tourPickOpen          bool                 // the artist page's tour filter floating sheet is open
	hideEnded             bool                 // the artist page hides tours whose shows have all ended
	artistMonth           map[string]int       // active YYYYMM mini-calendar filter by artist ID; 0 shows all
	artistMonthsAll       map[string]bool      // whether >8-month mini-calendar strips are expanded by artist ID
	artistTab             int                  // 0 = 巡演, 1 = 抽选
	artistEndedRoundsOpen map[string]bool      // whether ended lottery rounds are expanded per artist ID
	deleteOpen            map[string]*bool     // the delete dialogs of the sources
	sourceForm            sourceDraft          // the 数据源 page's "新增数据源" form
	srcWall               *sourceWall          // one entrance per visit to Sources
	wallArt               map[string]wallArt   // prepared portraits, album covers and tour posters
	wallLibrary           map[string][]wallArt // one bounded batch of sleeves and concert art
	srcRoute              int                  // srcRouteIndex (Level 1 default) or srcRouteArtist (Level 2)
	srcArtistKey          string               // selected artist group key on Level 2
	srcArtistTab          int                  // srcArtistOverview, srcArtistShows, srcArtistSources
	srcArtistDir          int                  // Level 2 transition direction: 0 = from index, +1 = next, -1 = prev
	srcHubTab             int                  // srcHubArtists, srcHubSources, srcHubIssues, srcHubLogs
	srcQuery              string               // search filter on Level 1
	srcViewMode           int                  // srcViewCarousel (default) or srcViewGrid
	srcEntranceKey        string               // last random spotlight, independent of subsequent browsing
	srcCarouselIdx        int                  // active spotlight card index in 3D carousel
	srcCarouselTarget     float32              // continuous target index for spring animation
	srcCarouselPos        float32              // latest rendered continuous carousel position (ambient glow)
	srcDragDelta          float32              // accumulated horizontal drag px during active primary press
	srcDragBase           float32              // carousel position captured when active drag began
	srcDragActive         bool                 // whether an element is currently in an active primary press
	srcDragMoved          bool                 // whether active drag crossed the 6px deadzone (suppresses click on release)
	srcScrollAcc          float32              // accumulated horizontal touchpad movement
	srcScrollAt           time.Time            // last touchpad sample in this gesture
	srcHoverAccent        ui.Color             // ambient glow accent on Level 1 namecard grid
	srcRulesOpen          map[string]*bool     // expanded crawl rules disclosures by source ID
	srcGroupCollapsed     map[string]bool      // collapsed artist groups in 全部源 (false = default expanded)

	bitmaps          map[string]*ui.Bitmap // avatar pictures, made once
	preloadCarousel  func([]string)
	cardBitmaps      map[string]*ui.Bitmap        // HD letterbox-trimmed backdrops for stage cards (nil = too small)
	featheredBitmaps map[string]*ui.Bitmap        // radially feathered portraits for Level 2 masthead
	brandVis         map[string]*stageBrandVisual // official logos/icons/heroes, parsed once
	brandByHost      map[string]string            // hostname -> official site asset ID
	brandHostVer     int                          // brand.Store.Version() indexed in brandByHost
	avatarPoses      map[string]int
	avatarSVGs       map[avatarKey]*avatarArt // default avatars, recolored and parsed once
	principlesOpen   bool
	colors           map[string]ui.Color // resolved theme colors by artist ID

	nativeGlass         bool
	reduceTransparency  bool
	materialPref        string
	syncGlass           func([]nativeglass.Surface)
	invalidate          func()
	glassSidebar        ui.Handle
	glassNav            ui.Handle
	glassDeadlines      ui.Handle
	glassSearch         ui.Handle
	glassActions        ui.Handle
	glassArtistsSheet   ui.Handle
	searchHandle        ui.Handle
	stageSearchHandle   ui.Handle
	navBuilt            bool
	deadlinesPillBuilt  bool
	searchBuilt         bool
	actionsBuilt        bool
	artistsSheetBuilt   bool
	lastGlassState      [6]float32
	lastGlassSurfaces   []nativeglass.Surface
	glassSettle         int
	glassMissingRetries int

	appIcon       string                // the chosen app icon's key
	appIconFailed bool                  // the icon shows, but the system's copy was not written
	iconThumbs    map[string]*ui.Bitmap // the app icons' thumbnails, made once

	notified        map[string]string // deadline notifications already shown
	notifyOff       bool              // showing failed this run (denied, unsupported)
	reminderDays    int
	cancelReminders context.CancelFunc

	images         imageJobs
	imageCache     imageCacheState
	wallPool       wallPool
	cacheMu        sync.Mutex // serializes cache saves from overlapping syncs
	avatarMu       sync.Mutex // serializes avatar cache saves
	avatarSavedVer int        // last Store.Version() written to avatars.json
	brandMu        sync.Mutex // serializes brand cache saves
	brandsSavedVer int        // last brand.Store.Version() written to brands.json
}

// New returns the app showing today's month.
func New(opt Options) *App {
	deterministic := opt.Now != nil
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.Go == nil {
		opt.Go = func(f func()) { go f() }
	}
	if opt.Post == nil {
		opt.Post = func(f func()) { f() }
	}
	if opt.Config.Sources == nil {
		opt.Config = config.Default()
	}
	if opt.Locale == "" {
		opt.Locale = "zh-Hans"
	}
	if opt.Catalog == nil {
		opt.Catalog = catalog.New(dedup.Options{Artists: opt.Config.Artists, SourceNames: sourceNames(opt.Config.Sources), Locale: opt.Locale})
	} else {
		opt.Catalog.SetLocale(opt.Locale)
	}
	if opt.Scheduler == nil {
		opt.Scheduler = crawler.New(opt.Catalog, opt.Config.Sources)
		opt.Scheduler.Now = opt.Now
		// Use a single host queue for the calendar and artwork from the same sites.
		if f, ok := opt.BrandGetter.(*crawler.Fetcher); ok && !f.IgnoreRobots {
			opt.Scheduler.Getter = f
		}
	}
	if opt.Version == "" {
		opt.Version = buildinfo.Version
	}
	reminderDays := config.DefaultReminderDays
	if opt.ReminderDays != nil {
		reminderDays = *opt.ReminderDays
	}
	if opt.Avatars == nil {
		opt.Avatars = avatar.NewStore()
	}
	if opt.Brands == nil {
		opt.Brands = brand.NewStore()
	}
	post := opt.Post
	opt.Scheduler.OnChange = func() { post(func() {}) } // redraw
	// The snapshot of the last sync shows before the first frame; the
	// background sync then updates it as usual.
	if opt.CachePath != "" {
		anns, state, err := cache.LoadWithRefresh(opt.CachePath)
		if err != nil {
			log.Printf("cache: %v", err)
		}
		if len(anns) > 0 {
			opt.Catalog.SetInclude(opt.Scheduler.Enabled)
			opt.Catalog.Restore(anns)
			opt.Catalog.PruneSources(func(id string) bool {
				for _, st := range opt.Scheduler.Statuses() {
					if st.Config.ID == id {
						return true
					}
				}
				return false
			})
			opt.Scheduler.RestoreRefreshState(state)
			log.Printf("cache: restored %d announcements from %s", len(opt.Catalog.Announcements()), opt.CachePath)
		}
	}
	today := domain.DateOf(opt.Now(), theme.DisplayZone)
	notified := map[string]string{}
	for id, at := range opt.Notified {
		notified[id] = at
	}
	creditsStyle := creditsWallVinyl
	if !deterministic {
		creditsStyle = rand.IntN(creditsWallCount)
	}
	a := &App{opt: opt, cursor: today, selected: today, inspector: false, sideHide: false, mapScope: MapUpcoming,
		creditsWallStyle: creditsStyle,
		lang:             opt.Locale, langChoice: opt.LocalePref,
		sourceOff: map[string]*bool{}, srcOn: map[string]*bool{}, rawOpen: map[string]*bool{}, tourOpen: map[string]*bool{}, tourPick: map[string]string{}, artistMonth: map[string]int{}, artistMonthsAll: map[string]bool{}, artistEndedRoundsOpen: map[string]bool{}, deleteOpen: map[string]*bool{}, srcRulesOpen: map[string]*bool{}, srcGroupCollapsed: map[string]bool{}, showSources: false, showChanges: false,
		bitmaps: map[string]*ui.Bitmap{}, cardBitmaps: map[string]*ui.Bitmap{}, featheredBitmaps: map[string]*ui.Bitmap{}, brandVis: map[string]*stageBrandVisual{}, avatarSVGs: map[avatarKey]*avatarArt{}, pins: map[string]bool{},
		reminderDays: reminderDays,
		notified:     notified, sourceForm: newSourceDraft(), region: allRegions, city: allCities,
		sideWidth: theme.SidebarWidth, inspectWidth: theme.InspectorWidth, mapCam: mapView{zoom: mapMinZoom, hover: -1},
		nativeGlass: opt.NativeGlass, reduceTransparency: opt.ReduceTransparency, materialPref: opt.MaterialPref, syncGlass: opt.SyncGlass, invalidate: opt.Invalidate,
		appIcon: appicons.Normalize(opt.AppIcon), iconThumbs: map[string]*ui.Bitmap{},
		avatarSavedVer: opt.Avatars.Version(),
		brandsSavedVer: opt.Brands.Version()}
	if opt.LaunchAnimation {
		a.launch = newLaunchScene(launchStyle(rand.IntN(int(launchStyleCount))), a.today())
	}
	if opt.Avatars.NeedsMigration() {
		a.avatarSavedVer = -1
	}
	for _, id := range opt.Pinned {
		a.pins[id] = true
	}
	// Resolve once at startup and on the avatar worker after a change.
	// Each frame reads a single palette, even during a sync.
	a.images.ctx, a.images.cancel = context.WithCancel(context.Background())
	a.colors = a.artistColors()
	a.wallArt = make(map[string]wallArt)
	a.wallLibrary = make(map[string][]wallArt)
	opt.Avatars.OnChange = func(id string) {
		if a.images.ctx.Err() != nil {
			return
		}
		next := a.artistColors()
		av, _ := opt.Avatars.Get(id)
		art := wallPortrait(av)
		post(func() {
			if a.images.ctx.Err() != nil {
				return
			}
			a.wallArt[id] = art
			a.colors = next
			a.cache.stage = nil
			delete(a.bitmaps, id)
			delete(a.cardBitmaps, id)
			delete(a.featheredBitmaps, id)
		})
	}
	opt.Brands.OnProgress = a.saveBrandsIfDirty
	opt.Brands.OnChange = func(id string) {
		if a.images.ctx.Err() != nil {
			return
		}
		asset, _ := opt.Brands.Get(id)
		art := wallPoster(id, asset)
		post(func() {
			if a.images.ctx.Err() != nil {
				return
			}
			if strings.HasPrefix(id, "tour:") {
				a.wallArt[id] = art
			}
			delete(a.brandVis, id)
			a.brandHostVer = -1
		})
	}
	for i := range a.kindOn {
		a.kindOn[i] = true
	}
	a.snap = opt.Catalog.Snapshot()
	opt.Scheduler.AfterSync = func() {
		a.saveCache()
		// Fresh deadlines: the UI thread shows the reminders, as a system
		// notification may wait for the permission.
		a.opt.Post(a.notifyDeadlines)
		// Avatars and official tour/festival favicons that failed while a site
		// was down (or newly discovered from fresh announcements) retry after sync.
		a.refreshAvatars(a.images.ctx, false)
		a.opt.Post(func() { a.refreshBrands(a.images.ctx) })
	}
	return a
}

// sourceNames maps each source to the text its search matches: the name
// in every language it is written in, so a search finds a source whatever
// language the interface shows.
func sourceNames(srcs []domain.SourceConfig) map[string]string {
	m := map[string]string{}
	for _, s := range srcs {
		all := []string{s.Name}
		for _, tag := range localeChoices {
			if name := s.DisplayName(tag); name != s.Name {
				all = append(all, name)
			}
		}
		m[s.ID] = strings.Join(all, " ")
	}
	return m
}

func (a *App) today() domain.Date { return domain.DateOf(a.opt.Now(), theme.DisplayZone) }

// sourceName is the name a source is known by in the language the app
// shows: the sync log and the inspector's announcements name it too, so
// they must not keep the wording of sources.yaml.
func (a *App) sourceName(id string) string {
	for _, s := range a.opt.Config.Sources {
		if s.ID == id {
			return s.DisplayName(lang())
		}
	}
	return id
}

// sourceConfig is the source an announcement came from: its configured
// address names the service whose mark the page shows.
func (a *App) sourceConfig(an domain.PublicAnnouncement) domain.SourceConfig {
	for _, s := range a.opt.Config.Sources {
		if s.ID == an.SourceID {
			return s
		}
	}
	return domain.SourceConfig{ID: an.SourceID, URL: an.URL, Kind: a.sourceKind(an.SourceID)}
}

func (a *App) sourceKind(id string) domain.SourceKind {
	for _, s := range a.opt.Config.Sources {
		if s.ID == id {
			return s.Kind
		}
	}
	return ""
}

func (a *App) selectEntry(e domain.Entry) {
	if a.entryID == "" {
		a.inspDir = 1
	} else {
		a.inspDir = 0
	}
	a.entryID = e.ID
	a.cursor = e.Date
	a.selected = e.Date
	a.filterOpen = false
	a.inspector = true
}

func (a *App) showEntry(id string) {
	if e, ok := a.snap.Entry(id); ok {
		a.section = SectionCalendar
		if Mode(a.mode) == ModeAgenda {
			a.mode = int(ModeMonth)
		}
		a.cursor = e.Date
		a.selectEntry(e)
	}
}

func (a *App) openEvent(ev domain.PublicEvent) {
	for _, e := range a.snap.Entries {
		if e.EventID == ev.ID && e.Kind == domain.EntryLive {
			a.showEntry(e.ID)
			return
		}
	}
	for _, e := range a.snap.Entries {
		if e.EventID == ev.ID {
			a.showEntry(e.ID)
			return
		}
	}
}

func (a *App) openRound(r domain.PublicTicketRound) {
	var fallback string
	for _, e := range a.snap.Entries {
		if e.RoundID != r.ID {
			continue
		}
		if e.Kind == domain.EntryLotteryClose {
			a.showEntry(e.ID)
			return
		}
		if fallback == "" || e.Kind == domain.EntryLotteryOpen || e.Kind == domain.EntrySaleOpen {
			fallback = e.ID
		}
	}
	if fallback != "" {
		a.showEntry(fallback)
	}
}

// Navigation.

func (a *App) step(n int) {
	a.calDir = n
	switch Mode(a.mode) {
	case ModeMonth:
		a.cursor = a.cursor.AddMonths(n)
	case ModeWeek:
		a.cursor = a.cursor.AddDays(7 * n)
	case ModeAgenda:
		a.cursor = a.cursor.AddDays(30 * n)
	default:
		a.cursor = a.cursor.AddDays(n)
	}
	a.selected, a.entryID = a.cursor, ""
}

func (a *App) goToday() {
	today := a.today()
	switch {
	case today.Before(a.cursor):
		a.calDir = -1
	case a.cursor.Before(today):
		a.calDir = 1
	default:
		a.calDir = 0
	}
	a.cursor = today
	a.selected, a.entryID = a.cursor, ""
}

func (a *App) setMode(m Mode) {
	if Mode(a.mode) != m {
		a.calDir = int(m) - a.mode
		a.mode = int(m)
		a.scrollHours = true
	}
}

func (a *App) shortcuts(c *ui.Context) {
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyComma):
		a.navigate(settingsItem.id)
	case c.Shortcut(ui.Cmd, ui.KeyLeft):
		a.step(-1)
	case c.Shortcut(ui.Cmd, ui.KeyRight):
		a.step(1)
	case c.Shortcut(ui.Cmd, ui.KeyT):
		a.goToday()
	case c.Shortcut(ui.Cmd, ui.KeyR):
		a.Refresh()
	case c.Shortcut(ui.Cmd, ui.KeyF):
		if a.section == SectionSources && a.srcRoute == srcRouteIndex && !a.sourceForm.open && a.srcHubTab != srcHubLogs {
			a.srcWall = nil
			a.stageSearchHandle.Focus(c)
		} else if a.hasInspector() && !a.filterOpen {
			a.searchHandle.Focus(c)
		}
	case c.Shortcut(ui.Cmd|ui.Alt, ui.KeyI):
		a.inspector = !a.inspector
		if a.inspector {
			a.filterOpen = false
			a.deadlinesOpen = false
		}
	case c.Shortcut(sidebarModifiers, ui.KeyS):
		a.sideHide = !a.sideHide
		a.deadlinesOpen = false
	case a.section == SectionSources && a.sourceForm.open && c.Shortcut(0, ui.KeyEscape):
		a.sourceForm.open = false
	case a.srcWall != nil && c.Shortcut(0, ui.KeyEscape):
		a.srcWall = nil
	case a.section == SectionSources && a.srcRoute == srcRouteArtist && c.Shortcut(ui.Alt, ui.KeyLeft):
		a.stepStageArtist(-1)
	case a.section == SectionSources && a.srcRoute == srcRouteArtist && c.Shortcut(ui.Alt, ui.KeyRight):
		a.stepStageArtist(1)
	case a.section == SectionSources && a.srcRoute == srcRouteArtist && c.Shortcut(0, ui.KeyEscape):
		if len(a.stageData().artists) > 0 {
			a.srcRoute = srcRouteIndex
		}
	case a.section == SectionSources && a.srcRoute == srcRouteIndex && a.srcQuery != "" && c.Shortcut(0, ui.KeyEscape):
		a.srcQuery = ""
	case a.section == SectionSources && a.srcRoute == srcRouteIndex && a.srcHubTab == srcHubArtists && a.srcViewMode == srcViewCarousel && !a.sourceForm.open && a.srcQuery == "" && c.Shortcut(0, ui.KeyLeft):
		a.stepCarousel(-1)
	case a.section == SectionSources && a.srcRoute == srcRouteIndex && a.srcHubTab == srcHubArtists && a.srcViewMode == srcViewCarousel && !a.sourceForm.open && a.srcQuery == "" && c.Shortcut(0, ui.KeyRight):
		a.stepCarousel(1)
	case a.section == SectionSources && a.srcRoute == srcRouteIndex && a.srcHubTab == srcHubArtists && a.srcViewMode == srcViewCarousel && !a.sourceForm.open && a.srcQuery == "" && c.Shortcut(0, ui.KeyEnter):
		artists := a.stageData().artists
		if len(artists) > 0 {
			idx := ((a.srcCarouselIdx % len(artists)) + len(artists)) % len(artists)
			a.openStageArtist(artists[idx].key, srcArtistOverview)
		}
	case a.filterOpen && c.Shortcut(0, ui.KeyEscape):
		a.filterOpen = false
	case a.section == SectionArtists && a.tourPickOpen && c.Shortcut(0, ui.KeyEscape):
		a.tourPickOpen = false
	case a.section == SectionArtists && a.artistID != "" && a.artistMonth[a.artistID] != 0 && c.Shortcut(0, ui.KeyEscape):
		delete(a.artistMonth, a.artistID)
	case a.inspectorShown() && a.entryID != "" && c.Shortcut(0, ui.KeyEscape):
		a.inspDir = -1
		a.entryID = ""
	case a.inspectorShown() && a.section == SectionMap && a.mapPref != "" && c.Shortcut(0, ui.KeyEscape):
		a.inspDir = -1
		a.mapPref = ""
	case a.inspectorShown() && c.Shortcut(0, ui.KeyEscape):
		a.inspector = false
	}
	for i, k := range []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4} {
		if c.Shortcut(ui.Cmd, k) {
			a.navigate("calendar")
			a.setMode(Mode(i))
		}
	}
}

// View lays out the unified semantic topbar (Toolbar A + Branding slot),
// collapsible Liquid Glass sidebar/rail, floating Liquid Glass inspector
// drawer, and floating filter drawer with light scrim.
func (a *App) View(c *ui.Context) {
	a.expireWallHint(c)
	a.snap = a.opt.Catalog.Snapshot()
	c.SetTheme(theme.Spotlight())
	if a.sideWidth <= 0 {
		a.sideWidth = theme.SidebarWidth
	}
	if a.inspectWidth <= 0 {
		a.inspectWidth = theme.InspectorWidth
	}
	a.navBuilt, a.deadlinesPillBuilt, a.searchBuilt, a.actionsBuilt, a.artistsSheetBuilt = false, false, false, false, false
	a.shortcuts(c)
	if a.section != SectionSettings || a.settingsTab != settingsTabCredits {
		a.creditsWallOn = false
	}
	prev := a.mode
	bar := c.TitleBar()
	if a.usesNativeGlass() {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(theme.WindowBackdrop)
	}
	var sideW float32
	surface := ui.Box(c).Fill()
	if a.launch != nil {
		a.launchOverlay(c, surface)
	}
	surface.Children(func() {
		root := ui.Row(c).Fill().Padding(theme.PaneInset).Gap(0).AlignItems(ui.Stretch)
		shown := root.AnimateTo("sidebar", b2f(!a.sideHide), ui.Animation{
			Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.02},
		})
		if a.sideHide && shown*a.sideWidth < 2 {
			shown = 0
		}
		a.sideShown = shown
		sideW = a.sideWidth * shown
		sideGap := float32(theme.PaneGap) * shown
		// Expanded sidebar drops flush with the content sheet top, leaving the
		// top-left titlebar band clear for the macOS traffic lights.
		sideDrop := sidebarTopDrop()
		colLeft := float32(theme.PaneInset) + sideW + sideGap
		sheetBG := theme.CloudWhite
		switch a.section {
		case SectionArtists:
			if a.usesNativeGlass() {
				sheetBG = ui.RGBA(255, 254, 251, 0.56)
			} else {
				sheetBG = theme.CardSurface
			}
		case SectionSettings:
			sheetBG = theme.CardSurface
		case SectionSources:
			sheetBG = a.sourcesSheetBG()
		}
		root.Children(func() {
			if sideW > 0.5 {
				side := ui.Column(c).Bind(&a.glassSidebar).Width(sideW).Shrink(0).
					Margin(sideDrop, sideGap, 0, 0).Radius(theme.PaneRadius).Clip()
				if a.sideHide {
					side.PassThrough()
				}
				switch {
				case a.usesNativeGlass():
					side.Background(theme.SidebarGlassFill).
						InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
						Shadow(0, 2, 6, 0, theme.GlassShadowTight).
						Shadow(0, 4, 15, 0, theme.GlassShadowSoft)
				case a.usesGlassVisual():
					side.Material(theme.FloatingPanelMaterial()).
						InsetShadow(0, 0, 0, 0.85, theme.GlassInnerRim).
						Border(1, theme.FloatingEdge).
						Shadow(0, 2, 6, 0, theme.GlassShadowTight).
						Shadow(0, 4, 15, 0, theme.GlassShadowSoft)
				default:
					side.Background(theme.CloudWhite).Border(1, theme.PaperRim).
						Shadow(0, 1, 3, 0, theme.ShadowSubtle).
						Shadow(0, 4, 14, -2, theme.GlassShadowSoft)
				}
				side.Children(func() {
					ui.Column(c).Width(a.sideWidth).Grow(1).Shrink(0).Children(func() { a.sidebar(c, bar) })
				})
			}
			ui.Column(c.Key("main-column")).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				a.toolbar(c, bar, colLeft)
				ui.Box(c).Grow(1).Shrink(1).MinWidth(0).Children(func() {
					sheet := ui.Box(c.Key("sheet-host")).Fill().Bind(&a.glassArtistsSheet).Radius(theme.SheetRadius).Clip()
					// The opaque Sources index covers the sheet. Animating its
					// hidden background would rebuild the view during the wall.
					animBG := sheetBG
					if a.section != SectionSources || a.srcRoute != srcRouteIndex {
						animBG = sheet.AnimateColor("sheet-bg", sheetBG, ui.Animation{
							Duration:  180 * time.Millisecond,
							Oklab:     true,
							NonMotion: true,
						})
					}
					if a.section == SectionArtists {
						a.artistsSheetBuilt = true
						switch {
						case a.usesNativeGlass():
							sheet.Background(animBG).
								InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
								Border(1, theme.FloatingEdge).
								Shadow(0, 2, 10, 0, theme.ShadowSubtle)
						case a.usesGlassVisual():
							sheet.Material(theme.FloatingPanelMaterial()).
								InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
								Border(1, theme.FloatingEdge).
								Shadow(0, 2, 10, 0, theme.ShadowSubtle)
						default:
							sheet.Background(animBG).Border(1, theme.PaperRim)
						}
					} else {
						sheet.Background(animBG).
							Border(1, theme.PaperRim).
							Shadow(0, 1, 6, 0, theme.SheetShadow)
					}
					sheet.Children(func() {
						page := ui.Box(c.Key(a.section)).Fill()
						// Keep the map's projection and the carousel's clip fixed.
						if a.section != SectionMap && a.section != SectionSources {
							page.Transition(pageTransition())
						}
						page.Children(func() {
							switch a.section {
							case SectionCalendar:
								a.calendar(c)
							case SectionArtists:
								a.artistsPage(c)
							case SectionSources:
								a.sourcesPage(c)
							case SectionSettings:
								a.settingsPage(c)
							case SectionMap:
								a.mapPage(c)
							}
						})
					})
					// Floating Liquid Glass inspector drawer matching filter-drawer
					// style, without a scrim so the calendar/map remains interactive.
					if a.inspectorShown() {
						insp := ui.Column(c.Key("inspector-drawer")).Absolute().Top(8).Bottom(8).Right(8).
							Width(a.inspectWidth).Radius(theme.FloatingRadius).
							Shadow(0, 14, 36, -4, theme.PanelShadow).
							Shadow(0, 2, 8, 0, theme.GlassShadowTight).Clip().
							Transition(drawerTransition())
						if a.usesGlassVisual() {
							insp.Material(theme.FloatingPanelMaterial()).
								InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
								Border(1, theme.FloatingEdge)
						} else {
							insp.Background(theme.CloudWhite).Border(1, theme.PaperRim)
						}
						insp.Children(func() {
							a.inspectorResizer(c)
							a.inspectorPanel(c)
						})
					}
				})
			})
			a.sideResizer(c, sideW, shown)
		})
		// Filter B (08-B): temporary right-docked overlay drawer with light
		// click-outside scrim below the toolbar.
		if a.filterOpen && a.hasInspector() {
			top := float32(theme.PaneInset + theme.CapsuleH + theme.PaneGap)
			ui.Box(c.Key("filter-scrim")).Absolute().Top(top).Left(0).Right(0).Bottom(0).
				Background(ui.RGBA(46, 42, 40, 0.07)).Transition(scrimTransition()).HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputPointerDown {
					a.filterOpen = false
					return true
				}
				return false
			})
			drawer := ui.Column(c.Key("filter-drawer")).Absolute().Top(top+8).Bottom(theme.PaneInset+8).Right(theme.PaneInset+8).
				Width(320).Radius(theme.FloatingRadius).
				Shadow(0, 14, 36, -4, theme.PanelShadow).
				Shadow(0, 2, 8, 0, theme.GlassShadowTight).Clip().
				Transition(drawerTransition())
			if a.usesGlassVisual() {
				drawer.Material(theme.FloatingPanelMaterial()).
					InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
					Border(1, theme.FloatingEdge)
			} else {
				drawer.Background(theme.CloudWhite).Border(1, theme.PaperRim)
			}
			drawer.Children(func() {
				a.filterDrawer(c)
			})
		}
		// Artists page tour filter: right-docked Liquid Glass floating sheet
		// matching filter-drawer with lighter single shadow.
		if a.section == SectionArtists && a.tourPickOpen {
			top := float32(theme.PaneInset + theme.CapsuleH + theme.PaneGap)
			ui.Box(c.Key("tour-filter-scrim")).Absolute().Top(top).Left(0).Right(0).Bottom(0).
				Background(ui.RGBA(46, 42, 40, 0.07)).Transition(scrimTransition()).HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputPointerDown {
					a.tourPickOpen = false
					return true
				}
				return false
			})
			drawer := ui.Column(c.Key("tour-filter-drawer")).Absolute().Top(top+8).Bottom(theme.PaneInset+8).Right(theme.PaneInset+8).
				Width(320).Radius(theme.FloatingRadius).
				Shadow(0, 8, 22, -4, theme.PanelShadow).Clip().
				Transition(drawerTransition())
			if a.usesGlassVisual() {
				drawer.Material(theme.FloatingPanelMaterial()).
					InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
					Border(1, theme.FloatingEdge)
			} else {
				drawer.Background(theme.CloudWhite).Border(1, theme.PaperRim)
			}
			drawer.Children(func() {
				a.tourFilterDrawer(c)
			})
		}
		a.toastViewport(c)
	})
	a.syncNativeGlass(c, sideW)
	if a.mode != prev {
		a.scrollHours = true
	}
}

func (a *App) inspectorShown() bool { return a.inspector && a.hasInspector() }

// hasInspector reports whether the page supports the floating inspector.
func (a *App) hasInspector() bool { return a.section == SectionCalendar || a.section == SectionMap }

// sheetWidth is the width of the sheet the page is drawn on, from the
// window's width as View lays it out.
func (a *App) sheetWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	side := a.sideWidth * a.sideShown
	gap := float32(theme.PaneGap) * a.sideShown
	w -= 2*theme.PaneInset + side + gap
	return w
}

// sheetHeight is the inner vertical height of the sheet below the toolbar and Level 1 header.
func (a *App) sheetHeight(c *ui.Context) float32 {
	_, h := c.Size()
	return max(300, h-2*theme.PaneInset-theme.CapsuleH-theme.PaneGap-46)
}

// sideResizer is the sidebar's right edge: drag it, or focus it and use the
// arrows, to change the expanded sidebar's width. It is hidden while the
// sidebar collapses to its rail.
func (a *App) sideResizer(c *ui.Context, sideW float32, shown float32) {
	if a.sideHide || shown < 0.99 {
		return
	}
	h := ui.Box(c).Absolute().Left(theme.PaneInset + sideW - 3).Top(theme.PaneInset + theme.CapsuleH + theme.PaneGap).Bottom(theme.PaneInset).Width(6).
		Cursor(ui.CursorResizeEW).Focusable().Role(ui.RoleSplitter).
		Label(locales.SidebarResizerLabel()).Tooltip(locales.SidebarResizerTooltip())
	if dx, _, ok := h.Dragged(); ok && dx != 0 {
		a.sideWidth = clampWidth(a.sideWidth+dx, 180, 340)
	}
	if h.Shortcut(0, ui.KeyLeft) {
		a.sideWidth = clampWidth(a.sideWidth-10, 180, 340)
	}
	if h.Shortcut(0, ui.KeyRight) {
		a.sideWidth = clampWidth(a.sideWidth+10, 180, 340)
	}
	hot := h.Hovered() || h.FocusVisible()
	h.Draw(func(p *ui.Painter, r ui.Rect) {
		if hot {
			p.Fill(ui.Rect{X: r.X + r.W/2 - 0.5, Y: r.Y + 8, W: 1, H: max(r.H-16, 0)}, theme.LiveCoral.Alpha(0.7), 0)
		}
	})
}

// inspectorResizer is the inspector's left edge.
func (a *App) inspectorResizer(c *ui.Context) {
	h := ui.Box(c).Absolute().Left(0).Top(0).FillHeight().Width(6).
		Cursor(ui.CursorResizeEW).Focusable().Role(ui.RoleSplitter).
		Label(locales.InspectorResizerLabel()).Tooltip(locales.InspectorResizerTooltip())
	if dx, _, ok := h.Dragged(); ok && dx != 0 {
		a.inspectWidth = clampWidth(a.inspectWidth-dx, 280, 360)
	}
	if h.Shortcut(0, ui.KeyLeft) {
		a.inspectWidth = clampWidth(a.inspectWidth+10, 280, 360)
	}
	if h.Shortcut(0, ui.KeyRight) {
		a.inspectWidth = clampWidth(a.inspectWidth-10, 280, 360)
	}
	hot := h.Hovered() || h.FocusVisible()
	h.Draw(func(p *ui.Painter, r ui.Rect) {
		if hot {
			p.Fill(ui.Rect{X: r.X + r.W/2 - 0.5, Y: r.Y + 8, W: 1, H: max(r.H-16, 0)}, theme.LiveCoral.Alpha(0.7), 0)
		}
	})
}

func clampWidth(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

func (a *App) toastViewport(c *ui.Context) {
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(0, 20, 22, 20).AlignItems(ui.Center).Gap(8)
		for _, ts := range toasts {
			tp := ui.ToastBase(c, ts)
			pill := tp.Root.Row().AlignItems(ui.Center).Gap(10).
				Padding(9, 16).Radius(theme.RadiusFull).MaxWidth(520).
				Shadow(0, 10, 28, -4, theme.ShadowFloat).
				Shadow(0, 2, 6, 0, theme.GlassShadowTight).Clip().
				Transition(toastTransition())
			if a.usesGlassVisual() {
				pill.Material(theme.FloatingControlMaterial()).
					InsetShadow(0, 0, 0, 0.9, theme.GlassInnerRim).
					Border(1, theme.FloatingEdge)
			} else {
				pill.Background(theme.CloudWhite).Border(1, theme.PaperRim)
			}
			pill.Children(func() {
				if ts.Description == "" {
					ui.Text(c, ts.Title).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
						TextColor(theme.InkCharcoal).SingleLine().Shrink(1)
				} else {
					ui.Column(c).Shrink(1).Gap(2).Children(func() {
						ui.Text(c, ts.Title).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi).
							TextColor(theme.InkCharcoal).SingleLine()
						ui.Text(c, ts.Description).FontSize(theme.FontMicro).
							TextColor(theme.TextSecondary)
					})
				}
				if ts.Action != "" {
					act := tp.ActionButton().Padding(3, 10).Radius(theme.RadiusFull).
						TextColor(theme.CoralText).FontSize(theme.FontCaption).FontWeight(theme.WeightSemi)
					if act.Hovered() {
						act.Background(theme.GlassSelected)
					}
					act.Children(func() { ui.Text(c, ts.Action).SingleLine() })
				}
			})
		}
	})
}
