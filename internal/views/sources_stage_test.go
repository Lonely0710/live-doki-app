package views

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/cache"
	"livedoki/internal/catalog"
	"livedoki/internal/crawler"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func TestStageDataInvalidation(t *testing.T) {
	now := time.Date(2026, 12, 8, 23, 59, 0, 0, domain.Tokyo)
	var post func()
	app := New(Options{
		Config: config.Config{
			Sources: []domain.SourceConfig{{ID: "s1", Artist: "Aimer", Enabled: true}},
			Artists: []domain.Artist{{Name: "Aimer"}},
		},
		Now:  func() time.Time { return now },
		Post: func(f func()) { post = f },
	})
	first := app.stageData()
	if len(first.artists) != 1 || first.artists[0].hasPhoto {
		t.Fatal("expected one configured artist without a photo")
	}
	app.srcRoute = srcRouteArtist
	app.sourcesSheetBG()
	app.stepCarousel(1)
	if app.stageData() != first {
		t.Fatal("sheet and carousel should reuse the same directory")
	}

	// Adding a disabled source keeps every displayed summary count unchanged.
	app.opt.Scheduler.Add(domain.SourceConfig{ID: "extra"})
	added := app.stageData()
	if len(added.others) != 1 || len(added.statuses) != 2 || len(first.statuses) != 1 {
		t.Fatal("source changes must replace the directory without mutating older data")
	}
	app.opt.Scheduler.SetEnabled("s1", false)
	if app.stageData().artists[0].off != 1 {
		t.Fatal("switching off a source did not update artist status")
	}
	app.opt.Scheduler.SetEnabled("s1", true)
	before := app.stageData()
	app.opt.Catalog.Ingest([]domain.PublicAnnouncement{{
		SourceID: "s1", URL: "https://example.com/tour", Title: "Aimer TOUR",
		RawText: "2026年12月8日(火) 東京都 東京ドーム", Schedule: true,
		ArtistHints: []string{"Aimer"}, PublishedAt: now, FetchedAt: now,
	}})
	app.snap = app.opt.Catalog.Rebuild()
	if app.stageData().artists[0].upcoming != 1 || before.artists[0].upcoming != 0 {
		t.Fatal("new catalog snapshot did not refresh upcoming shows")
	}
	now = now.Add(time.Minute)
	after := app.stageData()
	if after.artists[0].upcoming != 0 {
		t.Fatal("Tokyo midnight did not roll over the upcoming shows")
	}
	app.lang = "ja"
	localized := app.stageData()
	if localized == after {
		t.Fatal("locale change did not refresh the directory")
	}

	id := localized.artists[0].artistID
	app.opt.Avatars.Restore(map[string]avatar.Avatar{
		id: {ArtistID: id, Image: image.NewNRGBA(image.Rect(0, 0, 20, 20)), ColorVersion: avatar.CurrentColorVersion},
	})
	post = nil
	app.opt.Avatars.OnChange(id)
	if post == nil || app.stageData() != localized {
		t.Fatal("avatar cache invalidation must run in the posted UI callback")
	}
	post()
	if !app.stageData().artists[0].hasPhoto || len(app.bitmaps) != 0 {
		t.Fatal("the directory should notice a new photo without creating a bitmap")
	}
}

func BenchmarkStageData(b *testing.B) {
	app := New(Options{Config: config.Default()})
	b.Run("rebuild", func(b *testing.B) {
		for b.Loop() {
			app.collectStageArtists(app.opt.Scheduler.Statuses())
		}
	})
	b.Run("cached", func(b *testing.B) {
		app.stageData()
		for b.Loop() {
			app.stageData()
		}
	})
}

func TestStageAccentContrast(t *testing.T) {
	samples := []ui.Color{
		ui.Hex("#000000"),
		ui.Hex("#1A1A22"),
		ui.Hex("#2E2A28"),
		ui.Hex("#3B3B8F"),
		ui.Hex("#BB4025"),
		ui.Hex("#E85A3A"),
		ui.Hex("#FFD9A8"),
		ui.Hex("#22B05E"),
		ui.Hex("#888888"),
	}
	for _, raw := range samples {
		got := theme.StageAccent(raw)
		if cr := theme.Contrast(got, theme.StageBg); cr < 4.5 {
			t.Errorf("StageAccent(%v) = %v has contrast %.2f against StageBg, want >= 4.5", raw, got, cr)
		}
	}
}

func TestSourcesStageHeroAndTabs(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1440, 900)
	tt.Frame()
	if err := tt.Click(locales.NavSources()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.srcRoute != srcRouteIndex {
		t.Fatalf("expected default sources route to be Level 1 namecard directory, got %d", app.srcRoute)
	}
	if app.srcHubTab != srcHubArtists {
		t.Fatalf("expected default hub tab to be artists directory, got %d", app.srcHubTab)
	}
	if app.srcViewMode != srcViewCarousel {
		t.Fatalf("expected default view mode to be 3D carousel, got %d", app.srcViewMode)
	}
	// Ensure the crossed-out eyebrow never appears anywhere.
	for _, line := range tt.Texts() {
		if strings.Contains(line, "OFFICIAL LIVE & NEWS") {
			t.Fatalf("removed eyebrow text appeared: %q", line)
		}
	}
	artists, _ := app.collectStageArtists(app.opt.Scheduler.Statuses())
	if len(artists) == 0 || len(artists[0].statuses) == 0 {
		t.Fatal("expected configured artist sources")
	}
	// Step carousel via keyboard right and left.
	if len(artists) > 1 {
		start := app.srcCarouselIdx
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if want := (start + 1) % len(artists); app.srcCarouselIdx != want {
			t.Fatalf("KeyRight expected carousel index %d, got %d", want, app.srcCarouselIdx)
		}
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		if app.srcCarouselIdx != start {
			t.Fatalf("KeyLeft expected carousel index %d, got %d", start, app.srcCarouselIdx)
		}
	}
	// Toggle to grid view and back to carousel.
	if err := tt.Click(locales.SourcesStageViewGrid()); err != nil {
		t.Fatalf("click grid toggle: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcViewMode != srcViewGrid {
		t.Fatalf("expected srcViewGrid, got %d", app.srcViewMode)
	}
	if err := tt.Click(locales.SourcesStageViewCarousel()); err != nil {
		t.Fatalf("click carousel toggle: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	// Click the active spotlight CTA to enter Level 2 graphic world.
	if err := tt.Click(locales.SourcesStageOpenArtist()); err != nil {
		t.Fatalf("click open artist CTA: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcRoute != srcRouteArtist {
		t.Fatalf("expected clicking open artist CTA to open Level 2 artist stage, got %d", app.srcRoute)
	}
	// Switch to 行程 tab.
	if err := tt.Click(locales.SourcesStageShowsTab()); err != nil {
		t.Fatalf("click shows tab: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcArtistTab != srcArtistShows {
		t.Fatalf("expected srcArtistShows, got %d", app.srcArtistTab)
	}
	// Return to 概览 and open 数据源 via the inline CTA (avoids ambiguous click with sidebar nav "数据源").
	if err := tt.Click(locales.SourcesStageOverviewTab()); err != nil {
		t.Fatalf("click overview tab: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.SourcesStageManageSources()); err != nil {
		t.Fatalf("click manage sources CTA: %v", err)
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcArtistTab != srcArtistSources {
		t.Fatalf("expected srcArtistSources, got %d", app.srcArtistTab)
	}
	idx := app.defaultStageArtistIndex(artists)
	sa := artists[idx]
	src := sa.statuses[0].Config
	ruleLabel := locales.SourcesStageRules() + "  " + stageStrategyLabel(src)
	if err := tt.Click(ruleLabel); err != nil {
		t.Fatalf("toggle rules %q: %v", ruleLabel, err)
	}
	tt.Frame()
	if open := app.srcRulesOpen[src.ID]; open == nil || !*open {
		t.Fatalf("rules disclosure did not open for %s", src.ID)
	}
	// Toggle source switch off and back on.
	before := app.opt.Scheduler.Enabled(src.ID)
	if err := tt.Click(locales.SourcesEnable(src.DisplayName(lang()))); err != nil {
		t.Fatalf("toggle switch: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.opt.Scheduler.Enabled(src.ID) == before {
		t.Fatalf("stageSwitch did not toggle scheduler enabled state for %s", src.ID)
	}
	// Alt+Right steps to next artist when multiple artists exist.
	if len(artists) > 1 {
		prevKey := app.srcArtistKey
		tt.Key(ui.Alt, ui.KeyRight)
		tt.Frame()
		if app.srcArtistKey == prevKey {
			t.Fatalf("Alt+Right did not switch artist from %q", prevKey)
		}
	}
	// Escape steps back to Level 1 directory.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcRoute != srcRouteIndex {
		t.Fatalf("Escape on Level 2 should return to Level 1 index, got %d", app.srcRoute)
	}
	// Walk Level 1 hub tabs and search.
	for _, tc := range []struct {
		label string
		want  int
	}{
		{locales.SourcesStageAllSourcesTab(), srcHubSources},
		{locales.SourcesStageIssuesTab(), srcHubIssues},
		{locales.SourcesStageLogsTab(), srcHubLogs},
		{locales.SourcesStageArtistsTab(), srcHubArtists},
	} {
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click hub tab %q: %v", tc.label, err)
		}
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		if app.srcHubTab != tc.want {
			t.Fatalf("hub tab = %d, want %d", app.srcHubTab, tc.want)
		}
	}
	app.srcQuery = "nonexistent-artist-xyz"
	tt.Frame()
	if !tt.HasText(locales.SourcesStageNoMatches()) {
		t.Fatal("expected no matches message for empty search")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.srcQuery != "" {
		t.Fatalf("Escape on Level 1 should clear search, got %q", app.srcQuery)
	}
	// Verify minimum window width renders without panics.
	ttMin := ui.NewTester(app.View, theme.MinWidth, theme.MinHeight)
	app.srcRoute = srcRouteArtist
	app.srcArtistTab = srcArtistOverview
	ttMin.Frame()
	app.srcRoute = srcRouteIndex
	app.srcHubTab = srcHubArtists
	ttMin.Frame()
}

func TestSourcesStageDemoOnlyFallback(t *testing.T) {
	app := New(Options{
		Config: config.Config{Sources: []domain.SourceConfig{
			{ID: "demo", Name: "Demo", Kind: domain.SourceDemo, Enabled: true},
		}},
	})
	tt := ui.NewTester(app.View, 1280, 820)
	app.navigate("sources")
	tt.Frame()
	if app.srcRoute != srcRouteIndex {
		t.Fatalf("demo-only config should fall back to Level 1 index, got %d", app.srcRoute)
	}
	if app.srcHubTab != srcHubSources {
		t.Fatalf("demo-only config should select all-sources tab, got %d", app.srcHubTab)
	}
}

func TestSourcesStageShowJumpToCalendar(t *testing.T) {
	now := time.Date(2026, 10, 21, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	if len(app.snap.Events) == 0 {
		t.Fatal("expected demo events")
	}
	ev := app.snap.Events[0]
	app.navigate("sources")
	app.openEvent(ev)
	if app.section != SectionCalendar || !app.inspector || app.entryID == "" {
		t.Fatalf("openEvent did not jump to calendar inspector: section=%v inspector=%v entry=%q", app.section, app.inspector, app.entryID)
	}
}

func TestArtistThemesContrast(t *testing.T) {
	names := []string{
		"ZUTOMAYO", "Vaundy", "King Gnu", "Ado", "Official髭男dism",
		"Mrs. GREEN APPLE", "ヨルシカ", "藤井風", "RADWIMPS", "緑黄色社会",
		"なとり", "米津玄師", "YOASOBI", "back number", "星野源",
		"Aimer", "優里", "milet", "あたらよ", "『ユイカ』", "美波",
		"CustomDarkBand", "CustomLightBand",
	}
	for _, name := range names {
		fallback := theme.LiveCoral
		if name == "CustomDarkBand" {
			fallback = ui.Hex("#1E2438")
		} else if name == "CustomLightBand" {
			fallback = ui.Hex("#A8D5BA")
		}
		at := stageThemeFor(name, fallback)
		if cr := theme.Contrast(at.ink, at.paper); cr < 4.5 {
			t.Errorf("%s: ink/paper contrast = %.2f, want >= 4.5", name, cr)
		}
		if cr := theme.Contrast(at.cardInk, at.cardBg); cr < 4.5 {
			t.Errorf("%s: cardInk/cardBg contrast = %.2f, want >= 4.5", name, cr)
		}
		if cr := theme.Contrast(at.headerFg, at.headerBg); cr < 4.5 {
			t.Errorf("%s: headerFg/headerBg contrast = %.2f, want >= 4.5", name, cr)
		}
		if cr := theme.Contrast(at.dotColor, theme.StageBg); cr < 4.5 {
			t.Errorf("%s: dotColor/StageBg contrast = %.2f, want >= 4.5", name, cr)
		}
		if at.watermark == "" {
			t.Errorf("%s: missing watermark", name)
		}
		if at.watermarkFont == "" {
			t.Errorf("%s: missing watermarkFont", name)
		}
		if at.displayFont == "" {
			t.Errorf("%s: missing displayFont", name)
		}
		if at.cardGradA.A == 0 || at.cardGradB.A == 0 {
			t.Errorf("%s: missing fallback card gradient colors", name)
		}
	}
}

func TestSourcesStageSnapshots(t *testing.T) {
	outDir := os.Getenv("LIVE_CALENDAR_STAGE_SNAP")
	if outDir == "" {
		t.Skip("set LIVE_CALENDAR_STAGE_SNAP to render stage snapshots")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	names := map[string]string{}
	for _, s := range cfg.Sources {
		names[s.ID] = s.Name
	}
	cat := catalog.New(dedup.Options{Artists: cfg.Artists, SourceNames: names})
	sched := crawler.New(cat, cfg.Sources)
	cat.SetInclude(sched.Enabled)
	now := time.Now().In(domain.Tokyo)
	if cachePath, err := config.CachePath(); err == nil {
		if anns, refresh, err := cache.LoadWithRefresh(cachePath); err == nil && len(anns) > 0 {
			cat.Restore(anns)
			sched.RestoreRefreshState(refresh)
		} else {
			cat = demoCatalog(t, now)
		}
	} else {
		cat = demoCatalog(t, now)
	}
	store := avatar.NewStore()
	if avatarPath, err := config.AvatarCachePath(); err == nil {
		if cached, err := cache.LoadAvatars(avatarPath); err == nil {
			store.Restore(cached)
		}
	}
	brandStore := brand.NewStore()
	if brandPath, err := config.BrandCachePath(); err == nil {
		if cached, err := cache.LoadBrands(brandPath); err == nil {
			brandStore.Restore(cached)
		}
	}
	app := New(Options{
		Config:    cfg,
		Catalog:   cat,
		Scheduler: sched,
		Avatars:   store,
		Brands:    brandStore,
		Now:       func() time.Time { return now },
	})
	app.InitLocale("zh-Hans")
	tt := ui.NewTester(app.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	save := func(file string) {
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		tt.Frame()
		img := tt.Image()
		f, err := os.Create(filepath.Join(outDir, file))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	app.section = SectionSources // Snapshot a specific artist without the randomized entrance.
	app.srcRoute = srcRouteIndex
	app.srcHubTab = srcHubArtists
	app.srcViewMode = srcViewCarousel
	app.srcCarouselIdx = 1 // Official髭男dism spotlighted to verify real official logo on 3D card
	save("carousel.png")

	app.srcViewMode = srcViewGrid
	save("grid.png")

	app.srcHubTab = srcHubSources
	save("sources-all.png")
	app.srcQuery = "kenshi"
	save("sources-search.png")
	app.srcQuery = ""
	app.srcHubTab = srcHubIssues
	save("issues-empty.png")
	app.srcHubTab = srcHubLogs
	save("logs-empty.png")
	app.srcHubTab = srcHubArtists

	artists, _ := app.collectStageArtists(app.opt.Scheduler.Statuses())
	carouselTargets := map[string]string{
		"mrsgreenapple": "carousel-mga.png",
		"radwimps":      "carousel-radwimps.png",
		"ヨルシカ":          "carousel-yorushika.png",
	}
	app.srcViewMode = srcViewCarousel
	for i, sa := range artists {
		if file, ok := carouselTargets[normalize.Key(sa.artistName)]; ok {
			app.srcCarouselIdx = i
			app.srcCarouselPos = float32(i)
			save(file)
		}
	}

	targets := map[string]string{
		"official髭男dism": "higedan.png",
		"vaundy":         "vaundy.png",
		"zutomayo":       "zutomayo.png",
		"kinggnu":        "kinggnu.png",
		"radwimps":       "radwimps.png",
		"緑黄色社会":          "ryokushaka.png",
		"milet":          "milet.png",
		"aimer":          "aimer.png",
		"米津玄師":           "yonezu.png",
		"美波":             "minami.png",
	}
	for _, sa := range artists {
		key := normalize.Key(sa.artistName)
		if file, ok := targets[key]; ok {
			app.openStageArtist(sa.key, srcArtistOverview)
			save(file)
		}
	}
}

func TestCarouselHoverDoesNotDrag(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	tt := ui.NewTester(app.View, 1440, 900)
	tt.Frame()
	if err := tt.Click(locales.NavSources()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.srcViewMode != srcViewCarousel {
		t.Fatalf("expected carousel mode, got %d", app.srcViewMode)
	}
	// Click inside the carousel arena on a flanking card (previously left srcDragging stuck true).
	tt.ClickAt(530, 420)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if app.srcRoute != srcRouteIndex {
		app.srcRoute = srcRouteIndex
		tt.Frame()
	}
	idxBefore := app.srcCarouselIdx
	posBefore := app.srcCarouselPos
	for _, x := range []float32{400, 520, 660, 780, 900} {
		tt.Move(x, 420)
		tt.Frame()
		if app.srcDragActive || app.srcDragMoved || app.srcDragDelta != 0 {
			t.Fatalf("hover move to x=%.0f triggered drag state: active=%v moved=%v delta=%.2f", x, app.srcDragActive, app.srcDragMoved, app.srcDragDelta)
		}
		if app.srcCarouselIdx != idxBefore {
			t.Fatalf("hover move to x=%.0f changed srcCarouselIdx from %d to %d", x, idxBefore, app.srcCarouselIdx)
		}
		if math.Abs(float64(app.srcCarouselPos-posBefore)) > 0.05 {
			t.Fatalf("hover move to x=%.0f drifted srcCarouselPos from %.3f to %.3f", x, posBefore, app.srcCarouselPos)
		}
	}
}

func TestCarouselLogoCaptionDeduplication(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	monoSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 32"><rect width="120" height="32" fill="#000"/></svg>`)
	brandStore := brand.NewStore()
	brandStore.Restore(map[string]brand.Asset{
		"artist-vaundy": {
			ArtistID:    "artist-vaundy",
			OfficialURL: "https://vaundy.jp/",
			LogoURL:     "https://vaundy.jp/static/vaundy/official/logo.svg",
			LogoSVG:     monoSVG,
			LogoIsMono:  true,
		},
		"artist-yonezu": {
			ArtistID:    "artist-yonezu",
			OfficialURL: "https://reissuerecords.net/",
			LogoURL:     "https://reissuerecords.net/logo.svg",
			LogoSVG:     monoSVG,
			LogoIsMono:  true,
		},
	})
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Brands:  brandStore,
		Now:     func() time.Time { return now },
	})
	bvVaundy := app.brandVisual("artist-vaundy")
	if bvVaundy == nil || !bvVaundy.hasLogoFor(true) {
		t.Fatal("expected Vaundy official logo visual")
	}
	if bvVaundy.logoIsLabel {
		t.Fatal("expected Vaundy official logo to not be flagged as label-only")
	}
	bvYonezu := app.brandVisual("artist-yonezu")
	if bvYonezu == nil || !bvYonezu.hasLogoFor(true) {
		t.Fatal("expected Yonezu official logo visual")
	}
	if !bvYonezu.logoIsLabel {
		t.Fatal("expected REISSUE RECORDS logo to be flagged as label-only")
	}

	renderCardTexts := func(sa stageArtist) []string {
		tt := ui.NewTester(func(c *ui.Context) {
			anyDrag := false
			app.stageCarouselCard(c, sa, 0, 1, carouselPose{box: ui.Rect{W: 300, H: 390}, scale: 1, edgeAlpha: 1, ctaAlpha: 1}, &anyDrag)
		}, 400, 460)
		tt.Frame()
		return tt.Texts()
	}

	countText := func(list []string, target string) int {
		n := 0
		for _, txt := range list {
			if txt == target {
				n++
			}
		}
		return n
	}

	vaundyTexts := renderCardTexts(stageArtist{
		key:        "vaundy",
		artistID:   "artist-vaundy",
		artistName: "Vaundy",
		theme:      stageThemeFor("Vaundy", ui.Hex("#E85A3A")),
	})
	// Only the card ButtonBase label and the official SVG logo label should carry "Vaundy" (no extra caption Text).
	if got := countText(vaundyTexts, "Vaundy"); got != 2 {
		t.Fatalf("expected 2 label occurrences for Vaundy (card + logo, no caption), got %d in %v", got, vaundyTexts)
	}

	yonezuTexts := renderCardTexts(stageArtist{
		key:        "yonezu",
		artistID:   "artist-yonezu",
		artistName: "米津玄師",
		theme:      stageThemeFor("米津玄師", ui.Hex("#4A90E2")),
	})
	// Label-only logo (REISSUE RECORDS) keeps the extra plain-text caption: card label + logo label + caption = 3.
	if got := countText(yonezuTexts, "米津玄師"); got != 3 {
		t.Fatalf("expected 3 occurrences for 米津玄師 (card + label logo + caption), got %d in %v", got, yonezuTexts)
	}
}

func TestStageSourceShortName(t *testing.T) {
	cases := []struct {
		full, artist string
		aliases      []string
		want         string
	}{
		{"米津玄師 官网 LIVE", "米津玄師", []string{"Kenshi Yonezu"}, "官网 LIVE"},
		{"Official髭男dism 官网 NEWS", "Official髭男dism", nil, "官网 NEWS"},
		{"演示数据（虚构）", "米津玄師", nil, "演示数据（虚构）"},
		{"米津玄師", "米津玄師", nil, "米津玄師"},
		{"Aimer 15th “NORANEKO” LIVE", "Aimer", nil, "15th “NORANEKO” LIVE"},
	}
	for _, tc := range cases {
		if got := stageSourceShortName(tc.full, tc.artist, tc.aliases); got != tc.want {
			t.Errorf("stageSourceShortName(%q, %q) = %q, want %q", tc.full, tc.artist, got, tc.want)
		}
	}
}

func TestFeatheredBitmap(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 120, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 120; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 80, A: 255})
		}
	}
	store := avatar.NewStore()
	store.Restore(map[string]avatar.Avatar{
		"a-test": {ArtistID: "a-test", Image: img},
	})
	app := New(Options{Avatars: store})
	if got := app.featheredBitmap("a-test"); got == nil {
		t.Fatal("expected non-nil feathered bitmap")
	}
	// Cached second lookup returns identical pointer.
	if got2 := app.featheredBitmap("a-test"); got2 != app.featheredBitmaps["a-test"] {
		t.Fatal("expected feathered bitmap to be cached")
	}
}

func TestTrimLetterboxAndCardBitmap(t *testing.T) {
	// (a) Symmetric 100px white top/bottom letterbox bars on a 600x600 image trim cleanly.
	sym := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 600; x++ {
			if y < 100 || y >= 500 {
				sym.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				// Textured content so rows inside are not uniform.
				sym.SetNRGBA(x, y, color.NRGBA{R: uint8((x * 7) % 256), G: uint8((y * 5) % 256), B: uint8(((x + y) * 3) % 256), A: 255})
			}
		}
	}
	trimmed := trimLetterbox(sym)
	if got := trimmed.Bounds().Dy(); got != 396 {
		t.Fatalf("symmetric letterbox trim height = %d, want 396", got)
	}
	if got := trimmed.Bounds().Dx(); got != 600 {
		t.Fatalf("symmetric letterbox trim width = %d, want 600", got)
	}

	// (b) Single-sided top sky/wall band must remain untouched.
	single := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 600; x++ {
			if y < 120 {
				single.SetNRGBA(x, y, color.NRGBA{R: 240, G: 240, B: 245, A: 255})
			} else {
				single.SetNRGBA(x, y, color.NRGBA{R: uint8((x * 11) % 256), G: uint8((y * 7) % 256), B: uint8(((x + y) * 5) % 256), A: 255})
			}
		}
	}
	untouched := trimLetterbox(single)
	if untouched.Bounds().Dx() != 600 || untouched.Bounds().Dy() != 600 {
		t.Fatalf("single-sided band was trimmed to %v, want 600x600", untouched.Bounds())
	}

	// (c) Small 192x192 avatar stays usable for circular avatars but is rejected as a card backdrop.
	small := image.NewNRGBA(image.Rect(0, 0, 192, 192))
	for y := 0; y < 192; y++ {
		for x := 0; x < 192; x++ {
			small.SetNRGBA(x, y, color.NRGBA{R: 40, G: 120, B: 140, A: 255})
		}
	}
	store := avatar.NewStore()
	store.Restore(map[string]avatar.Avatar{
		"a-small": {ArtistID: "a-small", Image: small},
		"a-hd":    {ArtistID: "a-hd", Image: sym},
	})
	app := New(Options{Avatars: store})
	if app.bitmap("a-small") == nil {
		t.Fatal("expected small avatar to still return non-nil bitmap for circular avatars")
	}
	if app.cardBitmap("a-small", nil) != nil {
		t.Fatal("expected small 192x192 avatar to return nil from cardBitmap")
	}
	if app.cardBitmap("a-hd", nil) == nil {
		t.Fatal("expected HD avatar to return non-nil bitmap from cardBitmap")
	}
}

func TestStageSearchClickTypeAndAliasMatch(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{
		Config:  config.Default(),
		Catalog: demoCatalog(t, now),
		Now:     func() time.Time { return now },
	})
	app.InitLocale("zh-Hans")
	tt := ui.NewTester(app.View, 1440, 900)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click(locales.NavSources()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.SourcesStageAllSourcesTab()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.SourcesStageSearchPlaceholder()); err != nil {
		t.Fatalf("clicking search placeholder failed: %v", err)
	}
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("clicking stage search box should focus stage-search-input")
	}
	tt.Type("kenshi")
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcQuery != "kenshi" {
		t.Fatalf("srcQuery = %q, want %q", app.srcQuery, "kenshi")
	}
	if !tt.HasText("米津玄師") {
		t.Fatal("expected 米津玄師 to match alias search 'kenshi'")
	}
	if tt.HasText("RADWIMPS") {
		t.Fatal("expected RADWIMPS to be filtered out for 'kenshi'")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcQuery != "" {
		t.Fatalf("Escape should clear srcQuery, got %q", app.srcQuery)
	}
	if err := tt.Click(locales.SourcesStageArtistsTab()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("Cmd+F on Sources index should focus stage search input")
	}
	tt.Type("vaundy")
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if app.srcQuery != "vaundy" {
		t.Fatalf("srcQuery = %q, want %q", app.srcQuery, "vaundy")
	}
	if !tt.HasText("Vaundy") {
		t.Fatal("expected Vaundy to show for 'vaundy'")
	}
}
