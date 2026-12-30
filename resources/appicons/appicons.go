// Package appicons holds the app icons the user can choose in 设置: a
// thumbnail of each for the settings row, and the images the running
// platform shows (see the darwin and windows files). They are embedded so
// the app carries them; internal/appicon applies them.
package appicons

import "embed"

// Keep the existing preference keys and Windows shortcut filenames across
// the artwork change. Default is also the bundle icon (resources/icon.png).
const (
	Default = "default"
	Chorus  = "spotlight-live10"
	Ticket  = "ticket-square"
	Showday = "spotlight-calendar"
)

// Keys follows the artwork order: Wink, Chorus, Ticket, Show Day.
var Keys = []string{Default, Chorus, Ticket, Showday}

//go:embed thumbs/*.png
var thumbs embed.FS

// Known reports whether key names one of the icons.
func Known(key string) bool {
	for _, k := range Keys {
		if k == key {
			return true
		}
	}
	return false
}

// Normalize returns key if it names an icon, and Default otherwise: a key
// of an icon a later version dropped falls back to the built-in one.
func Normalize(key string) string {
	if Known(key) {
		return key
	}
	return Default
}

// Thumb is the 144-px tile for the settings card, without the transparent margin.
func Thumb(key string) []byte {
	b, _ := thumbs.ReadFile("thumbs/" + Normalize(key) + ".png")
	return b
}
