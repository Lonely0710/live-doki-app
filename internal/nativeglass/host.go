// Package nativeglass manages macOS 26+ AppKit NSGlassEffectView panes
// placed beneath MyGo's transparent native UI surface. On older macOS,
// Windows, Linux, and headless tests it becomes a no-op so callers fall back
// cleanly to solid surfaces.
package nativeglass

import "github.com/egoist/mygo/ui"

// Style mirrors NSGlassEffectViewStyle.
type Style uintptr

const (
	// Regular is AppKit's regular Liquid Glass material (style 0).
	Regular Style = 0
	// Clear is AppKit's clear Liquid Glass material (style 1).
	Clear Style = 1
)

// Surface describes one native glass pane aligned to a committed MyGo rect.
type Surface struct {
	Key     string
	Rect    ui.Rect // committed bounds in MyGo surface DIPs (top-left origin)
	Radius  float32
	Tint    ui.Color // optional sRGB tint (zero clears tint)
	Visible bool
}
