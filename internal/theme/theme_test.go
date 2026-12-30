package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
)

func TestTypographyScale(t *testing.T) {
	sizes := []int{FontMicro, FontCaption, FontBody, FontTitleSm, FontTitleMd, FontTitleLg, FontStageSm, FontStageLg}
	for i := 1; i < len(sizes); i++ {
		if sizes[i] <= sizes[i-1] {
			t.Errorf("typography scale not strictly ascending at %d: %v", i, sizes)
		}
	}
	weights := []int{WeightRegular, WeightMedium, WeightSemi, WeightBold}
	for i := 1; i < len(weights); i++ {
		if weights[i] <= weights[i-1] {
			t.Errorf("typography weights not strictly ascending at %d: %v", i, weights)
		}
	}
	if !(LineTight < LineBody && LineBody < LineQuote) {
		t.Errorf("line heights not strictly ascending: %v, %v, %v", LineTight, LineBody, LineQuote)
	}
}

func TestArtistPaletteContrast(t *testing.T) {
	for _, h := range []string{"#CDAE2D", "#C6CED3", "#050C2D", "#F4E7D7", "#030303", "#3975AB", "#FFFF00"} {
		p := Artist(ui.Hex(h))
		if got := Contrast(p.Text, p.Tint); got < 4.5 {
			t.Errorf("%s: name on chip contrast %.2f < 4.5", h, got)
		}
		if got := Contrast(p.OnBase, p.Base); got < 3 {
			t.Errorf("%s: initial on avatar contrast %.2f < 3", h, got)
		}
	}
}

func TestControlContrast(t *testing.T) {
	for _, pair := range [][2]ui.Color{
		{CloudWhite, Action},
		{CloudWhite, Destructive},
		{DestructiveText, CloudWhite},
		{DestructiveText, DestructiveTint.Over(CloudWhite)},
		{NavSelectedText, SelectedBg},
		{TextSecondary, SurfaceMuted},
		{TextSecondary, CloudWhite},
		{TextSecondary, CardSurface},
		{CoralText, CardSurface},
		{NavSelectedText, SidebarSelectedGlass.Over(WindowBackdrop)},
		{InkCharcoal, WindowBackdrop},
		{InkCharcoal, SidebarGlassFill.Over(WindowBackdrop)},
		{InkCharcoal, CapsuleGlassFill.Over(WindowBackdrop)},
		{InkCharcoal, GlassFieldFill.Over(CloudWhite)},
		{TextSecondary, GlassFieldFill.Over(CloudWhite)},
		{CoralText, GlassFieldFill.Over(CloudWhite)},
		{InkCharcoal, GlassFieldFill.Over(WindowBackdrop)},
		{CoralText, GlassFieldFill.Over(WindowBackdrop)},
		{InkCharcoal, WeekendCell},
		{TextSecondary, WeekendCell},
		{CoralText, WeekendCell},
	} {
		if ratio := Contrast(pair[0], pair[1]); ratio < 4.5 {
			t.Errorf("control contrast %.2f below 4.5", ratio)
		}
	}
	if OutsideMonth != CloudWhite {
		t.Errorf("OutsideMonth = %v, want CloudWhite %v", OutsideMonth, CloudWhite)
	}
	if WeekendCell == CloudWhite {
		t.Errorf("WeekendCell should differ from CloudWhite")
	}
}

func TestGlassTokenAlphas(t *testing.T) {
	tokens := map[string]ui.Color{
		"SidebarGlassFill":     SidebarGlassFill,
		"CapsuleGlassFill":     CapsuleGlassFill,
		"SidebarSelectedGlass": SidebarSelectedGlass,
		"GlassInnerRim":        GlassInnerRim,
		"GlassHover":           GlassHover,
		"GlassPressed":         GlassPressed,
		"GlassSheenHover":      GlassSheenHover,
		"GlassSheenPressed":    GlassSheenPressed,
		"GlassTrackFill":       GlassTrackFill,
		"GlassFieldFill":       GlassFieldFill,
	}
	for name, c := range tokens {
		if c.A == 0 || c.A == 255 {
			t.Errorf("%s alpha = %d, want strictly translucent (1..254)", name, c.A)
		}
	}
}

func TestCalendarEmphasis(t *testing.T) {
	day := domain.Date{Year: 2026, Month: 12, Day: 31}
	for _, base := range append(Legend, ui.Hex("#112288"), ui.Hex("#CDAE2D"), ui.Hex("#437380"), ui.Hex("#040409"), ui.Hex("#ACAAA7"), ui.Hex("#FEF9F5"), ui.Hex("#00FFEE")) {
		past := CalendarPalette(base, day.AddDays(-1), day)
		now := CalendarPalette(base, day, day)
		future := CalendarPalette(base, day.AddDays(1), day)
		for _, col := range []ui.Color{past.Accent, past.Tint, past.Strong, past.Hover, past.Text} {
			if col.R != col.G || col.G != col.B {
				t.Errorf("past marker still colored: %v", col)
			}
		}
		if Contrast(now.Tint, CloudWhite) <= Contrast(future.Tint, CloudWhite) || Contrast(now.Accent, CloudWhite) <= Contrast(future.Accent, CloudWhite) {
			t.Errorf("today has insufficient emphasis for %v", base)
		}
		for _, p := range []ArtistPalette{past, now, TodayLive(base), future} {
			for _, fill := range []ui.Color{p.Tint, p.Hover, p.Strong} {
				start, end := p.LiveFill(fill)
				for _, bg := range []ui.Color{fill, start, end} {
					if Contrast(p.Text, bg) < 4.5 || Contrast(p.Detail(), bg) < 4.5 {
						t.Errorf("low contrast for %v on %v", p.Text, bg)
					}
				}
			}
		}
	}
}
