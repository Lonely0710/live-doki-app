package views

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/theme"
	"livedoki/locales"
)

//go:embed uniguri-folder.png
var folderPNG []byte

var folderIcon = sync.OnceValue(func() *ui.Bitmap {
	b, err := ui.DecodeBitmap(folderPNG)
	if err != nil {
		panic(err)
	}
	return b
})

// Derive the root from a file in the active profile. The configuration
// can be embedded or overridden independently of the storage directory.
func (a *App) dataFolder() string {
	for _, path := range []string{a.opt.CachePath, a.opt.PinsPath, a.opt.AvatarCachePath} {
		if filepath.IsAbs(path) {
			return filepath.Dir(path)
		}
	}
	return ""
}

// Show the folder once. Only descendants of the active profile can be
// presented relative to it. The configuration may live elsewhere.
func displayPath(root, path string) (string, bool) {
	if root != "" && path != root {
		if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) && rel != "." {
			return rel, false
		}
	}
	text := path
	if home, err := os.UserHomeDir(); err == nil {
		if rel, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(rel) {
			text = filepath.Join("~", rel)
		}
	}
	return text, root != "" && path == root
}

// Drop whole parent directories first. Keep the file extension even if
// the last component alone is too wide.
func fitSettingPath(text string, fits func(string) bool) string {
	if fits(text) {
		return text
	}
	if first := strings.IndexAny(text, "/\\"); first >= 0 {
		prefix := text[:first+1] + "…"
		for i := first + 1; i < len(text); i++ {
			if text[i] == '/' || text[i] == '\\' {
				if candidate := prefix + text[i:]; fits(candidate) {
					return candidate
				}
			}
		}
		text = text[strings.LastIndexAny(text, "/\\")+1:]
		if fits("…" + text) {
			return "…" + text
		}
	}
	name := []rune(text)
	lo, hi := 0, len(name)
	short := func(n int) string { return string(name[:n/2]) + "…" + string(name[len(name)-(n+1)/2:]) }
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(short(mid)) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return short(lo)
}

// Keep the label and copy control visible even at the minimum window width.
// The displayed abbreviation never goes to the clipboard.
func settingPathRow(c *ui.Context, key, title, root, path string) {
	if path == "" {
		settingValueRow(c, title, locales.SettingsStatusUnavailable(), nil)
		return
	}
	if path == config.Embedded {
		settingValueRow(c, title, locales.SourcesDefaultConfig(), nil)
		return
	}
	text, folder := displayPath(root, path)
	ui.Row(c).FillWidth().MinHeight(46).Padding(9, 18).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(theme.FontBody).FontWeight(theme.WeightMedium).
			TextColor(theme.InkCharcoal).Shrink(0).SingleLine()
		value := ui.Row(c.Key(key + "-value")).Grow(1).Shrink(1).MinWidth(0).Justify(ui.End).AlignItems(ui.Center).Gap(5).Tooltip(path)
		width := value.LayoutBounds().W
		value.Children(func() {
			if folder {
				ui.Image(c, folderIcon()).Size(28, 24).Fit(ui.Contain).Shrink(0).
					Role(ui.RoleImage).Label(root).Tooltip(path)
				width -= 28 + 5
			}
			if width > 0 {
				text = fitSettingPath(text, func(s string) bool {
					w, _ := c.MeasureText(0, ui.Span{Text: s, Font: theme.FontMono, Size: theme.FontCaption})
					return w <= width-2
				})
			}
			ui.Text(c, text).Font(theme.FontMono).FontSize(theme.FontCaption).
				TextColor(theme.TextSecondary).TextAlign(ui.End).Shrink(1).MinWidth(0).
				SingleLine().Label(path).Tooltip(path)
		})
		copyButton(c, key, locales.SettingsCopyPath(), path, btnSM)
	})
}
