package views

import (
	"embed"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
)

// Layered pure-vector exports of the three Figma master components in rack
// 11 / 艺人缺省头像 512 × 512 (38:1599):
//   - poseChorus (38:1600): A / 跟唱
//   - poseWink   (38:1658): B / 眨眼
//   - poseVinyl  (38:1689): C / 黑胶
//
//go:embed avatars/*.svg
var avatarFiles embed.FS

const (
	poseChorus = iota
	poseWink
	poseVinyl
	defaultAvatarPoseCount
)

const (
	avatarBaseSize = 464.0
	avatarBleedPad = 80.0
	vinylDiscSize  = 326.0
	vinylCenterX   = 232.0
	vinylCenterY   = 446.0
)

type avatarKey struct {
	pose  int
	color ui.Color
}

// sharedAvatarLayers holds non-themeable SVG layers parsed once for all artists.
type sharedAvatarLayers struct {
	chorusSparkle *ui.SVG
	winkSpot      *ui.SVG
	winkBody      *ui.SVG
	winkNote      *ui.SVG
	winkSpark1    *ui.SVG
	winkSpark2    *ui.SVG
	vinylBody     *ui.SVG
	vinylPaws     *ui.SVG
	vinylSparkle  *ui.SVG
}

func mustLoadAvatarSVG(name string) *ui.SVG {
	data, err := avatarFiles.ReadFile("avatars/" + name + ".svg")
	if err != nil {
		panic("views: read avatar layer " + name + ": " + err.Error())
	}
	return ui.MustParseSVG(data)
}

func mustReadAvatarRaw(name string) string {
	data, err := avatarFiles.ReadFile("avatars/" + name + ".svg")
	if err != nil {
		panic("views: read avatar layer " + name + ": " + err.Error())
	}
	return string(data)
}

var loadSharedAvatarLayers = sync.OnceValue(func() sharedAvatarLayers {
	return sharedAvatarLayers{
		chorusSparkle: mustLoadAvatarSVG("chorus-sparkle"),
		winkSpot:      mustLoadAvatarSVG("wink-spot"),
		winkBody:      mustLoadAvatarSVG("wink-body"),
		winkNote:      mustLoadAvatarSVG("wink-note"),
		winkSpark1:    mustLoadAvatarSVG("wink-spark1"),
		winkSpark2:    mustLoadAvatarSVG("wink-spark2"),
		vinylBody:     mustLoadAvatarSVG("vinyl-body"),
		vinylPaws:     mustLoadAvatarSVG("vinyl-paws"),
		vinylSparkle:  mustLoadAvatarSVG("vinyl-sparkle"),
	}
})

// avatarArt holds the parsed SVG layers and ring accent for one (pose, color).
type avatarArt struct {
	pose   int
	ring   ui.Color
	bg     *ui.SVG
	spot   *ui.SVG
	body   *ui.SVG
	mic    *ui.SVG
	disc   *ui.SVG
	paws   *ui.SVG
	note   *ui.SVG
	spark1 *ui.SVG
	spark2 *ui.SVG
}

// Assign the missing photos in name order, independent of pinning, filters
// and which surface renders first. Remember the assignments through syncs.
func (a *App) defaultAvatarIndex(id string) int {
	if pose, ok := a.avatarPoses[id]; ok {
		return pose
	}
	if a.avatarPoses == nil {
		a.avatarPoses = make(map[string]int)
	}
	assign := func(key string) {
		if _, ok := a.avatarPoses[key]; !ok {
			a.avatarPoses[key] = len(a.avatarPoses) % defaultAvatarPoseCount
		}
	}
	if a.snap != nil {
		artists := slices.Clone(a.snap.Artists)
		slices.SortFunc(artists, func(x, y domain.Artist) int {
			if x.Name == y.Name {
				return strings.Compare(x.ID, y.ID)
			}
			return strings.Compare(x.Name, y.Name)
		})
		for _, ar := range artists {
			if av, ok := a.opt.Avatars.Get(ar.ID); !ok || av.Image == nil {
				assign(ar.ID)
			}
		}
	}
	assign(id)
	return a.avatarPoses[id]
}

// Keep light artist colors legible without changing the artist's base hue.
func defaultAvatarPalette(col ui.Color) (disc, ink, accent ui.Color) {
	col.A = 255
	disc = col.Mix(theme.CloudWhite, 0.82)
	ink = col.Mix(theme.InkCharcoal, 0.80)
	accent = col
	for i := 0; i < 10 && theme.Contrast(accent, disc) < 3; i++ {
		accent = accent.Mix(theme.InkCharcoal, 0.18)
	}
	for i := 0; i < 8 && theme.Contrast(ink, disc) < 4.5; i++ {
		ink = ink.Mix(theme.InkCharcoal, 0.2)
	}
	return disc, ink, accent
}

func avatarHex(c ui.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func avatarReplacer(col ui.Color) (*strings.Replacer, ui.Color) {
	col.A = 255
	_, _, accent := defaultAvatarPalette(col)
	rep := strings.NewReplacer(
		"__DISC_TOP__", avatarHex(col.Mix(ui.Hex("#FFFDF8"), 0.93)),
		"__DISC_MID__", avatarHex(col.Mix(ui.Hex("#FFF6EA"), 0.83)),
		"__DISC_BOT__", avatarHex(col.Mix(ui.Hex("#FFE8CF"), 0.68)),
		"__VIVID_0__", avatarHex(accent.Mix(theme.InkCharcoal, 0.08)),
		"__VIVID_1__", avatarHex(accent),
		"__VIVID_2__", avatarHex(accent.Mix(ui.Hex("#FFBE88"), 0.32)),
		"__VIVID_3__", avatarHex(accent.Mix(ui.Hex("#FFF2DE"), 0.62)),
		"__ACCENT_LIGHT__", avatarHex(accent.Mix(ui.Hex("#FFF8F0"), 0.34)),
		"__ACCENT_MID__", avatarHex(accent.Mix(ui.Hex("#FFF0E4"), 0.14)),
		"__ACCENT__", avatarHex(accent),
	)
	return rep, accent
}

func parseThemedAvatarLayer(rep *strings.Replacer, name string) *ui.SVG {
	src := rep.Replace(mustReadAvatarRaw(name))
	return ui.MustParseSVG([]byte(src))
}

// The same palette can share parsed avatar layers across artists and sizes.
func (a *App) defaultAvatar(id string, col ui.Color) *avatarArt {
	col.A = 255
	key := avatarKey{a.defaultAvatarIndex(id), col}
	if a.avatarSVGs == nil {
		a.avatarSVGs = make(map[avatarKey]*avatarArt)
	}
	if art := a.avatarSVGs[key]; art != nil {
		return art
	}
	rep, ring := avatarReplacer(col)
	shared := loadSharedAvatarLayers()
	var art *avatarArt
	switch key.pose {
	case poseChorus:
		art = &avatarArt{
			pose:   poseChorus,
			ring:   ring,
			bg:     parseThemedAvatarLayer(rep, "chorus-bg"),
			body:   parseThemedAvatarLayer(rep, "chorus-body"),
			mic:    parseThemedAvatarLayer(rep, "chorus-mic"),
			note:   parseThemedAvatarLayer(rep, "chorus-note"),
			spark1: shared.chorusSparkle,
		}
	case poseWink:
		art = &avatarArt{
			pose:   poseWink,
			ring:   ui.Hex("#FFF6E8").Alpha(0.42),
			bg:     parseThemedAvatarLayer(rep, "wink-bg"),
			spot:   shared.winkSpot,
			body:   shared.winkBody,
			note:   shared.winkNote,
			spark1: shared.winkSpark1,
			spark2: shared.winkSpark2,
		}
	default:
		art = &avatarArt{
			pose:   poseVinyl,
			ring:   ring,
			bg:     parseThemedAvatarLayer(rep, "vinyl-bg"),
			body:   shared.vinylBody,
			disc:   parseThemedAvatarLayer(rep, "vinyl-disc"),
			paws:   shared.vinylPaws,
			note:   parseThemedAvatarLayer(rep, "vinyl-note"),
			spark1: shared.vinylSparkle,
		}
	}
	a.avatarSVGs[key] = art
	return art
}

// avatarPhaseOffset gives each artist a deterministic starting phase in [0, 1)
// so adjacent avatars groove naturally instead of moving in lockstep.
func avatarPhaseOffset(id string) float64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return float64(h.Sum32()) / float64(math.MaxUint32)
}

func (art *avatarArt) draw(p *ui.Painter, box ui.Rect, phaseOffset float64, animate bool, hover float32) {
	if box.W <= 0 || box.H <= 0 {
		return
	}
	k := box.W / avatarBaseSize
	pad := avatarBleedPad * k
	padded := ui.Rect{X: box.X - pad, Y: box.Y - pad, W: box.W + 2*pad, H: box.H + 2*pad}

	var u, theta float64
	h := float64(hover)
	if animate {
		period := 3200 * time.Millisecond
		switch art.pose {
		case poseWink:
			period = 3000 * time.Millisecond
		case poseVinyl:
			period = 4000 * time.Millisecond
		}
		elapsed := float64(p.Now().UnixNano()) / float64(period.Nanoseconds())
		u = math.Mod(elapsed+phaseOffset, 1.0)
		if u < 0 {
			u += 1.0
		}
		theta = u * 2 * math.Pi
		p.After(33 * time.Millisecond)
	} else {
		h = 0
	}

	pt := func(nx, ny float32) (float32, float32) {
		return box.X + nx*k, box.Y + ny*k
	}
	drawLayer := func(svg *ui.SVG, ox, oy, sx, sy, rotDeg, dx, dy float32) {
		tr := ui.Scaling(sx, sy).Then(ui.Rotation(rotDeg)).Then(ui.Translation(dx, dy))
		p.Transform(tr, ox, oy, func() {
			p.Image(svg, padded, ui.Contain)
		})
	}

	p.Clip(box, box.W/2, func() {
		p.Image(art.bg, box, ui.Contain)
		switch art.pose {
		case poseChorus:
			bx, by := pt(260, 400)
			drawLayer(art.body, bx, by,
				float32(1+0.01*h),
				float32(1+0.015*math.Sin(2*theta)+0.02*h),
				float32(math.Sin(theta)*(3.6+2.0*h)),
				0, float32(-math.Abs(math.Sin(theta))*(5.5+3.0*h))*k)

			mx, my := pt(112, 418)
			drawLayer(art.mic, mx, my, 1, 1,
				float32(math.Sin(theta-0.55)*(5.0+2.8*h)),
				0, float32(-math.Sin(theta-0.55)*(6.5+3.5*h))*k)

			nx, ny := pt(371, 92)
			ns := float32(1 + 0.05*math.Sin(2*theta) + 0.04*h)
			drawLayer(art.note, nx, ny, ns, ns,
				float32(math.Sin(theta+0.4)*(9.0+4.5*h)),
				0, float32(-math.Sin(theta+0.7)*(9.0+4.5*h))*k)

			sx, sy := pt(82, 136)
			ss := float32(1 + 0.14*math.Sin(2*theta+0.6) + 0.06*h)
			drawLayer(art.spark1, sx, sy, ss, ss, float32(math.Sin(theta+0.9)*16), 0, 0)

			p.Stroke(box, art.ring, box.W/2, max(1.5, box.W/24))

		case poseWink:
			spx, spy := pt(120, 120)
			sps := float32(1 + 0.045*math.Sin(theta))
			drawLayer(art.spot, spx, spy, sps, sps, 0,
				float32(math.Sin(theta)*6)*k, float32(math.Cos(theta)*4)*k)

			bx, by := pt(224, 428)
			bs := float32(1 + 0.02*h)
			drawLayer(art.body, bx, by, bs, bs,
				float32(math.Sin(theta)*(4.2+2.2*h)),
				0, float32(-(0.5-0.5*math.Cos(2*theta))*(7.5+3.5*h))*k)

			nx, ny := pt(101, 135)
			ns := float32(1 + 0.05*math.Sin(2*theta+0.4) + 0.04*h)
			drawLayer(art.note, nx, ny, ns, ns,
				float32(math.Sin(theta+0.6)*(10.5+4.5*h)),
				0, float32(-math.Sin(theta+0.9)*(10.0+4.5*h))*k)

			s1x, s1y := pt(378, 102)
			s1s := float32(1 + 0.16*math.Sin(2*theta+0.5) + 0.06*h)
			drawLayer(art.spark1, s1x, s1y, s1s, s1s, float32(math.Sin(theta)*16), 0, 0)

			s2x, s2y := pt(62, 212)
			s2s := float32(1 + 0.16*math.Sin(2*theta+1.8) + 0.06*h)
			drawLayer(art.spark2, s2x, s2y, s2s, s2s, float32(-math.Sin(theta+1.1)*18), 0, 0)

			p.Stroke(box, art.ring, box.W/2, max(1.2, box.W/32))

		case poseVinyl:
			bx, by := pt(232, 332)
			bs := float32(1 + 0.015*h)
			drawLayer(art.body, bx, by, bs, bs,
				float32(math.Sin(2*theta)*(3.2+2.0*h)),
				0, float32(-math.Abs(math.Sin(2*theta))*(5.0+2.5*h))*k)

			cx, cy := pt(vinylCenterX, vinylCenterY)
			discDim := float32(vinylDiscSize) * k
			discRect := ui.Rect{X: cx - discDim/2, Y: cy - discDim/2, W: discDim, H: discDim}
			spinDeg := float32(u * 360.0)
			p.Transform(ui.Rotation(spinDeg), cx, cy, func() {
				p.Image(art.disc, discRect, ui.Contain)
			})

			px, py := pt(232, 308)
			tap := max(0, math.Sin(2*theta-0.4))
			drawLayer(art.paws, px, py, 1, 1,
				float32(math.Sin(2*theta)*(1.4+0.8*h)),
				0, float32(-tap*(3.5+2.0*h))*k)

			nx, ny := pt(371, 129)
			ns := float32(1 + 0.05*math.Sin(2*theta) + 0.04*h)
			drawLayer(art.note, nx, ny, ns, ns,
				float32(math.Sin(2*theta+0.3)*(8.5+4.0*h)),
				0, float32(-math.Sin(2*theta+0.6)*(8.5+4.0*h))*k)

			sx, sy := pt(98, 122)
			ss := float32(1 + 0.15*math.Sin(2*theta+1.1) + 0.06*h)
			drawLayer(art.spark1, sx, sy, ss, ss, float32(math.Sin(2*theta)*15), 0, 0)

			p.Stroke(box, art.ring, box.W/2, max(1.5, box.W/24))
		}
	})
}
