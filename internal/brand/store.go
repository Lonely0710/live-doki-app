package brand

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"net/url"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/webp"

	"livedoki/internal/avatar"
	"livedoki/internal/domain"
	"livedoki/internal/sources"
)

const (
	// RevalidateTTL skips re-fetching recently inspected official sites at launch.
	RevalidateTTL = 7 * 24 * time.Hour
	// ErrorBackoff avoids repeatedly hitting sites that returned 403/robots/network errors.
	ErrorBackoff = 24 * time.Hour
	// MaxAssetBytes bounds raster downloads from official websites.
	MaxAssetBytes = 4 << 20
	// MaxSVGBytes bounds SVG logo downloads.
	MaxSVGBytes = 512 << 10
	// HeroMaxDim caps cached official key visual (og:image) size.
	HeroMaxDim = 1800
	// LogoMaxDim caps cached raster official logo size.
	LogoMaxDim = 600
	// IconMaxDim caps cached official site icon size.
	IconMaxDim = 256
)

// Target describes one public official webpage (artist site, tour page, or
// festival site) whose favicon, logo, key visual, and theme color can be cached.
type Target struct {
	ID          string
	OfficialURL string
}

// Asset holds the public official visual resources fetched from one artist's website
// or tour/festival microsite.
type Asset struct {
	ArtistID       string
	OfficialURL    string
	HeroURL        string
	HeroImage      image.Image
	BgURL          string
	BgImage        image.Image
	LogoURL        string
	LogoSVG        []byte
	LogoImage      image.Image
	LogoIsLight    bool
	LogoIsMono     bool
	LogoAltURL     string
	LogoAltSVG     []byte
	LogoAltImage   image.Image
	LogoAltIsLight bool
	LogoAltIsMono  bool
	IconURL        string
	IconSVG        []byte
	IconImage      image.Image
	TitleURL       string
	TitleSVG       []byte
	TitleImage     image.Image
	TitleIsLight   bool
	TitleIsMono    bool
	ThemeColor     color.RGBA
	HasThemeColor  bool
	FetchedAt      time.Time
	Err            string
}

// HasLogo reports whether any official logo (SVG or raster) is stored.
func (a Asset) HasLogo() bool {
	return len(a.LogoSVG) > 0 || a.LogoImage != nil || len(a.LogoAltSVG) > 0 || a.LogoAltImage != nil
}

// Store holds fetched official-site visual assets safely across goroutines.
type Store struct {
	Now func() time.Time

	mu         sync.RWMutex
	m          map[string]Asset
	version    int
	running    bool
	OnChange   func(artistID string)
	OnProgress func()
}

// NewStore returns an empty official-brand store.
func NewStore() *Store { return &Store{m: map[string]Asset{}} }

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Get returns the cached brand asset for artist id.
func (s *Store) Get(id string) (Asset, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.m[id]
	return a, ok
}

// Version increments on every store mutation.
func (s *Store) Version() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}

// Clear drops all artist and tour assets without firing change or progress
// callbacks. Stop the fetch workers first so they cannot repopulate the store.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = make(map[string]Asset)
	s.version++
}

// Restore loads cached assets before the first UI frame without firing OnChange.
func (s *Store) Restore(m map[string]Asset) {
	s.mu.Lock()
	if s.m == nil {
		s.m = map[string]Asset{}
	}
	for id, a := range m {
		s.m[id] = a
	}
	s.version++
	s.mu.Unlock()
}

// Snapshot returns a shallow copy suitable for disk persistence.
func (s *Store) Snapshot() map[string]Asset {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]Asset, len(s.m))
	for id, a := range s.m {
		out[id] = a
	}
	return out
}

func (s *Store) put(a Asset) {
	s.mu.Lock()
	if s.m == nil {
		s.m = map[string]Asset{}
	}
	s.m[a.ArtistID] = a
	s.version++
	fn := s.OnChange
	s.mu.Unlock()
	if fn != nil {
		fn(a.ArtistID)
	}
}

// Fetch politely discovers and downloads official visual resources for each
// artist with an OfficialURL. Single-asset download failures never drop the rest.
// Returns true if this call executed a pass (false if another pass was already running).
func (s *Store) Fetch(ctx context.Context, g sources.Getter, artists []domain.Artist, force bool) bool {
	targets := make([]Target, 0, len(artists))
	for _, ar := range artists {
		if ar.OfficialURL == "" {
			continue
		}
		targets = append(targets, Target{ID: avatar.ArtistID(ar), OfficialURL: ar.OfficialURL})
	}
	return s.FetchTargets(ctx, g, targets, force)
}

// FetchTargets politely discovers and downloads official visual resources for
// arbitrary public pages (artists, tours, or festivals). Returns true if this
// call executed a pass (false if another pass was already running).
func (s *Store) FetchTargets(ctx context.Context, g sources.Getter, targets []Target, force bool) bool {
	if g == nil || len(targets) == 0 {
		return false
	}
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return false
	}
	s.running = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	now := s.now()
	seen := make(map[string]bool, len(targets))
	rawCache := make(map[string][]byte, len(targets)*2)
	s.mu.RLock()
	lastVer := s.version
	onProg := s.OnProgress
	s.mu.RUnlock()
	updated := 0
	for _, t := range targets {
		if ctx.Err() != nil {
			return true
		}
		if t.ID == "" || t.OfficialURL == "" || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		s.fetchTarget(ctx, g, t, now, force, rawCache)
		s.mu.RLock()
		curVer := s.version
		s.mu.RUnlock()
		if curVer != lastVer {
			lastVer = curVer
			updated++
			if onProg != nil && updated%5 == 0 {
				onProg()
			}
		}
	}
	return true
}

func fetchRaw(ctx context.Context, g sources.Getter, rawURL string, rawCache map[string][]byte) ([]byte, string, error) {
	if rawCache != nil {
		if cached, ok := rawCache[rawURL]; ok {
			return cached, rawURL, nil
		}
	}
	resp, err := g.Get(ctx, rawURL)
	if err != nil {
		return nil, "", err
	}
	body := resp.Body
	if len(body) == 0 && resp.Text != "" {
		body = []byte(resp.Text)
	}
	if len(body) == 0 {
		return nil, resp.URL, errInvalidImage
	}
	finalURL := resp.URL
	if finalURL == "" {
		finalURL = rawURL
	}
	if rawCache != nil {
		cp := append([]byte(nil), body...)
		rawCache[rawURL] = cp
		if finalURL != rawURL {
			rawCache[finalURL] = cp
		}
	}
	return body, finalURL, nil
}

func (s *Store) fetchTarget(ctx context.Context, g sources.Getter, t Target, now time.Time, force bool, rawCache map[string][]byte) {
	if !force {
		if old, ok := s.Get(t.ID); ok && old.OfficialURL == t.OfficialURL && !old.FetchedAt.IsZero() && !now.Before(old.FetchedAt) {
			ttl := RevalidateTTL
			if old.Err != "" {
				ttl = ErrorBackoff
			}
			if now.Sub(old.FetchedAt) < ttl {
				return
			}
		}
	}
	htmlBytes, pageURL, err := fetchRaw(ctx, g, t.OfficialURL, rawCache)
	if err != nil {
		if old, ok := s.Get(t.ID); ok && (old.HasLogo() || old.IconImage != nil || len(old.IconSVG) > 0) {
			return
		}
		s.put(Asset{ArtistID: t.ID, OfficialURL: t.OfficialURL, FetchedAt: now, Err: err.Error()})
		return
	}
	if pageURL == "" {
		pageURL = t.OfficialURL
	}
	isTour := strings.HasPrefix(t.ID, "tour:")
	cand := Extract(pageURL, htmlBytes)
	asset := Asset{
		ArtistID:      t.ID,
		OfficialURL:   t.OfficialURL,
		LogoURL:       cand.LogoURL,
		LogoAltURL:    cand.LogoAltURL,
		ThemeColor:    cand.ThemeColor,
		HasThemeColor: cand.HasThemeColor,
		FetchedAt:     now,
	}
	if cand.LogoURL != "" {
		asset.LogoSVG, asset.LogoImage, asset.LogoIsLight, asset.LogoIsMono = fetchLogo(ctx, g, cand.LogoURL, rawCache)
		if isWhiteVariant(cand.LogoURL) {
			asset.LogoIsLight = true
		}
	}
	if cand.LogoAltURL != "" {
		asset.LogoAltSVG, asset.LogoAltImage, asset.LogoAltIsLight, asset.LogoAltIsMono = fetchLogo(ctx, g, cand.LogoAltURL, rawCache)
		if isWhiteVariant(cand.LogoAltURL) {
			asset.LogoAltIsLight = true
		}
	}
	if isTour && cand.TourTitleURL != "" {
		asset.TitleURL = cand.TourTitleURL
		asset.TitleSVG, asset.TitleImage, asset.TitleIsLight, asset.TitleIsMono = fetchLogo(ctx, g, cand.TourTitleURL, rawCache)
	}
	// Hero resolution: prefer tour-specific key visual on tour pages.
	var heroCandidates []string
	if isTour && cand.TourHeroURL != "" {
		heroCandidates = append(heroCandidates, cand.TourHeroURL)
	}
	if cand.HeroURL != "" {
		heroCandidates = append(heroCandidates, cand.HeroURL)
	}
	for _, hu := range heroCandidates {
		if img, err := fetchImage(ctx, g, hu, HeroMaxDim, rawCache); err == nil && IsUsableHero(img) {
			asset.HeroImage = img
			asset.HeroURL = hu
			break
		}
	}
	// Icon resolution: tour emblem candidates → declared link icons → /favicon.ico → square logo → cropped hero.
	triedIcon := map[string]bool{}
	tryIcon := func(rawURL string) bool {
		if rawURL == "" || triedIcon[rawURL] {
			return false
		}
		triedIcon[rawURL] = true
		lu := strings.ToLower(rawURL)
		if isSVGURL(rawURL) {
			body, _, err := fetchRaw(ctx, g, rawURL, rawCache)
			if err != nil || len(body) > MaxSVGBytes || !bytes.Contains(bytes.ToLower(body), []byte("<svg")) {
				return false
			}
			asset.IconSVG = append([]byte(nil), body...)
			asset.IconURL = rawURL
			return true
		}
		body, _, err := fetchRaw(ctx, g, rawURL, rawCache)
		if err != nil || len(body) > MaxAssetBytes {
			return false
		}
		decoded, err := decodeRaster(rawURL, body)
		if err != nil {
			return false
		}
		if strings.Contains(lu, "coming_soon") {
			asset.IconImage = cropSpriteUpperIcon(decoded, IconMaxDim)
		} else {
			asset.IconImage = avatar.ResizeForCache(decoded, IconMaxDim)
		}
		asset.IconURL = rawURL
		return asset.IconImage != nil
	}
	if isTour {
		for _, u := range cand.TourIconURLs {
			if tryIcon(u) {
				break
			}
		}
	}
	if asset.IconImage == nil && len(asset.IconSVG) == 0 {
		for _, u := range cand.IconURLs {
			if tryIcon(u) {
				break
			}
		}
	}
	if asset.IconImage == nil && len(asset.IconSVG) == 0 {
		if favURL := originFaviconURL(pageURL); favURL != "" {
			tryIcon(favURL)
		}
	}
	if asset.IconImage == nil && len(asset.IconSVG) == 0 && asset.LogoImage != nil {
		b := asset.LogoImage.Bounds()
		if b.Dx() > 0 && b.Dy() > 0 {
			ratio := float64(max(b.Dx(), b.Dy())) / float64(min(b.Dx(), b.Dy()))
			if ratio <= 1.6 {
				asset.IconImage = avatar.ResizeForCache(asset.LogoImage, IconMaxDim)
			}
		}
	}
	if asset.IconImage == nil && len(asset.IconSVG) == 0 && asset.HeroImage != nil {
		asset.IconImage = squareCropThumb(asset.HeroImage, IconMaxDim)
	}
	// Theme color & official microsite CSS background resolution.
	if len(cand.CSSURLs) > 0 {
		slug := pagePathSlug(pageURL)
		for _, cu := range cand.CSSURLs {
			body, _, err := fetchRaw(ctx, g, cu, rawCache)
			if err != nil || len(body) > MaxSVGBytes {
				continue
			}
			if !asset.HasThemeColor {
				if col, ok := ExtractCSSThemeColor(body, slug); ok {
					asset.ThemeColor = col
					asset.HasThemeColor = true
				}
			}
			if isTour && asset.BgImage == nil {
				if bgURL := ExtractCSSBackgroundURL(cu, body); bgURL != "" {
					if img, err := fetchImage(ctx, g, bgURL, HeroMaxDim, rawCache); err == nil && img.Bounds().Dx() >= 200 && img.Bounds().Dy() >= 200 {
						asset.BgURL = bgURL
						asset.BgImage = img
					}
				}
			}
			if asset.HasThemeColor && (!isTour || asset.BgImage != nil) {
				break
			}
		}
	}
	if !asset.HasThemeColor {
		skipHeroColor := isTour && IsGenericShareImage(asset.HeroURL)
		for i, src := range []image.Image{asset.HeroImage, asset.IconImage} {
			if src == nil || (i == 0 && skipHeroColor) {
				continue
			}
			if col, share := avatar.Dominant(src); share > 0 && !isNeutralGray(col) {
				asset.ThemeColor = col
				asset.HasThemeColor = true
				break
			}
		}
	}
	s.put(asset)
}

// IsGenericShareImage reports whether rawURL looks like a generic site-wide
// share/OGP image rather than a tour-specific poster or key visual.
func IsGenericShareImage(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	lu := strings.ToLower(rawURL)
	return containsAny(lu, []string{"ogimg.png", "ogpshare", "common/ogp", "renewal2025/ogp", "seat_map", "seatmap", "rr_logo_icon"})
}

// IsSponsorLogo reports whether rawURL points to a sponsor, partner, or store
// logo rather than the artist's or tour's own wordmark.
func IsSponsorLogo(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	return containsAny(strings.ToLower(rawURL), []string{
		"suntory", "sponsor", "partner", "logo_brothers", "store_logo", "mart_logo", "logo_wess", "logo_maro",
	})
}

var sharedPortalHosts = []string{
	"sonymusic.co.jp", "universal-music.co.jp", "twitter.com", "x.com",
	"youtube.com", "instagram.com", "tiktok.com", "eplus.jp", "pia.jp", "l-tike.com",
}

func originFaviconURL(pageURL string) string {
	u, err := url.Parse(pageURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	if containsAny(u.Host, sharedPortalHosts) {
		return ""
	}
	return u.Scheme + "://" + u.Host + "/favicon.ico"
}

func squareCropThumb(img image.Image, maxDim int) image.Image {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	side := min(w, h)
	x0 := b.Min.X + (w-side)/2
	y0 := b.Min.Y + (h-side)/2
	dst := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			dst.Set(x, y, img.At(x0+x, y0+y))
		}
	}
	return avatar.ResizeForCache(dst, maxDim)
}

// cropSpriteUpperIcon extracts the non-dark pixel-art sprite from the upper
// 60% of a dark-background "coming soon" animation frame and pads it to a
// square thumbnail so the icon reads cleanly without the caption text.
func cropSpriteUpperIcon(img image.Image, maxDim int) image.Image {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	yLimit := b.Min.Y + (h*60)/100
	minX, minY := b.Max.X, yLimit
	maxX, maxY := b.Min.X, b.Min.Y
	found := false
	for y := b.Min.Y; y < yLimit; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			if a16 < 0x4000 {
				continue
			}
			lum := (0.299*float64(r16) + 0.587*float64(g16) + 0.114*float64(b16)) / 65535.0
			if lum > 0.14 {
				found = true
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if !found || maxX <= minX || maxY <= minY {
		return squareCropThumb(img, maxDim)
	}
	bw, bh := maxX-minX+1, maxY-minY+1
	side := max(bw, bh)
	pad := max(4, side/6)
	side += pad * 2
	cx := (minX + maxX) / 2
	cy := (minY + maxY) / 2
	x0 := cx - side/2
	y0 := cy - side/2
	dst := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		sy := y0 + y
		for x := 0; x < side; x++ {
			sx := x0 + x
			if sx >= b.Min.X && sx < b.Max.X && sy >= b.Min.Y && sy < b.Max.Y {
				dst.Set(x, y, img.At(sx, sy))
			} else {
				dst.SetNRGBA(x, y, color.NRGBA{R: 12, G: 14, B: 14, A: 255})
			}
		}
	}
	return avatar.ResizeForCache(dst, maxDim)
}

func fetchLogo(ctx context.Context, g sources.Getter, rawURL string, rawCache map[string][]byte) (svg []byte, img image.Image, isLight, isMono bool) {
	body, _, err := fetchRaw(ctx, g, rawURL, rawCache)
	if err != nil || len(body) == 0 {
		return nil, nil, false, false
	}
	trimmed := bytes.TrimSpace(body)
	if isSVGURL(rawURL) || bytes.Contains(bytes.ToLower(trimmed[:min(len(trimmed), 256)]), []byte("<svg")) {
		if len(body) > MaxSVGBytes {
			return nil, nil, false, false
		}
		if !bytes.Contains(bytes.ToLower(body), []byte("<svg")) {
			return nil, nil, false, false
		}
		mono := SVGIsMonochrome(body)
		light := isWhiteVariant(rawURL) || (!mono && SVGIsLight(body))
		return append([]byte(nil), body...), nil, light, mono
	}
	if len(body) > MaxAssetBytes {
		return nil, nil, false, false
	}
	decoded, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, nil, false, false
	}
	scaled := avatar.ResizeForCache(decoded, LogoMaxDim)
	light, mono := AnalyzeRasterLogo(scaled)
	return nil, scaled, light, mono
}

func fetchImage(ctx context.Context, g sources.Getter, rawURL string, maxDim int, rawCache map[string][]byte) (image.Image, error) {
	body, _, err := fetchRaw(ctx, g, rawURL, rawCache)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 || len(body) > MaxAssetBytes {
		return nil, errInvalidImage
	}
	if isSVGURL(rawURL) {
		return nil, errInvalidImage
	}
	decoded, err := decodeRaster(rawURL, body)
	if err != nil {
		return nil, err
	}
	return avatar.ResizeForCache(decoded, maxDim), nil
}

func decodeRaster(rawURL string, body []byte) (image.Image, error) {
	lu := strings.ToLower(rawURL)
	if isICOData(body) || strings.HasSuffix(lu, ".ico") || strings.Contains(lu, ".ico?") {
		if img, err := decodeICO(body); err == nil {
			return img, nil
		}
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	return img, err
}

func isICOData(b []byte) bool {
	return len(b) >= 6 && b[0] == 0 && b[1] == 0 && b[2] == 1 && b[3] == 0
}

// decodeICO selects the largest PNG or 24/32-bit DIB BMP icon entry from an ICO file.
func decodeICO(data []byte) (image.Image, error) {
	if !isICOData(data) {
		return nil, errInvalidImage
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count <= 0 || len(data) < 6+count*16 {
		return nil, errInvalidImage
	}
	bestArea := -1
	bestBPP := -1
	var best []byte
	for i := 0; i < count; i++ {
		off := 6 + i*16
		w := int(data[off])
		if w == 0 {
			w = 256
		}
		h := int(data[off+1])
		if h == 0 {
			h = 256
		}
		bpp := int(binary.LittleEndian.Uint16(data[off+6 : off+8]))
		size := int(binary.LittleEndian.Uint32(data[off+8 : off+12]))
		imgOff := int(binary.LittleEndian.Uint32(data[off+12 : off+16]))
		if imgOff < 6+count*16 || size <= 0 || imgOff+size > len(data) {
			continue
		}
		area := w * h
		if area > bestArea || (area == bestArea && bpp > bestBPP) {
			bestArea = area
			bestBPP = bpp
			best = data[imgOff : imgOff+size]
		}
	}
	if len(best) == 0 {
		return nil, errInvalidImage
	}
	if len(best) >= 8 && bytes.Equal(best[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return png.Decode(bytes.NewReader(best))
	}
	return decodeBMPDIB(best)
}

func decodeBMPDIB(dib []byte) (image.Image, error) {
	if len(dib) < 40 {
		return nil, errInvalidImage
	}
	hdrSize := int(binary.LittleEndian.Uint32(dib[0:4]))
	if hdrSize < 40 || hdrSize > len(dib) {
		return nil, errInvalidImage
	}
	w := int(int32(binary.LittleEndian.Uint32(dib[4:8])))
	totalH := int(int32(binary.LittleEndian.Uint32(dib[8:12])))
	bpp := int(binary.LittleEndian.Uint16(dib[14:16]))
	comp := binary.LittleEndian.Uint32(dib[16:20])
	if comp != 0 || w <= 0 || w > 512 || (bpp != 24 && bpp != 32) {
		return nil, errInvalidImage
	}
	topDown := totalH < 0
	if topDown {
		totalH = -totalH
	}
	h := totalH / 2
	if h <= 0 || h > 512 {
		return nil, errInvalidImage
	}
	bytesPerPx := bpp / 8
	rowStride := (w*bytesPerPx + 3) &^ 3
	xorEnd := hdrSize + rowStride*h
	if xorEnd > len(dib) {
		return nil, errInvalidImage
	}
	andStride := ((w + 31) / 32) * 4
	hasAND := xorEnd+andStride*h <= len(dib)

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	allZeroAlpha := bpp == 32
	if allZeroAlpha {
		for y := 0; y < h && allZeroAlpha; y++ {
			rowOff := hdrSize + y*rowStride
			for x := 0; x < w; x++ {
				if dib[rowOff+x*4+3] != 0 {
					allZeroAlpha = false
					break
				}
			}
		}
	}
	for y := 0; y < h; y++ {
		srcY := h - 1 - y
		if topDown {
			srcY = y
		}
		rowOff := hdrSize + srcY*rowStride
		andOff := xorEnd + srcY*andStride
		for x := 0; x < w; x++ {
			px := rowOff + x*bytesPerPx
			b, g, r := dib[px], dib[px+1], dib[px+2]
			a := uint8(255)
			if bpp == 32 && !allZeroAlpha {
				a = dib[px+3]
			} else if hasAND {
				byteIdx := x / 8
				bit := uint(7 - (x % 8))
				if (dib[andOff+byteIdx]>>bit)&1 != 0 {
					a = 0
				}
			}
			dst.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	return dst, nil
}

type staticErr string

func (e staticErr) Error() string { return string(e) }

const errInvalidImage = staticErr("invalid or oversized image")
