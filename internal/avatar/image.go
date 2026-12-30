package avatar

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // decoders of the pictures
	"image/jpeg"
	"image/png"
	"math"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/internal/sources"
	"livedoki/locales"
)

// CacheMaxDim bounds cached artist image dimensions. 1000 px supports crisp
// Retina hero framing on the Sources stage as well as circular avatars.
const CacheMaxDim = 1000

const (
	cacheJPEGQuality = 90
	minHDCachedDim   = 400
)

// needsHDUpgrade reports whether a cached catalog picture uses a legacy
// thumbnail URL or falls below the HD dimension threshold.
func needsHDUpgrade(av Avatar, ar domain.Artist) bool {
	if av.Source == SourceConfig || ar.AvatarURL != "" || av.URL == "" {
		return false
	}
	if upgradeImageURL(av.URL, av.Source) != av.URL {
		return true
	}
	if av.Image != nil {
		b := av.Image.Bounds()
		if max(b.Dx(), b.Dy()) < minHDCachedDim {
			return true
		}
	}
	return false
}

// ResizeForCache scales img down so its longest side is at most maxDim while
// preserving aspect ratio. Smaller images are returned untouched.
func ResizeForCache(img image.Image, maxDim int) image.Image {
	if img == nil || maxDim <= 0 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || (w <= maxDim && h <= maxDim) {
		return img
	}
	var nw, nh int
	if w >= h {
		nw = maxDim
		nh = max(1, int(math.Round(float64(h)*float64(maxDim)/float64(w))))
	} else {
		nh = maxDim
		nw = max(1, int(math.Round(float64(w)*float64(maxDim)/float64(h))))
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	return dst
}

// hasAlpha reports whether any pixel in img is meaningfully translucent.
func hasAlpha(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return false
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a < 0xffff {
				return true
			}
		}
	}
	return false
}

// EncodeForCache downscales img to CacheMaxDim and encodes opaque images as
// JPEG (quality 88) and images with transparency as PNG.
func EncodeForCache(img image.Image) ([]byte, error) {
	scaled := ResizeForCache(img, CacheMaxDim)
	var buf bytes.Buffer
	if hasAlpha(scaled) {
		if err := png.Encode(&buf, scaled); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	if err := jpeg.Encode(&buf, scaled, &jpeg.Options{Quality: cacheJPEGQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DecodeFromCache decodes cached JPEG, PNG, GIF, or WebP bytes.
func DecodeFromCache(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// Fallback is the theme color of an artist without a picture: a fixed
// hue chosen by the name, so it stays the same between launches.
func Fallback(name string) color.RGBA {
	return hsl(nameHue(name), 0.55, 0.48)
}

func nameHue(name string) float64 {
	var h uint32 = 2166136261
	for _, b := range []byte(normalize.Key(name)) {
		h = (h ^ uint32(b)) * 16777619
	}
	return float64(h % 360)
}

func hsl(h, s, l float64) color.RGBA {
	c := (1 - abs(2*l-1)) * s
	x := c * (1 - abs(mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	f := func(v float64) uint8 { return uint8((v+m)*255 + 0.5) }
	return color.RGBA{f(r), f(g), f(b), 255}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func mod(a, b float64) float64 { return a - b*float64(int(a/b)) }

func applyManualColor(av Avatar, ar domain.Artist) Avatar {
	if c, ok := parseHex(ar.Color); ok {
		av.Color, av.Manual = c, true
	} else if av.Manual {
		av.Manual = false
		av.extractColor()
	}
	return av
}

// fetchOne finds one artist's picture. offline reports that no catalog
// could be reached at all, as opposed to none of them knowing the artist:
// the pass stops on the former.
func fetchOne(ctx context.Context, g Getters, ar domain.Artist, id string, old Avatar, refresh bool, now time.Time, state *lookupState) (av Avatar, offline bool) {
	if refresh {
		return revalidateOne(ctx, g, ar, old, now), false
	}
	av = Avatar{
		ArtistID: id, URL: ar.AvatarURL, Source: SourceConfig, Color: Fallback(ar.Name),
		FetchedAt: now,
	}
	if c, ok := parseHex(ar.Color); ok {
		av.Color, av.Manual = c, true
	}
	if av.URL == "none" {
		av.URL, av.Err = "", locales.AvatarDisabled()
		return av, false
	}
	if av.URL == "" {
		pic, source, offline, err := lookup(ctx, g, ar, state)
		if err != nil {
			av.Err = err.Error()
			return av, offline
		}
		av.URL, av.Source = pic, source
	}
	if old.URL == av.URL {
		seedValidators(g.Pictures, av.URL, old.ETag, old.LastModified)
	}
	resp, err := g.Pictures.Get(ctx, av.URL)
	if err != nil {
		av.Err = locales.AvatarDownloadFailed(err.Error())
		return av, false
	}
	if resp.NotModified {
		if old.Image != nil {
			old.Err, old.FetchedAt = "", now
			return old, false
		}
		av.Err = locales.AvatarEmpty()
		return av, false
	}
	if len(resp.Body) == 0 {
		av.Err = locales.AvatarEmpty()
		return av, false
	}
	img, _, err := image.Decode(bytes.NewReader(resp.Body))
	if err != nil {
		av.Err = locales.AvatarDecodeFailed(err.Error())
		return av, false
	}
	av.Image = img
	av.Hash = hashBytes(resp.Body)
	av.ETag, av.LastModified = resp.ETag, resp.LastModified
	av.extractColor()
	return av, false
}

// revalidateOne asks whether a cached picture changed, with its validators.
// It keeps the cached image unless the server sent different bytes.
func revalidateOne(ctx context.Context, g Getters, ar domain.Artist, old Avatar, now time.Time) Avatar {
	av := applyManualColor(old, ar)
	av.Err = ""
	av.FetchedAt = now
	seedValidators(g.Pictures, av.URL, old.ETag, old.LastModified)
	resp, err := g.Pictures.Get(ctx, av.URL)
	if err != nil {
		av.Err = locales.AvatarDownloadFailed(err.Error())
		return av
	}
	if resp.NotModified {
		av.ETag, av.LastModified = resp.ETag, resp.LastModified
		return av
	}
	if len(resp.Body) == 0 {
		av.Err = locales.AvatarEmpty()
		return av
	}
	av.ETag, av.LastModified = resp.ETag, resp.LastModified
	hash := hashBytes(resp.Body)
	if av.Hash != "" && hash == av.Hash {
		return av // same picture: keep the cached one
	}
	img, _, err := image.Decode(bytes.NewReader(resp.Body))
	if err != nil {
		av.Err = locales.AvatarDecodeFailed(err.Error())
		return av
	}
	av.Image = img
	av.Hash = hash
	av.extractColor()
	return av
}

// seedValidators gives a fetcher the validators of the cached copy.
func seedValidators(get sources.Getter, raw, etag, lastModified string) {
	if cg, ok := get.(interface{ SetValidators(string, string, string) }); ok {
		cg.SetValidators(raw, etag, lastModified)
	}
}

func hashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func parseHex(s string) (color.RGBA, bool) {
	var r, g, b uint8
	if len(s) != 7 || s[0] != '#' {
		return color.RGBA{}, false
	}
	if _, err := fmt.Sscanf(s[1:], "%02x%02x%02x", &r, &g, &b); err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{r, g, b, 255}, true
}
