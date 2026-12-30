package views

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/locales"
)

func TestSettingsImageCache(t *testing.T) {
	defer i18n.SetLocaleFunc(nil)
	for _, tc := range []struct {
		tag  string
		w, h int
	}{
		{"zh-Hans", 1440, 900},
		{"ja", 1100, 680},
		{"en", 820, 680},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			i18n.SetLocaleFunc(func() string { return tc.tag })
			// Synthetic totals and empty cache paths keep this independent of the user's files.
			app := New(Options{Locale: tc.tag, Go: func(fn func()) { fn() }})
			app.section, app.settingsTab = SectionSettings, settingsTabData
			app.imageCache = imageCacheState{Avatars: 4_200_000, Brands: 11_600_000, Wall: 23_800_000, Ready: true}
			tt := ui.NewTester(app.View, tc.w, tc.h)
			if os.Getenv("LIVE_CALENDAR_IMAGE_CACHE_SHOTS") == "" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			}
			tt.SetLocale(tc.tag)
			tt.Frame()
			tt.Advance(450 * time.Millisecond)
			check := func(labels ...string) {
				t.Helper()
				tt.Frame()
				for _, label := range labels {
					if !tt.HasText(label) {
						t.Fatalf("missing %q in %v", label, tt.Texts())
					}
				}
			}
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			shot := func(name string) {
				t.Helper()
				if dir := os.Getenv("LIVE_CALENDAR_IMAGE_CACHE_SHOTS"); dir != "" {
					tt.Advance(400 * time.Millisecond)
					if err := savePNG(filepath.Join(dir, tc.tag+"-"+name+".png"), tt.Image()); err != nil {
						t.Fatal(err)
					}
				}
			}
			check(locales.SettingsImageCache(), locales.SettingsAvatars(), locales.SettingsImageCacheBrands(),
				locales.SettingsImageCacheWall(), "4.2 MB", "11.6 MB", "23.8 MB", "39.6 MB")
			for _, pair := range [][2]string{
				{locales.SettingsAvatars(), "4.2 MB"},
				{locales.SettingsImageCacheBrands(), "11.6 MB"},
				{locales.SettingsImageCacheWall(), "23.8 MB"},
			} {
				label, hasLabel := tt.Find(pair[0])
				size, hasSize := tt.Find(pair[1])
				gap := size.X - (label.X + label.W)
				dy := size.Y + size.H/2 - (label.Y + label.H/2)
				if !hasLabel || !hasSize || gap < 3 || gap > 12 || dy < -2 || dy > 2 || size.X+size.W > float32(tc.w) {
					t.Errorf("expected %q beside %q, got size %+v and label %+v", pair[1], pair[0], size, label)
				}
			}
			shot("before")
			click(locales.SettingsImageCacheClear())
			check(locales.SettingsImageCacheExplanation(), locales.SettingsImageCacheConfirm())
			shot("confirm")
			if tc.tag == "zh-Hans" {
				click(locales.CommonCancel())
				check(locales.SettingsImageCacheClear(), "39.6 MB")
				click(locales.SettingsImageCacheClear())
				tt.Key(0, ui.KeyEscape)
				check(locales.SettingsImageCacheClear(), "39.6 MB")
				click(locales.SettingsImageCacheClear())
			}
			click(locales.SettingsImageCacheConfirm())
			check(locales.SettingsImageCacheCleared(), "0 B")
			shot("after")
			if !app.imageCache.Cleared || app.imageCache.Total() != 0 {
				t.Fatalf("cache after confirmation = %+v", app.imageCache)
			}
			r, ok := tt.Find(locales.SettingsImageCacheClear())
			if !ok {
				t.Fatal("empty cache should keep the disabled action visible")
			}
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			if tt.HasText(locales.SettingsImageCacheConfirm()) {
				t.Fatal("empty cache should not open confirmation")
			}
		})
	}
}

func TestSettingsImageCacheFeedback(t *testing.T) {
	app := New(Options{})
	tt := ui.NewTester(app.settingsImageCache, 430, 260)
	for _, tc := range []struct {
		state imageCacheState
		want  string
	}{
		{imageCacheState{}, locales.SettingsImageCacheReading()},
		{imageCacheState{Failed: true}, locales.SettingsImageCacheUnavailable()},
		{imageCacheState{Ready: true, Busy: true, Wall: 960}, locales.SettingsImageCacheClearing()},
		{imageCacheState{Ready: true, Failed: true, Wall: 960}, locales.SettingsImageCacheFailed()},
	} {
		app.imageCache = tc.state
		tt.Frame()
		if !tt.HasText(tc.want) {
			t.Fatalf("state %+v missing %q in %v", tc.state, tc.want, tt.Texts())
		}
	}
	if err := tt.Click(locales.SettingsImageCacheClear()); err != nil || !tt.HasText(locales.SettingsImageCacheConfirm()) {
		t.Fatalf("failed clear should allow a retry: %v, %v", err, tt.Texts())
	}
}
