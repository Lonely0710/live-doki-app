package views

import (
	"image/color"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/brand"
)

type stageBrandVisual struct {
	iconBmp       *ui.Bitmap
	iconSVG       *ui.SVG
	heroBmp       *ui.Bitmap
	tourHeroBmp   *ui.Bitmap
	bgBmp         *ui.Bitmap
	titleSVG      *ui.SVG
	titleLightBmp *ui.Bitmap
	titleDarkBmp  *ui.Bitmap
	titleIsLight  bool
	titleIsMono   bool
	titleW        float32
	titleH        float32
	logoLightSVG  *ui.SVG
	cardLogo      *ui.Bitmap
	logoLightMono bool
	logoDarkSVG   *ui.SVG
	logoDarkMono  bool
	logoLightBmp  *ui.Bitmap
	logoLightW    float32
	logoLightH    float32
	logoDarkBmp   *ui.Bitmap
	logoDarkW     float32
	logoDarkH     float32
	logoIsLabel   bool
	themeColor    ui.Color
	hasThemeColor bool
}

// Rasterize only the white-on-dark carousel logo at up to 3x. Other
// surfaces still use the original vector and their own size and tint.
func (bv *stageBrandVisual) prepareCardLogo() {
	if bv.logoLightSVG == nil {
		return
	}
	w, h := bv.logoLightSVG.Size()
	scale := min(816/w, 168/h)
	img := bv.logoLightSVG.Image(int(math.Ceil(float64(w*scale))), int(math.Ceil(float64(h*scale))), color.White)
	if bv.logoLightMono {
		for i := 0; i < len(img.Pix); i += 4 {
			a := img.Pix[i+3]
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = a, a, a
		}
	}
	bv.cardLogo = ui.NewBitmap(img)
}

func safeParseSVG(data []byte) *ui.SVG {
	if len(data) == 0 {
		return nil
	}
	s, err := ui.ParseSVG(data)
	if err != nil || s == nil {
		return nil
	}
	w, h := s.Size()
	if w <= 0 || h <= 0 {
		return nil
	}
	return s
}

func (a *App) brandVisual(id string) *stageBrandVisual {
	if a.opt.Brands == nil || id == "" {
		return nil
	}
	if bv, ok := a.brandVis[id]; ok {
		return bv
	}
	asset, ok := a.opt.Brands.Get(id)
	if !ok {
		return nil
	}
	bv := prepareBrandVisual(asset)
	a.brandVis[id] = bv
	return bv
}

func prepareBrandVisual(asset brand.Asset) *stageBrandVisual {
	bv := &stageBrandVisual{}
	lowURL := strings.ToLower(asset.OfficialURL + " " + asset.LogoURL)
	bv.logoIsLabel = strings.Contains(lowURL, "reissuerecords")
	if asset.HasThemeColor {
		bv.themeColor = ui.RGB(asset.ThemeColor.R, asset.ThemeColor.G, asset.ThemeColor.B)
		bv.hasThemeColor = true
	}
	if asset.IconImage != nil {
		bv.iconBmp = ui.NewBitmap(asset.IconImage)
	}
	if len(asset.IconSVG) > 0 {
		bv.iconSVG = safeParseSVG(asset.IconSVG)
	}
	if len(asset.TitleSVG) > 0 {
		bv.titleSVG = safeParseSVG(asset.TitleSVG)
		bv.titleIsLight = asset.TitleIsLight
		bv.titleIsMono = asset.TitleIsMono
	}
	if asset.TitleImage != nil {
		bmp := ui.NewBitmap(asset.TitleImage)
		bv.titleW = float32(asset.TitleImage.Bounds().Dx())
		bv.titleH = float32(asset.TitleImage.Bounds().Dy())
		bv.titleIsLight = asset.TitleIsLight
		bv.titleIsMono = asset.TitleIsMono
		if asset.TitleIsLight {
			bv.titleLightBmp = bmp
		} else {
			bv.titleDarkBmp = bmp
			if asset.TitleIsMono {
				if inv := brand.InvertMonochrome(asset.TitleImage); inv != nil {
					bv.titleLightBmp = ui.NewBitmap(inv)
				}
			}
		}
	}
	if asset.HeroImage != nil && brand.IsUsableHero(asset.HeroImage) {
		bv.heroBmp = ui.NewBitmap(asset.HeroImage)
		if !brand.IsGenericShareImage(asset.HeroURL) {
			bv.tourHeroBmp = bv.heroBmp
		}
	}
	if asset.BgImage != nil {
		bv.bgBmp = ui.NewBitmap(asset.BgImage)
	}
	registerSVG := func(raw []byte, isLight, isMono bool) {
		svg := safeParseSVG(raw)
		if svg == nil {
			return
		}
		if isMono {
			// Monochrome SVGs can be tinted to either light or dark surfaces safely.
			if bv.logoLightSVG == nil {
				bv.logoLightSVG, bv.logoLightMono = svg, true
			}
			if bv.logoDarkSVG == nil {
				bv.logoDarkSVG, bv.logoDarkMono = svg, true
			}
			return
		}
		if isLight || brand.SVGIsLight(raw) {
			bv.logoLightSVG, bv.logoLightMono = svg, false
		} else {
			bv.logoDarkSVG, bv.logoDarkMono = svg, false
		}
	}
	if !brand.IsSponsorLogo(asset.LogoURL) {
		registerSVG(asset.LogoSVG, asset.LogoIsLight, asset.LogoIsMono)
	}
	if !brand.IsSponsorLogo(asset.LogoAltURL) {
		registerSVG(asset.LogoAltSVG, asset.LogoAltIsLight, asset.LogoAltIsMono)
	}

	if asset.LogoImage != nil && !brand.IsSponsorLogo(asset.LogoURL) {
		bmp := ui.NewBitmap(asset.LogoImage)
		bw, bh := float32(asset.LogoImage.Bounds().Dx()), float32(asset.LogoImage.Bounds().Dy())
		if asset.LogoIsLight {
			if asset.LogoIsMono {
				if white := brand.InvertMonochrome(asset.LogoImage); white != nil {
					bv.logoLightBmp, bv.logoLightW, bv.logoLightH = ui.NewBitmap(white), bw, bh
				}
			}
			if bv.logoLightBmp == nil {
				bv.logoLightBmp, bv.logoLightW, bv.logoLightH = bmp, bw, bh
			}
		} else {
			if bv.logoDarkBmp == nil {
				bv.logoDarkBmp, bv.logoDarkW, bv.logoDarkH = bmp, bw, bh
			}
			if asset.LogoIsMono && bv.logoLightBmp == nil {
				if inv := brand.InvertMonochrome(asset.LogoImage); inv != nil {
					bv.logoLightBmp, bv.logoLightW, bv.logoLightH = ui.NewBitmap(inv), bw, bh
				}
			}
		}
	}
	if asset.LogoAltImage != nil && !brand.IsSponsorLogo(asset.LogoAltURL) {
		bmp := ui.NewBitmap(asset.LogoAltImage)
		bw, bh := float32(asset.LogoAltImage.Bounds().Dx()), float32(asset.LogoAltImage.Bounds().Dy())
		if asset.LogoAltIsLight {
			if bv.logoLightBmp == nil {
				bv.logoLightBmp, bv.logoLightW, bv.logoLightH = bmp, bw, bh
			}
		} else {
			if bv.logoDarkBmp == nil {
				bv.logoDarkBmp, bv.logoDarkW, bv.logoDarkH = bmp, bw, bh
			}
			if asset.LogoAltIsMono && bv.logoLightBmp == nil {
				if inv := brand.InvertMonochrome(asset.LogoAltImage); inv != nil {
					bv.logoLightBmp, bv.logoLightW, bv.logoLightH = ui.NewBitmap(inv), bw, bh
				}
			}
		}
	}
	return bv
}

func (bv *stageBrandVisual) hasLogoFor(onDark bool) bool {
	if bv == nil {
		return false
	}
	if onDark {
		return bv.logoLightSVG != nil || bv.logoLightBmp != nil
	}
	return bv.logoDarkSVG != nil || bv.logoDarkBmp != nil
}

// drawOfficialLogo renders the artist's real fetched official SVG/PNG logo
// sized neatly to fit within maxW × height, returning false when unavailable.
func drawOfficialLogo(c *ui.Context, bv *stageBrandVisual, onDark bool, tint ui.Color, maxW, height float32, label string) bool {
	if bv == nil {
		return false
	}
	var svg *ui.SVG
	var mono bool
	var bmp *ui.Bitmap
	var bw, bh float32
	if onDark {
		svg, mono, bmp, bw, bh = bv.logoLightSVG, bv.logoLightMono, bv.logoLightBmp, bv.logoLightW, bv.logoLightH
	} else {
		svg, mono, bmp, bw, bh = bv.logoDarkSVG, bv.logoDarkMono, bv.logoDarkBmp, bv.logoDarkW, bv.logoDarkH
	}
	fitBox := func(natW, natH float32) (w, h float32) {
		aspect := natW / max(natH, 1)
		h = height
		// Give compact/stacked logos (e.g. Higedan 3-line logo, King Gnu crest) extra vertical presence.
		if aspect < 2.2 {
			capH := float32(34)
			if height >= 36 {
				capH = 56
			}
			h = min(height*1.45, capH)
		}
		w = h * natW / max(natH, 1)
		if w > maxW {
			h = maxW * natH / max(natW, 1)
			w = maxW
		}
		return w, h
	}
	if svg != nil {
		sw, sh := svg.Size()
		w, h := fitBox(sw, sh)
		if h < 12 {
			return false
		}
		if onDark && height == 38 && tint == ui.RGB(255, 255, 255) && bv.cardLogo != nil {
			ui.Image(c, bv.cardLogo).Fit(ui.Contain).Size(w, h).Shrink(0).Label(label)
		} else if mono {
			// Render monochrome SVGs inside a TextColor-bearing parent so ui.Icon inherits tint reliably.
			ui.Box(c).Size(w, h).TextColor(tint).Shrink(0).Label(label).Children(func() {
				ui.Icon(c, svg).Size(w, h)
			})
		} else {
			ui.Image(c, svg).Fit(ui.Contain).Size(w, h).Shrink(0).Label(label)
		}
		return true
	}
	if bmp != nil {
		if bw <= 0 || bh <= 0 {
			return false
		}
		w, h := fitBox(bw, bh)
		if h < 12 {
			return false
		}
		ui.Image(c, bmp).Fit(ui.Contain).Size(w, h).Shrink(0).Label(label)
		return true
	}
	return false
}

// Index only the asset IDs. Looking up a favicon should not decode all
// the catalog's tour posters, alternate logos and large background images.
func (a *App) brandVisualByHost(rawURL string) *stageBrandVisual {
	host := strings.TrimPrefix(sourceHost(rawURL), "www.")
	if a.opt.Brands == nil || host == "" {
		return nil
	}
	ver := a.opt.Brands.Version()
	if a.brandHostVer != ver || a.brandByHost == nil {
		idx := make(map[string]string)
		for id, asset := range a.opt.Brands.Snapshot() {
			if asset.IconImage == nil {
				continue
			}
			h := strings.TrimPrefix(sourceHost(asset.OfficialURL), "www.")
			if h != "" && (idx[h] == "" || id < idx[h]) {
				idx[h] = id
			}
		}
		a.brandByHost = idx
		a.brandHostVer = ver
	}
	return a.brandVisual(a.brandByHost[host])
}

// drawOfficialIcon renders the fetched official site icon (apple-touch-icon / webclip).
func drawOfficialIcon(c *ui.Context, bv *stageBrandVisual, size, radius float32, label string) bool {
	if bv == nil || bv.iconBmp == nil {
		return false
	}
	ui.Box(c).Size(size, size).Radius(radius).Clip().Shrink(0).
		Role(ui.RoleImage).Label(label).Children(func() {
		ui.Image(c, bv.iconBmp).Fit(ui.Cover).Size(size, size)
	})
	return true
}
