package views

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/catalog"
	"livedoki/internal/dedup"
	"livedoki/internal/domain"
	"livedoki/locales"
)

func artistsE1TestApp(t *testing.T) (*App, time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	artist := domain.Artist{ID: "kg", Name: "King Gnu", Followed: true}
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{artist}, Locale: "zh-Hans"})
	anns := []domain.PublicAnnouncement{
		{
			ID:          "ann-dome",
			SourceID:    "demo",
			URL:         "https://example.com/kg-dome",
			Title:       "King Gnu 10th Dome Tour 開催決定！",
			ArtistHints: []string{"King Gnu"},
			PublishedAt: now.Add(-48 * time.Hour),
			FetchedAt:   now,
			RawText: `King Gnu 10th Dome Tour

2027年1月18日(月) 東京・東京ドーム
開場 17:00 / 開演 18:30

2027年2月7日(日) 愛知・バンテリンドーム ナゴヤ
開場 15:30 / 開演 17:00

オフィシャル一次先行（抽選）
受付期間：2027年1月10日(日) 12:00〜2027年1月18日(月) 23:59
当落発表：2027年1月22日(金) 15:00

一般発売
2027年1月30日(土) 10:00〜`,
		},
		{
			ID:          "ann-past",
			SourceID:    "demo",
			URL:         "https://example.com/kg-past",
			Title:       "King Gnu Past Tour 2026",
			ArtistHints: []string{"King Gnu"},
			PublishedAt: now.Add(-60 * 24 * time.Hour),
			FetchedAt:   now,
			RawText: `King Gnu Past Tour 2026

2026年11月14日(土) 東京・東京ガーデンシアター
開場 17:00 / 開演 18:00

2026年11月15日(日) 東京・東京ガーデンシアター
開場 16:00 / 開演 17:00`,
		},
		{
			ID:          "ann-solo",
			SourceID:    "demo",
			URL:         "https://example.com/kg-cdj",
			Title:       "COUNTDOWN JAPAN 26/27 出演決定",
			ArtistHints: []string{"King Gnu"},
			PublishedAt: now.Add(-24 * time.Hour),
			FetchedAt:   now,
			RawText: `COUNTDOWN JAPAN 26/27

2026年12月30日(水) 千葉・幕張メッセ`,
		},
	}
	cat.Ingest(anns)
	cat.Rebuild()

	app := New(Options{Config: config.Default(), Catalog: cat, Now: func() time.Time { return now }})
	app.section = SectionArtists
	sums := app.artistSummaries()
	if len(sums) == 0 {
		t.Fatal("expected parsed artist summary for King Gnu")
	}
	app.artistID = sums[0].Artist.ID
	return app, now
}

func TestArtistsE1MiniCalendarAndMonthFilter(t *testing.T) {
	app, _ := artistsE1TestApp(t)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	sums := app.artistSummaries()
	sel := sums[0]
	id := sel.Artist.ID
	var activeTour, endedTour string
	for _, tour := range sel.Tours {
		if app.endedTour(tour) {
			endedTour = tour.Name
		} else if tour.Name != "" {
			activeTour = tour.Name
		}
	}
	if activeTour == "" || endedTour == "" {
		t.Fatalf("expected both active and ended tours, got tours=%d (active=%q ended=%q)", len(sel.Tours), activeTour, endedTour)
	}

	// Unfinished tours start expanded; ended tour starts collapsed.
	if !*app.tourShown(id, activeTour, false) {
		t.Fatal("active tour should default to expanded")
	}
	if *app.tourShown(id, endedTour, true) {
		t.Fatal("ended tour should default to collapsed")
	}

	// Verify 4-color legend + same-day dual badge copy render.
	for _, want := range []string{
		locales.LegendLive(),
		locales.LegendLottery(),
		locales.LegendResult(),
		locales.LegendSale(),
		locales.ArtistLegendBoth(),
	} {
		if !tt.HasText(want) {
			t.Errorf("expected legend label %q", want)
		}
	}

	// Verify month buckets combine Live and Ticket milestones, including overlap on 2027-01-18.
	months := buildArtistMonths(sel.Tours)
	var jan *artistMonthBucket
	for i := range months {
		if months[i].Key == 202701 {
			jan = &months[i]
		}
	}
	if jan == nil {
		t.Fatalf("missing 2027-01 bucket (got %d months)", len(months))
	}
	if len(jan.LiveDays[18]) == 0 || len(jan.TicketDays[18]) == 0 {
		t.Fatalf("expected same-day Live + Ticket on Jan 18, got live=%d ticket=%d", len(jan.LiveDays[18]), len(jan.TicketDays[18]))
	}
	if jan.TicketCount < 3 {
		t.Fatalf("expected >= 3 ticket milestones in Jan 2027, got %d", jan.TicketCount)
	}

	// Click 2027-01 mini-calendar to filter shows and rounds to January.
	janTitle := monthTitle(domain.Date{Year: 2027, Month: 1, Day: 1})
	if err := tt.Click(locales.ArtistMonthSelect(janTitle)); err != nil {
		t.Fatalf("click Jan mini-calendar: %v", err)
	}
	tt.Frame()
	if app.artistMonth[id] != 202701 {
		t.Fatalf("expected artistMonth[%s]=202701, got %d", id, app.artistMonth[id])
	}
	if _, found := tt.Find(locales.ArtistMonthClear(janTitle)); !found {
		t.Fatal("expected active month clear pill after filtering")
	}

	// Escape clears month filter.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.artistMonth[id] != 0 {
		t.Fatalf("expected Escape to clear month filter, got %d", app.artistMonth[id])
	}

	// Clear pill directly clears month filter.
	if err := tt.Click(locales.ArtistMonthSelect(janTitle)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(locales.ArtistMonthClear(janTitle)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.artistMonth[id] != 0 {
		t.Fatalf("expected clear pill to reset month filter, got %d", app.artistMonth[id])
	}
}

func TestArtistsLiquidGlassTourFilterDrawer(t *testing.T) {
	app, _ := artistsE1TestApp(t)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	sel := app.artistSummaries()[0]
	id := sel.Artist.ID
	var targetTour string
	for _, tour := range sel.Tours {
		if tour.Name != "" && !app.endedTour(tour) {
			targetTour = tour.Name
			break
		}
	}
	if targetTour == "" {
		t.Fatal("expected an active named tour")
	}

	triggerLabel := locales.ArtistTourFilter(locales.ArtistAllTours())
	if err := tt.Click(triggerLabel); err != nil {
		t.Fatalf("click tour filter trigger: %v", err)
	}
	tt.Frame()
	if !app.tourPickOpen {
		t.Fatal("expected tour filter floating drawer to open")
	}
	for _, want := range []string{locales.FilterReset(), locales.FilterDone(), locales.ArtistAllTours()} {
		if _, found := tt.Find(want); !found {
			t.Errorf("expected drawer control %q", want)
		}
	}

	// Select a specific tour; drawer closes and filter applies.
	if err := tt.Click(locales.ArtistOnly(targetTour)); err != nil {
		t.Fatalf("select tour in drawer: %v", err)
	}
	tt.Frame()
	if app.tourPickOpen {
		t.Fatal("selecting a tour should close the drawer")
	}
	if got := app.tourPick[id]; got != tourKey(targetTour) {
		t.Fatalf("tourPick[%s] = %q, want %q", id, got, tourKey(targetTour))
	}

	// Reopen drawer and reset.
	if err := tt.Click(locales.ArtistTourFilter(targetTour)); err != nil {
		t.Fatalf("reopen tour filter drawer: %v", err)
	}
	tt.Frame()
	if err := tt.Click(locales.FilterReset()); err != nil {
		t.Fatalf("click reset: %v", err)
	}
	tt.Frame()
	if app.tourPick[id] != "" || app.hideEnded {
		t.Fatalf("reset should clear tour filter and hideEnded: pick=%q hideEnded=%v", app.tourPick[id], app.hideEnded)
	}

	// Escape closes the drawer.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.tourPickOpen {
		t.Fatal("Escape should close tour filter drawer")
	}
}

func TestArtistsTabSwitchLotteriesAndEmptyState(t *testing.T) {
	app, _ := artistsE1TestApp(t)
	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	// Default tab is 巡演 (0). Switch to 抽选 (1).
	if app.artistTab != 0 {
		t.Fatalf("expected default artistTab=0, got %d", app.artistTab)
	}
	if err := tt.Click(locales.ArtistTabLotteries()); err != nil {
		t.Fatalf("click Lotteries tab: %v", err)
	}
	tt.Frame()
	if app.artistTab != 1 {
		t.Fatalf("expected artistTab=1 after clicking Lotteries, got %d", app.artistTab)
	}
	if !tt.HasText(locales.ArtistLotteriesActive()) && !tt.HasText(locales.ArtistLotteriesUpcoming()) {
		t.Fatal("expected grouped Open/Upcoming section heading on Lotteries tab")
	}

	// Switch back to 巡演.
	if err := tt.Click(locales.ArtistTabTours()); err != nil {
		t.Fatalf("click Tours tab: %v", err)
	}
	tt.Frame()
	if app.artistTab != 0 {
		t.Fatalf("expected artistTab=0 after clicking Tours, got %d", app.artistTab)
	}

	// Verify an artist with 0 ticket rounds renders the empty state in Lotteries tab.
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	yor := domain.Artist{ID: "yor", Name: "ヨルシカ", Followed: true}
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{yor}, Locale: "zh-Hans"})
	cat.Ingest([]domain.PublicAnnouncement{{
		ID:          "ann-yor",
		SourceID:    "demo",
		URL:         "https://example.com/yor",
		Title:       "ヨルシカ LIVE TOUR 2027",
		ArtistHints: []string{"ヨルシカ"},
		PublishedAt: now,
		FetchedAt:   now,
		RawText:     "ヨルシカ LIVE TOUR 2027\n\n2027年3月12日(金) 東京・東京国際フォーラム\n開場 18:00 / 開演 19:00",
	}})
	cat.Rebuild()
	emptyApp := New(Options{Config: config.Default(), Catalog: cat, Now: func() time.Time { return now }})
	emptyApp.section = SectionArtists
	emptyApp.artistTab = 1
	ttEmpty := ui.NewTester(emptyApp.View, 1280, 820)
	ttEmpty.Frame()
	if !ttEmpty.HasText(locales.ArtistTicketsEmptyTitle()) {
		t.Fatalf("expected empty lottery state %q", locales.ArtistTicketsEmptyTitle())
	}

	// Light stage theme (ZUTOMAYO) renders cleanly on Tours tab without panic.
	zuto := domain.Artist{ID: "zuto", Name: "ZUTOMAYO", Followed: true}
	zCat := catalog.New(dedup.Options{Artists: []domain.Artist{zuto}, Locale: "zh-Hans"})
	zCat.Ingest([]domain.PublicAnnouncement{{
		ID:          "ann-z",
		SourceID:    "demo",
		URL:         "https://example.com/z",
		Title:       "ZUTOMAYO Hall Tour 2027",
		ArtistHints: []string{"ZUTOMAYO"},
		PublishedAt: now,
		FetchedAt:   now,
		RawText:     "ZUTOMAYO Hall Tour 2027\n\n2027年1月15日(金) 広島・広島文化学園HBGホール\n開場 17:00 / 開演 18:00",
	}})
	zCat.Rebuild()
	zApp := New(Options{Config: config.Default(), Catalog: zCat, Now: func() time.Time { return now }})
	zApp.section = SectionArtists
	zApp.artistTab = 0
	ttZ := ui.NewTester(zApp.View, 1280, 820)
	ttZ.Frame()
}

func TestArtistsTourOfficialURLAndFestivalTheme(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	today := domain.DateOf(now, domain.Tokyo)
	zuto := domain.Artist{ID: "zuto", Name: "ZUTOMAYO", OfficialURL: "https://zutomayo.net/", Followed: true}
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{zuto}, Locale: "zh-Hans"})
	cat.Ingest([]domain.PublicAnnouncement{
		{
			ID:          "ann-hall",
			SourceID:    "demo",
			URL:         "https://zutomayo.net/live/59",
			Title:       "ZUTOMAYO Hall Tour 2027 「アピクラ電機」",
			ArtistHints: []string{"ZUTOMAYO"},
			PublishedAt: now,
			FetchedAt:   now,
			RawText:     "ZUTOMAYO Hall Tour 2027 「アピクラ電機」\n\n2027年1月15日(金) 広島・広島文化学園HBGホール",
		},
		{
			ID:          "ann-sp",
			SourceID:    "demo",
			URL:         "https://zutomayo.net/live/55",
			Title:       "SOUND PLANET FESTIVAL",
			ArtistHints: []string{"ZUTOMAYO"},
			PublishedAt: now,
			FetchedAt:   now,
			RawText:     "SOUND PLANET FESTIVAL\nhttps://soundplanetfestival.co.kr/\n2026年9月12日(土) 千葉・幕張メッセ",
		},
		{
			ID:          "ann-rij",
			SourceID:    "demo",
			URL:         "https://zutomayo.net/live/56",
			Title:       "ROCK IN JAPAN FESTIVAL 2026",
			ArtistHints: []string{"ZUTOMAYO"},
			PublishedAt: now,
			FetchedAt:   now,
			RawText:     "ROCK IN JAPAN FESTIVAL 2026\nhttps://rijfes.jp/\n2026年9月20日(日) 千葉・蘇我スポーツ公園",
		},
	})
	snap := cat.Rebuild()

	hallTour := catalog.Tour{Name: "ZUTOMAYO Hall Tour 2027 「アピクラ電機」", Events: []domain.PublicEvent{{AnnouncementIDs: []string{"ann-hall"}, Type: domain.TypeLive}}}
	spTour := catalog.Tour{Name: "SOUND PLANET FESTIVAL", Events: []domain.PublicEvent{{AnnouncementIDs: []string{"ann-sp"}, Type: domain.TypeFestival}}}
	rijTour := catalog.Tour{Name: "ROCK IN JAPAN FESTIVAL 2026", Events: []domain.PublicEvent{{AnnouncementIDs: []string{"ann-rij"}, Type: domain.TypeFestival}}}
	secTour := catalog.Tour{Name: "文禍伝雷", Events: []domain.PublicEvent{{Type: domain.TypeLive}}}

	if isFestivalTour(hallTour) {
		t.Fatal("hall tour must not be classified as festival")
	}
	if !isFestivalTour(spTour) || !isFestivalTour(rijTour) {
		t.Fatal("festivals must be classified as festival")
	}
	if got := tourOfficialURL(snap, zuto.OfficialURL, spTour); got != "https://soundplanetfestival.co.kr/" {
		t.Fatalf("SOUND PLANET URL = %q", got)
	}
	if got := tourOfficialURL(snap, zuto.OfficialURL, rijTour); got != "https://rijfes.jp/" {
		t.Fatalf("ROCK IN JAPAN URL = %q", got)
	}
	if got := tourOfficialURL(snap, zuto.OfficialURL, hallTour); got != "https://zutomayo.net/live/59" {
		t.Fatalf("Hall Tour URL = %q", got)
	}

	base := stageThemeFor("ZUTOMAYO", ui.Hex("#F2B233"))
	prim, fest1 := resolveTourTheme("ZUTOMAYO", ui.Hex("#F2B233"), base, hallTour, true, nil)
	if fest1 || prim.bgKind != bgHoneycomb || prim.isDark || !strings.Contains(prim.displayFont, "Impact") {
		t.Fatalf("apicula tour must keep ZUTOMAYO honey-gold Impact style, got fest=%v bg=%v dark=%v font=%q", fest1, prim.bgKind, prim.isDark, prim.displayFont)
	}
	sec, fest2 := resolveTourTheme("ZUTOMAYO", ui.Hex("#F2B233"), base, secTour, false, nil)
	if fest2 || sec.bgKind != bgWovenLinen || sec.isDark {
		t.Fatalf("bunka-denrai tour must use light woven moss linen world, got fest=%v bg=%v dark=%v", fest2, sec.bgKind, sec.isDark)
	}
	otherSec := catalog.Tour{Name: "Another Tour", Events: []domain.PublicEvent{{Type: domain.TypeLive}}}
	secFallback, _ := resolveTourTheme("ZUTOMAYO", ui.Hex("#F2B233"), base, otherSec, false, nil)
	if secFallback.bgKind == bgHoneycomb || secFallback.bgKind == bgTealHoneycomb || secFallback.isDark {
		t.Fatalf("secondary fallback must be light non-honeycomb, got bg=%v dark=%v", secFallback.bgKind, secFallback.isDark)
	}
	rij, fest3 := resolveTourTheme("ZUTOMAYO", ui.Hex("#F2B233"), base, rijTour, false, nil)
	if !fest3 || rij.bgKind == bgHoneycomb {
		t.Fatalf("RIJ festival theme unexpected: fest=%v bg=%v", fest3, rij.bgKind)
	}

	// Verify audited tour themes & microsite URL extraction across artists.
	yorBase := stageThemeFor("ヨルシカ", ui.Hex("#93ACB1"))
	ichi, ok := specialTourThemeFor("LIVE TOUR 2026「一人称」", yorBase)
	if !ok || ichi.headerBg != ui.Hex("#E3DFD5") || ichi.displayFont != yorBase.displayFont {
		t.Fatalf("一人称 theme unexpected: ok=%v bg=%v font=%q", ok, ichi.headerBg, ichi.displayFont)
	}
	tou, ok := specialTourThemeFor("LIVE TOUR 2025「盗作 再演」", yorBase)
	if !ok || tou.headerBg != ui.Hex("#37587E") || tou.displayFont != yorBase.displayFont {
		t.Fatalf("盗作 再演 theme unexpected: ok=%v bg=%v font=%q", ok, tou.headerBg, tou.displayFont)
	}
	for _, tc := range []struct {
		name string
		hex  string
	}{
		{"Official髭男dism DOME TOUR 2027-2028", "#161616"},
		{"one-man tour FOUR-RE:ISM", "#CCA700"},
		{"Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”", "#0D1C19"},
		{"back number fanclub tour 2027 one room party vol.8", "#5A9FC0"},
		{"Aimer 15th Anniversary PROJECT “NORANEKO”", "#1E4F7A"},
		{"FUJII KAZE PREMA WORLD TOUR", "#C8C5A8"},
		{"米津玄師 2026 TOUR / GHOST", "#243447"},
		{"米津玄師 2025 TOUR / JUNK", "#23201E"},
	} {
		got, ok := specialTourThemeFor(tc.name, base)
		if !ok || got.headerBg != ui.Hex(tc.hex) || got.isDark {
			t.Fatalf("specialTourThemeFor(%q) = ok:%v bg:%v dark:%v, want %s light body", tc.name, ok, got.headerBg, got.isDark, tc.hex)
		}
	}

	// Non-festival tourOfficialURL extracts embedded /feature/ microsite while rejecting .css.
	cat2 := catalog.New(dedup.Options{Artists: []domain.Artist{{ID: "yor", Name: "ヨルシカ", OfficialURL: "https://yorushika.com/"}}, Locale: "zh-Hans"})
	cat2.Ingest([]domain.PublicAnnouncement{{
		ID: "ann-ichi", SourceID: "demo", URL: "https://yorushika.com/news/detail/11732",
		Title: "LIVE TOUR 2026「一人称」", ArtistHints: []string{"ヨルシカ"}, PublishedAt: now, FetchedAt: now,
		RawText: "https://yorushika.com/assets/style.min.css\nhttps://yorushika.com/feature/livetour2026_ichininsho\n2026年5月1日(金) 宮城・ゼビオアリーナ仙台",
	}})
	snap2 := cat2.Rebuild()
	if got := tourOfficialURL(snap2, "https://yorushika.com/", catalog.Tour{Name: "LIVE TOUR 2026「一人称」", Events: []domain.PublicEvent{{AnnouncementIDs: []string{"ann-ichi"}, Type: domain.TypeLive}}}); got != "https://yorushika.com/feature/livetour2026_ichininsho" {
		t.Fatalf("tourOfficialURL 一人称 = %q", got)
	}

	// Single-axis lottery state classification.
	stale := domain.PublicTicketRound{Lottery: true, OpensAt: &domain.Moment{Date: domain.Date{Year: 2026, Month: 10, Day: 30}}}
	if got := classifyArtistRound(stale, false, today, false); got != roundStateEnded {
		t.Fatalf("stale open-only lottery = %v, want roundStateEnded", got)
	}
	future := domain.PublicTicketRound{Lottery: true, OpensAt: &domain.Moment{Date: domain.Date{Year: 2027, Month: 1, Day: 10}}}
	if got := classifyArtistRound(future, false, today, false); got != roundStateUpcoming {
		t.Fatalf("future lottery = %v, want roundStateUpcoming", got)
	}
	activeSale := domain.PublicTicketRound{Lottery: false, OpensAt: &domain.Moment{Date: domain.Date{Year: 2026, Month: 12, Day: 26}}}
	if got := classifyArtistRound(activeSale, false, today, false); got != roundStateOpen {
		t.Fatalf("active sale = %v, want roundStateOpen", got)
	}
	endedTourSale := domain.PublicTicketRound{Lottery: false, OpensAt: &domain.Moment{Date: domain.Date{Year: 2026, Month: 9, Day: 19}}}
	if got := classifyArtistRound(endedTourSale, true, today, false); got != roundStateEnded {
		t.Fatalf("ended-tour past sale = %v, want roundStateEnded", got)
	}

	// Expanded tour card with official CSS background (small square tile + wide image) renders cleanly underneath cards.
	bs := brand.NewStore()
	wideBg := image.NewRGBA(image.Rect(0, 0, 1200, 600))
	tileBg := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for _, img := range []*image.RGBA{wideBg, tileBg} {
		b := img.Bounds()
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				img.Set(x, y, color.RGBA{R: 60, G: 110, B: 100, A: 255})
			}
		}
	}
	for _, tc := range []struct {
		name string
		img  image.Image
	}{
		{"none", nil},
		{"tile256", tileBg},
		{"wide1200", wideBg},
	} {
		asset := brand.Asset{
			ArtistID:  tourBrandKey(snap.Events[0].Tour),
			HeroURL:   "https://d12oj0i0pu43cb.cloudfront.net/zutomayo.net/share/apicula-denki/apicula-denki_kv.jpg",
			HeroImage: wideBg,
		}
		if tc.img != nil {
			asset.BgURL = "https://zutomayo.net/themes/zutomayo/_assets/img/special/bunkadenrai/bg_green.jpg"
			asset.BgImage = tc.img
		}
		bs.Restore(map[string]brand.Asset{asset.ArtistID: asset})
		pApp := New(Options{Config: config.Default(), Catalog: cat, Brands: bs, Now: func() time.Time { return now }})
		pApp.section = SectionArtists
		pApp.artistTab = 0
		pTT := ui.NewTester(pApp.View, 1280, 820)
		pTT.Frame()
	}

	// Exercise all 6 new official live promo page vector theme backgrounds.
	for _, bg := range []stageBgKind{
		bgShadowLantern, bgRecitalStaff, bgDomeSpotlights,
		bgTwilightHaze, bgSunlitParchment, bgGhostMist,
	} {
		tt := stageThemeFor("ZUTOMAYO", ui.Hex("#F2B233"))
		tt.bgKind = bg
		ttTest := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(640, 240).Draw(func(p *ui.Painter, r ui.Rect) {
				drawThemeBackground(p, r, tt)
			})
		}, 640, 240)
		ttTest.Frame()
	}

	// Mixed tour with ended + upcoming + SOLD OUT shows renders upcoming ABOVE divider,
	// ended BELOW divider, years on cross-year shows, and SOLD OUT stamp.
	mixApp, _ := artistsE1TestApp(t)
	ePast := domain.PublicEvent{ID: "e-past", Title: "Mixed Tour", VenueName: "Old Hall", StartDate: domain.Date{Year: 2026, Month: 12, Day: 1}, Status: domain.StatusSoldOut}
	eNext := domain.PublicEvent{ID: "e-next", Title: "Mixed Tour", VenueName: "New Dome", StartDate: domain.Date{Year: 2027, Month: 2, Day: 1}, Status: domain.StatusSoldOut}
	mixTour := catalog.Tour{
		Name:   "Mixed Tour",
		Events: []domain.PublicEvent{ePast, eNext},
	}
	mixTheme := stageThemeFor("King Gnu", ui.Hex("#D7261E"))
	mixTT := ui.NewTester(func(c *ui.Context) {
		mixApp.artistStageTourBlock(c, "kg", mixTour, mixTour.Events, mixTheme, 0, true, nil, nil, false)
	}, 900, 360)
	mixTT.Frame()
	if !mixTT.HasText(locales.ArtistTourEnded()) {
		t.Fatalf("expected ended divider %q in mixed tour", locales.ArtistTourEnded())
	}
	if !mixTT.HasText("SOLD OUT") {
		t.Fatal("expected SOLD OUT rubber stamp in mixed tour")
	}
	if !mixTT.HasText("2027") || !mixTT.HasText("2026") {
		t.Fatal("expected cross-year tour dates to display both 2027 and 2026")
	}
	nextR, okNext := mixTT.Find(mixApp.showDateLabel(eNext.StartDate, true) + " New Dome")
	divR, okDiv := mixTT.Find(locales.ArtistTourEnded())
	pastR, okPast := mixTT.Find(mixApp.showDateLabel(ePast.StartDate, true) + " Old Hall")
	if !okNext || !okDiv || !okPast {
		t.Fatalf("missing rects: next=%v div=%v past=%v", okNext, okDiv, okPast)
	}
	if !(nextR.Y < divR.Y && divR.Y < pastR.Y) {
		t.Fatalf("expected upcoming above divider above ended: nextY=%v divY=%v pastY=%v", nextR.Y, divR.Y, pastR.Y)
	}

	// Verify banner bottom padding strictly clears every header's bottom decoration.
	if got := tourBannerPadBottom(hdrRivetsTriple, true); got < 11 {
		t.Fatalf("hdrRivetsTriple expanded padBottom=%v, want >= 11", got)
	}
	if got := tourBannerPadBottom(hdrBarricadeTape, true); got < 9 {
		t.Fatalf("hdrBarricadeTape padBottom=%v, want >= 9", got)
	}
	if got := tourBannerPadBottom(hdrSplitBar, true); got < 7 {
		t.Fatalf("hdrSplitBar padBottom=%v, want >= 7", got)
	}
	if got := tourBannerPadBottom(hdrChannelTV, true); got < 7 {
		t.Fatalf("hdrChannelTV padBottom=%v, want >= 7", got)
	}

	// Exercise all 4 drawTourBannerNameplate tiers cleanly (including wide 16:9 strip).
	monoSVG, err := ui.ParseSVG([]byte(`<svg viewBox="0 0 100 24"><path fill="#ECEFEE" d="M0 0h100v24H0z"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	stTest := stageThemeFor("ZUTOMAYO", ui.Hex("#F2B233"))
	posterBmp := ui.NewBitmap(wideBg)
	tiers := []struct {
		tourBV   *stageBrandVisual
		artistBV *stageBrandVisual
		isFest   bool
	}{
		{&stageBrandVisual{titleSVG: monoSVG, titleIsMono: true}, nil, false},
		{&stageBrandVisual{logoDarkSVG: monoSVG, logoDarkMono: true}, nil, false},
		{&stageBrandVisual{tourHeroBmp: posterBmp}, nil, false},
		{nil, &stageBrandVisual{logoDarkSVG: monoSVG, logoDarkMono: true}, false},
		{nil, nil, true},
	}
	for _, tc := range tiers {
		ttTier := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).FillWidth().Height(52).Children(func() {
				drawTourBannerNameplate(c, tc.tourBV, tc.artistBV, "Test Tour", stTest, tc.isFest, true)
				drawTourBannerTitle(c, "Test Tour", "2027", stTest)
			})
		}, 600, 60)
		ttTier.Frame()
	}
}

func TestArtistsAvatarCircleAndFeatheredHero(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	artist := domain.Artist{ID: "kg", Name: "King Gnu", Followed: true}
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{artist}, Locale: "zh-Hans"})
	cat.Ingest([]domain.PublicAnnouncement{{
		ID:          "ann-kg",
		SourceID:    "demo",
		URL:         "https://example.com/kg",
		Title:       "King Gnu Dome Tour 2027",
		ArtistHints: []string{"King Gnu"},
		PublishedAt: now,
		FetchedAt:   now,
		RawText:     "King Gnu Dome Tour 2027\n\n2027年1月18日(月) 東京・東京ドーム",
	}})
	cat.Rebuild()

	photo := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			photo.SetNRGBA(x, y, color.NRGBA{R: 30, G: 120, B: 220, A: 255})
		}
	}
	store := avatar.NewStore()
	store.Restore(map[string]avatar.Avatar{
		"kg": {ArtistID: "kg", Image: photo},
	})

	app := New(Options{Config: config.Default(), Catalog: cat, Avatars: store, Now: func() time.Time { return now }})
	app.colors["kg"] = ui.Hex("#D7261E")
	app.section = SectionArtists
	app.artistID = "kg"

	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()
	if app.featheredBitmaps["kg"] == nil {
		t.Fatal("expected artists page hero to populate featheredBitmaps for selected artist")
	}

	isRingRed := func(px color.RGBA) bool {
		return px.R > 170 && px.G < 80 && px.B < 80
	}

	// Ringless circular sidebar avatar: no contrasting theme ring pixels, blue photo inside.
	bg := ui.Hex("#FFFEFB")
	ttCircle := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(60, 60).Center().Background(bg).Children(func() {
			app.avatarCircleView(c, "kg", "King Gnu", 34)
		})
	}, 60, 60)
	ttCircle.Frame()
	circleImg := ttCircle.Image()
	centerPx := circleImg.RGBAAt(30, 30)
	if centerPx.B < 180 || centerPx.R > 80 {
		t.Fatalf("expected blue photo at circle center, got %+v", centerPx)
	}
	for y := 0; y < 60; y++ {
		for x := 0; x < 60; x++ {
			if isRingRed(circleImg.RGBAAt(x, y)) {
				t.Fatalf("unexpected theme ring pixel at (%d,%d): %+v", x, y, circleImg.RGBAAt(x, y))
			}
		}
	}

	// Feathered hero portrait: opaque photo at center, smoothly blended near outer radius, zero ring pixels.
	ttFeather := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(100, 100).Center().Background(bg).Children(func() {
			app.featheredAvatarView(c, "kg", "King Gnu", 80, 54, 0, 0, 0, 0)
		})
	}, 100, 100)
	ttFeather.Frame()
	fImg := ttFeather.Image()
	fCenter := fImg.RGBAAt(50, 50)
	fSolid := fImg.RGBAAt(50+26, 50) // r = 26/40 = 0.65 (<= 0.74 solid core)
	fMid := fImg.RGBAAt(50+34, 50)   // r = 34/40 = 0.85 (smooth feather blend)
	fOuter := fImg.RGBAAt(50+39, 50) // r = 39/40 = 0.975 (near-zero alpha)
	if fCenter.B < 180 || fCenter.R > 80 {
		t.Fatalf("expected opaque blue photo at feathered center, got %+v", fCenter)
	}
	if fSolid.B < 180 || fSolid.R > 80 {
		t.Fatalf("expected solid blue photo at r=0.65, got %+v", fSolid)
	}
	if !(fMid.R > fCenter.R+40 && fMid.R < 235) {
		t.Fatalf("expected mid-feather pixel (r=0.85) to blend between photo and background: center=%+v mid=%+v", fCenter, fMid)
	}
	if fOuter.R < 250 {
		t.Fatalf("expected outer feathered pixel (r=0.975) to fade cleanly into warm paper background: center=%+v outer=%+v", fCenter, fOuter)
	}
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			if isRingRed(fImg.RGBAAt(x, y)) {
				t.Fatalf("unexpected theme ring pixel in feathered hero at (%d,%d): %+v", x, y, fImg.RGBAAt(x, y))
			}
		}
	}

	// Fallback (no cached photo) renders cleanly without panic for both helpers.
	ttFallback := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Size(160, 100).Center().Gap(12).Background(bg).Children(func() {
			app.avatarCircleView(c, "missing", "Missing Artist", 34)
			app.featheredAvatarView(c, "missing", "Missing Artist", 76, 54, -8, -2, -8, -4)
		})
	}, 160, 100)
	ttFallback.Frame()
}

func TestArtistsAvatarArchetypes(t *testing.T) {
	// 1. Uniform-background landscape black logo (ヨルシカ ogimg.png archetype): 1000x525 pure white with black emblem.
	logo := image.NewNRGBA(image.Rect(0, 0, 1000, 525))
	for y := 0; y < 525; y++ {
		for x := 0; x < 1000; x++ {
			logo.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	for y := 98; y <= 428; y++ {
		for x := 330; x <= 670; x++ {
			dx, dy := float64(x-500)/160.0, float64(y-263)/150.0
			d := dx*dx + dy*dy
			if d >= 0.72 && d <= 1.0 {
				logo.SetNRGBA(x, y, color.NRGBA{R: 12, G: 12, B: 12, A: 255})
			}
		}
	}
	for y := 150; y <= 376; y++ {
		for x := 490; x <= 510; x++ {
			logo.SetNRGBA(x, y, color.NRGBA{R: 12, G: 12, B: 12, A: 255})
		}
	}

	// 2. Wide letterboxed 3-member band photo (Mrs. GREEN APPLE archetype): 600x600 with white top/bottom bars.
	band := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 600; x++ {
			if y < 100 || y >= 500 {
				band.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
				continue
			}
			switch {
			case x >= 40 && x < 160:
				band.SetNRGBA(x, y, color.NRGBA{R: 220, G: 40, B: 40, A: 255})
			case x >= 240 && x < 360:
				band.SetNRGBA(x, y, color.NRGBA{R: 40, G: 185, B: 60, A: 255})
			case x >= 440 && x < 560:
				band.SetNRGBA(x, y, color.NRGBA{R: 40, G: 90, B: 220, A: 255})
			default:
				v := uint8(190 + (y*17+x*13)%50)
				band.SetNRGBA(x, y, color.NRGBA{R: v, G: v + 4, B: v + 8, A: 255})
			}
		}
	}

	// 3. 3-sided studio black-canvas portrait (美波 archetype): 600x600 black with centered textured subject.
	studio := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 600; x++ {
			if x >= 180 && x < 420 && y >= 60 {
				studio.SetNRGBA(x, y, color.NRGBA{
					R: uint8(100 + (x*7)%120),
					G: uint8(90 + (y*5)%120),
					B: uint8(110 + ((x+y)*3)%120),
					A: 255,
				})
			} else {
				studio.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
			}
		}
	}

	if got := trimLetterbox(band).Bounds(); got.Dx() != 600 || got.Dy() != 396 {
		t.Fatalf("band trimLetterbox = %v, want 600x396", got)
	}
	if got := trimLetterbox(studio).Bounds(); got.Dx() != 600 || got.Dy() != 600 {
		t.Fatalf("3-sided studio portrait was falsely trimmed to %v, want 600x600", got)
	}

	store := avatar.NewStore()
	store.Restore(map[string]avatar.Avatar{
		"logo":   {ArtistID: "logo", Image: logo},
		"band":   {ArtistID: "band", Image: band},
		"studio": {ArtistID: "studio", Image: studio},
	})
	app := New(Options{Avatars: store})

	// Logo must not replace widescreen stage card backdrops.
	if app.cardBitmap("logo", nil) != nil {
		t.Fatal("expected uniform-background logo to return nil from cardBitmap")
	}

	// Logo rendered on pale cyan card uses the soft feathered white halo portrait effect:
	// crisp dark emblem inside the solid core, white halo outside the emblem, faded to tintBG at outer corners.
	tintBG := ui.Hex("#E4F0F2")
	ttLogo := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(100, 100).Center().Background(tintBG).Children(func() {
			app.featheredAvatarView(c, "logo", "Logo", 76, 54, 0, 0, 0, 0)
		})
	}, 100, 100)
	ttLogo.Frame()
	lImg := ttLogo.Image()
	isTint := func(px color.RGBA) bool {
		return absInt(int(px.R)-0xE4) <= 6 && absInt(int(px.G)-0xF0) <= 6 && absInt(int(px.B)-0xF2) <= 6
	}
	if corner := lImg.RGBAAt(12, 12); !isTint(corner) {
		t.Fatalf("expected feathered logo outer corner faded to tintBG #E4F0F2, got %+v", corner)
	}
	if halo := lImg.RGBAAt(50, 26); halo.R < 248 || halo.G < 248 || halo.B < 248 {
		t.Fatalf("expected luminous white halo inside solid core above emblem, got %+v", halo)
	}
	if core := lImg.RGBAAt(50, 50); core.R > 60 || core.G > 60 || core.B > 60 {
		t.Fatalf("expected crisp black emblem core at center, got %+v", core)
	}

	// Wide band photo: both sidebar circular bitmap and feathered hero preserve left (red), center (green), right (blue).
	checkThreeSubjects := func(label string, fn func(c *ui.Context)) {
		t.Helper()
		tt := ui.NewTester(fn, 100, 100)
		tt.Frame()
		img := tt.Image()
		var hasRed, hasGreen, hasBlue bool
		for y := 0; y < 100; y++ {
			for x := 0; x < 100; x++ {
				px := img.RGBAAt(x, y)
				if px.R > 180 && px.G < 90 && px.B < 90 {
					hasRed = true
				}
				if px.G > 150 && px.R < 90 && px.B < 100 {
					hasGreen = true
				}
				if px.B > 180 && px.R < 90 && px.G < 130 {
					hasBlue = true
				}
			}
		}
		if !hasRed || !hasGreen || !hasBlue {
			t.Fatalf("%s cropped outer band members: red=%v green=%v blue=%v", label, hasRed, hasGreen, hasBlue)
		}
	}
	checkThreeSubjects("sidebar circle", func(c *ui.Context) {
		ui.Box(c).Size(100, 100).Center().Background(ui.Hex("#FFFEFB")).Children(func() {
			app.avatarCircleView(c, "band", "Band", 68)
		})
	})
	checkThreeSubjects("feathered hero", func(c *ui.Context) {
		ui.Box(c).Size(100, 100).Center().Background(ui.Hex("#FFFEFB")).Children(func() {
			app.featheredAvatarView(c, "band", "Band", 76, 54, 0, 0, 0, 0)
		})
	})
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestArtistsSidebarHeroScoreboardAndAliases(t *testing.T) {
	// Deduplication checks across case, width, punctuation, and primary-name duplicates.
	cases := []struct {
		ar   domain.Artist
		want []string
	}{
		{
			ar:   domain.Artist{Name: "Official髭男dism", Aliases: []string{"ヒゲダン", "Official HIGE DANdism", "OFFICIAL HIGE DANDISM", "Official Hige Dandism"}},
			want: []string{"ヒゲダン", "Official HIGE DANdism"},
		},
		{
			ar:   domain.Artist{Name: "ZUTOMAYO", Aliases: []string{"ずっと真夜中でいいのに。", "ずっと真夜中でいいのに", "ずとまよ"}},
			want: []string{"ずっと真夜中でいいのに。", "ずとまよ"},
		},
		{
			ar:   domain.Artist{Name: "Mrs. GREEN APPLE", Aliases: []string{"ミセス", "Mrs.GREEN APPLE", "ミセスグリーンアップル"}},
			want: []string{"ミセス", "ミセスグリーンアップル"},
		},
		{
			ar:   domain.Artist{Name: "なとり", Aliases: []string{"natori", "Natori"}},
			want: []string{"natori"},
		},
	}
	for _, tc := range cases {
		got := displayArtistAliases(tc.ar)
		if len(got) != len(tc.want) {
			t.Fatalf("displayArtistAliases(%q) = %v, want %v", tc.ar.Name, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("displayArtistAliases(%q)[%d] = %q, want %q", tc.ar.Name, i, got[i], tc.want[i])
			}
		}
	}

	now := time.Date(2026, 12, 29, 12, 0, 0, 0, domain.Tokyo)
	upcoming := domain.Artist{
		ID:       "kg",
		Name:     "King Gnu",
		Aliases:  []string{"キングヌー", "KING GNU", "kinggnu"},
		Followed: true,
	}
	pastOnly := domain.Artist{
		ID:       "yor",
		Name:     "ヨルシカ",
		Aliases:  []string{"Yorushika"},
		Followed: true,
	}
	cat := catalog.New(dedup.Options{Artists: []domain.Artist{upcoming, pastOnly}, Locale: "zh-Hans"})
	cat.Ingest([]domain.PublicAnnouncement{
		{
			ID:          "ann-kg",
			SourceID:    "demo",
			URL:         "https://example.com/kg",
			Title:       "King Gnu Dome Tour 2027",
			ArtistHints: []string{"King Gnu"},
			PublishedAt: now,
			FetchedAt:   now,
			RawText: `King Gnu Dome Tour 2027

2027年1月18日(月) 東京・東京ドーム

オフィシャル一次先行（抽選）
受付期間：2027年1月10日(日) 12:00〜2027年1月15日(金) 23:59`,
		},
		{
			ID:          "ann-yor",
			SourceID:    "demo",
			URL:         "https://example.com/yor",
			Title:       "ヨルシカ Tour 2026",
			ArtistHints: []string{"ヨルシカ"},
			PublishedAt: now.Add(-60 * 24 * time.Hour),
			FetchedAt:   now,
			RawText:     "ヨルシカ Tour 2026\n\n2026年10月1日(木) 東京・日本武道館",
		},
	})
	cat.Rebuild()

	app := New(Options{Config: config.Default(), Catalog: cat, Now: func() time.Time { return now }})
	app.section = SectionArtists
	app.artistID = "kg"

	tt := ui.NewTester(app.View, 1280, 820)
	tt.Frame()

	// Sidebar shows compact mono date + prefecture on the same row for upcoming artist,
	// without venue name or "暂无后续演出".
	dateR, okDate := tt.Find("2027.1.18")
	if !okDate {
		t.Fatal("expected sidebar mono date 2027.1.18 for artist with upcoming show")
	}
	prefR, okPref := tt.Find(prefLabel("東京"))
	if !okPref {
		t.Fatal("expected sidebar prefecture 東京都 beside next-show date")
	}
	if prefR.X <= dateR.X || absInt(int(prefR.Y-dateR.Y)) > 4 {
		t.Fatalf("expected prefecture right of date on same row: date=%+v pref=%+v", dateR, prefR)
	}
	if _, okVenue := tt.Find("東京ドーム"); okVenue && tt.HasText("東京ドーム") {
		if vR, _ := tt.Find("東京ドーム"); vR.X < 280 {
			t.Fatalf("expected prefecture (not venue) in sidebar, found 東京ドーム at %+v", vR)
		}
	}
	if tt.HasText(locales.ArtistNoUpcoming()) {
		t.Fatal("did not expect '暂无后续演出' copy in artists sidebar")
	}
	// Hero shows deduplicated alias pill without "别名：" prefix and without old summary line.
	if !tt.HasText("キングヌー") {
		t.Fatal("expected deduplicated alias pill キングヌー in hero")
	}
	if tt.HasText("别名：") {
		t.Fatal("did not expect legacy '别名：' prefix in hero")
	}
	if tt.HasText("场演出") || tt.HasText("轮票务未截止") {
		t.Fatal("did not expect legacy ArtistSummary line in hero")
	}
	// Split-flap scoreboard renders shows & tickets units in hero (above the legend bar).
	showsR, okShows := tt.Find(locales.StatShows(1))
	ticketsR, okTickets := tt.Find(locales.StatTickets(2))
	legendR, okLegend := tt.Find(locales.LegendLive())
	if !okShows || !okTickets || !okLegend {
		t.Fatalf("missing rects: shows=%v tickets=%v legend=%v", okShows, okTickets, okLegend)
	}
	if !(showsR.Y < legendR.Y && ticketsR.Y < legendR.Y) {
		t.Fatalf("expected hero scoreboard above legend bar: showsY=%v ticketsY=%v legendY=%v", showsR.Y, ticketsR.Y, legendR.Y)
	}
}
