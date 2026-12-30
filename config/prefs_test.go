package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPrefsWeekStartRoundTrip(t *testing.T) {
	isolateUserData(t)

	// No prefs.json yet: the week starts on Monday.
	p, err := LoadPrefs()
	if err != nil || p.Weekday() != time.Monday {
		t.Fatalf("defaults = %+v, %v", p, err)
	}
	if err := SaveWeekStart(time.Sunday); err != nil {
		t.Fatal(err)
	}
	path, err := PrefsPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	p, err = LoadPrefs()
	if err != nil || p.Weekday() != time.Sunday {
		t.Fatalf("loaded = %+v, %v", p, err)
	}
	if err := SaveWeekStart(time.Monday); err != nil {
		t.Fatal(err)
	}
	if p, err = LoadPrefs(); err != nil || p.Weekday() != time.Monday {
		t.Fatalf("loaded = %+v, %v", p, err)
	}
}

func TestPrefsUnknownWeekStart(t *testing.T) {
	isolateUserData(t)
	path, err := PrefsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"week_start":"tue"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPrefs(); err == nil {
		t.Fatal("expected an error for an unknown week_start")
	}
}

func TestPrefsAppIconKeepsWeekStart(t *testing.T) {
	isolateUserData(t)

	if err := SaveWeekStart(time.Sunday); err != nil {
		t.Fatal(err)
	}
	if err := SaveAppIcon("ticket-square"); err != nil {
		t.Fatal(err)
	}
	p, err := LoadPrefs()
	if err != nil || p.AppIcon != "ticket-square" || p.Weekday() != time.Sunday {
		t.Fatalf("loaded = %+v, %v", p, err)
	}
	// Changing the week keeps the icon.
	if err := SaveWeekStart(time.Monday); err != nil {
		t.Fatal(err)
	}
	if p, err = LoadPrefs(); err != nil || p.AppIcon != "ticket-square" {
		t.Fatalf("loaded = %+v, %v", p, err)
	}
}

func TestPrefsMaterialRoundTrip(t *testing.T) {
	isolateUserData(t)

	p, err := LoadPrefs()
	if err != nil || p.Material != MaterialAuto || p.MaterialMode() != MaterialGlass {
		t.Fatalf("defaults = %+v, %v", p, err)
	}
	if err := SaveWeekStart(time.Sunday); err != nil {
		t.Fatal(err)
	}
	if err := SaveAppIcon("ticket-square"); err != nil {
		t.Fatal(err)
	}
	if err := SaveMaterial(MaterialPaper); err != nil {
		t.Fatal(err)
	}
	p, err = LoadPrefs()
	if err != nil || p.Material != MaterialPaper || p.MaterialMode() != MaterialPaper || p.Weekday() != time.Sunday || p.AppIcon != "ticket-square" {
		t.Fatalf("paper loaded = %+v, %v", p, err)
	}
	if err := SaveMaterial(MaterialGlass); err != nil {
		t.Fatal(err)
	}
	p, err = LoadPrefs()
	if err != nil || p.Material != MaterialGlass || p.MaterialMode() != MaterialGlass {
		t.Fatalf("glass loaded = %+v, %v", p, err)
	}
	if err := SaveMaterial(MaterialAuto); err != nil {
		t.Fatal(err)
	}
	p, err = LoadPrefs()
	if err != nil || p.Material != MaterialAuto || p.MaterialMode() != MaterialGlass {
		t.Fatalf("auto loaded = %+v, %v", p, err)
	}
	if err := SaveMaterial("frosted"); err == nil {
		t.Fatal("expected error saving unknown material")
	}
	path, err := PrefsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"material":"frosted"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPrefs(); err == nil {
		t.Fatal("expected error loading unknown material")
	}
}

func TestPrefsReminderDays(t *testing.T) {
	isolateUserData(t)
	if err := SaveWeekStart(time.Sunday); err != nil {
		t.Fatal(err)
	}
	if prefs, err := LoadPrefs(); err != nil || prefs.ReminderDays != nil {
		t.Fatalf("legacy profile: %+v, %v", prefs, err)
	}
	for _, days := range []int{7, 1, 3, 0} {
		if err := SaveReminderDays(days); err != nil {
			t.Fatal(err)
		}
		if err := SaveMaterial(MaterialPaper); err != nil {
			t.Fatal(err)
		}
		prefs, err := LoadPrefs()
		if err != nil || prefs.ReminderDays == nil || *prefs.ReminderDays != days ||
			prefs.Weekday() != time.Sunday || prefs.Material != MaterialPaper {
			t.Fatalf("after saving %d days: %+v, %v", days, prefs, err)
		}
	}
	if err := SaveReminderDays(99); err == nil {
		t.Fatal("accepted unsupported reminder setting")
	}
}
