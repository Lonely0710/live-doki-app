package icons

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestArtwork(t *testing.T) {
	allRoles := []Name{
		// Kubai (32)
		Arrow, Broom, CacheBroom, Info, InfoActive, Document, ExpandLog,
		Venue, Tour, Notes, GeneralSale, RSS, Announcement, NextShow,
		Sync, ToolSynced, ToolSyncFailed,
		FooterSuspended, Suspended, Empty, PurchaseTicket,
		StageSync, StageOpen, StageDelete, StageRSS, StageDemo,
		SettingsGeneral, SettingsAppearance, SettingsArtists,
		SettingsData, SettingsShortcuts, SettingsCredits,
		// Jelly (39)
		Calendar, List, MapJapan, Live, SourcesNav, SettingsNav,
		SidebarLeft, Previous, Next, Search, Filter, More,
		Down, SettingDown, Fold, Checked, Time, ShowTime,
		Review, Result, Link, Copy, OpenAnnouncement,
		UpdateLog, ZoomIn, ZoomOut, Pin, PinActive,
		View, ViewDisabled, SourceSite, API, Clear,
		Synced, SyncFailed, RowRetry, RowCheck, Filtered, Add,
	}
	for _, name := range allRoles {
		_, inKubai := kubaiSpecs[name]
		motion, inJelly := jellyClips[name]
		if inKubai == inJelly {
			t.Errorf("role %q must be in exactly one source (kubai=%t, jelly=%t)", name, inKubai, inJelly)
		}
		if inJelly {
			if motion.MS <= 0 || motion.rest == nil || len(motion.Frames) == 0 {
				t.Errorf("incomplete Jelly track %q", name)
				continue
			}
			frames := motion.active()
			if len(frames) != len(motion.Frames) {
				t.Errorf("Jelly %q frame count mismatch", name)
			}
			differs := false
			for i, src := range motion.Frames {
				if frames[i] == nil {
					t.Errorf("Jelly %q frame %d parsed nil", name, i)
				}
				if src != string(read("jelly/"+string(name)+".svg")) {
					differs = true
				}
			}
			if !differs {
				t.Errorf("Jelly %q has no frame differing from rest", name)
			}
		}
	}
	if len(kubaiSpecs) != 32 {
		t.Errorf("expected 32 kubaiSpecs, got %d", len(kubaiSpecs))
	}
	if len(jellyClips) != 39 {
		t.Errorf("expected 39 jellyClips, got %d", len(jellyClips))
	}
	for _, id := range []string{"calendar", "list", "map", "artists", "sources", "settings"} {
		if NavName(id) == "" {
			t.Errorf("missing NavName for %s", id)
		}
	}
}

func TestJellyCurrentColorTint(t *testing.T) {
	render := func(name Name, col ui.Color) []byte {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.Hex("#FFFFFF")).Center().Children(func() {
				Draw(c, name, 32, col)
			})
		}, 48, 48)
		tt.Frame()
		return bytes.Clone(tt.Image().Pix)
	}
	for _, name := range []Name{Calendar, Synced, Previous, ShowTime, ViewDisabled, SidebarLeft, ZoomIn, Time, Add} {
		coral := render(name, ui.Hex("#E85A3A"))
		teal := render(name, ui.Hex("#128780"))
		if bytes.Equal(coral, teal) {
			t.Errorf("Jelly %q did not respond to color tint", name)
		}
	}
}

func TestKubaiHoverAndReducedMotion(t *testing.T) {
	for _, name := range []Name{
		Broom, CacheBroom, Sync, StageSync, Venue, Info,
		SettingsGeneral, SettingsAppearance, SettingsArtists, SettingsData, SettingsShortcuts, SettingsCredits,
	} {
		for _, reduce := range []bool{false, true} {
			hot := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.Hex("#FFFFFF")).Center().Children(func() {
					DrawHot(c, name, 48, ui.Hex("#2E2A28"), hot)
				})
			}, 80, 80)
			tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
			tt.Frame()
			before := bytes.Clone(tt.Image().Pix)
			hot = true
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			changed := !bytes.Equal(tt.Image().Pix, before)
			tt.Advance(120 * time.Millisecond)
			tt.Frame()
			changed = changed || !bytes.Equal(tt.Image().Pix, before)
			if same := !changed; same != reduce {
				t.Errorf("Kubai %q unchanged=%t with reduced motion=%t", name, same, reduce)
			}
		}
	}
}

func TestJellyHoverAndReducedMotion(t *testing.T) {
	for _, name := range []Name{Search, PinActive, SidebarLeft, Time, Synced, Add} {
		for _, reduce := range []bool{false, true} {
			hot := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.Hex("#FFFFFF")).Center().Children(func() {
					DrawHot(c, name, 48, ui.Hex("#E85A3A"), hot)
				})
			}, 80, 80)
			tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
			tt.Frame()
			before := bytes.Clone(tt.Image().Pix)
			hot = true
			tt.Frame()
			tt.Advance(240 * time.Millisecond)
			tt.Frame()
			if same := bytes.Equal(tt.Image().Pix, before); same != reduce {
				t.Errorf("Jelly %q unchanged=%t with reduced motion=%t", name, same, reduce)
			}
			tt.Advance(2 * time.Second)
			tt.Frame()
			if !bytes.Equal(tt.Image().Pix, before) {
				t.Errorf("Jelly %q did not return to its resting artwork", name)
			}
		}
	}
}

func TestSyncViewRunningPulse(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#FFFFFF")).Center().Children(func() {
			SyncView(c, Sync, 48, ui.Hex("#3B71C4"), false, true)
		})
	}, 80, 80)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("SyncView did not animate while running=true")
	}
}
