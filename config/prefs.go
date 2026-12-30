package config

import (
	"fmt"
	"time"
)

// The first column of the calendar's week, as prefs.json spells it.
const (
	WeekStartMonday = "mon" // the default
	WeekStartSunday = "sun"
)

// The desktop appearance material, as prefs.json spells it.
const (
	MaterialAuto  = ""      // follow default (Liquid Glass where available)
	MaterialGlass = "glass" // Liquid Glass chrome with light sheen
	MaterialPaper = "paper" // warm opaque paper with soft shadow cards
)

const DefaultReminderDays = 3

// Prefs are the choices kept across launches independently of sources.
type Prefs struct {
	WeekStart string `json:"week_start"`
	// Missing in older profiles. An explicit zero turns reminders off.
	ReminderDays *int `json:"reminder_days,omitempty"`
	// AppIcon is the key of the icon chosen in 设置 (resources/appicons);
	// empty or unknown is the built-in icon. It is not checked here, so a
	// key a later version drops falls back instead of failing the file.
	AppIcon string `json:"app_icon,omitempty"`
	// Material selects between Liquid Glass and warm paper solid mode.
	Material string `json:"material,omitempty"`
}

// PrefsPath is the file of the preferences. It sits next to the user's
// sources.yaml, as locale.json and pins.json do.
func PrefsPath() (string, error) {
	return dataPath("prefs.json")
}

// LoadPrefs reads prefs.json; a missing file keeps the defaults, a week
// that starts on Monday.
func LoadPrefs() (Prefs, error) {
	p, err := PrefsPath()
	if err != nil {
		return Prefs{}, err
	}
	var f Prefs
	if err := readJSON(p, &f); err != nil {
		return Prefs{}, err
	}
	if f.WeekStart == "" {
		f.WeekStart = WeekStartMonday
	}
	if f.WeekStart != WeekStartMonday && f.WeekStart != WeekStartSunday {
		return Prefs{}, fmt.Errorf("prefs.json: unknown week_start %q", f.WeekStart)
	}
	if f.Material != MaterialAuto && f.Material != MaterialGlass && f.Material != MaterialPaper {
		return Prefs{}, fmt.Errorf("prefs.json: unknown material %q", f.Material)
	}
	if f.ReminderDays != nil && !validReminderDays(*f.ReminderDays) {
		f.ReminderDays = nil
	}
	return f, nil
}

func validReminderDays(days int) bool {
	return days == 0 || days == 1 || days == DefaultReminderDays || days == 7
}

func SaveReminderDays(days int) error {
	if !validReminderDays(days) {
		return fmt.Errorf("prefs.json: unsupported reminder_days %d", days)
	}
	return savePrefs(func(p *Prefs) { p.ReminderDays = &days })
}

// MaterialMode returns the effective material mode, defaulting to glass.
func (p Prefs) MaterialMode() string {
	if p.Material == MaterialPaper {
		return MaterialPaper
	}
	return MaterialGlass
}

// Weekday is the first column the preferences ask for.
func (p Prefs) Weekday() time.Weekday {
	if p.WeekStart == WeekStartSunday {
		return time.Sunday
	}
	return time.Monday
}

// SaveWeekStart writes the first column of the week, keeping the rest of
// the preferences as they were.
func SaveWeekStart(w time.Weekday) error {
	key := WeekStartMonday
	if w == time.Sunday {
		key = WeekStartSunday
	}
	return savePrefs(func(p *Prefs) { p.WeekStart = key })
}

// SaveAppIcon writes the key of the app icon, keeping the rest of the
// preferences as they were.
func SaveAppIcon(key string) error {
	return savePrefs(func(p *Prefs) { p.AppIcon = key })
}

// SaveMaterial writes the interface material mode, keeping the rest of the
// preferences as they were.
func SaveMaterial(mode string) error {
	switch mode {
	case MaterialAuto, MaterialGlass, MaterialPaper:
	default:
		return fmt.Errorf("prefs.json: unknown material %q", mode)
	}
	return savePrefs(func(p *Prefs) { p.Material = mode })
}

// savePrefs changes prefs.json with edit. The file is read as it is, not
// through LoadPrefs: a value LoadPrefs refuses must not cost the others.
func savePrefs(edit func(*Prefs)) error {
	p, err := PrefsPath()
	if err != nil {
		return err
	}
	var prefs Prefs
	if err := readJSON(p, &prefs); err != nil {
		prefs = Prefs{}
	}
	edit(&prefs)
	return writeJSON(p, prefs)
}
