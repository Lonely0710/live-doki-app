package views

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

func TestSettingsAppIcons(t *testing.T) {
	choices := []string{appicons.Default, appicons.Chorus, appicons.Ticket, appicons.Showday}
	if len(appicons.Keys) != len(choices) {
		t.Fatalf("unexpected icon choices %v", appicons.Keys)
	}
	var saved string
	app := New(Options{SetAppIcon: func(key string, done func(error)) {
		saved = key
		done(nil)
	}})
	if app.appIcon != appicons.Default {
		t.Fatalf("initial icon = %q", app.appIcon)
	}
	tt := ui.NewTester(app.View, theme.MinWidth, theme.MinHeight)
	if err := tt.Click(locales.NavSettings()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(locales.SettingsGroupAppearance()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for i, key := range choices {
		if appicons.Keys[i] != key || app.iconThumbs[key] == nil {
			t.Fatalf("missing or misplaced icon %q", key)
		}
	}
	// Pick each alternate and then restore the bundle icon.
	for _, key := range []string{appicons.Chorus, appicons.Ticket, appicons.Showday, appicons.Default} {
		if err := tt.Click(appIconName(key)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if app.appIcon != key || saved != key || app.appIconFailed {
			t.Fatalf("clicked %q, selected %q, saved %q", key, app.appIcon, saved)
		}
		if restored := New(Options{AppIcon: saved}); restored.appIcon != key {
			t.Fatalf("restoring %q selected %q", saved, restored.appIcon)
		}
	}
}

func TestAppIconGridStableAcrossSelection(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.appIconGrid, 704, 190)
	tt.SetScale(2)
	tt.Frame()
	tiles := make(map[string]ui.Rect)
	for _, key := range appicons.Keys {
		r, ok := tt.Find(appIconName(key))
		if !ok {
			t.Fatal("missing tile", key)
		}
		if first := tiles[appicons.Default]; first.W > 0 && (r.Y != first.Y || r.W != first.W || r.H != first.H) {
			t.Fatalf("unequal icon tiles: %v, %v", first, r)
		}
		tiles[key] = r
	}
	check := func() {
		t.Helper()
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		for key, want := range tiles {
			if got, ok := tt.Find(appIconName(key)); !ok || got != want {
				t.Fatalf("tile %q moved from %v to %v", key, want, got)
			}
		}
	}
	for _, key := range appicons.Keys {
		r := tiles[key]
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		check()
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		check()
		if app.appIcon != key {
			t.Fatal("failed to select", key)
		}
	}
}
