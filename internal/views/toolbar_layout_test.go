package views

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/locales"
)

func TestCollapsedToolbarFitsWindowControls(t *testing.T) {
	now := time.Date(2026, 10, 21, 21, 29, 0, 0, domain.Tokyo)
	for _, tag := range []string{"zh-Hans", "ja", "en"} {
		for _, tc := range []struct {
			name string
			bar  ui.TitleBar
		}{
			{"windows", ui.TitleBar{Height: theme.TitleBarHeight, Right: 3 * 46}},
			{"macOS", ui.TitleBar{Height: theme.TitleBarHeight, Left: 74}},
		} {
			t.Run(tag+"/"+tc.name, func(t *testing.T) {
				i18n.SetLocaleFunc(func() string { return tag })
				defer i18n.SetLocaleFunc(nil)
				// An unknown adapter triggers a sync failure without network I/O.
				cfg := config.Config{Sources: []domain.SourceConfig{
					{ID: "demo", Kind: domain.SourceDemo, Enabled: true},
					{ID: "offline", Kind: "unavailable", Enabled: true},
				}}
				app := New(Options{
					Config: cfg, Catalog: demoCatalog(t, now), Now: func() time.Time { return now },
					Locale: tag, NativeGlass: tc.bar.Left > 0,
				})
				app.opt.Scheduler.RunOnce(t.Context(), "offline")
				app.sideWidth = 340
				var nav, due, search, actions ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					app.View(c)
					nav, due = app.glassNav.Bounds(c), app.glassDeadlines.Bounds(c)
					search, actions = app.glassSearch.Bounds(c), app.glassActions.Bounds(c)
				}, theme.MinWidth, theme.MinHeight)
				tt.SetTitleBar(tc.bar)
				tt.SetLocale(tag)
				tt.Frame()
				if app.opt.Scheduler.Summary().Failed == 0 || len(app.upcomingDeadlines(0)) == 0 {
					t.Fatal("fixture must show both failure and deadline badges")
				}
				app.sideHide = true
				start := tt.Now()
				for _, delta := range []time.Duration{0, 80 * time.Millisecond, 240 * time.Millisecond} {
					tt.Advance(delta)
					tt.Frame()
					tt.Frame() // Read the preceding frame's committed handles.
					elapsed := tt.Now().Sub(start)
					r, ok := tt.Find(locales.ToolbarInspectorShow(inspectorShortcut))
					if !ok || r.W < theme.ControlH-1 || r.X+r.W > theme.MinWidth-tc.bar.Right {
						t.Errorf("inspector missing or outside toolbar at %v", elapsed)
					}
					if nav.X < tc.bar.Left || nav.X+nav.W > due.X || due.X+due.W > search.X || search.W < toolbarSearchMin ||
						search.X+search.W > actions.X || actions.X+actions.W > theme.MinWidth-tc.bar.Right {
						t.Errorf("toolbar panes overlap at %v: nav=%v deadlines=%v search=%v actions=%v", elapsed, nav, due, search, actions)
					}
				}
				if err := tt.Click(locales.NavMap()); err != nil {
					t.Fatal(err)
				}
				if app.section != SectionMap {
					t.Fatal("collapsed map control did not navigate")
				}
				tt.Key(ui.Cmd, ui.KeyF)
				tt.Type("x")
				if app.query != "x" {
					t.Fatal("compact search field did not accept input")
				}
				tt.Key(0, ui.KeyEscape)
				if err := tt.Click(locales.NavSources()); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find(locales.SourcesAdd()); !ok {
					t.Fatal("source action unexpectedly moved into overflow")
				}
				tt.SetSize(1440, theme.WindowHeight)
				app.navigate("calendar")
				tt.Frame()
				tt.Frame()
				if search.W != toolbarSearchPreferred {
					t.Errorf("wide search width = %.1f, want %d", search.W, toolbarSearchPreferred)
				}
			})
		}
	}
}
