package views

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/config"
	"livedoki/locales"
)

func TestLaunchArtworkAndLifetime(t *testing.T) {
	if a := New(Options{}); a.launch != nil {
		t.Fatal("a secondary view requested the cold-start animation")
	}
	for _, tc := range []struct {
		style    launchStyle
		duration time.Duration
	}{
		{launchTicket, 960 * time.Millisecond}, {launchWink, 700 * time.Millisecond},
	} {
		a := New(Options{Now: func() time.Time { return time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC) }})
		s := newLaunchScene(tc.style, a.today())
		if s == nil || s.duration != tc.duration {
			t.Fatal("missing launch scene")
		}
		switch tc.style {
		case launchTicket:
			if s.month != "2027 / 01" || s.day != "01" || s.left == nil || s.right == nil || s.waves == nil || s.open != nil || s.wink != nil {
				t.Fatal("ticket date should use Tokyo time and load only its own layers")
			}
		case launchWink:
			if s.ticket != nil || s.body != nil || s.waves != nil {
				t.Fatal("wink loaded unused ticket artwork")
			}
		}
		a.launch = s
		tt := ui.NewTester(func(c *ui.Context) {
			if a.launch != nil {
				a.launchOverlay(c, ui.Box(c).Fill())
			}
		}, 284, 190)
		tt.Advance(tc.duration / 2)
		if a.launch != s || s.start.IsZero() {
			t.Fatal("a redraw changed the selected scene")
		}
		if !s.holdTarget {
			t.Fatal("the destination should be hidden while the artwork is moving")
		}
		tt.Advance(tc.duration/2 - 15*time.Millisecond)
		if a.launch != s || s.holdTarget {
			t.Fatal("the destination did not return before the final fade")
		}
		tt.Advance(35 * time.Millisecond)
		if a.launch != nil {
			t.Fatal("scene still alive after its handoff")
		}
		tt.SetWindowHidden(true)
		tt.SetWindowHidden(false)
		tt.Frame()
		if a.launch != nil {
			t.Fatal("a restored window should not replay the entrance")
		}
	}
}

func TestLaunchDismissal(t *testing.T) {
	for _, event := range []string{"click", "key", "scroll", "motion", "notification", "hide"} {
		t.Run(event, func(t *testing.T) {
			a := New(Options{LaunchAnimation: true})
			if a.launch == nil || a.launch.style >= launchStyleCount {
				t.Fatal("no cold start")
			}
			pressed := false
			tt := ui.NewTester(func(c *ui.Context) {
				root := ui.Box(c).Fill()
				if a.launch != nil {
					a.launchOverlay(c, root)
				}
				root.Children(func() {
					if ui.ButtonBase(c).Fill().Clicked() {
						pressed = true
					}
				})
			}, 200, 158)
			switch event {
			case "click":
				tt.ClickAt(45, 67)
				if !pressed {
					t.Fatal("launch consumed the first click")
				}
			case "key":
				tt.KeyDown(ui.KeyEscape)
			case "scroll":
				tt.Scroll(36, 51, 0, -31)
			case "motion":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			case "notification":
				a.OpenEntry("reminder")
			case "hide":
				a.FinishLaunch()
			}
			if a.launch != nil {
				t.Fatalf("%s did not finish launch", event)
			}
		})
	}
}

func TestLaunchNavigation(t *testing.T) {
	a := New(Options{LaunchAnimation: true})
	tt := ui.NewTester(a.View, 1100, 680)
	if err := tt.Click(locales.NavSettings()); err != nil {
		t.Fatal(err)
	}
	if a.section != SectionSettings || a.launch != nil {
		t.Fatal("first click should navigate immediately")
	}
	a.navigate("calendar")
	tt.Frame()
	if a.launch != nil {
		t.Fatal("navigation replayed the launch scene")
	}
}

// Render the native opening on top of the live calendar, without starting sync.
func TestLaunchSnapshots(t *testing.T) {
	dir := os.Getenv("LIVEDOKI_LAUNCH_SHOTS")
	if dir == "" {
		t.Skip("LIVEDOKI_LAUNCH_SHOTS not set")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path, err := config.CachePath()
	if err != nil {
		t.Fatal(err)
	}
	for _, style := range []launchStyle{launchTicket, launchWink} {
		a := New(Options{Locale: "zh-Hans", CachePath: path})
		a.launch = newLaunchScene(style, a.today())
		tt := ui.NewTester(a.View, 1280, 820)
		prev := 0
		for _, ms := range []int{140, 254, 342, 425, 511, 620, 746, 811, 872, 990} {
			tt.Advance(time.Duration(ms-prev) * time.Millisecond)
			prev = ms
			if err := savePNG(filepath.Join(dir, fmt.Sprintf("%d-%03d.png", style, ms)), tt.Image()); err != nil {
				t.Fatal(err)
			}
			if style == launchWink && ms >= 746 {
				break
			}
		}
	}
}
