package views

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/nativeglass"
	"livedoki/locales"
)

func TestSettingsPathsAreLiteralAndCopyable(t *testing.T) {
	for _, path := range []string{
		"/Applications/My Apps/LiveDoki.app",
		"/Users/test/Library/Application Support/Live Calendar/pins.json",
		"C:\\Users\\test+name\\AppData\\Roaming\\LiveDoki\\cache.json",
		"/Users/test/work/`backup`/sources.yaml",
		config.Embedded, "",
	} {
		tt := ui.NewTester(func(c *ui.Context) {
			settingPathRow(c, "test-path", locales.SettingsConfigFile(), "", path)
		}, 395, 180)
		tt.Frame()
		if path == config.Embedded || path == "" {
			if _, ok := tt.Find(locales.SettingsCopyPath()); ok {
				t.Fatalf("non-file %q has a copy control", path)
			}
			continue
		}
		if !tt.HasText(path) {
			t.Fatalf("path text changed: %v", tt.Texts())
		}
		if err := tt.Click(locales.SettingsCopyPath()); err != nil || tt.Clipboard() != path {
			t.Fatalf("copy %q = %q, %v", path, tt.Clipboard(), err)
		}
	}
}

func TestFallbackGlassStatusAndSystemOverride(t *testing.T) {
	app := New(Options{MaterialPref: config.MaterialGlass, SyncGlass: func([]nativeglass.Surface) {
		t.Fatal("unavailable native host should not be called")
	}})
	app.section, app.settingsTab = SectionSettings, settingsTabAppearance
	tt := ui.NewTester(app.View, 1100, 720)
	check := func(want string) {
		t.Helper()
		tt.Frame()
		if !tt.HasText(want) {
			t.Fatalf("missing material status %q in %v", want, tt.Texts())
		}
	}
	check(locales.SettingsMaterialFallback())
	app.SetMaterialMode(config.MaterialPaper)
	check(locales.SettingsMaterialSolid())
	app.SetMaterialMode(config.MaterialGlass)
	app.SetReduceTransparency(true)
	check(locales.SettingsMaterialReduced())
	app.SetReduceTransparency(false)
	check(locales.SettingsMaterialFallback())
	if app.materialPref != config.MaterialGlass {
		t.Fatal("the system override changed the user preference")
	}
}

func TestDataFolderAbbreviatesOnlyFilesInActiveProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := filepath.Join(t.TempDir(), "Live Calendar")
	cache := filepath.Join(root, "cache.json")
	app := New(Options{CachePath: cache, InstallPath: filepath.Join(t.TempDir(), "LiveDoki.app")})
	if got := app.dataFolder(); got != root {
		t.Fatalf("data folder = %q, want %q", got, root)
	}
	for _, tc := range []struct {
		path, label string
		folder      bool
	}{
		{root, root, true},
		{cache, "cache.json", false},
		{filepath.Join(root, "tour", "sources.yaml"), filepath.Join("tour", "sources.yaml"), false},
		{root + "-backup", root + "-backup", false},
		{app.opt.InstallPath, app.opt.InstallPath, false},
	} {
		if got, folder := displayPath(root, tc.path); got != tc.label || folder != tc.folder {
			t.Fatalf("displayPath(%q, %q) = %q, %t", root, tc.path, got, folder)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			settingPathRow(c, "file", locales.SettingsDataStorage(), root, tc.path)
		}, 460, 200)
		tt.Frame()
		if !tt.HasText(tc.label) {
			t.Fatalf("missing %q in %v", tc.label, tt.Texts())
		}
		if err := tt.Click(locales.SettingsCopyPath()); err != nil || tt.Clipboard() != tc.path {
			t.Fatalf("copy %q = %q, %v", tc.label, tt.Clipboard(), err)
		}
	}
}

func TestSettingPathKeepsFilename(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := filepath.Join(home, "Library", "Application Support", "LiveDoki")
	if got, folder := displayPath(root, root); !folder || got != filepath.Join("~", "Library", "Application Support", "LiveDoki") {
		t.Fatalf("unexpected folder label %q", got)
	}
	fits := func(text string) bool { return len([]rune(text)) <= 22 }
	for _, path := range []string{
		"/var/folders/temporary/long/dev-home/demo.yaml",
		"C:\\Users\\test\\AppData\\Roaming\\LiveDoki\\demo.yaml",
	} {
		if got := fitSettingPath(path, fits); !fits(got) || !strings.Contains(got, "…") || !strings.HasSuffix(got, "demo.yaml") {
			t.Errorf("abbreviated %q to %q", path, got)
		}
	}
	if got := fitSettingPath(strings.Repeat("音楽", 45)+".yaml", fits); !fits(got) || !strings.HasSuffix(got, ".yaml") {
		t.Errorf("long filename lost its extension: %q", got)
	}
}
