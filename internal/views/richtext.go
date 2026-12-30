package views

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
)

// settingsValue is the secondary text on the right of a settings row, its
// `file names` and `keys` in monospace.
func settingsValue(c *ui.Context, s string) ui.Element {
	return codeText(c, s, theme.FontBody).TextColor(theme.TextSecondary).LineHeight(theme.LineBody).Grow(1).Shrink(1)
}

// codeText is a text whose `backquoted` runs are code: a file name, a
// key, a shortcut, set in monospace on a light tint.
func codeText(c *ui.Context, s string, size float32) ui.Element {
	return codeTextSize(c, s, size, size-1)
}

// codeTextSize is codeText with the size of the code runs given.
func codeTextSize(c *ui.Context, s string, size, codeSize float32) ui.Element {
	parts := strings.Split(s, "`")
	spans := make([]ui.Span, 0, len(parts))
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i%2 == 0 {
			spans = append(spans, ui.Span{Text: p})
			continue
		}
		// A keystroke reads as keys: its glyphs set apart, a size above the
		// words around it. A file name or a key of a file keeps its size.
		text, spanSize := p, codeSize
		if isKeys(p) {
			text, spanSize = spacedKeys(p), size+1
		}
		// An empty inline object on each side keeps the tint off the words
		// around it.
		gap := ui.Span{Text: "￼", ObjectWidth: 4, ObjectHeight: 1}
		spans = append(spans, gap, ui.Span{Text: text, Font: theme.FontMono, Size: spanSize,
			Color: theme.InkCharcoal, Background: theme.MistGray.Alpha(0.45), Radius: theme.RadiusXS}, gap)
	}
	return ui.RichText(c, spans...).FontSize(size)
}
