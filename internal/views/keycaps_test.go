package views

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/locales"
)

func TestKeycapRowSeparatesChordsAndRanges(t *testing.T) {
	for _, tc := range []struct {
		keys string
		want []string
	}{
		{"Ctrl+← / Ctrl+→", []string{"Ctrl", "←", "/", "Ctrl", "→"}},
		{"Ctrl+1 – 4", []string{"Ctrl", "1", "–", "4"}},
		{"Alt+F4", []string{"Alt", "F4"}},
		{"⌘ ← / ⌘ →", []string{"⌘", "←", "/", "⌘", "→"}},
	} {
		tt := ui.NewTester(func(c *ui.Context) { keycapRow(c, tc.keys) }, 300, 40)
		tt.Frame()
		if got := tt.Texts(); !slices.Equal(got, tc.want) {
			t.Errorf("keys %q rendered as %q, want %q", tc.keys, got, tc.want)
		}
	}
}

func TestSettingsMenuBarKeycaps(t *testing.T) {
	original := isDarwin
	defer func() {
		isDarwin = original
		i18n.SetLocaleFunc(nil)
	}()
	for _, tag := range []string{"zh-Hans", "ja", "en"} {
		i18n.SetLocaleFunc(func() string { return tag })
		app := New(Options{})
		app.InitLocale(tag)
		isDarwin = true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Gap(18).Children(func() { app.settingsGeneralTab(c) })
		}, 630, 520)
		tt.SetLocale(tag)
		tt.Frame()
		before, after, ok := strings.Cut(locales.SettingsMenuBarValue("|"), "|")
		prefix, hasPrefix := tt.Find(strings.TrimSpace(before))
		cmd, hasCmd := tt.Find("⌘")
		q, hasQ := tt.Find("Q")
		suffix, hasSuffix := tt.Find(strings.TrimSpace(after))
		if !ok || !hasPrefix || !hasCmd || !hasQ || !hasSuffix ||
			prefix.X+prefix.W > cmd.X || cmd.X+cmd.W > q.X || q.X+q.W > suffix.X || cmd.Y != q.Y {
			t.Errorf("%s: expected separate ⌘ and Q in the localized menu bar description, got %q", tag, tt.Texts())
		}

		isDarwin = false
		tt.Frame()
		if tt.HasText("⌘") || slices.Contains(tt.Texts(), "Q") || !tt.HasText(locales.SettingsTrayValue()) {
			t.Errorf("%s: expected the tray description without macOS shortcuts, got %q", tag, tt.Texts())
		}
	}
}
