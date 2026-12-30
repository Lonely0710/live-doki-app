package views

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func TestNavigationArtwork(t *testing.T) {
	for _, item := range append(navItems, footerItems...) {
		if icons.NavName(item.id) == "" {
			t.Errorf("missing Jelly icon for %s", item.id)
		}
	}
}

func TestSharedControls(t *testing.T) {
	previous := theme.WeekStart
	theme.WeekStart = time.Monday
	defer func() { theme.WeekStart = previous }()
	saved := time.Monday
	applied := ""
	app := New(Options{SetWeekStart: func(w time.Weekday) error { saved = w; return nil }, SetLocale: func(lang string) { applied = lang }})
	tt := ui.NewTester(app.View, 1280, 900)
	click := func(text string) {
		t.Helper()
		if err := tt.Click(text); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		tt.Frame()
	}
	click(locales.NavMap())
	if app.mapScope != ScopeUpcoming {
		t.Fatal("map should open on upcoming shows")
	}
	click(locales.ScopePast())
	if app.mapScope != ScopePast || app.scope != ScopeAll {
		t.Fatal("map scope changed the calendar filter")
	}
	click(locales.NavSettings())
	click(locales.WeekdayLongSun())
	if saved != time.Sunday || theme.WeekStart != saved {
		t.Fatal("week start was not applied and saved")
	}
	click(locales.LangFollowSystem())
	click(i18n.Autonym("ja"))
	if applied != "ja" || app.langChoice != applied {
		t.Fatalf("language not applied: %q / %q", applied, app.langChoice)
	}
	click(locales.SettingsGroupData())
	click(locales.SettingsPrinciples())
	if !app.principlesOpen {
		t.Fatal("data principles did not expand")
	}
	click(locales.NavSources())
	click(locales.SourcesAdd())
	click(sourceKindLabel(sourceKindIDs[1]))
	if app.sourceForm.kind != sourceKindIDs[1] {
		t.Fatal("source type was not updated")
	}
	click(locales.NavCalendar())
	click(locales.ToolbarViewLabel(modeLabel(ModeWeek), viewShortcut(int(ModeWeek))))
	if app.mode != int(ModeWeek) {
		t.Fatal("failed to switch to week view")
	}
	tt.Key(ui.Cmd, ui.Key1)
	tt.Frame()
	if app.mode != int(ModeMonth) {
		t.Fatal("failed to restore month view by shortcut")
	}
}

func TestMarkerRolloverAndBoard(t *testing.T) {
	now := time.Date(2026, 12, 31, 14, 59, 59, 0, time.UTC)
	app := New(Options{Now: func() time.Time { return now }})
	entry := domain.Entry{Kind: domain.EntryLotteryOpen, Date: domain.Date{Year: 2027, Month: 1, Day: 1}}
	future := app.entryPalette(entry)
	now = now.Add(time.Second)
	current := app.entryPalette(entry)
	now = now.Add(24 * time.Hour)
	past := app.entryPalette(entry)
	if future.Tint == current.Tint || current.Tint == past.Tint || past.Accent.R != past.Accent.G {
		t.Fatal("date emphasis did not roll over at Tokyo midnight")
	}
	if flipBoardWidth("0") != 14 || flipBoardWidth("123") != 46 {
		t.Fatal("number board measurement does not match the original tiles")
	}
}

func TestSettingsNavigationAndPopups(t *testing.T) {
	applied := ""
	app := New(Options{SetLocale: func(id string) { applied = id }})
	tt := ui.NewTester(app.View, theme.MinWidth, theme.MinHeight)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	click(locales.NavSettings())
	click(locales.LangFollowSystem())
	click(i18n.Autonym("ja"))
	if applied != "ja" || app.langChoice != "ja" {
		t.Fatalf("language selection did not commit: %q, %q", applied, app.langChoice)
	}
	for _, section := range []Section{SectionCalendar, SectionMap, SectionArtists, SectionSources} {
		app.section = section
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyComma)
		tt.Frame()
		if app.section != SectionSettings {
			t.Fatalf("settings unavailable from %v", section)
		}
	}
	click(locales.NavSources())
	click(locales.SourcesAdd())
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("add source should focus URL")
	}
	tt.Type("https://example.org")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.sourceForm.open || app.sourceForm.url != "https://example.org" {
		t.Fatalf("cancelled source form lost its draft: %v", app.sourceForm)
	}
}

func TestFilterPanel(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.View, theme.MinWidth, theme.MinHeight)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	tt.Frame()
	click(locales.ToolbarFilter())
	click(locales.FilterChanged())
	if !app.onlyChanged {
		t.Fatal("changed checkbox ineffective")
	}
	src := app.opt.Scheduler.Statuses()[0].Config
	click(src.DisplayName(lang()))
	if !*app.sourceOff[src.ID] {
		t.Fatal("source did not toggle")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if *app.sourceOff[src.ID] {
		t.Fatal("source did not toggle with space")
	}
	click(regionLabel(allRegions))
	click(regionLabel("kanto"))
	if app.region != "kanto" || !app.filterOpen {
		t.Fatalf("nested selector did not keep filter: %v, %v", app.region, app.filterOpen)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.filterOpen {
		t.Fatal("Escape did not dismiss filter")
	}
	app.scope = ScopePast
	app.navigate("map")
	app.mapScope = MapAll
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	click(locales.ToolbarFilter())
	click(locales.FilterReset())
	if app.filtersActive() || app.mapScope != MapUpcoming || app.scope != ScopePast {
		t.Fatal("reset leaked between date scopes")
	}
}

func TestRemovalRequiresExplicitConfirmation(t *testing.T) {
	open, removed := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		if confirmRemoval(c, &open, "example") {
			removed = true
		}
	}, 680, 460)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if open || removed {
		t.Fatal("default action should cancel")
	}
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open || removed {
		t.Fatal("escape should cancel")
	}
	open = true
	tt.Frame()
	if err := tt.Click(locales.CommonDelete()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if open || !removed {
		t.Fatal("explicit confirmation ignored")
	}
}

func TestCalendarUsesArtistPigment(t *testing.T) {
	now := time.Date(2026, 10, 21, 12, 0, 0, 0, domain.Tokyo)
	app := New(Options{Catalog: demoCatalog(t, now), Now: func() time.Time { return now }})
	for _, e := range app.snap.Entries {
		id, _ := app.entryArtist(e)
		if id == "" || e.Kind != domain.EntryLive {
			continue
		}
		e.Date, e.Status = app.today(), ""
		for _, color := range []ui.Color{ui.Hex("#212329"), ui.Hex("#999999"), ui.Hex("#BE3571")} {
			app.colors[id] = color
			for _, d := range []domain.Date{app.today(), app.today().AddDays(1)} {
				e.Date = d
				want := theme.CalendarPalette(color, d, app.today())
				if d == app.today() {
					want = theme.TodayLive(color)
				}
				if p := app.entryPalette(e); p != want || p.Base != color {
					t.Fatalf("artist %q on %v got %v, want %v", id, d, p, want)
				}
			}
		}
		return
	}
	t.Fatal("demo data missing live artist")
}

func TestTodayKeepsStatusColors(t *testing.T) {
	app := New(Options{})
	today := app.today()
	for _, e := range []domain.Entry{
		{Kind: domain.EntryLive, Status: domain.StatusCancelled},
		{Kind: domain.EntryLive, Status: domain.StatusPostponed},
		{Kind: domain.EntryLotteryOpen}, {Kind: domain.EntryLotteryClose},
		{Kind: domain.EntryResult}, {Kind: domain.EntrySaleOpen},
	} {
		e.Date = today
		want := theme.CalendarPalette(theme.KindColor(e.Kind, e.Status), today, today)
		if app.entryPalette(e) != want {
			t.Errorf("unexpected emphasis on %v %v", e.Kind, e.Status)
		}
	}
}

func TestDeadlineReminderChoice(t *testing.T) {
	saved := -1
	app := New(Options{SetReminderDays: func(days int) error { saved = days; return nil }})
	app.section = SectionSettings
	tt := ui.NewTester(app.View, theme.MinWidth, theme.MinHeight)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if !tt.HasText(locales.SettingsDeadlines()) || !tt.HasText(locales.SettingsDeadlinesValue(3)) {
		t.Fatal("General should default to three days")
	}
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	prev := locales.SettingsDeadlinesValue(3)
	for _, tc := range []struct {
		label string
		days  int
	}{
		{locales.SettingsDeadlinesOff(), 0},
		{locales.SettingsDeadlinesValue(1), 1},
		{locales.SettingsDeadlinesValue(7), 7},
		{locales.SettingsDeadlinesValue(3), 3},
	} {
		click(prev)
		click(tc.label)
		if saved != tc.days || app.reminderDays != tc.days || !tt.HasText(tc.label) {
			t.Fatalf("selected %q, got %d days, saved %d", tc.label, app.reminderDays, saved)
		}
		prev = tc.label
	}
	click(locales.SettingsGroupData())
	if app.settingsTab != settingsTabData || tt.HasText(locales.SettingsDeadlines()) {
		t.Fatal("Data & sync should no longer show reminder controls")
	}
}

func TestSelectionKeepsContentInPlace(t *testing.T) {
	app := New(Options{})
	live := domain.Entry{ID: "live", Kind: domain.EntryLive, Date: app.today(), Title: "Live"}
	ticket := domain.Entry{ID: live.ID, Kind: domain.EntryLotteryClose, Date: app.today(), Title: "Ticket"}
	month := artistMonthBucket{Year: live.Date.Year, Month: live.Date.Month}
	active := false
	for _, tc := range []struct {
		name string
		view func(*ui.Context)
	}{
		{"month", func(c *ui.Context) {
			app.artistMiniCalendarCard(c, "demo", theme.Artist(theme.LiveCoral), month, active, 220, weekdayHeaders())
		}},
		{"map", func(c *ui.Context) { app.mapShowCard(c, live, "", true) }},
		{"day live", func(c *ui.Context) { app.dayLiveCard(c, live) }},
		{"day ticket", func(c *ui.Context) { app.dayTicketRow(c, ticket) }},
		{"list", func(c *ui.Context) { app.entryRow(c, live) }},
		{"live chip", func(c *ui.Context) { app.liveChip(c, live, true) }},
		{"ticket chip", func(c *ui.Context) { app.chip(c, ticket, false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, app.entryID = false, ""
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).FillWidth().Children(func() { tc.view(c) })
			}, 440, 270)
			tt.Frame()
			before := map[string]ui.Rect{}
			for _, label := range tt.Texts() {
				if r, ok := tt.Find(label); ok {
					before[label] = r
				}
			}
			if len(before) == 0 {
				t.Fatal("no visible labels")
			}
			active, app.entryID = true, live.ID
			tt.Frame()
			for label, want := range before {
				if got, ok := tt.Find(label); !ok || got != want {
					t.Errorf("selection moved %q from %v to %v", label, want, got)
				}
			}
		})
	}
}
