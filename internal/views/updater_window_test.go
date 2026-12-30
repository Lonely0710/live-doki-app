package views

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/internal/updater"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

func TestUpdateViewAllPhasesAndActions(t *testing.T) {
	notes := updater.ParseMarkdown(`## 更新内容

- 适配 **Liquid Glass** 材质与实时通透折射
- 优化 ` + "`updater.json`" + ` 本地检查状态保存
- 查看 [发布说明](https://github.com/Lonely0710/live-doki-app/releases)
`)
	releaseDate := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

	t.Run("up_to_date_ok", func(t *testing.T) {
		var got updater.Action
		sess := updater.NewStaticSession(updater.State{
			Phase:          updater.PhaseUpToDate,
			CurrentVersion: "2.0.0",
		}, func(_ *updater.Session, a updater.Action, _ bool) {
			got = a
		})
		v := NewUpdateView(sess, appicons.Default, config.MaterialGlass, true, false)
		w, h := UpdateWindowSize(updater.State{Phase: updater.PhaseUpToDate})
		tt := ui.NewTester(v.View, w, h)
		tt.Frame()
		if !tt.HasText(locales.UpdaterUpToDate()) {
			t.Fatal("missing up-to-date heading")
		}
		if err := tt.Click(locales.UpdaterOk()); err != nil {
			t.Fatal(err)
		}
		if got != updater.ActionOK {
			t.Fatalf("action = %q, want %q", got, updater.ActionOK)
		}
	})

	t.Run("available_install_with_checkbox", func(t *testing.T) {
		var actions []updater.Action
		var autos []bool
		sess := updater.NewStaticSession(updater.State{
			Phase:              updater.PhaseAvailable,
			CurrentVersion:     "2.0.0",
			NewVersion:         "2.0.1",
			ReleaseDate:        releaseDate,
			Notes:              notes,
			AutomaticDownloads: false,
		}, func(_ *updater.Session, a updater.Action, auto bool) {
			actions = append(actions, a)
			autos = append(autos, auto)
		})
		w, h := UpdateWindowSize(updater.State{Phase: updater.PhaseAvailable, Notes: notes})
		v := NewUpdateView(sess, appicons.Default, config.MaterialGlass, true, false)
		tt := ui.NewTester(v.View, w, h)
		tt.Frame()
		if !tt.HasText(locales.UpdaterAvailable()) || !tt.HasText(locales.UpdaterInstallRelaunch()) {
			t.Fatal("missing available version copy or CTA")
		}
		if err := tt.Click(locales.UpdaterAutoDownload()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !v.checked {
			t.Fatal("expected checkbox checked after click")
		}
		if err := tt.Click(locales.UpdaterInstallRelaunch()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		// Second click on same prompt must be ignored.
		_ = tt.Click(locales.UpdaterSkip())
		tt.Frame()
		if len(actions) != 1 || actions[0] != updater.ActionInstall || !autos[0] {
			t.Fatalf("got actions=%v autos=%v, want [install] [true]", actions, autos)
		}
	})

	t.Run("available_escape_and_enter", func(t *testing.T) {
		var got updater.Action
		sess := updater.NewStaticSession(updater.State{
			Phase:          updater.PhaseAvailable,
			CurrentVersion: "2.0.0",
			NewVersion:     "2.0.1",
		}, func(_ *updater.Session, a updater.Action, _ bool) { got = a })
		v := NewUpdateView(sess, appicons.Default, config.MaterialPaper, false, false)
		tt := ui.NewTester(v.View, 480, 216)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if got != updater.ActionLater {
			t.Fatalf("Escape action = %q, want %q", got, updater.ActionLater)
		}
	})

	t.Run("error_retry_and_ready_relaunch", func(t *testing.T) {
		var got updater.Action
		sess := updater.NewStaticSession(updater.State{
			Phase:          updater.PhaseError,
			CurrentVersion: "2.0.0",
			ErrorKind:      updater.ErrorCheck,
			ErrorDetail:    "dial tcp: i/o timeout",
			CanRetry:       true,
		}, func(_ *updater.Session, a updater.Action, _ bool) { got = a })
		w, h := UpdateWindowSize(updater.State{Phase: updater.PhaseError, ErrorDetail: "err"})
		v := NewUpdateView(sess, appicons.Default, config.MaterialGlass, true, false)
		tt := ui.NewTester(v.View, w, h)
		tt.Frame()
		if err := tt.Click(locales.UpdaterRetry()); err != nil {
			t.Fatal(err)
		}
		if got != updater.ActionRetry {
			t.Fatalf("action = %q, want %q", got, updater.ActionRetry)
		}

		// Transition to Ready.
		sess.SetState(updater.State{
			Phase:          updater.PhaseReady,
			CurrentVersion: "2.0.0",
			NewVersion:     "2.0.1",
		})
		tt.Frame()
		if err := tt.Click(locales.UpdaterRelaunch()); err != nil {
			t.Fatal(err)
		}
		if got != updater.ActionRelaunch {
			t.Fatalf("action = %q, want %q", got, updater.ActionRelaunch)
		}
	})

	t.Run("all_phases_and_locales_render", func(t *testing.T) {
		phases := []updater.State{
			{Phase: updater.PhaseChecking, CurrentVersion: "2.0.0"},
			{Phase: updater.PhaseUpToDate, CurrentVersion: "2.0.0"},
			{Phase: updater.PhaseAvailable, CurrentVersion: "2.0.0", NewVersion: "2.0.1", ReleaseDate: releaseDate, Notes: notes},
			{Phase: updater.PhaseDownloading, CurrentVersion: "2.0.0", NewVersion: "2.0.1", Downloaded: 4_200_000, Total: 10_000_000},
			{Phase: updater.PhaseDownloading, CurrentVersion: "2.0.0", NewVersion: "2.0.1"},
			{Phase: updater.PhaseInstalling, CurrentVersion: "2.0.0", NewVersion: "2.0.1"},
			{Phase: updater.PhaseReady, CurrentVersion: "2.0.0", NewVersion: "2.0.1"},
			{Phase: updater.PhaseUnavailable, CurrentVersion: "2.0.0", DevBuild: true},
			{Phase: updater.PhaseUnavailable, CurrentVersion: "2.0.0", DevBuild: false},
			{Phase: updater.PhaseError, CurrentVersion: "2.0.0", ErrorKind: updater.ErrorCheck, ErrorDetail: "HTTP 503", CanRetry: true},
		}
		prevLocale := i18n.Locale()
		defer i18n.SetLocaleFunc(func() string { return prevLocale })
		for _, tag := range []string{"zh-Hans", "ja", "en"} {
			i18n.SetLocaleFunc(func() string { return tag })
			for _, st := range phases {
				sess := updater.NewStaticSession(st, nil)
				w, h := UpdateWindowSize(st)
				v := NewUpdateView(sess, appicons.Default, config.MaterialGlass, true, false)
				tt := ui.NewTester(v.View, w, h)
				tt.SetLocale(tag)
				tt.Frame()
				tt.Advance(200 * time.Millisecond)
				tt.Frame()
			}
		}
	})
}
