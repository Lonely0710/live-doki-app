package views

import (
	"context"
	"image"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/locales"
)

// The current configuration wins over cached colors. Missing and
// monochrome photos use the same stable artist hue on every surface.
func (a *App) artistColor(id, name string) ui.Color {
	if col, ok := a.colors[id]; ok {
		return col
	}
	av, _ := a.opt.Avatars.Get(id)
	f := av.ThemeColor(name)
	return ui.RGB(f.R, f.G, f.B)
}

// entryArtist is the artist an entry is drawn for: its first.
func (a *App) entryArtist(e domain.Entry) (id, name string) {
	for _, id := range e.ArtistIDs {
		if ar, ok := a.snap.Artist(id); ok {
			return id, ar.Name
		}
	}
	return "", ""
}

// Calendar dates use Tokyo days, independently of whether an application
// round which opened on an earlier date is still accepting entries.
func (a *App) entryPalette(e domain.Entry) theme.ArtistPalette {
	today := a.today()
	base := theme.KindColor(e.Kind, e.Status)
	if e.Kind == domain.EntryLive && e.Status != domain.StatusCancelled && e.Status != domain.StatusPostponed {
		if id, name := a.entryArtist(e); id != "" {
			base = a.artistColor(id, name)
		}
		if e.Date == today {
			return theme.TodayLive(base)
		}
	}
	return theme.CalendarPalette(base, e.Date, today)
}

const (
	minCardBackdropDim = 400
	minCardBackdropAlt = 320
)

// trimLetterbox removes symmetric baked-in horizontal or vertical matte bars
// (e.g. square JPG avatars wrapping a widescreen press photo with white bands)
// from high-resolution artist photos. Single-sided uniform skies/studio walls
// are left untouched.
func trimLetterbox(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < minCardBackdropDim || h < minCardBackdropDim {
		return img
	}
	const (
		maxUniformStd = 9.0
		maxEdgeDelta  = 14.0
		maxPairDelta  = 20.0
		minBarFrac    = 0.04
		maxBarSumFrac = 0.55
		seamMargin    = 2
	)
	x0, y0, x1, y1 := b.Min.X, b.Min.Y, b.Max.X, b.Max.Y
	xStep := max(1, w/128)
	tR, tG, tB, tStd := rowUniformStats(img, y0, x0, x1, xStep)
	bR, bG, bB, bStd := rowUniformStats(img, y1-1, x0, x1, xStep)
	if tStd < maxUniformStd && bStd < maxUniformStd && colorsClose(tR, tG, tB, bR, bG, bB, maxPairDelta) {
		top := 0
		for top < h/2 {
			r, g, bl, std := rowUniformStats(img, y0+top, x0, x1, xStep)
			if std >= maxUniformStd || !colorsClose(r, g, bl, tR, tG, tB, maxEdgeDelta) {
				break
			}
			top++
		}
		bot := 0
		for bot < h/2 {
			r, g, bl, std := rowUniformStats(img, y1-1-bot, x0, x1, xStep)
			if std >= maxUniformStd || !colorsClose(r, g, bl, bR, bG, bB, maxEdgeDelta) {
				break
			}
			bot++
		}
		if top >= int(float64(h)*minBarFrac) && bot >= int(float64(h)*minBarFrac) && top+bot <= int(float64(h)*maxBarSumFrac) {
			ny0, ny1 := y0+top+seamMargin, y1-bot-seamMargin
			if ny1-ny0 >= h/3 &&
				rowNonBgFrac(img, ny0, x0, x1, xStep, tR, tG, tB, maxEdgeDelta) >= 0.60 &&
				rowNonBgFrac(img, ny1-1, x0, x1, xStep, bR, bG, bB, maxEdgeDelta) >= 0.60 {
				y0, y1 = ny0, ny1
			}
		}
	}
	ch := y1 - y0
	yStep := max(1, ch/128)
	lR, lG, lB, lStd := colUniformStats(img, x0, y0, y1, yStep)
	rR, rG, rB, rStd := colUniformStats(img, x1-1, y0, y1, yStep)
	if lStd < maxUniformStd && rStd < maxUniformStd && colorsClose(lR, lG, lB, rR, rG, rB, maxPairDelta) {
		left := 0
		for left < w/2 {
			r, g, bl, std := colUniformStats(img, x0+left, y0, y1, yStep)
			if std >= maxUniformStd || !colorsClose(r, g, bl, lR, lG, lB, maxEdgeDelta) {
				break
			}
			left++
		}
		right := 0
		for right < w/2 {
			r, g, bl, std := colUniformStats(img, x1-1-right, y0, y1, yStep)
			if std >= maxUniformStd || !colorsClose(r, g, bl, rR, rG, rB, maxEdgeDelta) {
				break
			}
			right++
		}
		if left >= int(float64(w)*minBarFrac) && right >= int(float64(w)*minBarFrac) && left+right <= int(float64(w)*maxBarSumFrac) {
			nx0, nx1 := x0+left+seamMargin, x1-right-seamMargin
			if nx1-nx0 >= w/3 &&
				colNonBgFrac(img, nx0, y0, y1, yStep, lR, lG, lB, maxEdgeDelta) >= 0.60 &&
				colNonBgFrac(img, nx1-1, y0, y1, yStep, rR, rG, rB, maxEdgeDelta) >= 0.60 {
				x0, x1 = nx0, nx1
			}
		}
	}
	if x0 == b.Min.X && y0 == b.Min.Y && x1 == b.Max.X && y1 == b.Max.Y {
		return img
	}
	dst := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	draw.Draw(dst, dst.Bounds(), img, image.Pt(x0, y0), draw.Src)
	return dst
}

func colorsClose(r1, g1, b1, r2, g2, b2, tol float64) bool {
	return math.Abs(r1-r2) <= tol && math.Abs(g1-g2) <= tol && math.Abs(b1-b2) <= tol
}

func rowUniformStats(img image.Image, y, x0, x1, step int) (meanR, meanG, meanB, maxStd float64) {
	var sr, sg, sb, sr2, sg2, sb2 float64
	var n float64
	for x := x0; x < x1; x += step {
		r16, g16, b16, _ := img.At(x, y).RGBA()
		r, g, b := float64(r16>>8), float64(g16>>8), float64(b16>>8)
		sr += r
		sg += g
		sb += b
		sr2 += r * r
		sg2 += g * g
		sb2 += b * b
		n++
	}
	if n == 0 {
		return 0, 0, 0, 0
	}
	meanR, meanG, meanB = sr/n, sg/n, sb/n
	stdR := math.Sqrt(max(0, sr2/n-meanR*meanR))
	stdG := math.Sqrt(max(0, sg2/n-meanG*meanG))
	stdB := math.Sqrt(max(0, sb2/n-meanB*meanB))
	return meanR, meanG, meanB, max(stdR, max(stdG, stdB))
}

func colUniformStats(img image.Image, x, y0, y1, step int) (meanR, meanG, meanB, maxStd float64) {
	var sr, sg, sb, sr2, sg2, sb2 float64
	var n float64
	for y := y0; y < y1; y += step {
		r16, g16, b16, _ := img.At(x, y).RGBA()
		r, g, b := float64(r16>>8), float64(g16>>8), float64(b16>>8)
		sr += r
		sg += g
		sb += b
		sr2 += r * r
		sg2 += g * g
		sb2 += b * b
		n++
	}
	if n == 0 {
		return 0, 0, 0, 0
	}
	meanR, meanG, meanB = sr/n, sg/n, sb/n
	stdR := math.Sqrt(max(0, sr2/n-meanR*meanR))
	stdG := math.Sqrt(max(0, sg2/n-meanG*meanG))
	stdB := math.Sqrt(max(0, sb2/n-meanB*meanB))
	return meanR, meanG, meanB, max(stdR, max(stdG, stdB))
}

func rowNonBgFrac(img image.Image, y, x0, x1, step int, bgR, bgG, bgB, tol float64) float64 {
	var diff, n float64
	for x := x0; x < x1; x += step {
		r16, g16, b16, _ := img.At(x, y).RGBA()
		if !colorsClose(float64(r16>>8), float64(g16>>8), float64(b16>>8), bgR, bgG, bgB, tol) {
			diff++
		}
		n++
	}
	if n == 0 {
		return 0
	}
	return diff / n
}

func colNonBgFrac(img image.Image, x, y0, y1, step int, bgR, bgG, bgB, tol float64) float64 {
	var diff, n float64
	for y := y0; y < y1; y += step {
		r16, g16, b16, _ := img.At(x, y).RGBA()
		if !colorsClose(float64(r16>>8), float64(g16>>8), float64(b16>>8), bgR, bgG, bgB, tol) {
			diff++
		}
		n++
	}
	if n == 0 {
		return 0
	}
	return diff / n
}

// extendWideToSquare pads a wide landscape trimmed photo (e.g. widescreen band
// press shots after matte-bar trimming) vertically to a square using smoothed
// edge-clamped rows so circular and feathered avatars keep every band member.
func extendWideToSquare(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= h || h <= 0 || w > h*2 {
		return img
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, w))
	yOff := (w - h) / 2
	draw.Draw(dst, image.Rect(0, yOff, w, yOff+h), img, b.Min, draw.Src)

	fillRow := func(srcY, dstY, rad int) {
		prefR := make([]int, w+1)
		prefG := make([]int, w+1)
		prefB := make([]int, w+1)
		prefA := make([]int, w+1)
		sOff := srcY * dst.Stride
		for x := 0; x < w; x++ {
			p := sOff + x*4
			prefR[x+1] = prefR[x] + int(dst.Pix[p])
			prefG[x+1] = prefG[x] + int(dst.Pix[p+1])
			prefB[x+1] = prefB[x] + int(dst.Pix[p+2])
			prefA[x+1] = prefA[x] + int(dst.Pix[p+3])
		}
		dOff := dstY * dst.Stride
		for x := 0; x < w; x++ {
			l := max(0, x-rad)
			r := min(w-1, x+rad)
			cnt := r - l + 1
			p := dOff + x*4
			dst.Pix[p] = uint8((prefR[r+1] - prefR[l]) / cnt)
			dst.Pix[p+1] = uint8((prefG[r+1] - prefG[l]) / cnt)
			dst.Pix[p+2] = uint8((prefB[r+1] - prefB[l]) / cnt)
			dst.Pix[p+3] = uint8((prefA[r+1] - prefA[l]) / cnt)
		}
	}

	for y := 0; y < yOff; y++ {
		dist := yOff - y
		fillRow(yOff, y, min(18, dist/3+1))
	}
	botSrc := yOff + h - 1
	for y := yOff + h; y < w; y++ {
		dist := y - botSrc
		fillRow(botSrc, y, min(18, dist/3+1))
	}
	return dst
}

// cropUniformLogo detects a sparse logo/emblem on a uniform solid background
// (e.g. an apple-touch-icon or ogimg.png), keeps the opaque background intact,
// and crops tightly into a square padded by padFactor around the emblem.
func cropUniformLogo(src image.Image, padFactor float64) (*image.NRGBA, bool) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 16 || h < 16 {
		return nil, false
	}
	// Reject ordinary photos using just the border samples. Converting
	// every full-size JPEG to NRGBA here used to stall the first list frame.
	xStep := max(1, w/128)
	yStep := max(1, h/128)
	tR, tG, tB, tStd := rowUniformStats(src, b.Min.Y, b.Min.X, b.Max.X, xStep)
	bR, bG, bB, bStd := rowUniformStats(src, b.Max.Y-1, b.Min.X, b.Max.X, xStep)
	lR, lG, lB, lStd := colUniformStats(src, b.Min.X, b.Min.Y, b.Max.Y, yStep)
	rR, rG, rB, rStd := colUniformStats(src, b.Max.X-1, b.Min.Y, b.Max.Y, yStep)
	if tStd >= 6.0 || bStd >= 6.0 || lStd >= 6.0 || rStd >= 6.0 {
		return nil, false
	}
	if !colorsClose(tR, tG, tB, bR, bG, bB, 10.0) ||
		!colorsClose(tR, tG, tB, lR, lG, lB, 10.0) ||
		!colorsClose(tR, tG, tB, rR, rG, rB, 10.0) {
		return nil, false
	}
	bgR := (tR + bR + lR + rR) * 0.25
	bgG := (tG + bG + lG + rG) * 0.25
	bgB := (tB + bB + lB + rB) * 0.25

	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), src, b.Min, draw.Src)
	minX, maxX, minY, maxY := w, -1, h, -1
	fgCount := 0
	for y := 0; y < h; y++ {
		row := y * nrgba.Stride
		for x := 0; x < w; x++ {
			off := row + x*4
			dr := float64(nrgba.Pix[off]) - bgR
			dg := float64(nrgba.Pix[off+1]) - bgG
			db := float64(nrgba.Pix[off+2]) - bgB
			if dr*dr+dg*dg+db*db > 100.0 {
				fgCount++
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
	fgFrac := float64(fgCount) / float64(w*h)
	if fgFrac < 0.01 || fgFrac > 0.45 || maxX < minX || maxY < minY {
		return nil, false
	}

	bw, bh := maxX-minX+1, maxY-minY+1
	side := max(1, int(math.Ceil(float64(max(bw, bh))*padFactor)))
	cx, cy := (minX+maxX)/2, (minY+maxY)/2
	sx0, sy0 := cx-side/2, cy-side/2
	bg := []byte{uint8(math.Round(bgR)), uint8(math.Round(bgG)), uint8(math.Round(bgB)), 255}
	out := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:i+4], bg)
	}
	for y := 0; y < side; y++ {
		sy := sy0 + y
		if sy < 0 || sy >= h {
			continue
		}
		sRow := sy * nrgba.Stride
		dRow := y * out.Stride
		for x := 0; x < side; x++ {
			sx := sx0 + x
			if sx < 0 || sx >= w {
				continue
			}
			sOff := sRow + sx*4
			dOff := dRow + x*4
			copy(out.Pix[dOff:dOff+4], nrgba.Pix[sOff:sOff+4])
		}
	}
	return out, true
}

// Keep the HD originals for stage cards. A list portrait is at most 34pt,
// and the largest feathered portrait is 104pt.
func portraitImage(src image.Image, maxSide int, pad float64) image.Image {
	img := trimLetterbox(src)
	if logo, ok := cropUniformLogo(img, pad); ok {
		img = logo
	}
	b := img.Bounds()
	if size := max(b.Dx(), b.Dy()); size > maxSide {
		w, h := max(1, b.Dx()*maxSide/size), max(1, b.Dy()*maxSide/size)
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}
	return extendWideToSquare(img)
}

// Prepare the small portraits on a worker, then publish them together. If
// synchronization replaced any image, leave the newer UI cache alone.
func (a *App) warmPortraits(ctx context.Context) {
	store := a.opt.Avatars
	version := store.Version()
	a.opt.Go(func() {
		thumbs := make(map[string]image.Image)
		for id, av := range store.Snapshot() {
			if ctx.Err() != nil {
				return
			}
			if av.Image != nil {
				thumbs[id] = portraitImage(av.Image, 128, 1.42)
			}
		}
		if len(thumbs) == 0 || ctx.Err() != nil {
			return
		}
		a.opt.Post(func() {
			if ctx.Err() != nil || version != store.Version() {
				return
			}
			for id, img := range thumbs {
				if a.bitmaps[id] == nil {
					a.bitmaps[id] = ui.NewBitmap(img)
				}
			}
		})
	})
}

// bitmap is an artist's avatar picture, made into a texture once.
func (a *App) bitmap(id string) *ui.Bitmap {
	if b, ok := a.bitmaps[id]; ok {
		return b
	}
	av, ok := a.opt.Avatars.Get(id)
	if !ok || av.Image == nil {
		return nil
	}
	b := ui.NewBitmap(portraitImage(av.Image, 128, 1.42))
	a.bitmaps[id] = b
	return b
}

// cardBitmap returns a high-resolution letterbox-trimmed backdrop suitable for
// full-bleed carousel and grid cards. Small icons (< minCardBackdropDim) and
// uniform-background logos fall back to the official hero photo or nil (crisp
// bespoke vector gradient).
func (a *App) cardBitmap(id string, bv *stageBrandVisual) *ui.Bitmap {
	b, ok := a.cardBitmaps[id]
	if !ok {
		if av, found := a.opt.Avatars.Get(id); found && av.Image != nil {
			b = cardBackdrop(av.Image)
			a.cardBitmaps[id] = b
		}
	}
	if b == nil && bv != nil {
		return bv.heroBmp
	}
	return b
}

func cardBackdrop(img image.Image) *ui.Bitmap {
	if img == nil {
		return nil
	}
	img = trimLetterbox(img)
	tw, th := img.Bounds().Dx(), img.Bounds().Dy()
	if max(tw, th) < minCardBackdropDim || min(tw, th) < minCardBackdropAlt {
		return nil
	}
	if _, isLogo := cropUniformLogo(img, 1); isLogo {
		return nil
	}
	return ui.NewBitmap(img)
}

// featheredBitmap returns a cached square-cropped portrait with a smooth radial
// alpha feather so it blends naturally into the artist's paper surface with no border.
func (a *App) featheredBitmap(id string) *ui.Bitmap {
	if b, ok := a.featheredBitmaps[id]; ok {
		return b
	}
	av, ok := a.opt.Avatars.Get(id)
	if !ok || av.Image == nil {
		return nil
	}
	src := portraitImage(av.Image, 320, 1.58)
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	side := min(sw, sh)
	x0 := sb.Min.X + (sw-side)/2
	y0 := sb.Min.Y + int(float64(sh-side)*0.22)
	crop := image.Rect(x0, y0, x0+side, y0+side)
	dst := image.NewNRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), src, crop.Min, draw.Src)
	cx, cy := float64(side)*0.5, float64(side)*0.5
	half := float64(side) * 0.5
	for y := 0; y < side; y++ {
		dy := (float64(y) + 0.5 - cy) / half
		row := y * dst.Stride
		for x := 0; x < side; x++ {
			dx := (float64(x) + 0.5 - cx) / half
			r := math.Hypot(dx, dy)
			var mask float64
			switch {
			case r <= 0.74:
				mask = 1
			case r >= 0.98:
				mask = 0
			default:
				t := (r - 0.74) / 0.24
				mask = 1 - t*t*(3-2*t)
			}
			off := row + x*4 + 3
			dst.Pix[off] = uint8(math.Round(float64(dst.Pix[off]) * mask))
		}
	}
	b := ui.NewBitmap(dst)
	a.featheredBitmaps[id] = b
	return b
}

func (a *App) drawDefaultAvatar(box ui.Element, c *ui.Context, id, name string) ui.Element {
	col := a.artistColor(id, name)
	art := a.defaultAvatar(id, col)
	animate := !c.Preferences().ReduceMotion
	var target float32
	if box.Hovered() && animate {
		target = 1
	}
	hover := box.Animate("avatar-hover", target, 220*time.Millisecond)
	phase := avatarPhaseOffset(id)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		art.draw(p, r, phase, animate, hover)
	})
	return box
}

// avatarView is an artist's avatar: the picture in a circle ringed by the
// theme color, or the themed animated Kuriko portrait while there is no picture.
func (a *App) avatarView(c *ui.Context, id, name string, size float32) ui.Element {
	col := a.artistColor(id, name)
	ring := max(1.5, size/22)
	box := ui.Box(c).Size(size, size).Radius(size / 2).Shrink(0).Center().
		Role(ui.RoleImage).Label(locales.ArtistAvatarRole(name))
	if bmp := a.bitmap(id); bmp != nil {
		in := size - 2*ring
		box.Background(col).Children(func() {
			ui.Box(c).Size(in, in).Radius(in / 2).Clip().Children(func() {
				ui.Image(c, bmp).Fit(ui.Cover).Size(in, in)
			})
		})
		return box
	}
	return a.drawDefaultAvatar(box, c, id, name)
}

// avatarCircleView renders an artist's photo directly as a clean circle with
// no colored outer ring, falling back to the animated Kuriko portrait.
func (a *App) avatarCircleView(c *ui.Context, id, name string, size float32) ui.Element {
	box := ui.Box(c).Size(size, size).Radius(size / 2).Shrink(0).Center().
		Role(ui.RoleImage).Label(locales.ArtistAvatarRole(name))
	if bmp := a.bitmap(id); bmp != nil {
		box.Clip().Children(func() {
			ui.Image(c, bmp).Fit(ui.Cover).Size(size, size)
		})
		return box
	}
	return a.drawDefaultAvatar(box, c, id, name)
}

// featheredAvatarView renders a borderless radially feathered artist portrait
// so it blends smoothly into the surrounding tinted surface, falling back to
// the animated Kuriko portrait when no photo is cached.
func (a *App) featheredAvatarView(c *ui.Context, id, name string, size, fallbackSize, mTop, mRight, mBottom, mLeft float32) ui.Element {
	if bmp := a.featheredBitmap(id); bmp != nil {
		img := ui.Image(c, bmp).Fit(ui.Cover).Size(size, size).Shrink(0).
			Role(ui.RoleImage).Label(locales.ArtistAvatarRole(name))
		if mTop != 0 || mRight != 0 || mBottom != 0 || mLeft != 0 {
			img.Margin(mTop, mRight, mBottom, mLeft)
		}
		return img
	}
	box := ui.Box(c).Size(fallbackSize, fallbackSize).Radius(fallbackSize / 2).Shrink(0).Center().
		Role(ui.RoleImage).Label(locales.ArtistAvatarRole(name))
	return a.drawDefaultAvatar(box, c, id, name)
}
