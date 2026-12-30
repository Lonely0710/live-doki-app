package updater

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitPhase(t *testing.T, s *Session, want Phase) State {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		st, ch := s.Current()
		if st.Phase == want {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for phase %v (got %v)", want, st.Phase)
		}
		select {
		case <-ch:
		case <-s.Done():
			st, _ = s.Current()
			if st.Phase == want {
				return st
			}
			t.Fatalf("session ended before phase %v (got %v)", want, st.Phase)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func TestManagerUpToDate(t *testing.T) {
	dir := t.TempDir()
	opened := make(chan *Session, 1)
	m := New(Options{
		DisablePowerResume: true,
		Enabled:            func() bool { return true },
		AppVersion:         func() string { return "2.0.0" },
		StateDir:           func() (string, error) { return dir, nil },
		Check:              func(context.Context) (*Release, error) { return nil, nil },
		OpenWindow:         func(s *Session) { opened <- s },
	})
	m.CheckForUpdates()
	s := <-opened
	st := waitPhase(t, s, PhaseUpToDate)
	if st.CurrentVersion != "2.0.0" {
		t.Fatalf("CurrentVersion = %q, want 2.0.0", st.CurrentVersion)
	}
	s.Respond(st.Prompt, ActionOK, false)
	<-s.Done()

	// Ensure updater.json was written with lastCheck.
	raw, err := os.ReadFile(filepath.Join(dir, stateFileName))
	if err != nil {
		t.Fatalf("read updater.json: %v", err)
	}
	var ps persistedState
	if err := json.Unmarshal(raw, &ps); err != nil {
		t.Fatalf("unmarshal updater.json: %v", err)
	}
	if ps.LastCheck.IsZero() {
		t.Fatal("expected lastCheck persisted in updater.json")
	}
}

func TestManagerAvailableInstallAndRelaunch(t *testing.T) {
	dir := t.TempDir()
	opened := make(chan *Session, 1)
	relaunched := make(chan struct{}, 1)
	m := New(Options{
		DisablePowerResume: true,
		Enabled:            func() bool { return true },
		AppVersion:         func() string { return "2.0.0" },
		StateDir:           func() (string, error) { return dir, nil },
		OpenWindow:         func(s *Session) { opened <- s },
		Relaunch:           func() { relaunched <- struct{}{} },
		Check: func(context.Context) (*Release, error) {
			return &Release{
				Version: "2.0.1",
				Notes:   "- 全新 Liquid Glass 更新窗口",
				Install: func(_ context.Context, progress func(downloaded, total int64)) error {
					progress(5_000_000, 10_000_000)
					progress(10_000_000, 10_000_000)
					return nil
				},
			}, nil
		},
	})
	m.CheckForUpdates()
	s := <-opened
	st := waitPhase(t, s, PhaseAvailable)
	if st.NewVersion != "2.0.1" || len(st.Notes) == 0 {
		t.Fatalf("unexpected available state: %+v", st)
	}
	s.Respond(st.Prompt, ActionInstall, true)
	select {
	case <-relaunched:
	case <-time.After(2 * time.Second):
		t.Fatal("expected relaunch after install")
	}
	<-s.Done()

	raw, err := os.ReadFile(filepath.Join(dir, stateFileName))
	if err != nil {
		t.Fatalf("read updater.json: %v", err)
	}
	var ps persistedState
	if err := json.Unmarshal(raw, &ps); err != nil {
		t.Fatalf("unmarshal updater.json: %v", err)
	}
	if !ps.AutomaticDownloads {
		t.Fatal("expected automaticDownloads=true persisted")
	}
}

func TestManagerSkipAndErrorRetry(t *testing.T) {
	dir := t.TempDir()
	opened := make(chan *Session, 2)
	calls := 0
	m := New(Options{
		DisablePowerResume: true,
		Enabled:            func() bool { return true },
		AppVersion:         func() string { return "2.0.0" },
		StateDir:           func() (string, error) { return dir, nil },
		OpenWindow:         func(s *Session) { opened <- s },
		Check: func(context.Context) (*Release, error) {
			calls++
			if calls == 1 {
				return nil, errors.New("network timeout")
			}
			return &Release{Version: "2.0.1", Notes: "- fix"}, nil
		},
	})
	m.CheckForUpdates()
	s := <-opened
	st := waitPhase(t, s, PhaseError)
	if !st.CanRetry || st.ErrorKind != ErrorCheck {
		t.Fatalf("unexpected error state: %+v", st)
	}
	s.Respond(st.Prompt, ActionRetry, false)
	st = waitPhase(t, s, PhaseAvailable)
	s.Respond(st.Prompt, ActionSkip, false)
	<-s.Done()

	m.mu.Lock()
	skipped := m.state.SkippedVersion
	m.mu.Unlock()
	if skipped != "2.0.1" {
		t.Fatalf("skippedVersion = %q, want 2.0.1", skipped)
	}
}

func TestManagerUnavailable(t *testing.T) {
	opened := make(chan *Session, 1)
	m := New(Options{
		DisablePowerResume: true,
		Enabled:            func() bool { return false },
		IsDev:              func() bool { return true },
		AppVersion:         func() string { return "2.0.0" },
		OpenWindow:         func(s *Session) { opened <- s },
	})
	m.CheckForUpdates()
	s := <-opened
	st := waitPhase(t, s, PhaseUnavailable)
	if !st.DevBuild {
		t.Fatal("expected DevBuild=true")
	}
	s.Respond(st.Prompt, ActionOK, false)
	<-s.Done()
}

func TestManagerBackgroundAutoDownloadOffersRelaunch(t *testing.T) {
	dir := t.TempDir()
	// Pre-enable automaticDownloads in updater.json.
	data, _ := json.Marshal(persistedState{AutomaticDownloads: true})
	if err := os.WriteFile(filepath.Join(dir, stateFileName), data, 0o644); err != nil {
		t.Fatal(err)
	}
	opened := make(chan *Session, 1)
	relaunched := make(chan struct{}, 1)
	m := New(Options{
		DisablePowerResume: true,
		Enabled:            func() bool { return true },
		AppVersion:         func() string { return "2.0.0" },
		StateDir:           func() (string, error) { return dir, nil },
		OpenWindow:         func(s *Session) { opened <- s },
		Relaunch:           func() { relaunched <- struct{}{} },
		Check: func(context.Context) (*Release, error) {
			return &Release{
				Version: "2.0.1",
				Install: func(_ context.Context, progress func(downloaded, total int64)) error {
					progress(10, 10)
					return nil
				},
			}, nil
		},
	})
	m.begin(false)
	m.CheckForUpdates()
	s := <-opened
	st := waitPhase(t, s, PhaseReady)
	s.Respond(st.Prompt, ActionRelaunch, true)
	select {
	case <-relaunched:
	case <-time.After(2 * time.Second):
		t.Fatal("expected relaunch after ActionRelaunch")
	}
	<-s.Done()
}
