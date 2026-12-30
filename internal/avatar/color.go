package avatar

import (
	"image"
	"image/color"
	"math"
)

// Dominant finds a representative hue and the fraction of opaque samples
// supporting it. A zero share means no reliable hue (e.g. a B&W photo).
func Dominant(img image.Image) (color.RGBA, float64) {
	primary, share, _, _ := extractHues(img)
	return primary, share
}

func extractHues(img image.Image) (color.RGBA, float64, color.RGBA, float64) {
	const bins = 36
	type cluster struct {
		n              int
		score, r, g, b float64
	}
	var hues [bins]cluster
	var total, sr, sg, sb int
	bounds := img.Bounds()
	step := max(1, max(bounds.Dx(), bounds.Dy())/96)
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < 128 {
				continue
			}
			r, g, b := int(c.R), int(c.G), int(c.B)
			total++
			sr += r
			sg += g
			sb += b
			hi, lo := max(r, g, b), min(r, g, b)
			chroma := hi - lo
			if hi < 38 || lo > 215 || chroma < 24 {
				continue
			}
			// A circular histogram groups different exposures of a color.
			// Pool adjacent bins to avoid splitting a hue at a boundary.
			h := math.Atan2(math.Sqrt(3)*float64(g-b), float64(2*r-g-b))
			i := int(h*(bins/(2*math.Pi))+bins+0.5) % bins
			weight := float64(min(chroma, 140))
			weight *= weight
			// Muted warm portrait tones recur across otherwise unrelated
			// artists. Prefer a distinct pigment when one is present.
			if i >= 1 && i <= 4 && chroma < 100 {
				weight *= 0.30
			}
			for d := -1; d <= 1; d++ {
				v := &hues[(i+d+bins)%bins]
				w := weight
				if d != 0 {
					w *= 0.6
				}
				v.n++
				v.score += w
				v.r += w * float64(r)
				v.g += w * float64(g)
				v.b += w * float64(b)
			}
		}
	}
	if total == 0 {
		return color.RGBA{128, 128, 128, 255}, 0, color.RGBA{}, 0
	}
	var best cluster
	primaryBin := 0
	for i, v := range hues {
		// Tiny patches are commonly JPEG fringes, lettering or a logo.
		if v.n*200 >= total && v.score > best.score {
			best, primaryBin = v, i
		}
	}
	if best.n == 0 {
		return color.RGBA{uint8(sr / total), uint8(sg / total), uint8(sb / total), 255}, 0, color.RGBA{}, 0
	}
	mean := func(v cluster) color.RGBA {
		channel := func(sum float64) uint8 { return uint8(math.Round(sum / v.score)) }
		return color.RGBA{channel(v.r), channel(v.g), channel(v.b), 255}
	}
	primary := mean(best)
	first := toLab(themeColor(primary))
	var alternate color.RGBA
	var score float64
	for i, v := range hues {
		// Reject adjacent shades of the same hue and weak accents.
		gap := abs(float64(i - primaryBin))
		if min(gap, bins-gap) < 4 || v.n*200 < total || v.score <= best.score*.08 || v.score <= score {
			continue
		}
		c := themeColor(mean(v))
		if first.distance(toLab(c)) > 7 {
			alternate, score = c, v.score
		}
	}
	return primary, float64(best.n) / float64(total), alternate, score / best.score
}

// themeColor keeps the measured hue, bringing shadows and pale colors into
// the midtones. Scale all channels equally around the lightness midpoint.
func themeColor(c color.RGBA) color.RGBA {
	hi, lo := float64(max(c.R, c.G, c.B)), float64(min(c.R, c.G, c.B))
	if hi == lo {
		return c
	}
	mid := (hi + lo) / 2
	light := min(163, max(84, mid))
	scale := min(158, max(78, hi-lo)) / (hi - lo)
	channel := func(x uint8) uint8 { return uint8(math.Round(light + (float64(x)-mid)*scale)) }
	return color.RGBA{channel(c.R), channel(c.G), channel(c.B), 255}
}

// extractColor runs once when a photo is decoded or restored. Keep a
// zero share for monochrome pictures so the UI can use the artist's hue.
func (a *Avatar) extractColor() {
	if a.Image == nil || a.Manual {
		return
	}
	a.Color, a.Share, a.Alternate, a.RelativeScore = extractHues(a.Image)
	a.ColorVersion = CurrentColorVersion
	if a.Share > 0 {
		a.Color = themeColor(a.Color)
	}
}

// ThemeColor uses a quieter version of the name hue only when the image
// contains no usable color. A deliberately neutral manual color is valid.
func (a Avatar) ThemeColor(name string) color.RGBA {
	if a.Manual || a.Share > 0 {
		return a.Color
	}
	if a.Image != nil {
		return hsl(nameHue(name), 0.34, 0.46)
	}
	return Fallback(name)
}
