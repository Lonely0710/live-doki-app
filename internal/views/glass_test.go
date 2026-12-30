package views

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/nativeglass"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func TestFloatingInspectorPreservesSheetWidth(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{Config: config.Default(), Catalog: demoCatalog(t, now), Now: func() time.Time { return now }})
	if app.sideHide {
		t.Fatal("Sidebar should start fully expanded")
	}
	if app.inspector {
		t.Fatal("Inspector should start closed until selected")
	}
	var closedW, openW float32
	tt := ui.NewTester(func(c *ui.Context) {
		app.View(c)
		if app.inspector {
			openW = app.sheetWidth(c)
		} else {
			closedW = app.sheetWidth(c)
		}
	}, 1280, 820)
	tt.Frame()
	app.inspector = true
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if openW != closedW {
		t.Fatalf("floating inspector should preserve sheet width: open=%.1f, closed=%.1f", openW, closedW)
	}
}

func TestToolbarAIndependentAndGlassSurfaces(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	var last []nativeglass.Surface
	app := New(Options{
		Config:      config.Default(),
		Catalog:     demoCatalog(t, now),
		Now:         func() time.Time { return now },
		NativeGlass: true,
		SyncGlass:   func(s []nativeglass.Surface) { last = append([]nativeglass.Surface(nil), s...) },
	})
	find := func(key string) (nativeglass.Surface, bool) {
		for _, s := range last {
			if s.Key == key {
				return s, true
			}
		}
		return nativeglass.Surface{}, false
	}
	visible := func(key string) bool {
		s, ok := find(key)
		return ok && s.Visible
	}
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	tt.Frame()
	for _, key := range []string{"sidebar", "toolbar-search", "toolbar-actions"} {
		s, ok := find(key)
		if !ok || !s.Visible {
			t.Errorf("calendar should show native glass surface %q", key)
		}
		if s.Tint.A != 0 {
			t.Errorf("native glass surface %q should stay untinted (tintColor=nil) to avoid AppKit chroma-boosted opaque tinting", key)
		}
	}
	if visible("toolbar-nav") || visible("toolbar-deadlines") || visible("settings-nav") {
		t.Error("expanded calendar should hide collapsed topbar nav/deadlines and settings-nav")
	}
	// Collapsing swaps left sidebar glass for collapsed T2 topbar capsules.
	app.sideHide = true
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if visible("sidebar") {
		t.Error("collapsed state should hide left sidebar glass surface")
	}
	for _, key := range []string{"toolbar-nav", "toolbar-deadlines", "toolbar-search", "toolbar-actions"} {
		s, ok := find(key)
		if !ok || !s.Visible || s.Tint.A != 0 {
			t.Errorf("collapsed calendar should show untinted glass surface %q, got %+v (ok=%v)", key, s, ok)
		}
	}
	app.sideHide = false
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if !visible("sidebar") || visible("toolbar-nav") || visible("toolbar-deadlines") {
		t.Errorf("re-expanding should restore sidebar and hide collapsed topbar pills: %+v", last)
	}
	app.navigate("map")
	tt.Frame()
	tt.Frame()
	if visible("toolbar-date") || visible("toolbar-views") {
		t.Error("map should hide toolbar-date and toolbar-views")
	}
	if !visible("sidebar") || !visible("toolbar-search") || !visible("toolbar-actions") {
		t.Errorf("map glass surfaces unexpected: %+v", last)
	}
	app.navigate("sources")
	tt.Frame()
	tt.Frame()
	if !visible("sidebar") || visible("toolbar-date") || visible("toolbar-views") || visible("toolbar-search") || !visible("toolbar-actions") || visible("settings-nav") {
		t.Errorf("sources glass surfaces unexpected (07-A unified topbar expects toolbar-actions): %+v", last)
	}
	app.navigate("settings")
	tt.Frame()
	tt.Frame()
	if !visible("sidebar") || !visible("toolbar-actions") {
		t.Errorf("settings glass surfaces unexpected: %+v", last)
	}
	if visible("settings-nav") {
		t.Errorf("settings-nav should render via in-sheet shader glass, not behind-window native glass: %+v", last)
	}
	app.navigate("artists")
	tt.Frame()
	tt.Frame()
	if visible("settings-nav") {
		t.Error("leaving settings should hide its navigation rail")
	}
	if s, ok := find("artists-sheet"); !ok || !s.Visible || s.Tint.A != 0 {
		t.Errorf("artists should show untinted artists-sheet glass surface, got %+v (ok=%v)", s, ok)
	}

	// ⌘F focuses the search box and Esc clears the query.
	app.navigate("calendar")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("Cmd+F should focus search input")
	}
	tt.Type("demo")
	tt.Frame()
	if app.query != "demo" {
		t.Fatalf("typed query = %q, want %q", app.query, "demo")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.query != "" {
		t.Fatalf("Escape should clear query, got %q", app.query)
	}
}

func TestInspectorAOpenAndClose(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{Config: config.Default(), Catalog: demoCatalog(t, now), Now: func() time.Time { return now }})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if len(app.snap.Entries) == 0 {
		t.Fatal("expected demo entries")
	}
	entry := app.snap.Entries[0]
	app.showEntry(entry.ID)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !app.inspectorShown() || app.entryID != entry.ID {
		t.Fatalf("showEntry did not open inspector: shown=%v entry=%q", app.inspectorShown(), app.entryID)
	}
	if _, found := tt.Find(locales.InspectorTitle()); found {
		t.Fatalf("inspector should not render redundant heading %q", locales.InspectorTitle())
	}
	// First Escape steps back from entry to day view.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.entryID != "" || !app.inspectorShown() {
		t.Fatalf("first Escape should return to day view: entry=%q shown=%v", app.entryID, app.inspectorShown())
	}
	// Second Escape closes the inspector.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.inspectorShown() {
		t.Fatal("second Escape should close inspector")
	}
	// Header close button also closes it.
	app.inspector = true
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.CommonClose()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.inspector {
		t.Fatal("close button should close inspector")
	}
}

func TestMapBHorizontalControls(t *testing.T) {
	app := mapApp(t)
	app.mapScope = MapAll
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(locales.NavMap()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("1×") {
		t.Fatal("expected initial 1× zoom readout in bottom-center horizontal pill")
	}
	if err := tt.Click(locales.MapZoomIn()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.mapCam.zoom <= mapMinZoom || !tt.HasText("1.5×") {
		t.Fatalf("zoom after zoom-in = %.2f (expected 1.5×)", app.mapCam.zoom)
	}
	if err := tt.Click(locales.MapReset()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.mapCam.zoom != mapMinZoom || !tt.HasText("1×") {
		t.Fatalf("zoom after reset = %.2f (expected 1×)", app.mapCam.zoom)
	}
}

func TestReduceTransparencyFallback(t *testing.T) {
	var last []nativeglass.Surface
	app := New(Options{
		Config:      config.Default(),
		NativeGlass: true,
		SyncGlass:   func(s []nativeglass.Surface) { last = append([]nativeglass.Surface(nil), s...) },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if !app.usesNativeGlass() {
		t.Fatal("expected native glass active initially")
	}
	app.SetReduceTransparency(true)
	tt.Frame()
	if app.usesNativeGlass() {
		t.Fatal("ReduceTransparency should disable native glass")
	}
	for _, s := range last {
		if s.Visible {
			t.Errorf("surface %q remained visible under ReduceTransparency", s.Key)
		}
	}
	app.SetReduceTransparency(false)
	tt.Frame()
	if !app.usesNativeGlass() {
		t.Fatal("disabling ReduceTransparency should restore native glass")
	}
}

func TestSidebarBCollapseExpand(t *testing.T) {
	if len(navItems) != 4 {
		t.Fatalf("navItems len = %d, want 4 (list tab removed)", len(navItems))
	}
	for _, it := range navItems {
		if it.id == "list" {
			t.Fatal("sidebar navItems must not contain list tab")
		}
	}
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{Config: config.Default(), Catalog: demoCatalog(t, now), Now: func() time.Time { return now }})
	var expSheetW, colSheetW float32
	tt := ui.NewTester(func(c *ui.Context) {
		app.View(c)
		if app.sideHide {
			colSheetW = app.sheetWidth(c)
		} else {
			expSheetW = app.sheetWidth(c)
		}
	}, theme.MinWidth, theme.MinHeight)
	tt.Frame()
	if app.sideHide {
		t.Fatal("expected fully expanded sidebar by default")
	}
	if !tt.HasText(locales.NavRecentDeadlines()) {
		t.Error("expanded sidebar should show recent deadlines heading")
	}
	tt.Key(sidebarModifiers, ui.KeyS)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if !app.sideHide {
		t.Fatal("sidebar shortcut should collapse to top bar")
	}
	if colSheetW <= expSheetW {
		t.Fatalf("collapsed sheet width (%.1f) should exceed expanded width (%.1f)", colSheetW, expSheetW)
	}
	// Clicking the topbar deadlines capsule opens the Liquid Glass popover.
	if err := tt.Click(locales.NavRecentDeadlines()); err != nil {
		t.Fatalf("click collapsed deadlines pill: %v", err)
	}
	tt.Frame()
	if !app.deadlinesOpen || !tt.HasText(locales.DeadlinesWindow30d()) {
		t.Fatalf("deadlines popover did not open: open=%v", app.deadlinesOpen)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.deadlinesOpen {
		t.Fatal("Escape should close deadlines popover")
	}
	// Clicking the AppIcon expand trigger restores the sidebar.
	if err := tt.Click(locales.SidebarShow(sidebarShortcut)); err != nil {
		t.Fatalf("click AppIcon expand trigger: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if app.sideHide {
		t.Fatal("AppIcon expand trigger should expand sidebar")
	}
}

func TestFilterBDrawerAndMutualExclusion(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	app.inspector = true
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	countFilter := func() int {
		n := 0
		for _, text := range tt.Texts() {
			if text == locales.ToolbarFilter() {
				n++
			}
		}
		return n
	}
	filterLabelsBefore := countFilter()
	if err := tt.Click(locales.ToolbarFilter()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.filterOpen || app.inspector {
		t.Fatalf("opening filter drawer should close inspector: filter=%v inspector=%v", app.filterOpen, app.inspector)
	}
	if got := countFilter(); got > filterLabelsBefore {
		t.Fatalf("filter drawer should not render redundant heading %q (count before=%d after=%d)", locales.ToolbarFilter(), filterLabelsBefore, got)
	}
	if err := tt.Click(locales.FilterDone()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.filterOpen {
		t.Fatal("clicking Done should close filter drawer")
	}
	if err := tt.Click(locales.ToolbarFilter()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.filterOpen {
		t.Fatal("Escape should close filter drawer")
	}
	app.filterOpen = true
	tt.Frame()
	if err := tt.Click(locales.ToolbarInspectorShow(inspectorShortcut)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.inspector || app.filterOpen {
		t.Fatalf("opening inspector should close filter drawer: inspector=%v filter=%v", app.inspector, app.filterOpen)
	}
}

func TestSettingsTwoPaneNavigation(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(locales.NavSettings()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tabs := []struct {
		label string
		want  int
	}{
		{locales.SettingsGroupAppearance(), settingsTabAppearance},
		{locales.SettingsTabArtists(), settingsTabArtists},
		{locales.SettingsGroupData(), settingsTabData},
		{locales.SettingsGroupShortcuts(), settingsTabShortcuts},
		{locales.SettingsGroupCredits(), settingsTabCredits},
		{locales.SettingsGroupGeneral(), settingsTabGeneral},
	}
	for _, tc := range tabs {
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click tab %q: %v", tc.label, err)
		}
		tt.Frame()
		if app.settingsTab != tc.want {
			t.Fatalf("after clicking %q settingsTab=%d, want %d", tc.label, app.settingsTab, tc.want)
		}
	}
	if err := tt.Click(locales.SettingsGroupData()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(locales.SettingsPrinciples()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.principlesOpen {
		t.Fatal("data principles should expand")
	}
	// Verify narrow layout renders without panic.
	app.sideHide = false
	ttNarrow := ui.NewTester(app.View, 820, 680)
	ttNarrow.Frame()
}

func TestTrafficLightClearanceAndRailDrop(t *testing.T) {
	// Collapsed macOS: sidebar is 0pt, right column starts at PaneInset (8pt),
	// green traffic light ends at 74pt.
	pad := toolbarLeftPad(74, theme.PaneInset)
	if got := float32(theme.PaneInset) + pad; got < 90 {
		t.Fatalf("collapsed toolbar start = %.1f, want >= 90", got)
	}
	if drop := sidebarTopDrop(); drop != float32(theme.CapsuleH+theme.PaneGap) {
		t.Fatalf("expanded sidebar top drop = %.1f, want %.1f", drop, float32(theme.CapsuleH+theme.PaneGap))
	}
	// Expanded macOS: column starts well past traffic lights, no extra pad.
	if got := toolbarLeftPad(74, 208); got != 4 {
		t.Fatalf("expanded toolbar pad = %.1f, want 4", got)
	}
	// Windows / fullscreen: no traffic lights.
	if got := toolbarLeftPad(0, theme.PaneInset); got != 4 {
		t.Fatalf("no-traffic-light toolbar pad = %.1f, want 4", got)
	}
}

func TestMaterialModePreferenceToggle(t *testing.T) {
	var saved []string
	var last []nativeglass.Surface
	app := New(Options{
		Config:      config.Default(),
		NativeGlass: true,
		SetMaterial: func(mode string) { saved = append(saved, mode) },
		SyncGlass:   func(s []nativeglass.Surface) { last = append([]nativeglass.Surface(nil), s...) },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if !app.usesNativeGlass() || app.wantsPaper() {
		t.Fatal("expected Liquid Glass active by default")
	}
	app.SetMaterialMode(config.MaterialPaper)
	tt.Frame()
	if app.usesNativeGlass() || !app.wantsPaper() {
		t.Fatal("warm paper mode should disable native glass")
	}
	for _, s := range last {
		if s.Visible {
			t.Errorf("surface %q remained visible in warm paper mode", s.Key)
		}
	}
	// Switching back while ReduceTransparency is active must keep paper surfaces.
	app.SetReduceTransparency(true)
	app.SetMaterialMode(config.MaterialGlass)
	tt.Frame()
	if app.usesNativeGlass() || !app.wantsPaper() {
		t.Fatal("ReduceTransparency must take precedence over glass preference")
	}
	app.SetReduceTransparency(false)
	tt.Frame()
	if !app.usesNativeGlass() || app.wantsPaper() {
		t.Fatal("expected glass restored when ReduceTransparency clears")
	}
	if len(saved) != 2 || saved[0] != config.MaterialPaper || saved[1] != config.MaterialGlass {
		t.Fatalf("unexpected saved material sequence: %v", saved)
	}
}

func TestInPlaceCopyFeedbackAndFlatInspector(t *testing.T) {
	if theme.InspectorWidth != 320 {
		t.Fatalf("InspectorWidth = %d, want 320", theme.InspectorWidth)
	}
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{Config: config.Default(), Catalog: demoCatalog(t, now), Now: func() time.Time { return now }})
	if app.showSources || app.showChanges {
		t.Fatalf("provenance disclosures should start collapsed: sources=%v changes=%v", app.showSources, app.showChanges)
	}
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if len(app.snap.Entries) == 0 {
		t.Fatal("expected demo entries")
	}
	entry := app.snap.Entries[0]
	for _, e := range app.snap.Entries {
		if e.EventID != "" {
			entry = e
			break
		}
	}
	app.showEntry(entry.ID)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	// Normal Announced events must hide the redundant green status badge.
	if ev, ok := app.snap.Event(entry.EventID); ok && ev.Status == domain.StatusAnnounced {
		if _, found := tt.Find(domain.StatusAnnounced.Label(lang())); found {
			t.Fatal("normal Announced status pill should be hidden in Live inspector")
		}
	}
	// Expand collapsed Source Announcements card first (03-B default collapsed).
	annLabel := ""
	for _, txt := range tt.Texts() {
		if strings.HasPrefix(txt, "来源公告") {
			annLabel = txt
			break
		}
	}
	if annLabel == "" {
		t.Fatal("expected Source Announcements disclosure pill")
	}
	if err := tt.Click(annLabel); err != nil {
		t.Fatalf("expand source announcements: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	// Source announcements must not render the removed Copy Link button.
	if _, found := tt.Find(locales.InspectorCopySource()); found {
		t.Fatal("removed Copy Link button should not appear on source announcements")
	}
	// Parsed raw text expands inline with an icon-only Copy button (in-place feedback).
	if err := tt.Click(locales.InspectorParseText()); err != nil {
		t.Fatalf("expand parse text: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.InspectorCopyRaw()); err != nil {
		t.Fatalf("click copy raw: %v", err)
	}
	tt.Frame()
	if _, found := tt.Find(locales.InspectorCopiedShort()); !found {
		t.Fatal("expected in-place copied label immediately after clicking Copy icon")
	}
	tt.Advance(1800 * time.Millisecond)
	tt.Frame()
	if _, found := tt.Find(locales.InspectorCopiedShort()); found {
		t.Fatal("expected in-place copied feedback to reset after duration")
	}
}

func TestSyncSummarySemanticColors(t *testing.T) {
	cfg := config.Default()
	cfg.Sources = append(cfg.Sources, domain.SourceConfig{ID: "demo", Kind: domain.SourceDemo, Enabled: false})
	app := New(Options{Config: cfg})
	icon, _, col, _ := app.syncSummary()
	if icon != icons.Sync || col != theme.InkCharcoal {
		t.Fatalf("never synced = (%v, %v), want (Sync, InkCharcoal)", icon, col)
	}
	for _, st := range app.opt.Scheduler.Statuses() {
		app.opt.Scheduler.SetEnabled(st.Config.ID, false)
	}
	icon, _, col, _ = app.syncSummary()
	if icon != icons.FooterSuspended || col != theme.TextSecondary {
		t.Fatalf("no sources = (%v, %v), want (FooterSuspended, TextSecondary)", icon, col)
	}
	tIcon, _, tCol, _ := app.toolSyncSummary()
	if tIcon != icons.Suspended || tCol != theme.TextSecondary {
		t.Fatalf("toolbar no sources = (%v, %v), want (Suspended, TextSecondary)", tIcon, tCol)
	}
	app.opt.Scheduler.SetEnabled("demo", true)
	app.opt.Scheduler.RunOnce(t.Context(), "demo")
	icon, _, col, _ = app.syncSummary()
	if icon != icons.Synced {
		t.Fatalf("synced icon = %v, want Synced", icon)
	}
	wantGreen := theme.StatusSuccess.Mix(theme.InkCharcoal, 0.14)
	if col != wantGreen {
		t.Fatalf("synced color = %v, want %v", col, wantGreen)
	}
	tIcon, _, tCol, _ = app.toolSyncSummary()
	if tIcon != icons.ToolSynced || tCol != wantGreen {
		t.Fatalf("toolbar synced = (%v, %v), want (ToolSynced, %v)", tIcon, tCol, wantGreen)
	}
}

func TestScrollOnMoveHidesOnHoverAndShowsOnScroll(t *testing.T) {
	var track ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Spotlight())
		scrollOnMove(c, ui.Scroll(c.Key("test-scroll")).Size(120, 120), &track).Children(func() {
			ui.Box(c).FillWidth().Height(600).Background(theme.CloudWhite).Shrink(0)
		})
	}, 120, 120)
	tt.Frame()
	strip := func() []byte {
		img := tt.Image()
		var out []byte
		for y := 0; y < 120; y++ {
			rowStart := img.PixOffset(110, y)
			rowEnd := img.PixOffset(119, y) + 4
			out = append(out, img.Pix[rowStart:rowEnd]...)
		}
		return out
	}
	rest := strip()
	// Hovering without scrolling must NOT show the scrollbar.
	tt.Move(60, 60)
	tt.Frame()
	if !slices.Equal(strip(), rest) {
		t.Fatal("scrollbar appeared on hover without scrolling")
	}
	// Actual scroll must move track and reveal the scrollbar.
	tt.Scroll(60, 60, 0, 80)
	tt.Frame()
	if track.Y <= 0 {
		t.Fatalf("expected scroll offset > 0, got %v", track.Y)
	}
	if slices.Equal(strip(), rest) {
		t.Fatal("scrollbar did not appear while actively scrolling")
	}
	// After idle timeout, the scrollbar must hide again.
	tt.Advance(scrollRevealDuration + 100*time.Millisecond)
	tt.Frame()
	if !slices.Equal(strip(), rest) {
		t.Fatal("scrollbar remained visible after scroll idle timeout")
	}
}

func TestSyncNativeGlassDetectsSamePageWidthChange(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	invalidations := 0
	var last []nativeglass.Surface
	app := New(Options{
		Config:      config.Default(),
		Catalog:     demoCatalog(t, now),
		Now:         func() time.Time { return now },
		NativeGlass: true,
		SyncGlass:   func(s []nativeglass.Surface) { last = append([]nativeglass.Surface(nil), s...) },
		Invalidate:  func() { invalidations++ },
	})
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	tt.Frame()
	_ = last
	before := invalidations
	changed := []nativeglass.Surface{
		{Key: "sidebar", Rect: ui.Rect{X: 8, Y: 52, W: 192, H: 760}, Radius: 16, Visible: true},
		{Key: "toolbar-actions", Rect: ui.Rect{X: 1120, Y: 8, W: 148, H: 36}, Radius: 18, Visible: true},
	}
	if !glassSurfacesChanged(app.lastGlassSurfaces, changed) {
		t.Fatal("glassSurfacesChanged should detect same-page pill width change")
	}
	// Trigger a same-page geometry change via query clear button appearing/disappearing.
	app.sideHide = true
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if invalidations <= before {
		t.Fatalf("expected syncNativeGlass to request settle invalidations after layout change: before=%d after=%d", before, invalidations)
	}
}

func TestMapSmoothZoomAndReset(t *testing.T) {
	app := mapApp(t)
	app.mapScope = MapAll
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if err := tt.Click(locales.NavMap()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	m := &app.mapCam
	m.zoomAtSmooth(2.0, m.box.W/2, m.box.H/2)
	if m.zoom != 2.0 {
		t.Fatalf("logical zoom = %v, want 2.0 immediately", m.zoom)
	}
	tt.Frame()
	if m.visZoom >= 2.0 {
		t.Fatalf("expected visual zoom to spring smoothly toward 2.0, got %v immediately", m.visZoom)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if m.visZoom < 1.98 {
		t.Fatalf("expected visual zoom settled near 2.0 after 400ms, got %v", m.visZoom)
	}
	m.resetSmooth()
	if m.zoom != mapMinZoom {
		t.Fatalf("logical zoom after resetSmooth = %v, want %v", m.zoom, mapMinZoom)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if m.visZoom > 1.02 {
		t.Fatalf("expected visual zoom settled near 1.0 after resetSmooth, got %v", m.visZoom)
	}
}

func TestToastAndCrossPlatformGlassMode(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:      config.Default(),
		Catalog:     demoCatalog(t, now),
		Now:         func() time.Time { return now },
		NativeGlass: false,
	})
	emit := false
	tt := ui.NewTester(func(c *ui.Context) {
		if emit {
			c.Toast(locales.InspectorCopiedShort())
			emit = false
		}
		app.View(c)
	}, 1280, 820)
	tt.Frame()
	if app.usesNativeGlass() || !app.usesGlassVisual() {
		t.Fatal("expected cross-platform shader glass visual mode active")
	}
	emit = true
	tt.Frame()
	if !tt.HasText(locales.InspectorCopiedShort()) {
		t.Fatal("expected custom Liquid Glass toast viewport to display toast")
	}
	// Visit all sections and dialogs in shader glass mode, then warm paper mode.
	for _, pref := range []string{config.MaterialGlass, config.MaterialPaper} {
		app.SetMaterialMode(pref)
		for _, id := range []string{"calendar", "map", "artists", "sources", "settings"} {
			app.navigate(id)
			tt.Frame()
		}
		app.navigate("map")
		app.inspector = true
		tt.Frame()
		app.filterOpen = true
		app.inspector = false
		tt.Frame()
		app.filterOpen = false
	}
}
