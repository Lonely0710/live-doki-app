package cache

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
	"time"

	"livedoki/internal/brand"
)

func TestBrandsRoundTrip(t *testing.T) {
	if BrandVersion != 2 {
		t.Fatalf("BrandVersion = %d, want 2", BrandVersion)
	}
	p := filepath.Join(t.TempDir(), "brands.json")
	ic := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	ic.SetNRGBA(8, 8, color.NRGBA{R: 220, G: 80, B: 60, A: 255})
	svg := []byte(`<svg viewBox="0 0 100 20"><path fill="#000" d="M0 0h100v20H0z"/></svg>`)
	iconSVG := []byte(`<svg viewBox="0 0 14 16"><path fill="#ECEFEE" d="M0 0h14v16H0z"/></svg>`)
	titleSVG := []byte(`<svg viewBox="0 0 409 85"><path fill="black" fill-opacity="0.55" stroke="#ECEFEE" d="M0 0h10v10"/></svg>`)
	hero := image.NewNRGBA(image.Rect(0, 0, 24, 16))
	hero.SetNRGBA(1, 1, color.NRGBA{R: 40, G: 110, B: 80, A: 255})
	in := map[string]brand.Asset{
		"a-test": {
			ArtistID:      "a-test",
			OfficialURL:   "https://example.com/",
			BgURL:         "https://example.com/bg_green.jpg",
			BgImage:       hero,
			LogoURL:       "https://example.com/logo.svg",
			LogoSVG:       svg,
			LogoIsMono:    true,
			IconURL:       "https://example.com/icon.png",
			IconSVG:       iconSVG,
			IconImage:     ic,
			TitleURL:      "https://example.com/title.svg",
			TitleSVG:      titleSVG,
			TitleImage:    ic,
			ThemeColor:    color.RGBA{R: 212, G: 162, B: 30, A: 255},
			HasThemeColor: true,
			FetchedAt:     time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
		},
	}
	if err := SaveBrands(p, in); err != nil {
		t.Fatalf("SaveBrands: %v", err)
	}
	out, err := LoadBrands(p)
	if err != nil {
		t.Fatalf("LoadBrands: %v", err)
	}
	got, ok := out["a-test"]
	if !ok {
		t.Fatal("missing saved brand asset")
	}
	if string(got.LogoSVG) != string(svg) || !got.LogoIsMono {
		t.Fatalf("LogoSVG mismatch: %q mono=%v", got.LogoSVG, got.LogoIsMono)
	}
	if string(got.IconSVG) != string(iconSVG) || string(got.TitleSVG) != string(titleSVG) {
		t.Fatalf("IconSVG/TitleSVG mismatch")
	}
	if got.IconImage == nil || got.IconImage.Bounds().Dx() != 16 || got.TitleImage == nil {
		t.Fatalf("IconImage/TitleImage mismatch: icon=%v title=%v", got.IconImage, got.TitleImage)
	}
	if got.BgURL != "https://example.com/bg_green.jpg" || got.BgImage == nil || got.BgImage.Bounds().Dx() != 24 {
		t.Fatalf("BgURL/BgImage mismatch: url=%q img=%v", got.BgURL, got.BgImage)
	}
	if !got.HasThemeColor || got.ThemeColor != in["a-test"].ThemeColor {
		t.Fatalf("ThemeColor mismatch: %+v", got.ThemeColor)
	}
}
