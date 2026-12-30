package cache

import (
	"errors"
	"image"
	"image/color"
	"time"

	"livedoki/internal/avatar"
	"livedoki/internal/brand"
	"livedoki/locales"
)

// BrandVersion is the layout of brands.json. Bump it when the persisted shape changes.
const BrandVersion = 2

type brandFile struct {
	Version int                    `json:"version"`
	SavedAt time.Time              `json:"saved_at"`
	Brands  map[string]cachedBrand `json:"brands"`
}

type cachedBrand struct {
	ArtistID       string     `json:"artist_id"`
	OfficialURL    string     `json:"official_url"`
	HeroURL        string     `json:"hero_url,omitempty"`
	HeroData       []byte     `json:"hero,omitempty"`
	BgURL          string     `json:"bg_url,omitempty"`
	BgData         []byte     `json:"bg,omitempty"`
	LogoURL        string     `json:"logo_url,omitempty"`
	LogoSVG        []byte     `json:"logo_svg,omitempty"`
	LogoData       []byte     `json:"logo,omitempty"`
	LogoIsLight    bool       `json:"logo_is_light,omitempty"`
	LogoIsMono     bool       `json:"logo_is_mono,omitempty"`
	LogoAltURL     string     `json:"logo_alt_url,omitempty"`
	LogoAltSVG     []byte     `json:"logo_alt_svg,omitempty"`
	LogoAltData    []byte     `json:"logo_alt,omitempty"`
	LogoAltIsLight bool       `json:"logo_alt_is_light,omitempty"`
	LogoAltIsMono  bool       `json:"logo_alt_is_mono,omitempty"`
	IconURL        string     `json:"icon_url,omitempty"`
	IconSVG        []byte     `json:"icon_svg,omitempty"`
	IconData       []byte     `json:"icon,omitempty"`
	TitleURL       string     `json:"title_url,omitempty"`
	TitleSVG       []byte     `json:"title_svg,omitempty"`
	TitleData      []byte     `json:"title,omitempty"`
	TitleIsLight   bool       `json:"title_is_light,omitempty"`
	TitleIsMono    bool       `json:"title_is_mono,omitempty"`
	ThemeColor     color.RGBA `json:"theme_color,omitempty"`
	HasThemeColor  bool       `json:"has_theme_color,omitempty"`
	FetchedAt      time.Time  `json:"fetched_at"`
}

func encodeOptImage(img image.Image) []byte {
	if img == nil {
		return nil
	}
	b, err := avatar.EncodeForCache(img)
	if err != nil {
		return nil
	}
	return b
}

func decodeOptImage(data []byte) image.Image {
	if len(data) == 0 {
		return nil
	}
	img, err := avatar.DecodeFromCache(data)
	if err != nil {
		return nil
	}
	return img
}

// LoadBrands reads cached official-site visual assets from path.
func LoadBrands(path string) (map[string]brand.Asset, error) {
	var f brandFile
	ok, err := readSnapshot(path, locales.CacheKindBrands(), &f)
	if err != nil {
		return nil, err
	}
	if !ok {
		return map[string]brand.Asset{}, nil
	}
	if f.Version != BrandVersion {
		return nil, errors.New(locales.CacheVersionUnsupported(locales.CacheKindBrands(), f.Version, BrandVersion))
	}
	out := make(map[string]brand.Asset, len(f.Brands))
	for id, c := range f.Brands {
		out[id] = brand.Asset{
			ArtistID:       c.ArtistID,
			OfficialURL:    c.OfficialURL,
			HeroURL:        c.HeroURL,
			HeroImage:      decodeOptImage(c.HeroData),
			BgURL:          c.BgURL,
			BgImage:        decodeOptImage(c.BgData),
			LogoURL:        c.LogoURL,
			LogoSVG:        c.LogoSVG,
			LogoImage:      decodeOptImage(c.LogoData),
			LogoIsLight:    c.LogoIsLight,
			LogoIsMono:     c.LogoIsMono,
			LogoAltURL:     c.LogoAltURL,
			LogoAltSVG:     c.LogoAltSVG,
			LogoAltImage:   decodeOptImage(c.LogoAltData),
			LogoAltIsLight: c.LogoAltIsLight,
			LogoAltIsMono:  c.LogoAltIsMono,
			IconURL:        c.IconURL,
			IconSVG:        c.IconSVG,
			IconImage:      decodeOptImage(c.IconData),
			TitleURL:       c.TitleURL,
			TitleSVG:       c.TitleSVG,
			TitleImage:     decodeOptImage(c.TitleData),
			TitleIsLight:   c.TitleIsLight,
			TitleIsMono:    c.TitleIsMono,
			ThemeColor:     c.ThemeColor,
			HasThemeColor:  c.HasThemeColor,
			FetchedAt:      c.FetchedAt,
		}
	}
	return out, nil
}

// SaveBrands writes cached official-site visual assets atomically to path.
func SaveBrands(path string, brands map[string]brand.Asset) error {
	f := brandFile{
		Version: BrandVersion,
		SavedAt: time.Now(),
		Brands:  make(map[string]cachedBrand, len(brands)),
	}
	for id, a := range brands {
		if a.Err != "" && !a.HasLogo() && a.IconImage == nil && len(a.IconSVG) == 0 && a.HeroImage == nil && a.BgImage == nil && len(a.TitleSVG) == 0 && a.TitleImage == nil {
			continue
		}
		f.Brands[id] = cachedBrand{
			ArtistID:       a.ArtistID,
			OfficialURL:    a.OfficialURL,
			HeroURL:        a.HeroURL,
			HeroData:       encodeOptImage(a.HeroImage),
			BgURL:          a.BgURL,
			BgData:         encodeOptImage(a.BgImage),
			LogoURL:        a.LogoURL,
			LogoSVG:        a.LogoSVG,
			LogoData:       encodeOptImage(a.LogoImage),
			LogoIsLight:    a.LogoIsLight,
			LogoIsMono:     a.LogoIsMono,
			LogoAltURL:     a.LogoAltURL,
			LogoAltSVG:     a.LogoAltSVG,
			LogoAltData:    encodeOptImage(a.LogoAltImage),
			LogoAltIsLight: a.LogoAltIsLight,
			LogoAltIsMono:  a.LogoAltIsMono,
			IconURL:        a.IconURL,
			IconSVG:        a.IconSVG,
			IconData:       encodeOptImage(a.IconImage),
			TitleURL:       a.TitleURL,
			TitleSVG:       a.TitleSVG,
			TitleData:      encodeOptImage(a.TitleImage),
			TitleIsLight:   a.TitleIsLight,
			TitleIsMono:    a.TitleIsMono,
			ThemeColor:     a.ThemeColor,
			HasThemeColor:  a.HasThemeColor,
			FetchedAt:      a.FetchedAt,
		}
	}
	return writeSnapshot(path, locales.CacheKindBrands(), f)
}
