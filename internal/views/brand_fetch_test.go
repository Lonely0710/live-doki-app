package views

import (
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"livedoki/config"
	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/internal/cache"
	"livedoki/internal/crawler"
	"livedoki/internal/normalize"
)

// TestFetchOfficialBrands populates the local brands.json cache and exports
// raw downloaded originals + a JSON summary when LIVE_CALENDAR_FETCH_BRANDS=1.
func TestFetchOfficialBrands(t *testing.T) {
	if os.Getenv("LIVE_CALENDAR_FETCH_BRANDS") == "" {
		t.Skip("set LIVE_CALENDAR_FETCH_BRANDS=1 to fetch official artist visual assets")
	}
	rawDir := os.Getenv("LIVE_CALENDAR_BRAND_EXPORT")
	cfg := config.Default()
	store := brand.NewStore()
	fetcher := crawler.NewFetcher()
	store.Fetch(context.Background(), fetcher, cfg.Artists, true)

	brandPath, err := config.BrandCachePath()
	if err != nil {
		t.Fatal(err)
	}
	snap := store.Snapshot()
	if err := cache.SaveBrands(brandPath, snap); err != nil {
		t.Fatalf("SaveBrands: %v", err)
	}
	t.Logf("saved %d brand entries to %s", len(snap), brandPath)

	type row struct {
		Name       string   `json:"name"`
		Slug       string   `json:"slug"`
		Official   string   `json:"official_url"`
		LogoURL    string   `json:"logo_url,omitempty"`
		LogoType   string   `json:"logo_type,omitempty"`
		LogoW      int      `json:"logo_w,omitempty"`
		LogoH      int      `json:"logo_h,omitempty"`
		LogoMono   bool     `json:"logo_mono,omitempty"`
		LogoAltURL string   `json:"logo_alt_url,omitempty"`
		LogoAltTyp string   `json:"logo_alt_type,omitempty"`
		IconURL    string   `json:"icon_url,omitempty"`
		IconW      int      `json:"icon_w,omitempty"`
		IconH      int      `json:"icon_h,omitempty"`
		HeroURL    string   `json:"hero_url,omitempty"`
		HeroW      int      `json:"hero_w,omitempty"`
		HeroH      int      `json:"hero_h,omitempty"`
		ThemeHex   string   `json:"theme_hex,omitempty"`
		Err        string   `json:"err,omitempty"`
		Files      []string `json:"files,omitempty"`
	}
	var report []row
	for _, ar := range cfg.Artists {
		if ar.OfficialURL == "" {
			continue
		}
		id := avatar.ArtistID(ar)
		slug := normalize.Key(ar.Name)
		if slug == "" {
			slug = id
		}
		a, ok := snap[id]
		r := row{Name: ar.Name, Slug: slug, Official: ar.OfficialURL}
		if !ok {
			r.Err = "not fetched"
			report = append(report, r)
			continue
		}
		r.LogoURL = a.LogoURL
		r.LogoAltURL = a.LogoAltURL
		r.IconURL = a.IconURL
		r.HeroURL = a.HeroURL
		r.Err = a.Err
		if a.HasThemeColor {
			r.ThemeHex = "#" + hexByte(a.ThemeColor.R) + hexByte(a.ThemeColor.G) + hexByte(a.ThemeColor.B)
		}
		var dir string
		if rawDir != "" {
			dir = filepath.Join(rawDir, slug)
			if len(a.LogoSVG) > 0 || a.LogoImage != nil || len(a.LogoAltSVG) > 0 || a.LogoAltImage != nil || a.IconImage != nil || a.HeroImage != nil {
				_ = os.MkdirAll(dir, 0o755)
			}
		}
		if len(a.LogoSVG) > 0 {
			r.LogoType = "svg"
			r.LogoMono = a.LogoIsMono
			if dir != "" {
				p := filepath.Join(dir, "logo.svg")
				if os.WriteFile(p, a.LogoSVG, 0o644) == nil {
					r.Files = append(r.Files, p)
				}
			}
		} else if a.LogoImage != nil {
			r.LogoType = "raster"
			r.LogoMono = a.LogoIsMono
			r.LogoW = a.LogoImage.Bounds().Dx()
			r.LogoH = a.LogoImage.Bounds().Dy()
			if dir != "" {
				p := filepath.Join(dir, "logo.png")
				if savePNG(p, a.LogoImage) == nil {
					r.Files = append(r.Files, p)
				}
			}
		}
		if len(a.LogoAltSVG) > 0 {
			r.LogoAltTyp = "svg"
			if dir != "" {
				p := filepath.Join(dir, "logo_alt.svg")
				if os.WriteFile(p, a.LogoAltSVG, 0o644) == nil {
					r.Files = append(r.Files, p)
				}
			}
		} else if a.LogoAltImage != nil {
			r.LogoAltTyp = "raster"
			if dir != "" {
				p := filepath.Join(dir, "logo_alt.png")
				if savePNG(p, a.LogoAltImage) == nil {
					r.Files = append(r.Files, p)
				}
			}
		}
		if a.IconImage != nil {
			r.IconW = a.IconImage.Bounds().Dx()
			r.IconH = a.IconImage.Bounds().Dy()
			if dir != "" {
				p := filepath.Join(dir, "icon.png")
				if savePNG(p, a.IconImage) == nil {
					r.Files = append(r.Files, p)
				}
			}
		}
		if a.HeroImage != nil {
			r.HeroW = a.HeroImage.Bounds().Dx()
			r.HeroH = a.HeroImage.Bounds().Dy()
			if dir != "" {
				ext := "png"
				if u, err := url.Parse(a.HeroURL); err == nil && (strings.HasSuffix(strings.ToLower(u.Path), ".jpg") || strings.HasSuffix(strings.ToLower(u.Path), ".jpeg")) {
					ext = "jpg"
				}
				p := filepath.Join(dir, "ogp."+ext)
				if saveImg(p, a.HeroImage, ext == "jpg") == nil {
					r.Files = append(r.Files, p)
				}
			}
		}
		report = append(report, r)
	}
	b, _ := json.MarshalIndent(report, "", "  ")
	if rawDir != "" {
		_ = os.WriteFile(filepath.Join(rawDir, "report.json"), b, 0o644)
	}
	t.Logf("\n%s", string(b))
}

func savePNG(p string, img image.Image) error { return saveImg(p, img, false) }

func saveImg(p string, img image.Image, isJPEG bool) error {
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()
	if isJPEG {
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
	}
	return png.Encode(f, img)
}

func hexByte(v uint8) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{digits[v>>4], digits[v&0xf]})
}
