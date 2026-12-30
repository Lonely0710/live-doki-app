package views

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/buildinfo"
	"livedoki/internal/domain"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

func TestTabHeadingsInteractiveStates(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	// 1. Calendar heading (P2+P3): no redundant event/round counts in default mode.
	lives, _ := app.visibleCounts()
	if tt.HasText(locales.ShowsFullCount(lives)) {
		t.Fatal("calendar default heading should omit redundant shows count line")
	}

	// Interactive week strip + today + view switcher.
	if err := tt.Click(locales.ToolbarViewLabel(modeLabel(ModeWeek), viewShortcut(int(ModeWeek)))); err != nil {
		t.Fatalf("click week view: %v", err)
	}
	tt.Frame()
	if Mode(app.mode) != ModeWeek {
		t.Fatalf("mode = %v, want ModeWeek", Mode(app.mode))
	}
	prevCur := app.cursor
	targetDay := prevCur.AddDays(1)
	app.entryID = "stale-entry"
	beforeStrip := bytes.Clone(tt.Image().Pix)
	if err := tt.Click(dayTitle(targetDay)); err != nil {
		t.Fatalf("click week strip day %v: %v", targetDay, err)
	}
	tt.Frame()
	if app.cursor != targetDay {
		t.Fatalf("cursor = %v, want %v", app.cursor, targetDay)
	}
	if app.selected != targetDay {
		t.Fatalf("selected = %v, want %v (strip must link to calendar)", app.selected, targetDay)
	}
	if app.entryID != "" {
		t.Fatalf("entryID = %q, want empty after switching day in strip", app.entryID)
	}
	if bytes.Equal(beforeStrip, tt.Image().Pix) {
		t.Fatal("calendar view did not visually update after clicking week strip day")
	}
	// Bidirectional check: clicking a month day cell header updates both selected and cursor.
	app.mode = int(ModeMonth)
	tt.Frame()
	monthTarget := prevCur.AddDays(-1)
	cellBounds, ok := tt.Find(shortDay(monthTarget))
	if !ok {
		t.Fatalf("month day cell %s not found", shortDay(monthTarget))
	}
	tt.ClickAt(cellBounds.X+16, cellBounds.Y+16)
	tt.Frame()
	if app.selected != monthTarget || app.cursor != monthTarget {
		t.Fatalf("month cell click: cursor=%v selected=%v, want both %v", app.cursor, app.selected, monthTarget)
	}
	if app.inspector {
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	if err := tt.Click(locales.CommonToday()); err != nil {
		t.Fatalf("click today: %v", err)
	}
	tt.Frame()
	if app.cursor != app.today() || app.selected != app.today() {
		t.Fatalf("after today: cursor=%v selected=%v, want %v", app.cursor, app.selected, app.today())
	}

	// Filtered state (sky-blue P3).
	app.onlyChanged = true
	tt.Frame()
	if !tt.HasText(locales.CalendarHeadingFiltering()) {
		t.Fatal("expected filtering badge in calendar heading")
	}
	if err := tt.Click(locales.CalendarHeadingClear()); err != nil {
		t.Fatalf("clear filter from heading: %v", err)
	}
	tt.Frame()
	if app.filtersActive() {
		t.Fatal("expected filters cleared")
	}

	// Search state (amber P3 sticker trio + scope switcher + clear).
	app.query = "demo"
	tt.Frame()
	if !tt.HasText(locales.CalendarHeadingSearchTitle()) {
		t.Fatal("expected search title in calendar heading")
	}
	if err := tt.Click(locales.SearchClear()); err != nil {
		t.Fatalf("clear search from heading: %v", err)
	}
	tt.Frame()
	if app.query != "" {
		t.Fatalf("query = %q, want empty", app.query)
	}

	// 2. Settings headings and left Liquid Glass floating nav bar.
	app.navigate("settings")
	tt.Frame()
	if want := "v" + buildinfo.Version; !tt.HasText(want) {
		t.Fatalf("expected %s badge in settings heading", want)
	}
	for _, cat := range []struct {
		tab   int
		label string
	}{
		{settingsTabAppearance, locales.SettingsGroupAppearance()},
		{settingsTabArtists, locales.SettingsTabArtists()},
		{settingsTabData, locales.SettingsGroupData()},
		{settingsTabShortcuts, locales.SettingsGroupShortcuts()},
		{settingsTabCredits, locales.SettingsGroupCredits()},
		{settingsTabGeneral, locales.SettingsGroupGeneral()},
	} {
		if err := tt.Click(cat.label); err != nil {
			t.Fatalf("click settings tab %q: %v", cat.label, err)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if app.settingsTab != cat.tab {
			t.Fatalf("settingsTab = %d, want %d after clicking %q", app.settingsTab, cat.tab, cat.label)
		}
	}

	// 2b. The appearance heading reflects the choices made in the body only.
	app.settingsTab = settingsTabAppearance
	app.appIcon = appicons.Default
	app.SetMaterialMode(config.MaterialGlass)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	heading := ui.NewTester(app.settingsHeading, 1020, 92)
	heading.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	heading.Frame()
	for _, duplicate := range []string{locales.SettingsAppIcon(), locales.SettingsMaterialModeGlass(), locales.SettingsMaterialModePaper()} {
		if heading.HasText(duplicate) {
			t.Fatalf("appearance heading repeats %q", duplicate)
		}
	}
	// Only the colour fan is in the last 144pt. Changing the left thumbnail
	// alone must not satisfy this check.
	swatchPixels := func() []byte {
		heading.Frame()
		img := heading.Image()
		var colors []byte
		for y := 0; y < img.Bounds().Dy(); y++ {
			start := img.PixOffset(img.Bounds().Dx()-144, y)
			colors = append(colors, img.Pix[start:start+144*4]...)
		}
		return colors
	}
	beforeGrid := swatchPixels()
	if err := tt.Click(appIconName(appicons.Showday)); err != nil {
		t.Fatalf("click grid appicon showday: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.appIcon != appicons.Showday {
		t.Fatalf("after grid click: appIcon = %q, want %q", app.appIcon, appicons.Showday)
	}
	if bytes.Equal(beforeGrid, swatchPixels()) {
		t.Fatal("appearance swatches did not follow the selected app icon")
	}

	// Compare dark quills so changing only the background cannot pass.
	heading.Frame()
	glassPose := appearanceCrown(heading)
	if err := tt.Click(locales.SettingsMaterialModePaper()); err != nil {
		t.Fatalf("click material paper: %v", err)
	}
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if app.materialPref != config.MaterialPaper || app.usesGlassVisual() {
		t.Fatalf("after paper click: materialPref=%q usesGlass=%v", app.materialPref, app.usesGlassVisual())
	}
	heading.Frame()
	if bytes.Equal(glassPose, appearanceCrown(heading)) {
		t.Fatal("appearance heading did not visually update after switching to Warm Paper")
	}

	if err := tt.Click(locales.SettingsMaterialModeGlass()); err != nil {
		t.Fatalf("click material glass: %v", err)
	}
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if app.materialPref != config.MaterialGlass || !app.usesGlassVisual() {
		t.Fatalf("after glass click: materialPref=%q usesGlass=%v", app.materialPref, app.usesGlassVisual())
	}
	heading.Frame()
	if !bytes.Equal(glassPose, appearanceCrown(heading)) {
		t.Fatal("appearance heading did not visually update after switching back to Liquid Glass")
	}
	app.appIcon = appicons.Default
	app.SetMaterialMode(config.MaterialAuto)

	// 2c. Credits Honor Wall random shuffle on re-entry (no explicit shuffle button).
	app.settingsTab = settingsTabCredits
	tt.Frame()
	firstStyle := app.creditsWallStyle
	if firstStyle < 0 || firstStyle >= creditsWallCount {
		t.Fatalf("creditsWallStyle = %d out of range [0,%d)", firstStyle, creditsWallCount)
	}
	if tt.HasText("换一版") || tt.HasText("Shuffle") {
		t.Fatal("credits honor wall should not display an explicit shuffle button")
	}
	// Leaving Credits and re-entering should automatically pick a different random style.
	app.settingsTab = settingsTabGeneral
	tt.Frame()
	app.settingsTab = settingsTabCredits
	tt.Frame()
	if app.creditsWallStyle == firstStyle {
		t.Fatalf("creditsWallStyle stayed %d after re-entering credits tab", firstStyle)
	}

	// 3. Map heading (P4): title + stats + deep-teal scope switcher.
	app.navigate("map")
	tt.Frame()
	if !tt.HasText(locales.MapHeadingTitle()) {
		t.Fatal("expected map heading title")
	}
	if err := tt.Click(locales.ScopePast()); err != nil {
		t.Fatalf("click map scope past: %v", err)
	}
	tt.Frame()
	if app.mapScope != ScopePast {
		t.Fatalf("mapScope = %d, want %d", app.mapScope, ScopePast)
	}

	// 4. Artists heading (P5): title + counts + animated hide-ended switch.
	app.navigate("artists")
	tt.Frame()
	if !tt.HasText(locales.ArtistHideEnded()) {
		t.Fatal("expected hide-ended switch label in artists heading")
	}
	if err := tt.Click(locales.ArtistHideEnded()); err != nil {
		t.Fatalf("toggle hide-ended: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !app.hideEnded {
		t.Fatal("expected hideEnded=true after clicking switch")
	}

	// 5. Sources section intentionally has NO tab heading banner.
	app.navigate("sources")
	tt.Frame()
	if _, found := tt.Find(locales.NavSources()); !found {
		t.Fatal("sources should keep its topbar branding slot")
	}
	if tt.HasText(locales.MapHeadingTitle()) || tt.HasText(locales.CalendarHeadingSearchTitle()) {
		t.Fatal("sources should not display a tab heading banner")
	}
}

// Only the quills cross this region. Moving the stars, notes, eyes or
// props cannot hide a frozen mascot in either material.
func appearanceCrown(tt *ui.Tester) []byte {
	img := tt.Image()
	cx := img.Bounds().Dx() / 2
	var mask []byte
	for y := 2; y < 28; y++ {
		for x := cx - 31; x < cx+31; x++ {
			c := img.RGBAAt(x, y)
			if max(c.R, c.G, c.B) < 96 {
				mask = append(mask, 1)
			} else {
				mask = append(mask, 0)
			}
		}
	}
	return mask
}

func TestAppearanceMascotMotion(t *testing.T) {
	app := New(Options{})
	app.settingsTab = settingsTabAppearance
	for _, mode := range []string{config.MaterialGlass, config.MaterialPaper} {
		t.Run(mode, func(t *testing.T) {
			app.SetMaterialMode(mode)
			tt := ui.NewTester(app.settingsHeading, 440, 92)
			tt.SetPreferences(ui.Preferences{TextScale: 1})
			before := appearanceCrown(tt)
			// Let Painter.After supply the frames, without forcing a rebuild.
			tt.Advance(700 * time.Millisecond)
			mid := appearanceCrown(tt)
			tt.Advance(700 * time.Millisecond)
			if bytes.Equal(before, mid) && bytes.Equal(mid, appearanceCrown(tt)) {
				t.Fatal("appearance mascot did not move")
			}
			tt.SetPreferences(ui.Preferences{TextScale: 1, ReduceMotion: true})
			still := bytes.Clone(tt.Image().Pix)
			tt.Move(220, 38)
			tt.Advance(700 * time.Millisecond)
			if !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("appearance heading moved on hover with reduced motion")
			}
		})
	}
}

func TestAppearanceTicketInks(t *testing.T) {
	app := New(Options{MaterialPref: config.MaterialPaper})
	app.settingsTab = settingsTabAppearance
	tt := ui.NewTesterWith(app.settingsHeading, 840, 92, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true, TextScale: 1},
	})
	for i, key := range appicons.Keys {
		app.appIcon = key
		tt.Frame()
		img := tt.Image()
		for j, ink := range appearanceInks(i) {
			c := img.RGBAAt(img.Bounds().Dx()/2-2+11*j, 73)
			if c.R != ink.R || c.G != ink.G || c.B != ink.B {
				t.Fatalf("icon %s, ticket sample %d = %v, want %v", key, j, c, ink)
			}
		}
	}
}

func TestTabHeadingsMotion(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1280, 820)

	cases := []struct {
		name  string
		setup func()
	}{
		{"calendar-default", func() { app.navigate("calendar"); app.mode = int(ModeMonth); app.onlyChanged = false; app.query = "" }},
		{"calendar-filter", func() { app.navigate("calendar"); app.mode = int(ModeMonth); app.onlyChanged = true; app.query = "" }},
		{"calendar-search", func() {
			app.navigate("calendar")
			app.mode = int(ModeMonth)
			app.onlyChanged = false
			app.query = "Aimer"
		}},
		{"map", func() { app.navigate("map"); app.mapScope = MapAll }},
		{"artists", func() { app.navigate("artists") }},
		{"settings-general", func() { app.navigate("settings"); app.settingsTab = settingsTabGeneral }},
		{"settings-appearance-glass", func() {
			app.navigate("settings")
			app.settingsTab = settingsTabAppearance
			app.SetMaterialMode(config.MaterialGlass)
		}},
		{"settings-appearance-paper", func() {
			app.navigate("settings")
			app.settingsTab = settingsTabAppearance
			app.SetMaterialMode(config.MaterialPaper)
		}},
		{"settings-artists", func() {
			app.navigate("settings")
			app.settingsTab = settingsTabArtists
			app.SetMaterialMode(config.MaterialAuto)
		}},
		{"settings-data", func() { app.navigate("settings"); app.settingsTab = settingsTabData }},
		{"settings-shortcuts", func() { app.navigate("settings"); app.settingsTab = settingsTabShortcuts }},
		{"settings-credits", func() { app.navigate("settings"); app.settingsTab = settingsTabCredits }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			tt.SetPreferences(ui.Preferences{ReduceMotion: false, TextScale: 1})
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			before := bytes.Clone(tt.Image().Pix)
			tt.Advance(900 * time.Millisecond)
			tt.Frame()
			after := tt.Image().Pix
			if bytes.Equal(before, after) {
				t.Fatalf("%s heading did not animate after 900ms", tc.name)
			}

			// Verify ReduceMotion freezes heading animations cleanly.
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			still := bytes.Clone(tt.Image().Pix)
			tt.Advance(900 * time.Millisecond)
			tt.Frame()
			if !bytes.Equal(still, tt.Image().Pix) {
				t.Fatalf("%s heading animated despite ReduceMotion=true", tc.name)
			}
		})
	}
}

func TestTabHeadingsSnapshots(t *testing.T) {
	dir := os.Getenv("LIVE_HEADINGS_SNAP")
	if dir == "" {
		t.Skip("set LIVE_HEADINGS_SNAP to render heading PNG snapshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	encode := func(name string) {
		t.Helper()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	savePair := func(base string) {
		t.Helper()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		encode(base + ".png")

		tt.SetPreferences(ui.Preferences{ReduceMotion: false, TextScale: 1})
		tt.Frame()
		tt.Advance(1100 * time.Millisecond)
		tt.Frame()
		encode(base + "-motion.png")
	}

	app.navigate("calendar")
	app.mode = int(ModeMonth)
	app.inspector = false
	savePair("calendar-default")

	// Also save a day-switch linkage pair showing top 7-day strip <-> month grid highlight.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	app.cursor, app.selected, app.entryID = app.today(), app.today(), ""
	tt.Frame()
	encode("calendar-link-before.png")
	alt := app.today().AddDays(1)
	if err := tt.Click(dayTitle(alt)); err != nil {
		t.Fatalf("click week strip day for snapshot: %v", err)
	}
	tt.Frame()
	encode("calendar-link-after.png")
	app.cursor, app.selected, app.entryID = app.today(), app.today(), ""

	app.onlyChanged = true
	savePair("calendar-filter")
	app.onlyChanged = false

	app.query = "Aimer"
	savePair("calendar-search")
	app.query = ""

	app.navigate("map")
	app.mapScope = MapAll
	savePair("map")

	app.navigate("artists")
	savePair("artists")

	app.navigate("settings")
	for _, st := range []struct {
		tab  int
		name string
	}{
		{settingsTabGeneral, "settings-general"},
		{settingsTabAppearance, "settings-appearance"},
		{settingsTabArtists, "settings-artists"},
		{settingsTabData, "settings-data"},
		{settingsTabShortcuts, "settings-shortcuts"},
		{settingsTabCredits, "settings-credits"},
	} {
		app.settingsTab = st.tab
		savePair(st.name)
	}
	// Appearance linkage snapshot: Chorus icon + Warm Paper mode.
	app.settingsTab = settingsTabAppearance
	app.appIcon = appicons.Chorus
	app.SetMaterialMode(config.MaterialPaper)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	encode("settings-appearance-chorus-paper.png")
	app.appIcon = appicons.Default
	app.SetMaterialMode(config.MaterialAuto)
	// Capture all 4 Credits Honor Wall styles (A, C, D, E) plus D in Warm Paper mode.
	app.settingsTab = settingsTabCredits
	app.SetMaterialMode(config.MaterialGlass)
	for _, cw := range []struct {
		style int
		name  string
	}{
		{creditsWallVinyl, "settings-credits-a.png"},
		{creditsWallSticker, "settings-credits-c.png"},
		{creditsWallGlass, "settings-credits-d.png"},
		{creditsWallPoster, "settings-credits-e.png"},
	} {
		app.creditsWallOn = true
		app.creditsWallSeen = true
		app.creditsWallStyle = cw.style
		tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		encode(cw.name)
	}
	app.creditsWallOn = true
	app.creditsWallSeen = true
	app.creditsWallStyle = creditsWallGlass
	app.SetMaterialMode(config.MaterialPaper)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	encode("settings-credits-d-paper.png")
	app.SetMaterialMode(config.MaterialAuto)

	// Capture Settings General with collapsed sidebar to verify floating nav positioning.
	app.settingsTab = settingsTabGeneral
	app.sideHide = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	encode("settings-general-collapsed.png")
	// Capture collapsed Calendar topbar at 1280×820 (zh-Hans) and 1100×720 (ja).
	app.navigate("calendar")
	app.mode = int(ModeMonth)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	encode("calendar-collapsed.png")
	app.sideHide = false

	// Narrow 1100×720 Japanese collapsed topbar overflow check.
	i18n.SetLocaleFunc(func() string { return "ja" })
	jaApp := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
		Locale:  "ja",
	})
	jaApp.sideHide = true
	jaTT := ui.NewTester(jaApp.View, 1100, 720)
	jaTT.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	jaTT.Frame()
	jaTT.Advance(250 * time.Millisecond)
	jaTT.Frame()
	if f, err := os.Create(filepath.Join(dir, "calendar-collapsed-ja-1100.png")); err == nil {
		_ = png.Encode(f, jaTT.Image())
		_ = f.Close()
	}
	i18n.SetLocaleFunc(nil)
}

func TestTabHeadingsMascotSizeConsistency(t *testing.T) {
	specs := headingMascotSpecs()
	if len(specs) != 10 {
		t.Fatalf("expected 10 distinct heading mascot layers, got %d", len(specs))
	}
	minW, maxW := float32(1e9), float32(0)
	for _, sp := range specs {
		data, err := headingAssetFiles.ReadFile("headings/" + sp.asset)
		if err != nil {
			t.Fatalf("missing heading asset %s: %v", sp.asset, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode %s: %v", sp.asset, err)
		}
		b := img.Bounds()
		for _, pt := range [][2]int{{b.Min.X, b.Min.Y}, {b.Max.X - 1, b.Min.Y}} {
			_, _, _, a := img.At(pt[0], pt[1]).RGBA()
			if a != 0 {
				t.Fatalf("%s corner (%d,%d) alpha = %d, want 0 (opaque background bleed)", sp.asset, pt[0], pt[1], a>>8)
			}
		}
		if math.Abs(float64(sp.quills-headingMascotQuillsW)) > float64(headingMascotQuillsW)*0.02 {
			t.Fatalf("%s quills width %.2f exceeds 2%% tolerance from canonical %.2f", sp.asset, sp.quills, headingMascotQuillsW)
		}
		minW = min(minW, sp.quills)
		maxW = max(maxW, sp.quills)
	}
	if maxW-minW > float32(headingMascotQuillsW)*0.02 {
		t.Fatalf("heading mascot spread %.2f..%.2f exceeds 2%%", minW, maxW)
	}

	// Smoke-check narrow 1100px window renders all headings cleanly (map never shrinks mascot).
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1100, 720)
	for _, sec := range []Section{SectionCalendar, SectionMap, SectionArtists, SectionSettings} {
		app.section = sec
		tt.Frame()
	}
	app.section = SectionSettings
	for tab := 0; tab < settingsTabCount; tab++ {
		app.settingsTab = tab
		tt.Frame()
	}
}

func TestCreditsHonorWallShuffle(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	settle := func() {
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	app.navigate("settings")
	app.settingsTab = settingsTabCredits
	settle()

	first := app.creditsWallStyle
	if first < 0 || first >= creditsWallCount {
		t.Fatalf("creditsWallStyle = %d out of range [0,%d)", first, creditsWallCount)
	}
	// Explicit shuffle button must not be rendered.
	if tt.HasText("换一版") || tt.HasText("Shuffle") {
		t.Fatal("credits page should not show an explicit shuffle button")
	}
	before := bytes.Clone(tt.Image().Pix)

	// Leaving Credits to another tab and re-entering should automatically pick a different style.
	app.settingsTab = settingsTabGeneral
	settle()
	app.settingsTab = settingsTabCredits
	settle()
	second := app.creditsWallStyle
	if second == first {
		t.Fatalf("creditsWallStyle stayed %d after re-entering credits tab", first)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("credits honor wall did not visually update after re-entering credits tab")
	}

	// Leaving Settings to another section and returning should also auto-shuffle.
	app.navigate("calendar")
	settle()
	app.navigate("settings")
	app.settingsTab = settingsTabCredits
	settle()
	if app.creditsWallStyle == second {
		t.Fatalf("creditsWallStyle stayed %d after returning from calendar to credits", second)
	}

	// Verify all 4 styles render distinctly in Glass mode and Paper mode renders cleanly.
	if marks := loadCreditMarks(); marks.fanPages == nil || marks.xLogo == nil || marks.zutomayo == nil {
		t.Fatal("missing Fan Pages, X or ZUTOMAYO icon")
	}
	seen := map[string]int{}
	for _, st := range []int{creditsWallVinyl, creditsWallSticker, creditsWallGlass, creditsWallPoster} {
		app.creditsWallOn = true
		app.creditsWallSeen = true
		app.creditsWallStyle = st
		app.SetMaterialMode(config.MaterialGlass)
		settle()
		pix := string(tt.Image().Pix)
		if prev, dup := seen[pix]; dup {
			t.Fatalf("credits wall style %d rendered identically to style %d", st, prev)
		}
		seen[pix] = st

		app.SetMaterialMode(config.MaterialPaper)
		settle()
		if bytes.Equal([]byte(pix), tt.Image().Pix) {
			t.Fatalf("credits wall style %d did not change between Glass and Paper mode", st)
		}
		author, hasAuthor := tt.Find(creditsAuthorName)
		fan, hasFan := tt.Find("Fan Pages")
		mascot, hasMascot := tt.Find("ZUTOMAYO")
		if !hasFan || !hasMascot || fan.X != mascot.X || fan.Y+fan.H > mascot.Y || !tt.HasText(locales.SettingsCreditMascot()) {
			t.Fatalf("credits style %d: invalid special thanks layout: Fan Pages %v, ZUTOMAYO %v", st, fan, mascot)
		}
		if !hasAuthor || math.Abs(float64(author.Y-fan.Y)) > 44 {
			t.Fatalf("credits style %d: special thanks %v separated from author %v", st, fan, author)
		}
		for _, link := range []struct{ label, url string }{
			{creditsAuthorName, creditsAuthorURL},
			{"Fan Pages", "https://jpopfans.vercel.app/#harha"},
			{"@lurulu159", "https://x.com/lurulu159"},
			{"ZUTOMAYO", "https://zutomayo.net/"},
		} {
			before := len(tt.OpenedURLs())
			if err := tt.Click(link.label); err != nil {
				t.Fatalf("credits style %d, click %q: %v", st, link.label, err)
			}
			if got := tt.OpenedURLs()[before:]; len(got) != 1 || got[0] != link.url {
				t.Fatalf("credits style %d, %q opened %v, want %s", st, link.label, got, link.url)
			}
		}
	}
}
