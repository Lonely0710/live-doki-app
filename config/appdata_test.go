package config

import (
	"os"
	"path/filepath"
	"testing"

	"livedoki/internal/domain"
)

func isolateUserData(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	return home
}

func TestEmbeddedEditsPreserveExistingFile(t *testing.T) {
	isolateUserData(t)
	path, err := UserPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	const broken = "sources: [\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIVEDOKI_CONFIG", path)
	if _, err := Load(); err == nil {
		t.Fatal("accepted broken configuration")
	}
	cfg := Default()
	if _, err := AddSource(cfg.Path, domain.SourceConfig{ID: "new", Kind: domain.SourceDemo}); err == nil {
		t.Error("added to a fallback copy over an existing file")
	}
	if _, err := RemoveSource(cfg.Path, cfg.Sources[0].ID); err == nil {
		t.Error("removed from a fallback copy over an existing file")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != broken {
		t.Fatalf("original configuration changed or disappeared: %v", err)
	}
}

func TestEmbeddedEditCreatesUserCopy(t *testing.T) {
	isolateUserData(t)
	path, err := AddSource(Embedded, domain.SourceConfig{ID: "new", Kind: domain.SourceDemo})
	if err != nil {
		t.Fatal(err)
	}
	want, err := UserPath()
	if err != nil || path != want {
		t.Fatalf("path = %q, want %q, %v", path, want, err)
	}
	if _, err := RemoveSource(path, "new"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != string(embedded) {
		t.Fatalf("round trip changed the default configuration: %v", err)
	}
}

func TestUserJSON(t *testing.T) {
	isolateUserData(t)
	if tag, err := LoadLocale(); err != nil || tag != "" {
		t.Fatalf("default language = %q, %v", tag, err)
	}
	notified, err := LoadNotified()
	if err != nil || notified == nil || len(notified) != 0 {
		t.Fatalf("default notifications = %v, %v", notified, err)
	}
	notified["entry"] = "deadline"
	if err := SaveNotified(notified); err != nil {
		t.Fatal(err)
	}
	if err := SaveLocale("ja"); err != nil {
		t.Fatal(err)
	}
	if err := SaveLocale("invalid"); err == nil {
		t.Fatal("unknown language saved")
	}
	if tag, err := LoadLocale(); err != nil || tag != "ja" {
		t.Fatalf("language = %q, %v", tag, err)
	}
	if m, err := LoadNotified(); err != nil || m["entry"] != "deadline" {
		t.Fatalf("notifications = %v, %v", m, err)
	}
	if err := SaveNotified(nil); err != nil {
		t.Fatal(err)
	}
	if err := SavePins(nil); err != nil {
		t.Fatal(err)
	}
	dir, err := dataDir()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"pins.json": "[]\n", "notified.json": "{}\n"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(b) != want {
			t.Errorf("%s = %q, %v", name, b, err)
		}
	}
}

func TestRenamedDataDirectory(t *testing.T) {
	isolateUserData(t)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	legacy, current := filepath.Join(base, "Live Calendar"), filepath.Join(base, "LiveDoki")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "locale.json"), []byte(`{"locale":"ja"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if tag, err := LoadLocale(); err != nil || tag != "ja" {
		t.Fatalf("legacy locale = %q, %v", tag, err)
	}
	if err := os.MkdirAll(current, 0o755); err != nil {
		t.Fatal(err)
	}
	if path, err := CachePath(); err != nil || path != filepath.Join(current, "cache.json") {
		t.Fatalf("new cache path = %q, %v", path, err)
	}
}

func TestConfigEnvironmentCompatibility(t *testing.T) {
	isolateUserData(t)
	t.Setenv("LIVE_CALENDAR_CONFIG", "old.yaml")
	t.Setenv("LIVEDOKI_CONFIG", "")
	if got := Candidates()[0]; got != "old.yaml" {
		t.Errorf("legacy override = %q", got)
	}
	t.Setenv("LIVEDOKI_CONFIG", "new.yaml")
	if got := Candidates()[0]; got != "new.yaml" {
		t.Errorf("new override = %q", got)
	}
}
