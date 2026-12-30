package config

import (
	"fmt"
	"slices"
)

// Locales are the interface languages the app ships, the source first. An
// empty tag in locale.json means following the system's language.
var Locales = []string{"zh-Hans", "ja", "en"}

// LocalePath is the file of the chosen interface language. It sits next to
// the user's sources.yaml; MyGo keeps its own copy of the locale too, but
// cannot tell whether the user chose a language or the system.
func LocalePath() (string, error) {
	return dataPath("locale.json")
}

type localeFile struct {
	Locale string `json:"locale"`
}

// LoadLocale reads the chosen interface language; a missing file or an
// empty tag means following the system.
func LoadLocale() (string, error) {
	p, err := LocalePath()
	if err != nil {
		return "", err
	}
	var f localeFile
	if err := readJSON(p, &f); err != nil {
		return "", err
	}
	if f.Locale != "" && !ValidLocale(f.Locale) {
		return "", fmt.Errorf("locale.json: unknown language %q", f.Locale)
	}
	return f.Locale, nil
}

// SaveLocale writes the chosen interface language; "" follows the system.
func SaveLocale(tag string) error {
	if tag != "" && !ValidLocale(tag) {
		return fmt.Errorf("unknown language %q", tag)
	}
	p, err := LocalePath()
	if err != nil {
		return err
	}
	return writeJSON(p, localeFile{Locale: tag})
}

// ValidLocale reports whether tag is one of the app's interface languages.
func ValidLocale(tag string) bool {
	return slices.Contains(Locales, tag)
}
