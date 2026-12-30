package views

import (
	"embed"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/catalog"
	"livedoki/internal/domain"
	"livedoki/internal/icons"
	"livedoki/internal/theme"
	"livedoki/locales"
	"livedoki/resources/appicons"
)

//go:embed headings/*.png
var headingAssetFiles embed.FS

const (
	headingHeight        = float32(92)
	headingRadius        = theme.RadiusLG // 16pt
	headingMascotQuillsW = float32(66)    // canonical 栗子君 quill silhouette width (DIPs) across all 6 headings
	figmaBannerH         = float32(120)
	headingScale3        = float32(3) // @3x rasterized heading assets
)

type headingMascotSpec struct {
	asset  string
	quills float32
}

// headingMascotSpecs tracks the canonical rendered quill width of 栗子君 in
// every tab heading state (all normalized to headingMascotQuillsW = 66pt).
func headingMascotSpecs() []headingMascotSpec {
	return []headingMascotSpec{
		{"cal-mascot-body.png", headingMascotQuillsW},
		{"cal-filter-mascot.png", headingMascotQuillsW},
		{"cal-search-mascot.png", headingMascotQuillsW},
		{"map-reader.png", headingMascotQuillsW},
		{"artists-body.png", headingMascotQuillsW},
		{"settings-body.png", headingMascotQuillsW},
		{"settings-appearance-glass.png", headingMascotQuillsW},
		{"settings-appearance-paper.png", headingMascotQuillsW},
		{"settings-shortcuts-body.png", headingMascotQuillsW},
		{"settings-artists-body.png", headingMascotQuillsW},
	}
}

type headingAssets struct {
	// Settings Tab 0: General (116x92 @3x)
	settingsNoteUp  *ui.Bitmap
	settingsNoteOff *ui.Bitmap
	settingsBody    *ui.Bitmap
	settingsConsole *ui.Bitmap
	settingsPawL    *ui.Bitmap
	settingsPawR    *ui.Bitmap

	// Settings Tab 1: Appearance (116x92 @3x)
	settingsGlassBody *ui.Bitmap
	settingsPaperBody *ui.Bitmap
	settingsLedge     *ui.Bitmap
	settingsTicket    *ui.Bitmap
	settingsPencil    *ui.Bitmap

	// Settings Tab 2: Artists Display (116x92 @3x)
	settingsArtBody *ui.Bitmap
	settingsArtProp *ui.Bitmap
	settingsArtPawL *ui.Bitmap
	settingsArtPawR *ui.Bitmap

	// Data & Sync shares the headphone pose with General.
	settingsDataProp *ui.Bitmap
	settingsDataPawL *ui.Bitmap
	settingsDataPawR *ui.Bitmap

	// Settings Tab 4: Shortcuts
	settingsKeyBody *ui.Bitmap
	settingsKeyProp *ui.Bitmap
	settingsKeyPawL *ui.Bitmap
	settingsKeyPawR *ui.Bitmap

	// Settings Tab 5: Credits (116x92 @3x prop; shares winking settingsArtBody & paws)
	settingsCreditsProp *ui.Bitmap

	// Artists (132x108 @3x + vinyl/mini-vinyls)
	artistsVinylFull  *ui.Bitmap
	artistsBody       *ui.Bitmap
	artistsPawL       *ui.Bitmap
	artistsMic        *ui.Bitmap
	artistsMiniVinyls *ui.Bitmap

	// Map (modular: hero 184x92, pin 56x56, torii 84x92 @3x)
	mapBack   *ui.Bitmap
	mapClouds *ui.Bitmap
	mapPin    *ui.Bitmap
	mapReader *ui.Bitmap
	mapAtlas  *ui.Bitmap
	mapPawR   *ui.Bitmap
	mapPlane  *ui.Bitmap
	mapTorii  *ui.Bitmap

	// Calendar default (152x92 @3x)
	calBack       *ui.Bitmap
	calSpark      *ui.Bitmap
	calChime      *ui.Bitmap
	calSunbeams   *ui.Bitmap
	calMascotBody *ui.Bitmap
	calDesk       *ui.Bitmap
	calPawL       *ui.Bitmap

	// Calendar filter (88x88 sticker @3x + floating badges)
	calFilterMascot *ui.Bitmap
	calFilterBase   *ui.Bitmap
	calFilterS1     *ui.Bitmap
	calFilterS2     *ui.Bitmap
	calFilterSpark  *ui.Bitmap

	// Calendar search (88x88 sticker @3x + floating badges)
	calSearchMascot *ui.Bitmap
	calSearchBase   *ui.Bitmap
	calSearchS1     *ui.Bitmap
	calSearchS2     *ui.Bitmap
	calSearchS3     *ui.Bitmap
}

func mustHeadingPNG(name string) *ui.Bitmap {
	data, err := headingAssetFiles.ReadFile("headings/" + name)
	if err != nil {
		panic(fmt.Errorf("read heading asset %s: %w", name, err))
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(fmt.Errorf("decode heading asset %s: %w", name, err))
	}
	return bmp
}

var loadHeadingAssets = sync.OnceValue(func() headingAssets {
	return headingAssets{
		settingsNoteUp:  mustHeadingPNG("settings-note-up.png"),
		settingsNoteOff: mustHeadingPNG("settings-note-off.png"),
		settingsBody:    mustHeadingPNG("settings-body.png"),
		settingsConsole: mustHeadingPNG("settings-console.png"),
		settingsPawL:    mustHeadingPNG("settings-paw-l.png"),
		settingsPawR:    mustHeadingPNG("settings-paw-r.png"),

		settingsGlassBody: mustHeadingPNG("settings-appearance-glass.png"),
		settingsPaperBody: mustHeadingPNG("settings-appearance-paper.png"),
		settingsLedge:     mustHeadingPNG("settings-appearance-ledge.png"),
		settingsTicket:    mustHeadingPNG("settings-appearance-ticket.png"),
		settingsPencil:    mustHeadingPNG("settings-appearance-pencil.png"),

		settingsArtBody: mustHeadingPNG("settings-artists-body.png"),
		settingsArtProp: mustHeadingPNG("settings-artists-prop.png"),
		settingsArtPawL: mustHeadingPNG("settings-artists-paw-l.png"),
		settingsArtPawR: mustHeadingPNG("settings-artists-paw-r.png"),

		settingsDataProp: mustHeadingPNG("settings-data-prop.png"),
		settingsDataPawL: mustHeadingPNG("settings-data-paw-l.png"),
		settingsDataPawR: mustHeadingPNG("settings-data-paw-r.png"),

		settingsKeyBody:     mustHeadingPNG("settings-shortcuts-body.png"),
		settingsKeyProp:     mustHeadingPNG("settings-shortcuts-prop.png"),
		settingsKeyPawL:     mustHeadingPNG("settings-shortcuts-paw-l.png"),
		settingsKeyPawR:     mustHeadingPNG("settings-shortcuts-paw-r.png"),
		settingsCreditsProp: mustHeadingPNG("settings-credits-prop.png"),

		artistsVinylFull:  mustHeadingPNG("artists-vinyl-full.png"),
		artistsBody:       mustHeadingPNG("artists-body.png"),
		artistsPawL:       mustHeadingPNG("artists-paw-l.png"),
		artistsMic:        mustHeadingPNG("artists-mic.png"),
		artistsMiniVinyls: mustHeadingPNG("artists-mini-vinyls.png"),

		mapBack:   mustHeadingPNG("map-back.png"),
		mapClouds: mustHeadingPNG("map-clouds.png"),
		mapPin:    mustHeadingPNG("map-pin.png"),
		mapReader: mustHeadingPNG("map-reader.png"),
		mapAtlas:  mustHeadingPNG("map-atlas.png"),
		mapPawR:   mustHeadingPNG("map-paw-r.png"),
		mapPlane:  mustHeadingPNG("map-plane.png"),
		mapTorii:  mustHeadingPNG("map-torii.png"),

		calBack:       mustHeadingPNG("cal-back.png"),
		calSpark:      mustHeadingPNG("cal-spark.png"),
		calChime:      mustHeadingPNG("cal-chime.png"),
		calSunbeams:   mustHeadingPNG("cal-sunbeams.png"),
		calMascotBody: mustHeadingPNG("cal-mascot-body.png"),
		calDesk:       mustHeadingPNG("cal-desk.png"),
		calPawL:       mustHeadingPNG("cal-paw-l.png"),

		calFilterMascot: mustHeadingPNG("cal-filter-mascot.png"),
		calFilterBase:   mustHeadingPNG("cal-filter-base.png"),
		calFilterS1:     mustHeadingPNG("cal-filter-s1.png"),
		calFilterS2:     mustHeadingPNG("cal-filter-s2.png"),
		calFilterSpark:  mustHeadingPNG("cal-filter-spark.png"),

		calSearchMascot: mustHeadingPNG("cal-search-mascot.png"),
		calSearchBase:   mustHeadingPNG("cal-search-base.png"),
		calSearchS1:     mustHeadingPNG("cal-search-s1.png"),
		calSearchS2:     mustHeadingPNG("cal-search-s2.png"),
		calSearchS3:     mustHeadingPNG("cal-search-s3.png"),
	}
})

// headingClock drives smooth continuous 30 FPS motion and stays frozen at 0
// when ReduceMotion is enabled.
func headingClock(p *ui.Painter, animate bool, period time.Duration) (u, theta float64) {
	if !animate {
		return 0, 0
	}
	elapsed := float64(p.Now().UnixNano()) / float64(period.Nanoseconds())
	u = math.Mod(elapsed, 1.0)
	if u < 0 {
		u += 1.0
	}
	p.After(33 * time.Millisecond)
	return u, u * 2 * math.Pi
}

func drawHeadingPNG(p *ui.Painter, bmp *ui.Bitmap, x, y, scale float32) {
	if bmp == nil {
		return
	}
	bw, bh := bmp.Size()
	if bw <= 0 || bh <= 0 {
		return
	}
	w := float32(bw) / headingScale3 * scale
	h := float32(bh) / headingScale3 * scale
	p.ImageRegion(bmp, ui.Rect{}, ui.Rect{X: x, Y: y, W: w, H: h}, ui.ImageOptions{})
}

func drawHeadingPNGTransformed(
	p *ui.Painter, bmp *ui.Bitmap,
	x, y, scale float32,
	pivotX, pivotY float32, // local Figma units inside the bitmap's viewBox
	dx, dy, rotDeg, sx, sy, alpha float32,
) {
	if bmp == nil || alpha <= 0.005 {
		return
	}
	bw, bh := bmp.Size()
	if bw <= 0 || bh <= 0 {
		return
	}
	w := float32(bw) / headingScale3 * scale
	h := float32(bh) / headingScale3 * scale
	dst := ui.Rect{X: x, Y: y, W: w, H: h}
	opts := ui.ImageOptions{}
	if alpha < 0.999 {
		opts.Tint = ui.RGB(255, 255, 255).Alpha(min(1, max(0, alpha)))
	}
	if dx == 0 && dy == 0 && rotDeg == 0 && sx == 1 && sy == 1 {
		p.ImageRegion(bmp, ui.Rect{}, dst, opts)
		return
	}
	tr := ui.Scaling(sx, sy).Then(ui.Rotation(rotDeg)).Then(ui.Translation(dx, dy))
	p.Transform(tr, x+pivotX*scale, y+pivotY*scale, func() {
		p.ImageRegion(bmp, ui.Rect{}, dst, opts)
	})
}

func headingHoverBoost(el ui.Element, animate bool) float64 {
	if !animate {
		return 0
	}
	return float64(el.Animate("heading-hover", b2f(el.Hovered()), 220*time.Millisecond))
}

var settingsFaderPresets = [settingsTabCount][6]float32{
	{0.488, 0.838, 0.362, 0.722, 0.391, 0.585}, // general (exact Figma 93:7046)
	{0.320, 0.680, 0.520, 0.460, 0.810, 0.380}, // appearance
	{0.760, 0.440, 0.820, 0.340, 0.620, 0.520}, // artists
	{0.400, 0.800, 0.320, 0.760, 0.440, 0.680}, // data
	{0.600, 0.380, 0.740, 0.480, 0.700, 0.360}, // shortcuts
	{0.640, 0.520, 0.780, 0.580, 0.440, 0.720}, // credits
}

func headingHairline(c *ui.Context, col ui.Color) ui.Element {
	return ui.Box(c).Width(1).Height(11).Background(col).Shrink(0)
}

func drawSparkle4(p *ui.Painter, cx, cy, rad float32, col ui.Color) {
	var sp ui.Path
	sp.MoveTo(cx, cy-rad).
		LineTo(cx+rad*0.26, cy-rad*0.26).
		LineTo(cx+rad, cy).
		LineTo(cx+rad*0.26, cy+rad*0.26).
		LineTo(cx, cy+rad).
		LineTo(cx-rad*0.26, cy+rad*0.26).
		LineTo(cx-rad, cy).
		LineTo(cx-rad*0.26, cy-rad*0.26).
		Close()
	p.FillPath(&sp, col)
}

// drawSeg renders an exact diagonal or axis-aligned line segment (ui.Painter.Line
// snaps to horizontal/vertical rectangles).
func drawSeg(p *ui.Painter, x0, y0, x1, y1, width float32, col ui.Color) {
	var path ui.Path
	path.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(&path, width, col)
}

func drawMusicNote(p *ui.Painter, x, y, s float32, col ui.Color) {
	p.Fill(ui.Rect{X: x - 3.6*s, Y: y + 4.8*s, W: 5.4 * s, H: 4.0 * s}, col, 2.0*s)
	p.Fill(ui.Rect{X: x + 0.6*s, Y: y - 5.2*s, W: 1.5 * s, H: 11.4 * s}, col, 0.7*s)
	var flag ui.Path
	flag.MoveTo(x+1.3*s, y-5.2*s).
		CubeTo(x+5.8*s, y-4.2*s, x+6.2*s, y-1.0*s, x+4.4*s, y+1.2*s).
		LineTo(x+3.1*s, y+0.1*s).
		CubeTo(x+4.4*s, y-1.2*s, x+3.8*s, y-2.8*s, x+1.3*s, y-3.2*s).
		Close()
	p.FillPath(&flag, col)
}

func headingPillSegmented(
	c *ui.Context,
	sel *int,
	labels []string,
	activeBg, activeFg, inactiveFg, trackBg, activeShadow ui.Color,
	aria string,
	tip func(int) string,
) ui.Element {
	seg := ui.SegmentedBase(c.Key(aria), sel, len(labels))
	seg.Track.Height(36).Padding(4).Gap(2).Radius(theme.RadiusFull).AlignItems(ui.Center).
		Background(trackBg).
		Shadow(0, 1, 4, 0, ui.RGBA(56, 38, 31, 0.06)).
		Shrink(0).Label(aria).Children(func() {
		for i, text := range labels {
			selected := *sel == i
			lbl := text
			if tip != nil {
				lbl = tip(i)
			}
			s := seg.Segment(i).Height(28).Padding(0, 13).Radius(theme.RadiusFull).
				AlignItems(ui.Center).Label(lbl)
			if tip != nil {
				s.Tooltip(lbl)
			}
			if selected {
				s.Background(activeBg).Shadow(0, 1.5, 4, 0, activeShadow)
			} else {
				targetBG := ui.Transparent
				switch {
				case s.Pressed():
					targetBG = activeBg.Alpha(0.15)
				case s.Hovered():
					targetBG = activeBg.Alpha(0.08)
				}
				s.Background(s.AnimateColor("hseg-bg", targetBG, colorAnimFast()))
			}
			targetFg := inactiveFg
			if selected {
				targetFg = activeFg
			}
			fg := s.AnimateColor("hseg-fg", targetFg, colorAnimFast())
			s.Children(func() {
				ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).TextColor(fg).SingleLine()
			})
		}
	})
	return seg.Track
}

type ticketStyle struct {
	gradStops    []ui.GradientStop
	spotlights   bool
	stubFill     ui.Color
	innerStroke  ui.Color
	cornerStroke ui.Color
	perfFill     ui.Color
	perfRim      ui.Color
	barcodeFill  ui.Color
	outerStroke  ui.Color
}

var (
	calendarTicketStyle = ticketStyle{
		gradStops: []ui.GradientStop{
			{Color: ui.Hex("#FFF6E6"), At: 0},
			{Color: ui.Hex("#FFFEF8"), At: 0.5},
			{Color: ui.Hex("#FFEFDA"), At: 1},
		},
		spotlights:   true,
		stubFill:     ui.Hex("#FFEBD2").Alpha(0.82),
		innerStroke:  ui.Hex("#C49362").Alpha(0.36),
		cornerStroke: ui.Hex("#C49362").Alpha(0.58),
		perfFill:     ui.Hex("#C69E77").Alpha(0.55),
		perfRim:      ui.Hex("#E4B381").Alpha(0.80),
		barcodeFill:  ui.Hex("#CA9E75").Alpha(0.70),
		outerStroke:  ui.Hex("#E1BB8F").Alpha(0.80),
	}
	filterTicketStyle = ticketStyle{
		gradStops: []ui.GradientStop{
			{Color: ui.Hex("#F9FCFE"), At: 0},
			{Color: ui.Hex("#EFF6FC"), At: 0.62},
			{Color: ui.Hex("#E7F0F9"), At: 1},
		},
		stubFill:     ui.Hex("#DFECF9").Alpha(0.82),
		innerStroke:  ui.Hex("#7CA4D4").Alpha(0.34),
		cornerStroke: ui.Hex("#7CA4D4").Alpha(0.55),
		perfFill:     ui.Hex("#9BBCE2").Alpha(0.60),
		perfRim:      ui.Hex("#B9CBE0").Alpha(0.88),
		barcodeFill:  ui.Hex("#8CB0D8").Alpha(0.68),
		outerStroke:  ui.Hex("#BDD2EA").Alpha(0.88),
	}
	searchTicketStyle = ticketStyle{
		gradStops: []ui.GradientStop{
			{Color: ui.Hex("#FFFDF8"), At: 0},
			{Color: ui.Hex("#FCF4E5"), At: 0.62},
			{Color: ui.Hex("#F8ECDA"), At: 1},
		},
		stubFill:     ui.Hex("#F3E3CD").Alpha(0.80),
		innerStroke:  ui.Hex("#C49B6B").Alpha(0.34),
		cornerStroke: ui.Hex("#C49B6B").Alpha(0.55),
		perfFill:     ui.Hex("#C6A47E").Alpha(0.55),
		perfRim:      ui.Hex("#D7C9B6").Alpha(0.88),
		barcodeFill:  ui.Hex("#C29C72").Alpha(0.68),
		outerStroke:  ui.Hex("#DFC8AA").Alpha(0.85),
	}
)

// ticketOutlinePath builds a die-cut concert ticket contour matching Figma
// 92:4122 with outer rounded corners, top/bottom tear-line notches centered at
// splitX, and semicircular side punch notches at vertical midpoint.
func ticketOutlinePath(r ui.Rect, splitX, s float32) ui.Path {
	const k = float32(0.55228475)
	x0, y0 := r.X+0.5, r.Y+0.5
	x1, y1 := r.X+r.W-0.5, r.Y+r.H-0.5
	cy := (y0 + y1) * 0.5
	cr := 16 * s
	nw := 12 * s
	nd := 9 * s
	sw := 10 * s
	sd := 7 * s

	var p ui.Path
	p.MoveTo(x0+cr, y0).
		LineTo(splitX-nw, y0).
		CubeTo(splitX-8.8*s, y0, splitX-8.5*s, y0+nd, splitX, y0+nd).
		CubeTo(splitX+8.5*s, y0+nd, splitX+8.8*s, y0, splitX+nw, y0).
		LineTo(x1-cr, y0).
		CubeTo(x1-cr+cr*k, y0, x1, y0+cr-cr*k, x1, y0+cr).
		LineTo(x1, cy-sw).
		CubeTo(x1, cy-7.2*s, x1-sd, cy-6.8*s, x1-sd, cy).
		CubeTo(x1-sd, cy+6.8*s, x1, cy+7.2*s, x1, cy+sw).
		LineTo(x1, y1-cr).
		CubeTo(x1, y1-cr+cr*k, x1-cr+cr*k, y1, x1-cr, y1).
		LineTo(splitX+nw, y1).
		CubeTo(splitX+8.8*s, y1, splitX+8.5*s, y1-nd, splitX, y1-nd).
		CubeTo(splitX-8.5*s, y1-nd, splitX-8.8*s, y1, splitX-nw, y1).
		LineTo(x0+cr, y1).
		CubeTo(x0+cr-cr*k, y1, x0, y1-cr+cr*k, x0, y1-cr).
		LineTo(x0, cy+sw).
		CubeTo(x0, cy+7.2*s, x0+sd, cy+6.8*s, x0+sd, cy).
		CubeTo(x0+sd, cy-6.8*s, x0, cy-7.2*s, x0, cy-sw).
		LineTo(x0, y0+cr).
		CubeTo(x0, y0+cr-cr*k, x0+cr-cr*k, y0, x0+cr, y0).
		Close()
	return p
}

// drawTicketStubBase paints the die-cut concert ticket shell with contoured
// elevation shadow, stub tint, inner double borders, corner registration marks,
// vertical tear perforation punches, and a micro right-edge barcode.
func drawTicketStubBase(p *ui.Painter, r ui.Rect, splitX float32, st ticketStyle) {
	s := r.H / figmaBannerH
	path := ticketOutlinePath(r, splitX, s)

	// Two-pass contoured drop shadow so semicircular cutouts stay crisp.
	s2 := ticketOutlinePath(ui.Rect{X: r.X, Y: r.Y + 2.4*s, W: r.W, H: r.H}, splitX, s)
	p.FillPath(&s2, ui.RGBA(83, 53, 35, 0.04))
	s1 := ticketOutlinePath(ui.Rect{X: r.X, Y: r.Y + 1.1*s, W: r.W, H: r.H}, splitX, s)
	p.FillPath(&s1, ui.RGBA(83, 53, 35, 0.04))

	p.ClipPath(&path, func() {
		p.FillGradient(r, ui.LinearGradient{
			Angle: 90,
			Stops: st.gradStops,
		}, 0)

		if st.spotlights {
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.24, Y: 0.30},
				Radius: 0.56,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FFD9A8").Alpha(0.15), At: 0},
					{Color: ui.Hex("#FFD9A8").Alpha(0), At: 1},
				},
			}, 0)
			p.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: 0.72, Y: 0.78},
				Radius: 0.48,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#E85A3A").Alpha(0.07), At: 0},
					{Color: ui.Hex("#E85A3A").Alpha(0), At: 1},
				},
			}, 0)
		}

		// Right tear-off stub tint.
		p.Fill(ui.Rect{X: splitX, Y: r.Y, W: r.X + r.W - splitX, H: r.H}, st.stubFill, 0)

		// Delicate inner borders for main ticket & right stub.
		ir := 8 * s
		iy := r.Y + 6.5*s
		ih := r.H - 13*s
		mainLeft := r.X + 13*s
		mainW := splitX - 11*s - mainLeft
		if mainW > 20 {
			p.Stroke(ui.Rect{X: mainLeft, Y: iy, W: mainW, H: ih}, st.innerStroke, ir, 0.8)
		}
		stubLeft := splitX + 11*s
		stubW := r.X + r.W - 13*s - stubLeft
		if stubW > 20 {
			p.Stroke(ui.Rect{X: stubLeft, Y: iy, W: stubW, H: ih}, st.innerStroke, ir, 0.8)
		}

		// Four L-shaped corner registration marks inside main ticket body.
		cx0, cx1 := r.X+19*s, splitX-17*s
		cy0, cy1 := r.Y+12.5*s, r.Y+r.H-12.5*s
		cl := 6 * s
		if cx1-cx0 > 30 {
			var marks ui.Path
			marks.MoveTo(cx0, cy0+cl).LineTo(cx0, cy0).LineTo(cx0+cl, cy0).
				MoveTo(cx1-cl, cy0).LineTo(cx1, cy0).LineTo(cx1, cy0+cl).
				MoveTo(cx0, cy1-cl).LineTo(cx0, cy1).LineTo(cx0+cl, cy1).
				MoveTo(cx1-cl, cy1).LineTo(cx1, cy1).LineTo(cx1, cy1-cl)
			p.StrokePath(&marks, 1.1, st.cornerStroke)
		}

		// Vertical tear perforation guide line + 9 pill punches.
		drawSeg(p, splitX, r.Y+12*s, splitX, r.Y+r.H-12*s, 0.7, st.perfRim)
		pw, ph := 2.2*s, 4.5*s
		py0, py1 := r.Y+14*s, r.Y+r.H-14*s-ph
		for i := 0; i < 9; i++ {
			py := py0 + (py1-py0)*float32(i)/8
			punch := ui.Rect{X: splitX - pw/2, Y: py, W: pw, H: ph}
			p.Fill(punch, st.perfFill, pw/2)
			p.Stroke(punch, st.perfRim, pw/2, 0.6)
		}

		// Far-right micro barcode matching Figma 92:4129..4141.
		bars := [13][3]float32{
			{24, 6, 1.8}, {28.5, 4, 1.6}, {33, 7, 2.4}, {38.5, 5, 1.6},
			{43, 6.5, 2.2}, {48.5, 4.5, 1.8}, {53.5, 7, 2.5}, {59.5, 5, 1.6},
			{64, 6.5, 2.0}, {69.5, 4, 1.6}, {74, 7, 2.4}, {79.5, 5, 1.8},
			{84.5, 6, 2.0},
		}
		barRight := r.X + r.W - 18*s
		for _, b := range bars {
			bw := b[1] * s
			bh := b[2] * s
			p.Fill(ui.Rect{X: barRight - bw, Y: r.Y + b[0]*s, W: bw, H: bh}, st.barcodeFill, bh*0.3)
		}
	})

	p.StrokePath(&path, 1.0, st.outerStroke)
}

func measureCaptionW(c *ui.Context, text string) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: text, Size: float32(theme.FontCaption)})
	return w
}

func measureTicketSegW(c *ui.Context, labels []string) float32 {
	total := float32(8) // Track Padding(4) left+right
	for i, lbl := range labels {
		total += measureCaptionW(c, lbl) + 26 // Segment Padding(0, 13) left+right
		if i > 0 {
			total += 2 // Track Gap(2)
		}
	}
	return total
}

// calendarHeading renders the Calendar page heading as a die-cut concert ticket
// stub (matching Figma 92:3629 / 92:4120) across all 3 states (default warm,
// sky-blue filter, ivory-amber search) with smooth 30 FPS multi-layer animation.
func (a *App) calendarHeading(c *ui.Context) {
	searching := a.query != ""
	filtered := !searching && a.filtersActive()
	sheetW := a.sheetWidth(c)
	assets := loadHeadingAssets()
	animate := !c.Preferences().ReduceMotion
	if searching {
		a.calendarSearchHeading(c, sheetW, assets, animate)
		return
	}
	if filtered {
		a.calendarFilterHeading(c, sheetW, assets, animate)
		return
	}
	a.calendarDefaultHeading(c, sheetW, assets, animate)
}

func (a *App) calendarDefaultHeading(c *ui.Context, sheetW float32, assets headingAssets, animate bool) {
	labels := []string{modeLabel(ModeMonth), modeLabel(ModeWeek), modeLabel(ModeDay), modeLabel(ModeAgenda)}
	segW := measureTicketSegW(c, labels)
	ctrlW := segW
	showStep := sheetW >= 880
	if showStep {
		stepW := 10 + 26 + 1 + (18 + measureCaptionW(c, locales.CommonToday())) + 1 + 26
		ctrlW += 8 + stepW
	}
	stubW := ctrlW + 44 // Padding(0, 26, 0, 18)
	trackBG := ui.RGBA(255, 255, 255, 0.72)
	if !a.usesGlassVisual() {
		trackBG = theme.CloudWhite
	}

	root := ui.Row(c.Key("heading-calendar")).FillWidth().Height(headingHeight).AlignItems(ui.Center)
	if a.launch != nil && a.launch.style == launchTicket {
		root.Bind(&a.launch.target)
		a.launch.stubWidth = stubW
		if a.launch.holdTarget {
			root.Opacity(0)
		}
	}
	hBoost := headingHoverBoost(root, animate)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTicketStubBase(p, r, r.X+r.W-stubW, calendarTicketStyle)
	}).Children(func() {
		// Left animated desk-calendar mascot (152x92, QuillsW = 66pt, pure round paws) + title.
		ui.Row(c).FillHeight().Padding(0, 8, 0, 18).Gap(8).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
			ui.Box(c).Size(152, headingHeight).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				s := r.H / headingHeight
				ox, oy := r.X, r.Y
				u, theta := headingClock(p, animate, 4800*time.Millisecond)
				sunRot := float32(u * 90.0)
				chimeRot := float32(math.Sin(theta) * (5.0 + 2.8*hBoost))
				bodyRot := float32(math.Sin(theta) * (2.2 + 1.2*hBoost))
				bodyDY := float32(-(0.5-0.5*math.Cos(2*theta))*(1.6+0.9*hBoost)) * s
				pawRot := float32(math.Sin(2*theta-0.4) * (4.0 + 2.2*hBoost))
				pawDY := float32(-max(0, math.Sin(2*theta))*(1.6+0.9*hBoost)) * s
				sparkScale := float32(1 + (0.18+0.08*hBoost)*math.Sin(2*theta+0.5))
				sparkAlpha := float32(0.76 + 0.24*math.Sin(2*theta+0.5))

				// Exact z-order: back -> spark -> chime -> sunbeams -> body -> desk (with right paw) -> left paw
				drawHeadingPNG(p, assets.calBack, ox, oy, s)
				drawHeadingPNGTransformed(p, assets.calSpark, ox, oy, s, 141, 24, 0, 0, float32(math.Sin(theta)*10), sparkScale, sparkScale, sparkAlpha)
				drawHeadingPNGTransformed(p, assets.calChime, ox, oy, s, 19.3, 10.9, 0, 0, chimeRot, 1, 1, 1)
				drawHeadingPNGTransformed(p, assets.calSunbeams, ox, oy, s, 44, 20, 0, 0, sunRot, 1, 1, 1)
				drawHeadingPNGTransformed(p, assets.calMascotBody, ox, oy, s, 97, 70, 0, bodyDY, bodyRot, 1, 1, 1)
				drawHeadingPNG(p, assets.calDesk, ox, oy, s)
				drawHeadingPNGTransformed(p, assets.calPawL, ox, oy, s, 69, 57, 0, pawDY, pawRot, 1, 1, 1)
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, a.title()).FontSize(21).FontWeight(theme.WeightBold).
					TextColor(ui.Hex("#2E2828")).LetterSpacing(-0.4).SingleLine().Shrink(1)
				zone(c).FontSize(theme.FontMicro).Padding(2, 0, 0, 0)
			})
		})

		ui.Spacer(c)

		// Center interactive 7-day strip inside the main ticket body.
		if sheetW >= 720 {
			ui.Box(c).FillHeight().Padding(6, 4).Center().Shrink(0).Children(func() {
				a.calendarWeekStrip(c)
			})
			ui.Spacer(c)
		}

		// Right tear-off stub controls: < 今天 > + view switcher.
		ui.Row(c).Width(stubW).FillHeight().Padding(0, 26, 0, 18).Gap(8).
			Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Children(func() {
			if showStep {
				ui.Row(c.Key("heading-cal-step")).Height(36).Padding(3, 5).Gap(1).Radius(theme.RadiusFull).
					Background(trackBG).
					Shadow(0, 1, 4, 0, ui.RGBA(56, 38, 31, 0.06)).
					AlignItems(ui.Center).Children(func() {
					prev := ui.ButtonBase(c).Size(26, 28).Center().Radius(theme.RadiusFull).
						Label(a.stepLabel(-1)).Tooltip(a.stepLabel(-1))
					if prev.Hovered() {
						prev.Background(ui.Hex("#CD4525").Alpha(0.09))
					}
					if prev.Children(func() {
						icons.Draw(c, icons.Previous, theme.IconXS, ui.Hex("#64564F"))
					}).Clicked() {
						a.step(-1)
					}
					td := ui.ButtonBase(c).Height(28).Padding(0, 9).Center().Radius(theme.RadiusFull).
						Label(locales.CommonToday()).Tooltip(locales.ToolbarTodayTooltip(todayShortcut))
					if td.Hovered() {
						td.Background(ui.Hex("#CD4525").Alpha(0.09))
					}
					if td.Children(func() {
						ui.Text(c, locales.CommonToday()).FontSize(theme.FontCaption).
							FontWeight(theme.WeightMedium).TextColor(ui.Hex("#4A3C35")).SingleLine()
					}).Clicked() {
						a.goToday()
					}
					next := ui.ButtonBase(c).Size(26, 28).Center().Radius(theme.RadiusFull).
						Label(a.stepLabel(1)).Tooltip(a.stepLabel(1))
					if next.Hovered() {
						next.Background(ui.Hex("#CD4525").Alpha(0.09))
					}
					if next.Children(func() {
						icons.Draw(c, icons.Next, theme.IconXS, ui.Hex("#64564F"))
					}).Clicked() {
						a.step(1)
					}
				})
			}
			headingPillSegmented(
				c, &a.mode, labels,
				ui.Hex("#CD4525"), ui.Hex("#FFFFFF"), ui.Hex("#64564F"),
				trackBG, ui.Hex("#95401F").Alpha(0.18),
				locales.ToolbarView(),
				func(i int) string { return locales.ToolbarViewLabel(labels[i], viewShortcut(i)) },
			)
		})
	})
}

func (a *App) calendarFilterHeading(c *ui.Context, sheetW float32, assets headingAssets, animate bool) {
	lives, _ := a.visibleCounts()
	labels := []string{modeLabel(ModeMonth), modeLabel(ModeWeek), modeLabel(ModeDay), modeLabel(ModeAgenda)}
	clearW := 22 + 12 + 4 + measureCaptionW(c, locales.CalendarHeadingClear())
	segW := measureTicketSegW(c, labels)
	stubW := clearW + 8 + segW + 44

	root := ui.Row(c.Key("heading-calendar-filter")).FillWidth().Height(headingHeight).AlignItems(ui.Center)
	hBoost := headingHoverBoost(root, animate)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTicketStubBase(p, r, r.X+r.W-stubW, filterTicketStyle)
	}).Children(func() {
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Padding(0, 8, 0, 18).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(88, 88).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				_, theta := headingClock(p, animate, 4200*time.Millisecond)
				rot := float32(math.Sin(theta) * (2.4 + 1.4*hBoost))
				dy := float32(math.Sin(2*theta) * (1.5 + 0.8*hBoost))
				tr := ui.Rotation(rot).Then(ui.Translation(0, dy))
				p.Transform(tr, r.X+r.W/2, r.Y+r.H/2, func() {
					p.ImageRegion(assets.calFilterMascot, ui.Rect{}, r, ui.ImageOptions{})
				})
			})
			ui.Column(c).Gap(5).Shrink(1).MinWidth(0).Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
					ui.Text(c, a.title()).FontSize(21).FontWeight(theme.WeightBold).
						TextColor(ui.Hex("#2E2828")).LetterSpacing(-0.4).SingleLine().Shrink(1)
					zone(c).FontSize(theme.FontMicro).Padding(2, 0, 0, 0)
				})
				fb := ui.ButtonBase(c.Key("cal-filter-chip")).Row().Height(22).Padding(0, 9).Gap(5).
					Radius(theme.RadiusFull).Background(ui.Hex("#E8F1FC")).AlignItems(ui.Center).
					AlignSelf(ui.Start).Label(locales.CalendarHeadingClear())
				if fb.Hovered() {
					fb.Background(ui.Hex("#D4E6FA"))
				}
				if fb.Children(func() {
					icons.Draw(c, icons.Filter, 11, ui.Hex("#2455B8")).Shrink(0)
					ui.Text(c, locales.CalendarHeadingFiltering()).FontSize(theme.FontMicro).
						FontWeight(theme.WeightMedium).TextColor(ui.Hex("#2455B8")).SingleLine()
					ui.Text(c, locales.ShowsCount(lives)).Font(theme.FontMono).
						FontSize(theme.FontMicro).TextColor(ui.Hex("#2455B8")).SingleLine()
					ui.Text(c, "×").FontSize(theme.FontMicro).TextColor(ui.Hex("#2455B8")).SingleLine()
				}).Clicked() {
					a.resetFilters()
				}
			})
			if sheetW >= 840 {
				ui.Box(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Draw(func(p *ui.Painter, r ui.Rect) {
					bw, bh := assets.calFilterBase.Size()
					if bw <= 0 || bh <= 0 {
						return
					}
					s := min(r.H/figmaBannerH, r.W/(float32(bw)/headingScale3))
					ox := r.X + (r.W-float32(bw)/headingScale3*s)/2
					oy := r.Y + (r.H-float32(bh)/headingScale3*s)/2
					_, theta := headingClock(p, animate, 4200*time.Millisecond)
					drawHeadingPNG(p, assets.calFilterBase, ox, oy, s)
					drawHeadingPNGTransformed(p, assets.calFilterS1, ox, oy, s, 52, 44,
						0, float32(math.Sin(theta)*(3.2+1.8*hBoost))*s,
						float32(math.Sin(theta+0.4)*(3.5+2.0*hBoost)), 1, 1, 1)
					drawHeadingPNGTransformed(p, assets.calFilterS2, ox, oy, s, 155, 59,
						0, float32(math.Sin(theta+1.9)*(3.2+1.8*hBoost))*s,
						float32(math.Sin(theta+2.2)*(3.8+2.0*hBoost)), 1, 1, 1)
					spS := float32(1 + (0.22+0.08*hBoost)*math.Sin(2*theta+0.6))
					drawHeadingPNGTransformed(p, assets.calFilterSpark, ox, oy, s, 414, 18,
						0, 0, float32(math.Sin(theta)*18), spS, spS, float32(0.75+0.25*math.Sin(2*theta+0.6)))
				})
			} else {
				ui.Spacer(c)
			}
		})

		ui.Row(c).Width(stubW).FillHeight().Padding(0, 26, 0, 18).Gap(8).
			Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Children(func() {
			clr := ui.ButtonBase(c.Key("heading-filter-clear")).Row().Height(32).Padding(0, 11).Gap(4).
				Radius(theme.RadiusFull).Background(ui.Hex("#E8F1FC")).AlignItems(ui.Center).
				Label(locales.CalendarHeadingClear())
			if clr.Hovered() {
				clr.Background(ui.Hex("#D4E6FA"))
			}
			if clr.Children(func() {
				ui.Text(c, "×").FontSize(theme.FontBody).TextColor(ui.Hex("#2455B8"))
				ui.Text(c, locales.CalendarHeadingClear()).FontSize(theme.FontCaption).
					FontWeight(theme.WeightMedium).TextColor(ui.Hex("#2455B8")).SingleLine()
			}).Clicked() {
				a.resetFilters()
			}
			headingPillSegmented(
				c, &a.mode, labels,
				ui.Hex("#3D86F5"), ui.Hex("#FFFFFF"), ui.Hex("#506078"),
				ui.RGBA(255, 255, 255, 0.80), ui.Hex("#2455B8").Alpha(0.20),
				locales.ToolbarView(),
				func(i int) string { return locales.ToolbarViewLabel(labels[i], viewShortcut(i)) },
			)
		})
	})
}

func (a *App) calendarSearchHeading(c *ui.Context, sheetW float32, assets headingAssets, animate bool) {
	searchRes := a.searchResults()
	labels := scopeLabels()
	clearW := 22 + 12 + 4 + measureCaptionW(c, locales.CalendarHeadingClear())
	segW := measureTicketSegW(c, labels)
	stubW := clearW + 8 + segW + 44

	root := ui.Row(c.Key("heading-calendar-search")).FillWidth().Height(headingHeight).AlignItems(ui.Center)
	hBoost := headingHoverBoost(root, animate)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTicketStubBase(p, r, r.X+r.W-stubW, searchTicketStyle)
	}).Children(func() {
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Padding(0, 8, 0, 18).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(88, 88).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				_, theta := headingClock(p, animate, 4200*time.Millisecond)
				rot := float32(math.Sin(theta) * (2.4 + 1.4*hBoost))
				dy := float32(math.Sin(2*theta) * (1.5 + 0.8*hBoost))
				tr := ui.Rotation(rot).Then(ui.Translation(0, dy))
				p.Transform(tr, r.X+r.W/2, r.Y+r.H/2, func() {
					p.ImageRegion(assets.calSearchMascot, ui.Rect{}, r, ui.ImageOptions{})
				})
			})
			ui.Column(c).Gap(5).Shrink(1).MinWidth(0).Children(func() {
				ui.Text(c, locales.CalendarHeadingSearchTitle()).FontSize(21).
					FontWeight(theme.WeightBold).TextColor(ui.Hex("#2E2828")).LetterSpacing(-0.4).SingleLine()
				cb := ui.ButtonBase(c.Key("cal-search-chip")).Row().Height(22).Padding(0, 9).Gap(5).
					Radius(theme.RadiusFull).Background(ui.Hex("#FCECE6")).AlignItems(ui.Center).
					AlignSelf(ui.Start).Label(locales.SearchClear()).
					Tooltip(locales.CalendarSearchResults(a.query, len(searchRes)))
				if cb.Hovered() {
					cb.Background(ui.Hex("#F9DDD3"))
				}
				if cb.Children(func() {
					icons.Draw(c, icons.Search, 11, ui.Hex("#B63B20")).Shrink(0)
					ui.Text(c, "\""+a.query+"\"").FontSize(theme.FontMicro).FontWeight(theme.WeightMedium).
						TextColor(ui.Hex("#B63B20")).MaxWidth(116).SingleLine().Shrink(1)
					ui.Text(c, locales.CalendarHeadingSearchCount(len(searchRes))).Font(theme.FontMono).
						FontSize(theme.FontMicro).TextColor(ui.Hex("#B63B20")).SingleLine().Shrink(0)
					ui.Text(c, "×").FontSize(theme.FontMicro).TextColor(ui.Hex("#B63B20")).SingleLine().Shrink(0)
				}).Clicked() {
					a.query = ""
				}
			})
			if sheetW >= 840 {
				ui.Box(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Draw(func(p *ui.Painter, r ui.Rect) {
					bw, bh := assets.calSearchBase.Size()
					if bw <= 0 || bh <= 0 {
						return
					}
					s := min(r.H/figmaBannerH, r.W/(float32(bw)/headingScale3))
					ox := r.X + (r.W-float32(bw)/headingScale3*s)/2
					oy := r.Y + (r.H-float32(bh)/headingScale3*s)/2
					_, theta := headingClock(p, animate, 4200*time.Millisecond)
					drawHeadingPNG(p, assets.calSearchBase, ox, oy, s)
					drawHeadingPNGTransformed(p, assets.calSearchS1, ox, oy, s, 46, 42,
						0, float32(math.Sin(theta)*(3.2+1.8*hBoost))*s,
						float32(math.Sin(theta+0.3)*(3.6+2.0*hBoost)), 1, 1, 1)
					drawHeadingPNGTransformed(p, assets.calSearchS2, ox, oy, s, 141, 61,
						0, float32(math.Sin(theta+2.1)*(3.2+1.8*hBoost))*s,
						float32(math.Sin(theta+2.4)*(3.5+2.0*hBoost)), 1, 1, 1)
					drawHeadingPNGTransformed(p, assets.calSearchS3, ox, oy, s, 233, 39,
						0, float32(math.Sin(theta+4.1)*(3.0+1.6*hBoost))*s,
						float32(math.Sin(theta+4.4)*(3.2+1.8*hBoost)), 1, 1, 1)
				})
			} else {
				ui.Spacer(c)
			}
		})

		ui.Row(c).Width(stubW).FillHeight().Padding(0, 26, 0, 18).Gap(8).
			Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Children(func() {
			clr := ui.ButtonBase(c.Key("heading-search-clear")).Row().Height(32).Padding(0, 11).Gap(4).
				Radius(theme.RadiusFull).Background(ui.Hex("#EFE6D8")).AlignItems(ui.Center).
				Label(locales.SearchClear())
			if clr.Hovered() {
				clr.Background(ui.Hex("#E6DAC6"))
			}
			if clr.Children(func() {
				ui.Text(c, "×").FontSize(theme.FontBody).TextColor(ui.Hex("#5B4C42"))
				ui.Text(c, locales.CalendarHeadingClear()).FontSize(theme.FontCaption).
					FontWeight(theme.WeightMedium).TextColor(ui.Hex("#4A3C34")).SingleLine()
			}).Clicked() {
				a.query = ""
			}
			headingPillSegmented(
				c, &a.scope, labels,
				ui.Hex("#C94628"), ui.Hex("#FFFFFF"), ui.Hex("#64564F"),
				ui.RGBA(255, 255, 255, 0.82), ui.Hex("#95401F").Alpha(0.18),
				locales.FilterDateRange(), nil,
			)
		})
	})
}

// calendarWeekStrip renders Figma P2's clickable 7-day strip (93:4677).
func (a *App) calendarWeekStrip(c *ui.Context) {
	ws := a.cursor.WeekStart(theme.WeekStart)
	we := ws.AddDays(6)
	entries, _, _ := a.filteredRange(&a.cache.week, ws, we)
	hasLive := [7]bool{}
	hasTicket := [7]bool{}
	for _, e := range entries {
		idx := ws.DaysUntil(e.Date)
		if idx < 0 || idx > 6 {
			continue
		}
		if e.Kind == domain.EntryLive {
			hasLive[idx] = true
		} else {
			hasTicket[idx] = true
		}
	}
	today := a.today()
	headers := weekdayHeaders()
	accent := ui.Hex("#DB4A28")

	ui.Row(c.Key("cal-week-strip")).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
		for i := 0; i < 7; i++ {
			d := ws.AddDays(i)
			sel := d == a.cursor
			isToday := d == today
			inMonth := d.Month == a.cursor.Month && d.Year == a.cursor.Year
			wk := d.Weekday()

			btn := ui.ButtonBase(c.Key(fmt.Sprintf("ws-%d", i))).Column().Width(38).Height(58).
				Radius(11).Center().Gap(2).Label(dayTitle(d))
			switch {
			case sel:
				btn.Background(accent).Shadow(0, 2.5, 6, -1, ui.Hex("#BB391E").Alpha(0.18))
			case btn.Hovered():
				btn.Background(accent.Alpha(0.10))
			}
			if isToday && !sel {
				btn.InsetShadow(0, 0, 0, 1.2, accent.Alpha(0.55))
			}
			if btn.Children(func() {
				wkCol := ui.Hex("#66504B")
				if wk == time.Sunday {
					wkCol = ui.Hex("#CD4525")
				} else if wk == time.Saturday {
					wkCol = ui.Hex("#168B87")
				}
				dayCol := ui.Hex("#2E2828")
				if !inMonth {
					dayCol = ui.Hex("#846F64")
				}
				if sel {
					wkCol = ui.Hex("#FFFFFF")
					dayCol = ui.Hex("#FFFFFF")
				}
				ui.Text(c, headers[i]).FontSize(10).FontWeight(theme.WeightMedium).TextColor(wkCol).SingleLine()
				ui.Text(c, fmt.Sprint(d.Day)).Font(theme.FontMono).FontSize(15).
					FontWeight(theme.WeightBold).TextColor(dayCol).SingleLine()
				ui.Row(c).Height(6).Gap(2.5).AlignItems(ui.Center).Center().Children(func() {
					if hasLive[i] {
						dc := ui.Hex("#CD4525")
						if sel {
							dc = ui.Hex("#FFFFFF")
						}
						dot(c, dc, 4)
					}
					if hasTicket[i] {
						dc := ui.Hex("#168B87")
						if sel {
							dc = ui.Hex("#85E6DE")
						}
						dot(c, dc, 4)
					}
				})
			}).Clicked() {
				a.cursor, a.selected, a.entryID = d, d, ""
				a.scrollHours = true
			}
		}
	})
}

// settingsHeading renders a bespoke full-width animated heading for each of
// the six Settings tabs (the category switcher now lives in the left Liquid Glass
// floating navigation bar). Every tab keeps 栗子君 at canonical QuillsW = 66pt.
func (a *App) settingsHeading(c *ui.Context) {
	if a.settingsTab < 0 || a.settingsTab >= settingsTabCount {
		a.settingsTab = settingsTabGeneral
	}
	assets := loadHeadingAssets()
	animate := !c.Preferences().ReduceMotion
	tab := a.settingsTab
	preset := settingsFaderPresets[tab]

	root := ui.Row(c.Key("heading-settings")).FillWidth().Height(headingHeight).
		Padding(0, 20, 0, 28).Gap(12).AlignItems(ui.Center).
		Radius(headingRadius).Shadow(0, 3, 9, -1, ui.RGBA(83, 53, 35, 0.07))
	hBoost := headingHoverBoost(root, animate)

	var faders [6]float32
	for i := 0; i < 6; i++ {
		faders[i] = root.Animate(fmt.Sprintf("fader-%d", i), preset[i], 240*time.Millisecond)
	}

	curIcon := appicons.Normalize(a.appIcon)
	var appThumbs [4]*ui.Bitmap
	var selected int
	glass := a.usesGlassVisual()
	if tab == settingsTabAppearance {
		for i, k := range appicons.Keys {
			appThumbs[i] = a.iconThumb(k)
			if k == curIcon {
				selected = i
			}
		}
	}

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, headingRadius, func() {
			switch tab {
			case settingsTabAppearance:
				drawSettingsAppearanceBg(p, r, assets, appThumbs, selected, glass, animate, hBoost)
			case settingsTabArtists:
				drawSettingsArtistsBg(p, r, assets, animate, hBoost)
			case settingsTabData:
				drawSettingsDataBg(p, r, assets, animate, hBoost)
			case settingsTabShortcuts:
				drawSettingsShortcutsBg(p, r, assets, animate, hBoost)
			case settingsTabCredits:
				drawSettingsCreditsBg(p, r, assets, animate, hBoost)
			default:
				drawSettingsGeneralBg(p, r, assets, faders, animate, hBoost)
			}
			drawSettingsCornerRivets(p, r, r.H/headingHeight)
		})
	}).Children(func() {
		// Left title + version badge shared across all Settings headings.
		ui.Row(c).Gap(9).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Text(c, locales.NavSettings()).FontSize(22).
				FontWeight(theme.WeightBold).TextColor(ui.Hex("#2E2828")).LetterSpacing(-0.5).SingleLine()
			ui.Box(c).Height(20).Padding(0, 7).Radius(6).
				Background(ui.Hex("#493958").Alpha(0.09)).Center().Children(func() {
				ui.Text(c, "v"+a.opt.Version).Font(theme.FontMono).FontSize(theme.FontMicro).
					TextColor(ui.Hex("#6F6179")).SingleLine()
			})
		})

		ui.Spacer(c)

		// Right-side lightweight thematic badge per tab (keeps full banner airy & informative).
		switch tab {
		case settingsTabGeneral:
			settingsFlipClock(c, a.opt.Now(), animate)
		case settingsTabArtists:
			orbs := []ui.Color{ui.Hex("#E85A3A"), ui.Hex("#FFB64A"), ui.Hex("#289D97"), ui.Hex("#7B5EA7")}
			ui.Row(c.Key("st-badge-art")).Height(34).Padding(0, 11).Gap(6).Radius(theme.RadiusFull).
				Background(ui.RGBA(255, 255, 255, 0.68)).
				Shadow(0, 1, 5, 0, ui.RGBA(110, 62, 84, 0.10)).
				AlignItems(ui.Center).Shrink(0).Children(func() {
				for _, col := range orbs {
					ui.Box(c).Size(12, 12).Radius(6).Background(col).
						Shadow(0, 1, 3, 0, col.Alpha(0.35))
				}
				ui.Box(c).Margin(0, 0, 0, 2).Center().Children(func() {
					icons.Draw(c, icons.PinActive, 14, theme.LiveCoral).Shrink(0)
				})
			})
		case settingsTabData:
			ui.Row(c.Key("st-badge-data")).Height(34).Padding(0, 12).Gap(7).Radius(theme.RadiusFull).
				Background(ui.RGBA(255, 255, 255, 0.72)).
				Shadow(0, 1, 5, 0, ui.RGBA(36, 98, 96, 0.10)).
				AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Box(c).Padding(2, 6).Radius(5).Background(ui.Hex("#E4F4F2")).Children(func() {
					ui.Text(c, "RSS").Font(theme.FontMono).FontSize(10).FontWeight(theme.WeightBold).TextColor(ui.Hex("#1A7A75")).SingleLine() // i18n:ignore
				})
				ui.Box(c).Padding(2, 6).Radius(5).Background(ui.Hex("#E8F2FC")).Children(func() {
					ui.Text(c, "API").Font(theme.FontMono).FontSize(10).FontWeight(theme.WeightBold).TextColor(ui.Hex("#2455B8")).SingleLine() // i18n:ignore
				})
				ui.Text(c, "→").FontSize(11).TextColor(ui.Hex("#6C8A88")).SingleLine()
				ui.Box(c).Padding(2, 6).Radius(5).Background(ui.Hex("#F3EFE8")).Children(func() {
					ui.Text(c, "JSON").Font(theme.FontMono).FontSize(10).FontWeight(theme.WeightBold).TextColor(ui.Hex("#4A3E36")).SingleLine() // i18n:ignore
				})
			})
		case settingsTabShortcuts:
			ui.Row(c.Key("st-badge-key")).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				for _, k := range []string{platformText("⌘", "Ctrl"), "T", "F", "Esc"} {
					ui.Box(c).Height(26).MinWidth(26).Padding(0, 7).Radius(6).
						Background(ui.Hex("#FFFEFB")).Border(1, ui.Hex("#DDD4C8")).
						Shadow(0, 2, 0, 0, ui.Hex("#CFC5B8")).Center().Children(func() {
						ui.Text(c, k).Font(theme.FontMono).FontSize(11).FontWeight(theme.WeightBold).TextColor(ui.Hex("#4A423C")).SingleLine()
					})
				}
			})
		case settingsTabCredits:
			const mitURL = "https://github.com/Lonely0710/live-doki-app/blob/main/LICENSE"
			mitShieldBadge(c, "st-badge-credits", mitURL)
		}
	})
}

// mitShieldBadge renders the official Shields.io-style two-tone license|MIT badge.
func mitShieldBadge(c *ui.Context, key, mitURL string) {
	mb := ui.ButtonBase(c.Key(key)).Row().Height(26).Radius(6).Clip().Shrink(0).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.16)).
		Shadow(0, 2, 6, 0, ui.RGBA(46, 40, 36, 0.16)).
		Label("MIT License").Tooltip(locales.SettingsCreditLicense()) // i18n:ignore
	rightBg := ui.Hex("#2E2A28")
	if mb.Hovered() {
		rightBg = ui.Hex("#423C39")
	}
	if mb.Children(func() {
		ui.Box(c).FillHeight().Padding(0, 9).Background(ui.Hex("#55524F")).Center().Children(func() {
			ui.Text(c, "license").Font(theme.FontMono).FontSize(theme.FontMicro). // i18n:ignore
												FontWeight(theme.WeightMedium).TextColor(ui.Hex("#F7F5F2")).SingleLine()
		})
		ui.Box(c).FillHeight().Padding(0, 9).Background(rightBg).Center().Children(func() {
			ui.Text(c, "MIT").Font(theme.FontMono).FontSize(theme.FontMicro). // i18n:ignore
												FontWeight(theme.WeightBold).TextColor(ui.Hex("#FFFFFF")).SingleLine()
		})
	}).Clicked() {
		c.OpenURL(mitURL)
	}
}

// settingsFlipClock renders an authentic mechanical split-flap clock
// (Solari/Fliqlo style) displaying HH:MM JST inside a brushed dark rack bezel.
func settingsFlipClock(c *ui.Context, now time.Time, animate bool) {
	t := now.In(theme.DisplayZone)
	hh := t.Format("15")
	mm := t.Format("04")
	ui.Row(c.Key("st-badge-gen")).Padding(5, 8).Gap(5).Radius(10).
		Background(ui.Hex("#262126")).
		Border(1, ui.RGBA(255, 255, 255, 0.10)).
		Shadow(0, 3, 9, -1, ui.RGBA(42, 32, 50, 0.24)).
		AlignItems(ui.Center).Shrink(0).Children(func() {
		flipClockCard(c, hh)
		ui.Box(c).Size(6, 36).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
			alpha := float32(0.85)
			if animate {
				_, theta := headingClock(p, true, 1800*time.Millisecond)
				alpha = float32(0.38 + 0.58*(0.5+0.5*math.Sin(theta)))
			}
			col := ui.Hex("#F4E6D4").Alpha(alpha)
			const d = float32(3.4)
			cx := r.X + (r.W-d)/2
			p.Fill(ui.Rect{X: cx, Y: r.Y + 11.5, W: d, H: d}, col, d/2)
			p.Fill(ui.Rect{X: cx, Y: r.Y + 21.1, W: d, H: d}, col, d/2)
		})
		flipClockCard(c, mm)
		ui.Column(c).Gap(4).Padding(0, 1, 0, 2).Center().Shrink(0).Children(func() {
			ui.Box(c).Size(5, 5).Radius(2.5).Background(ui.Hex("#5BD5BC"))
			ui.Text(c, "JST").Font(theme.FontMono).FontSize(9.5). // i18n:ignore
										FontWeight(theme.WeightBold).TextColor(ui.Hex("#DAD2D8")).
										LetterSpacing(0.5).SingleLine()
		})
	})
}

func flipClockCard(c *ui.Context, pair string) {
	const (
		cardW  = float32(38)
		cardH  = float32(36)
		cardR  = float32(6)
		pinW   = float32(2.5)
		pinH   = float32(6)
		pinRad = float32(1)
	)
	card := ui.Box(c).Size(cardW, cardH).Radius(cardR).Center().Shrink(0)
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		mid := r.Y + float32(int(r.H/2))
		// Subtle stacked-leaf dark edge underneath.
		p.Fill(ui.Rect{X: r.X + 0.5, Y: r.Y + 1.5, W: r.W - 1, H: r.H}, ui.Hex("#131013"), cardR)
		p.Clip(r, cardR, func() {
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: mid - r.Y}, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#423B42"), At: 0},
					{Color: ui.Hex("#342E34"), At: 1},
				},
			}, 0)
			p.FillGradient(ui.Rect{X: r.X, Y: mid, W: r.W, H: r.Y + r.H - mid}, ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#2A252A"), At: 0},
					{Color: ui.Hex("#201C20"), At: 1},
				},
			}, 0)
			// 1px upper specular catchlight.
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, ui.RGBA(255, 255, 255, 0.13), 0)
		})
	})
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		mid := r.Y + float32(int(r.H/2))
		p.Clip(r, cardR, func() {
			p.Fill(ui.Rect{X: r.X, Y: mid - 0.5, W: r.W, H: 1.0}, ui.Hex("#110E11").Alpha(0.72), 0)
			p.Fill(ui.Rect{X: r.X, Y: mid + 0.5, W: r.W, H: 0.5}, ui.RGBA(255, 255, 255, 0.09), 0)
		})
		// Left and right metallic mechanical axle hinge pins flush on tile edges.
		py := mid - pinH/2
		for _, px := range []float32{r.X, r.X + r.W - pinW} {
			pin := ui.Rect{X: px, Y: py, W: pinW, H: pinH}
			p.Fill(pin, ui.Hex("#665E68"), pinRad)
			p.Fill(ui.Rect{X: px + 0.5, Y: mid - 0.5, W: pinW - 1, H: 1.0}, ui.Hex("#191519"), 0.4)
		}
	})
	card.Children(func() {
		ui.Text(c, pair).Font(theme.FontMono).FontSize(19).FontWeight(theme.WeightBold).
			TextColor(ui.Hex("#FFF4E4")).LetterSpacing(0.6).SingleLine()
	})
}

// drawSettingsCornerRivets renders the four brushed metallic rack-mount
// screws shared across all 5 Settings tab headings.
func drawSettingsCornerRivets(p *ui.Painter, r ui.Rect, sc float32) {
	d := 6.5 * sc
	for _, pt := range [][2]float32{
		{10 * sc, 9 * sc},
		{r.W - 16.5*sc, 9 * sc},
		{10 * sc, r.H - 15.5*sc},
		{r.W - 16.5*sc, r.H - 15.5*sc},
	} {
		sr := ui.Rect{X: r.X + pt[0], Y: r.Y + pt[1], W: d, H: d}
		p.FillGradient(sr, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{{Color: ui.Hex("#B0ACB6"), At: 0}, {Color: ui.Hex("#F9F9FA"), At: 1}},
		}, d/2)
		p.Stroke(sr, ui.Hex("#8E8A94").Alpha(0.55), d/2, 0.7)
		cx, cy := sr.X+sr.W/2, sr.Y+sr.H/2
		p.Transform(ui.Rotation(-27), cx, cy, func() {
			p.Fill(ui.Rect{X: cx - 2*sc, Y: cy - 0.5*sc, W: 4 * sc, H: max(1, 0.9*sc)}, ui.Hex("#7E7984"), 0.5*sc)
		})
	}
}

func settingsHeroX(r ui.Rect, sc float32) float32 {
	cx := r.X + r.W*0.50
	minCX := r.X + 170 + 115*sc
	maxCX := r.X + r.W - 180 - 115*sc
	if minCX <= maxCX {
		cx = min(max(cx, minCX), maxCX)
	}
	return cx - 58*sc
}

// Tab 0 · General: Brushed silver-lavender studio mixer rack with analog VU meter + 6 breathing faders.
func drawSettingsGeneralBg(p *ui.Painter, r ui.Rect, assets headingAssets, faders [6]float32, animate bool, hBoost float64) {
	sc := r.H / headingHeight
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#F3F1F4"), At: 0},
			{Color: ui.Hex("#E6E6F0"), At: 0.5},
			{Color: ui.Hex("#F7F6F9"), At: 1},
		},
	}, headingRadius)
	// Subtle horizontal studio rack hairline rules.
	for i := 1; i <= 3; i++ {
		y := r.Y + float32(i)*23*sc
		p.Line(r.X+160*sc, y, r.X+r.W-150*sc, y, 0.6, ui.Hex("#7A7088").Alpha(0.08))
	}
	if r.W < 620 {
		return
	}
	mx := settingsHeroX(r, sc)
	my := r.Y
	_, theta := headingClock(p, animate, 3600*time.Millisecond)

	// Left analog VU meter dial with live oscillating needle.
	vuX := mx - 168*sc
	if vuX > r.X+152*sc {
		vu := ui.Rect{X: vuX, Y: r.Y + 25*sc, W: 54 * sc, H: 40 * sc}
		p.Shadow(vu, 6*sc, 0, 2*sc, 5*sc, 0, ui.RGBA(56, 42, 68, 0.12))
		p.Fill(vu, ui.Hex("#FFF9ED"), 6*sc)
		p.Stroke(vu, ui.Hex("#C5BBCB"), 6*sc, 1.0)
		// Scale arc segments (teal / amber / coral).
		pvX, pvY := vu.X+vu.W/2, vu.Y+vu.H-6*sc
		for i := 0; i < 9; i++ {
			ang := -52.0 + float64(i)*13.0
			col := ui.Hex("#289D97")
			if i >= 5 && i < 7 {
				col = ui.Hex("#FFB64A")
			} else if i >= 7 {
				col = ui.Hex("#E85A3A")
			}
			rad := (ang - 90) * math.Pi / 180
			x0 := pvX + float32(math.Cos(rad))*16*sc
			y0 := pvY + float32(math.Sin(rad))*16*sc
			x1 := pvX + float32(math.Cos(rad))*21*sc
			y1 := pvY + float32(math.Sin(rad))*21*sc
			drawSeg(p, x0, y0, x1, y1, 1.6*sc, col)
		}
		needleDeg := float32(-8 + math.Sin(theta*2)*(24+12*hBoost) + math.Cos(theta*3)*8)
		if !animate {
			needleDeg = 10
		}
		p.Transform(ui.Rotation(needleDeg), pvX, pvY, func() {
			p.Line(pvX, pvY, pvX, pvY-23*sc, 1.4*sc, ui.Hex("#372F36"))
		})
		p.Fill(ui.Rect{X: pvX - 3*sc, Y: pvY - 3*sc, W: 6 * sc, H: 6 * sc}, ui.Hex("#5B5263"), 3*sc)
	}

	// Warm studio circular glow behind mascot.
	lampA := float32(0.76 + 0.10*math.Sin(theta))
	if !animate {
		lampA = 0.82
	}
	glowR := 41 * sc
	glow := ui.Rect{X: mx + 58*sc - glowR, Y: r.Y + 46*sc - glowR, W: glowR * 2, H: glowR * 2}
	p.FillGradient(glow, ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{{Color: ui.Hex("#FFE6B7").Alpha(lampA), At: 0}, {Color: ui.Hex("#FFD6BF").Alpha(lampA), At: 1}},
	}, glowR)

	upDY := float32(-math.Sin(theta)*(3.0+1.8*hBoost)) * sc
	upRot := float32(math.Sin(theta+0.3) * (8.0 + 4.0*hBoost))
	upAlpha := float32(0.84 + 0.16*math.Sin(theta))
	offDY := float32(-math.Sin(theta+math.Pi)*(3.0+1.8*hBoost)) * sc
	offRot := float32(math.Sin(theta+math.Pi+0.3) * (8.0 + 4.0*hBoost))
	offAlpha := float32(0.84 + 0.16*math.Sin(theta+math.Pi))
	if !animate {
		upAlpha, offAlpha = 1, 1
	}
	drawHeadingPNGTransformed(p, assets.settingsNoteUp, mx, my, sc, 105, 42, 0, upDY, upRot, 1, 1, upAlpha)
	drawHeadingPNGTransformed(p, assets.settingsNoteOff, mx, my, sc, 11, 51, 0, offDY, offRot, 1, 1, offAlpha)

	bodyRot := float32(math.Sin(theta) * (2.6 + 1.4*hBoost))
	bodyDY := float32(-math.Abs(math.Sin(theta))*(1.2+0.7*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsBody, mx, my, sc, 58, 70, 0, bodyDY, bodyRot, 1, 1, 1)
	drawHeadingPNG(p, assets.settingsConsole, mx, my, sc)

	// Live 9-bar LED EQ inside DJ console screen inset (25, 70.5, 34, 12.5).
	eqCols := [9]ui.Color{
		ui.Hex("#E85A3A"), ui.Hex("#F28A40"), ui.Hex("#FFB64A"),
		ui.Hex("#FFB64A"), ui.Hex("#68C07A"), ui.Hex("#289D97"),
		ui.Hex("#289D97"), ui.Hex("#FFB64A"), ui.Hex("#E85A3A"),
	}
	eqBase := [9]float64{0.34, 0.62, 0.45, 0.82, 0.58, 0.36, 0.72, 0.50, 0.28}
	scr := ui.Rect{X: mx + 25*sc, Y: my + 70.5*sc, W: 34 * sc, H: 12.5 * sc}
	p.Fill(scr, ui.Hex("#372F36"), 2.4*sc)
	for i := 0; i < 9; i++ {
		level := eqBase[i]
		if animate {
			pulse := 0.5 + 0.5*math.Sin(theta*float64(2+i%3)+float64(i)*0.95)
			level = min(0.95, max(0.20, eqBase[i]*(0.48+0.78*pulse)+hBoost*0.14*math.Abs(math.Sin(theta*2+float64(i)))))
		}
		bh := max(2*sc, 9.2*sc*float32(level))
		p.Fill(ui.Rect{X: mx + (27.6+float32(i)*3.32)*sc, Y: scr.Y + scr.H - 1.6*sc - bh, W: max(1.6, 2.0*sc), H: bh}, eqCols[i], 0.9*sc)
	}
	pawLDY := float32(math.Sin(theta)*(0.7+0.4*hBoost)) * sc
	pawRDX := float32(math.Sin(theta*2)*(1.1+0.8*hBoost)) * sc
	pawRDY := float32(math.Cos(theta*2)*(0.7+0.4*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsPawL, mx, my, sc, 37, 65, 0, pawLDY, 0, 1, 1, 1)
	drawHeadingPNGTransformed(p, assets.settingsPawR, mx, my, sc, 79, 65, pawRDX, pawRDY, 0, 1, 1, 1)

	// Six symmetric breathing studio faders.
	faderDX := [6]float32{-88, -62, -36, 148, 174, 200}
	faderCols := [6]ui.Color{
		ui.Hex("#F26C49"), ui.Hex("#FFB64A"), ui.Hex("#289D97"),
		ui.Hex("#F26C49"), ui.Hex("#FFB64A"), ui.Hex("#289D97"),
	}
	faderFreq := [6]float64{1, 2, 1, 2, 1, 2}
	faderPhase := [6]float64{0.0, 1.3, 2.5, 0.8, 3.6, 1.9}
	trackTop := r.Y + 18*sc
	trackH := 56 * sc
	trackBot := trackTop + trackH
	trackW := 4.2 * sc
	for i := 0; i < 6; i++ {
		fx := mx + faderDX[i]*sc
		if fx < r.X+150*sc || fx > r.X+r.W-168*sc {
			continue
		}
		val := faders[i]
		if animate {
			val = min(0.92, max(0.14, val+float32(math.Sin(theta*faderFreq[i]+faderPhase[i])*(0.048+0.036*hBoost))))
		}
		p.Fill(ui.Rect{X: fx, Y: trackTop, W: trackW, H: trackH}, ui.Hex("#BBB8C6"), 3*sc)
		fillH := max(4*sc, trackH*val)
		levelTop := trackBot - fillH
		p.Fill(ui.Rect{X: fx, Y: levelTop, W: trackW, H: fillH}, faderCols[i], 3*sc)
		tx := fx + 7.2*sc
		for t := 0; t < 9; t++ {
			tw := 2.4 * sc
			if t == 0 || t == 4 || t == 8 {
				tw = 4.0 * sc
			}
			p.Fill(ui.Rect{X: tx, Y: r.Y + (19.5+float32(t)*6.5)*sc, W: tw, H: max(1.0, 1.0*sc)}, ui.Hex("#494652").Alpha(0.35), 0.5*sc)
		}
		kw, kh := 16.5*sc, 11.2*sc
		knob := ui.Rect{X: fx - (kw-trackW)/2, Y: levelTop - kh/2, W: kw, H: kh}
		p.Shadow(knob, 3.2*sc, 0, 1.6*sc, 2.4*sc, 0, ui.RGBA(49, 41, 58, 0.19))
		p.FillGradient(knob, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{{Color: ui.Hex("#F0EEF1"), At: 0}, {Color: ui.Hex("#F9F9FB"), At: 0.5}, {Color: ui.Hex("#D9D9E1"), At: 1}},
		}, 3.2*sc)
		p.Stroke(knob, ui.RGBA(255, 255, 255, 0.45), 3.2*sc, 0.6)
		p.Fill(ui.Rect{X: knob.X + 3.2*sc, Y: knob.Y + (kh-1.2*sc)/2, W: kw - 6.4*sc, H: max(1.0, 1.2*sc)}, ui.Hex("#6B6471"), 1*sc)
	}
	// Right pulsing studio indicator LEDs.
	ledCols := [3]ui.Color{ui.Hex("#5BD5BC"), ui.Hex("#FFB64A"), ui.Hex("#E85A3A")}
	for i, lc := range ledCols {
		lx := mx + (234+float32(i)*14)*sc
		if lx > r.X+r.W-172*sc {
			continue
		}
		aLED := float32(0.55 + 0.45*(0.5+0.5*math.Sin(theta*2+float64(i)*1.4)))
		if !animate {
			aLED = 0.85
		}
		p.Fill(ui.Rect{X: lx - 6*sc, Y: r.Y + 40*sc, W: 12 * sc, H: 12 * sc}, lc.Alpha(0.18*aLED), 6*sc)
		p.Fill(ui.Rect{X: lx - 3*sc, Y: r.Y + 43*sc, W: 6 * sc, H: 6 * sc}, lc.Alpha(aLED), 3*sc)
	}
}

// The atelier reflects the icon and material chosen in the settings card.
func drawSettingsAppearanceBg(
	p *ui.Painter,
	r ui.Rect,
	assets headingAssets,
	appThumbs [4]*ui.Bitmap,
	selected int,
	glass, animate bool,
	hBoost float64,
) {
	sc := r.H / headingHeight
	// Update the material even when an inactive window suspends animation.
	glassMix := b2f(glass)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FCF2E2").Mix(ui.Hex("#FFF6EC"), glassMix), At: 0},
			{Color: ui.Hex("#FFF5DD").Mix(ui.Hex("#FCEEE7"), glassMix), At: 0.52},
			{Color: ui.Hex("#F7E6D0").Mix(ui.Hex("#F0ECF9"), glassMix), At: 1},
		},
	}, headingRadius)
	// Subtle atelier drafting grid (slightly crisper in Warm Paper mode).
	gridCol := ui.Hex("#B87A56").Alpha(0.10 - 0.03*glassMix)
	for x := r.X + 160*sc; x < r.X+r.W-160*sc; x += 22 * sc {
		p.Line(x, r.Y, x, r.Y+r.H, 0.7, gridCol)
	}
	for y := r.Y + 18*sc; y < r.Y+r.H; y += 22 * sc {
		p.Line(r.X+160*sc, y, r.X+r.W-160*sc, y, 0.7, gridCol)
	}
	// Registration marks on the warm paper.
	if !glass {
		tickCol := ui.Hex("#A88464").Alpha(0.28)
		tLen := 8 * sc
		for _, pt := range [][4]float32{
			{148 * sc, 10 * sc, 1, 1},
			{148 * sc, r.H - 10*sc, 1, -1},
			{r.W - 148*sc, 10 * sc, -1, 1},
			{r.W - 148*sc, r.H - 10*sc, -1, -1},
		} {
			tx, ty := r.X+pt[0], r.Y+pt[1]
			p.Line(tx, ty, tx+pt[2]*tLen, ty, 0.9, tickCol)
			p.Line(tx, ty, tx, ty+pt[3]*tLen, 0.9, tickCol)
		}
	}
	if r.W < 440 {
		return
	}
	mx := settingsHeroX(r, sc)
	_, theta := headingClock(p, animate, 4200*time.Millisecond)

	// Reserve the centre for the full-size pose and the right edge for the swatches.
	glowR := 40 * sc
	p.Fill(ui.Rect{X: mx + 58*sc - glowR, Y: r.Y + 46*sc - glowR, W: glowR * 2, H: glowR * 2}, ui.Hex("#FFD7A1").Mix(ui.Hex("#CAF0F5"), glassMix).Alpha(0.68), glowR)
	inks := appearanceInks(selected)
	drawAppearancePose(p, assets, mx, r.Y, sc, glass, inks, theta, hBoost)
	drawAppearanceSwatches(p, r, sc, inks, theta, hBoost)
	if r.W < 620 {
		return
	}

	// Liquid Glass diagonal sheen stripe and translucent refraction bubbles.
	if glass {
		sx0 := mx - 190*sc
		var sheen ui.Path
		sheen.MoveTo(sx0, r.Y).LineTo(sx0+74*sc, r.Y).LineTo(sx0+26*sc, r.Y+r.H).LineTo(sx0-48*sc, r.Y+r.H).Close()
		p.FillPath(&sheen, ui.RGBA(255, 255, 255, 0.24))

		bubbles := [][4]float32{{-152, 26, 18, 0.2}, {-44, 74, 13, 1.5}, {152, 24, 21, 2.8}, {210, 68, 12, 4.1}}
		for _, b := range bubbles {
			bx := mx + b[0]*sc
			by := r.Y + b[1]*sc + float32(math.Sin(theta+float64(b[3]))*2.6)*sc
			rad := b[2] * sc
			p.Fill(ui.Rect{X: bx - rad, Y: by - rad, W: rad * 2, H: rad * 2}, ui.RGBA(255, 255, 255, 0.34), rad)
			p.Stroke(ui.Rect{X: bx - rad, Y: by - rad, W: rad * 2, H: rad * 2}, ui.RGBA(255, 255, 255, 0.65), rad, 1.0)
		}
	}

	// Keep the active thumbnail visible when there is only room for one.
	tileDX := [4]float32{-144, -112, -80, -48}
	tileBY := [4]float32{51, 45, 49, 44}
	tileRot := [4]float32{-13, -5, 4, 12}
	drawIconTile := func(i int) {
		w := b2f(i == selected)
		tx := mx + tileDX[i]*sc
		if r.W < 740*sc {
			if i != selected {
				return
			}
			tx = mx - 48*sc
		}
		ty := r.Y + tileBY[i]*sc - 5.5*w*sc + float32(math.Sin(theta+float64(i)*1.1)*(1.8+1.0*hBoost))*sc
		sz := (22 + 10*w) * sc
		pad := 2.8 * sc
		rect := ui.Rect{X: tx - sz/2, Y: ty - sz/2, W: sz, H: sz}
		rot := tileRot[i]*(1-0.85*w) + float32(math.Sin(theta+float64(i))*1.8)*(1-0.4*w)
		rad := 7 * sc
		p.Transform(ui.Rotation(rot), tx, ty, func() {
			p.Shadow(rect, rad, 0, 2*sc, 6*sc, 0, ui.RGBA(80, 52, 38, 0.12+0.08*w))
			if w > 0.05 {
				p.Shadow(rect, rad, 0, 2*sc, 9*sc, 0, ui.RGBA(232, 90, 58, 0.24*w))
			}
			p.Fill(rect, ui.Hex("#FFFEFC"), rad)
			inner := ui.Rect{X: rect.X + pad, Y: rect.Y + pad, W: rect.W - pad*2, H: rect.H - pad*2}
			if bmp := appThumbs[i]; bmp != nil {
				p.Clip(inner, max(2*sc, rad-pad), func() {
					p.ImageRegion(bmp, ui.Rect{}, inner, ui.ImageOptions{})
				})
			} else {
				p.Fill(inner, ui.Hex("#E85A3A"), max(2*sc, rad-pad))
			}
			if w > 0.05 {
				p.Stroke(rect, ui.Hex("#E85A3A").Alpha(w), rad, 1.6*sc)
			} else {
				p.Stroke(rect, ui.RGBA(120, 100, 90, 0.14), rad, 0.8)
			}
		})
	}
	// Paint the selected tile above its neighbours.
	for i := range appThumbs {
		if i != selected {
			drawIconTile(i)
		}
	}
	drawIconTile(selected)

	if r.W >= 760*sc {
		dy := float32(math.Sin(theta)*(1.4+hBoost)) * sc
		drawHeadingPNGTransformed(p, assets.settingsPencil, mx+145*sc, r.Y+14*sc, sc,
			57, 45, 0, dy, float32(math.Sin(theta)*3), 1, 1, 1)
	}
}

// The ticket and the fan always use the same four inks.
func appearanceInks(selected int) [4]ui.Color {
	return [4][4]ui.Color{
		{ui.Hex("#E85A3A"), ui.Hex("#FFB64A"), ui.Hex("#289D97"), ui.Hex("#6C63B5")},
		{ui.Hex("#F26C49"), ui.Hex("#FFC857"), ui.Hex("#FF924C"), ui.Hex("#4B9C95")},
		{ui.Hex("#DC4A2D"), ui.Hex("#F28F3B"), ui.Hex("#C85C7E"), ui.Hex("#6E5C88")},
		{ui.Hex("#E45B3A"), ui.Hex("#2FA59E"), ui.Hex("#88C8B4"), ui.Hex("#F4B860")},
	}[selected]
}

// Four pigment strips share a brass pivot, clear of the heading's corner screws.
func drawAppearanceSwatches(p *ui.Painter, r ui.Rect, sc float32, inks [4]ui.Color, theta, hBoost float64) {
	cx, cy := r.X+r.W-84*sc, r.Y+70*sc
	paper := ui.Hex("#FFFDF8")
	spread := float32(34 + hBoost*3 + 1.2*math.Sin(theta))
	for i, ink := range inks {
		p.Transform(ui.Rotation((float32(i)-1.5)*spread), cx, cy, func() {
			strip := ui.Rect{X: cx - 13*sc, Y: cy - 59*sc, W: 26 * sc, H: 69 * sc}
			p.Shadow(strip, 4*sc, 0, 1.5*sc, 4*sc, 0, ui.RGBA(67, 40, 31, 0.19))
			p.Fill(strip, paper, 4*sc)
			p.Stroke(strip, ui.RGBA(75, 50, 43, 0.1), 4*sc, 0.7*sc)
			for j, tint := range [3]float32{0, .28, .58} {
				chip := ui.Rect{X: strip.X + 2.5*sc, Y: strip.Y + (2.5+15*float32(j))*sc, W: 21 * sc, H: 14 * sc}
				p.Fill(chip, ink.Mix(paper, tint), 1.4*sc)
			}
		})
	}
	for _, pin := range []struct {
		radius float32
		color  ui.Color
	}{{4, ui.Hex("#B47B39")}, {3.3, ui.Hex("#FFDC89")}, {1.6, ui.Hex("#99683D")}} {
		rad := pin.radius * sc
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, pin.color, rad)
	}
}

// Keep all motion in the artwork's 116x92 coordinate space. The eyes follow
// the face, while the paws stay attached to the ticket or the glass ledge.
func drawAppearancePose(p *ui.Painter, assets headingAssets, x, y, sc float32, glass bool, inks [4]ui.Color, theta, hover float64) {
	p.Transform(ui.Scaling(sc, sc).Then(ui.Translation(x, y)), 0, 0, func() {
		sway := float32(math.Sin(theta) * (1 + .4*hover))
		nod := float32(math.Sin(2*theta) * (1 + .3*hover))
		// Ease each lid over about 65 ms. The longer hold on the ticket
		// coincides with the lift so the wink reads even at 30 fps.
		lid := func(center, hold float64) float32 {
			t := min(1, max(0, (math.Abs(theta-center)-hold)/.1))
			return float32(1 - t*t*(3-2*t))
		}
		blink := lid(4.3, .035)
		right := blink
		body, turn, dy := assets.settingsGlassBody, -14+4*sway, -1.45*nod
		if !glass {
			body, turn, dy = assets.settingsPaperBody, 8+4*sway, -1-1.6*sway
			right = max(blink, lid(math.Pi/2, .21))
		}
		p.Transform(ui.Rotation(turn).Then(ui.Translation(1.25*sway, dy)), 58, 42, func() {
			drawHeadingPNG(p, body, 0, 0, 1)
			const scale = headingMascotQuillsW / 545 // 01 / Curious quill width
			p.Transform(ui.Scaling(scale, scale).Then(ui.Translation(58, 42)), 0, 0, func() {
				drawUniguriEyes(p, blink, right, -3+5*sway, 1)
			})
		})

		// Reuse the mixer paws, pivoting each at its actual contact point.
		paws := func(leftY, rightX, rightY float32) {
			drawHeadingPNGTransformed(p, assets.settingsPawL, 0, leftY-65, 1, 37, 65, 0, 0, -7+3*nod, 1.15, 1.15, 1)
			drawHeadingPNGTransformed(p, assets.settingsPawR, rightX-79, rightY-65, 1, 79, 65, 0, 0, 9-3*nod, 1.15, 1.15, 1)
		}
		if glass {
			drawHeadingPNG(p, assets.settingsLedge, 0, 0, 1)
			paws(64+.65*nod, 82, 62-.75*sway)
			drawSparkle4(p, 16, 27, 4.4+.95*nod, ui.Hex("#FFB648"))
			drawSparkle4(p, 104, 35, 3.8-.8*nod, ui.Hex("#58BFCB"))
			drawSparkle4(p, 97, 61, 4.6+nod, ui.Hex("#FFFFFF"))
			return
		}

		// Lift the ticket a beat behind the head. Rotate the entire print,
		// including the four colour samples, around the grip.
		lift := float32(math.Sin(theta-.32) * (1.1 + .45*hover))
		p.Transform(ui.Rotation(-3-1.2*nod).Then(ui.Translation(0, -lift)), 58, 60, func() {
			drawHeadingPNG(p, assets.settingsTicket, 0, 0, 1)
			for i, ink := range inks {
				p.Fill(ui.Rect{X: 51 + 11*float32(i), Y: 68, W: 9.5, H: 10.5}, ink, 2)
			}
			paws(61+.45*nod, 79, 61-.45*nod)
		})
		drawHeadingPNGTransformed(p, assets.settingsNoteOff, 2, -19, 1, 11, 51, 0, -2.6*sway, 7*sway, .82, .82, 1)
		drawSparkle4(p, 99, 21, 5.5+nod, ui.Hex("#F4A52C"))
		drawSparkle4(p, 105, 35, 3.4-.7*nod, ui.Hex("#279F98"))
	})
}

// Tab 2 · Artists Display: Backstage rose-plum spotlights, mini vinyl sleeves, winking mascot & stage card.
func drawSettingsArtistsBg(p *ui.Painter, r ui.Rect, assets headingAssets, animate bool, hBoost float64) {
	sc := r.H / headingHeight
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FBF0F4"), At: 0},
			{Color: ui.Hex("#F4E7F5"), At: 0.5},
			{Color: ui.Hex("#FCEEE6"), At: 1},
		},
	}, headingRadius)
	if r.W < 620 {
		return
	}
	mx := settingsHeroX(r, sc)
	my := r.Y
	_, theta := headingClock(p, animate, 4000*time.Millisecond)

	// Two soft sweeping stage spotlight cones.
	sweep := float32(math.Sin(theta) * (7.0 + 4.0*hBoost))
	for i, pt := range [][2]float32{{-18, 0}, {134, 0}} {
		ox, oy := mx+pt[0]*sc, r.Y
		ang := sweep
		if i == 1 {
			ang = -sweep
		}
		p.Transform(ui.Rotation(ang), ox, oy, func() {
			var cone ui.Path
			cone.MoveTo(ox-8*sc, oy).LineTo(ox+8*sc, oy).LineTo(ox+54*sc, r.Y+r.H).LineTo(ox-54*sc, r.Y+r.H).Close()
			col := ui.Hex("#FFCFB8").Alpha(0.24)
			if i == 1 {
				col = ui.Hex("#D8C6F0").Alpha(0.24)
			}
			p.FillPath(&cone, col)
		})
	}
	// Delicate musical staff across center.
	for i := 0; i < 5; i++ {
		y := r.Y + (34+float32(i)*7)*sc
		drawSeg(p, r.X+160*sc, y, r.X+r.W-135*sc, y-6*sc, 0.75, ui.Hex("#8E5676").Alpha(0.11))
	}

	// Left row of 3 mini colored vinyl sleeves with peeking bobbing discs.
	sleeveCols := [3]ui.Color{ui.Hex("#E85A3A"), ui.Hex("#289D97"), ui.Hex("#7B5EA7")}
	for i := 0; i < 3; i++ {
		sx := mx + (-128+float32(i)*34)*sc
		if sx < r.X+150*sc {
			continue
		}
		sy := r.Y + 42*sc
		peek := float32(math.Abs(math.Sin(theta+float64(i)*1.1))*(4.5+2.0*hBoost)) * sc
		disc := ui.Rect{X: sx + 3*sc, Y: sy - 7*sc - peek, W: 20 * sc, H: 20 * sc}
		p.Fill(disc, ui.Hex("#2E2A2E"), 10*sc)
		p.Fill(ui.Rect{X: disc.X + 7*sc, Y: disc.Y + 7*sc, W: 6 * sc, H: 6 * sc}, sleeveCols[i], 3*sc)
		slv := ui.Rect{X: sx, Y: sy, W: 26 * sc, H: 26 * sc}
		p.Shadow(slv, 4*sc, 0, 2*sc, 5*sc, 0, ui.RGBA(68, 36, 56, 0.14))
		p.Fill(slv, sleeveCols[i], 4*sc)
		p.Fill(ui.Rect{X: slv.X + 5*sc, Y: slv.Y + 6*sc, W: 14 * sc, H: 3 * sc}, ui.RGBA(255, 255, 255, 0.65), 1.5*sc)
	}

	// Soft rose halo behind winking mascot.
	glowR := 40 * sc
	p.Fill(ui.Rect{X: mx + 58*sc - glowR, Y: r.Y + 46*sc - glowR, W: glowR * 2, H: glowR * 2}, ui.Hex("#FFE0E8").Alpha(0.76), glowR)

	bodyRot := float32(math.Sin(theta) * (2.2 + 1.2*hBoost))
	bodyDY := float32(-math.Abs(math.Sin(theta))*(1.2+0.6*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsArtBody, mx, my, sc, 58, 70, 0, bodyDY, bodyRot, 1, 1, 1)
	drawHeadingPNG(p, assets.settingsArtProp, mx, my, sc)
	drawHeadingPNGTransformed(p, assets.settingsArtPawL, mx, my, sc, 35, 64, 0, float32(math.Sin(theta)*0.6)*sc, 0, 1, 1, 1)
	drawHeadingPNGTransformed(p, assets.settingsArtPawR, mx, my, sc, 81, 64, 0, float32(math.Sin(theta+1.2)*0.6)*sc, 0, 1, 1, 1)

	// Right pulsing theme-color orbs + floating musical notes.
	orbCols := [4]ui.Color{ui.Hex("#E85A3A"), ui.Hex("#FFB64A"), ui.Hex("#289D97"), ui.Hex("#7B5EA7")}
	for i, col := range orbCols {
		ox := mx + (152+float32(i)*22)*sc
		if ox > r.X+r.W-132*sc {
			continue
		}
		oy := r.Y + (48+float32(math.Sin(theta+float64(i)*1.3)*(6+2*hBoost)))*sc
		rad := (7.5 + float32(math.Sin(theta*2+float64(i))*1.2)) * sc
		p.Fill(ui.Rect{X: ox - rad*1.5, Y: oy - rad*1.5, W: rad * 3, H: rad * 3}, col.Alpha(0.16), rad*1.5)
		p.Fill(ui.Rect{X: ox - rad, Y: oy - rad, W: rad * 2, H: rad * 2}, col, rad)
	}
	ny1 := r.Y + 32*sc - float32(math.Sin(theta)*3.2)*sc
	p.Transform(ui.Rotation(float32(math.Sin(theta)*8-10)), mx+8*sc, ny1, func() {
		drawMusicNote(p, mx+8*sc, ny1, 1.0*sc, ui.Hex("#E85A3A"))
	})
	ny2 := r.Y + 28*sc - float32(math.Sin(theta+1.8)*3.2)*sc
	p.Transform(ui.Rotation(float32(math.Sin(theta+1.8)*8+12)), mx+114*sc, ny2, func() {
		drawMusicNote(p, mx+114*sc, ny2, 0.95*sc, ui.Hex("#7B5EA7"))
	})
}

// Tab 3 · Data & Sync: Fresh seafoam-sky radio station with live radar sweep, expanding tower waves & packet flow.
func drawSettingsDataBg(p *ui.Painter, r ui.Rect, assets headingAssets, animate bool, hBoost float64) {
	sc := r.H / headingHeight
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#EDF8F7"), At: 0},
			{Color: ui.Hex("#E3F3FA"), At: 0.5},
			{Color: ui.Hex("#EEF6F1"), At: 1},
		},
	}, headingRadius)
	if r.W < 620 {
		return
	}
	mx := settingsHeroX(r, sc)
	my := r.Y
	u, theta := headingClock(p, animate, 3200*time.Millisecond)

	// Concentric translucent radar rings behind center mascot.
	rcx, rcy := mx+58*sc, r.Y+46*sc
	for i := 1; i <= 3; i++ {
		rad := float32(34+i*24) * sc
		p.Stroke(ui.Rect{X: rcx - rad, Y: rcy - rad, W: rad * 2, H: rad * 2}, ui.Hex("#1A8E8B").Alpha(0.11), rad, 0.9)
	}

	// Left animated A-frame broadcast tower with expanding signal waves.
	tx := mx - 96*sc
	if tx > r.X+156*sc {
		tyTop := r.Y + 28*sc
		yBot := r.Y + 74*sc
		var tower ui.Path
		tower.MoveTo(tx-11*sc, yBot).LineTo(tx, tyTop).LineTo(tx+11*sc, yBot)
		tower.MoveTo(tx-7.5*sc, r.Y+59*sc).LineTo(tx+7.5*sc, r.Y+59*sc)
		tower.MoveTo(tx-4.5*sc, r.Y+46*sc).LineTo(tx+4.5*sc, r.Y+46*sc)
		p.StrokePath(&tower, 1.9*sc, ui.Hex("#2F6A70"))
		p.Fill(ui.Rect{X: tx - 3.5*sc, Y: tyTop - 3.5*sc, W: 7 * sc, H: 7 * sc}, ui.Hex("#E85A3A"), 3.5*sc)
		for i := 0; i < 3; i++ {
			ph := float32(math.Mod(u+float64(i)/3.0, 1.0))
			if !animate {
				ph = float32(i+1) * 0.28
			}
			rad := (8 + ph*24) * sc
			p.Stroke(ui.Rect{X: tx - rad, Y: tyTop - rad, W: rad * 2, H: rad * 2},
				ui.Hex("#199B9D").Alpha(0.42*(1-ph)), rad, 1.3*sc)
		}
	}

	// Center halo + headphone mascot (66pt) + radar console.
	glowR := 40 * sc
	p.Fill(ui.Rect{X: rcx - glowR, Y: rcy - glowR, W: glowR * 2, H: glowR * 2}, ui.Hex("#D4F2EE").Alpha(0.85), glowR)

	bodyRot := float32(math.Sin(theta) * (2.2 + 1.2*hBoost))
	bodyDY := float32(-math.Abs(math.Sin(theta))*(1.1+0.6*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsBody, mx, my, sc, 58, 70, 0, bodyDY, bodyRot, 1, 1, 1)
	drawHeadingPNG(p, assets.settingsDataProp, mx, my, sc)

	// Live sweeping radar beam + 3 pulsing signal blips inside console screen (24, 69, 42, 14).
	scr := ui.Rect{X: mx + 24*sc, Y: my + 69*sc, W: 42 * sc, H: 14 * sc}
	p.Clip(scr, 2.8*sc, func() {
		p.Fill(scr, ui.Hex("#243A40"), 0)
		// Subtle horizontal radar baseline.
		p.Line(scr.X, scr.Y+scr.H/2, scr.X+scr.W, scr.Y+scr.H/2, 0.7, ui.Hex("#5BD5BC").Alpha(0.22))
		bx := scr.X + float32(u)*scr.W
		if !animate {
			bx = scr.X + scr.W*0.62
		}
		p.FillGradient(ui.Rect{X: bx - 10*sc, Y: scr.Y, W: 10 * sc, H: scr.H}, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{{Color: ui.Hex("#5BD5BC").Alpha(0), At: 0}, {Color: ui.Hex("#5BD5BC").Alpha(0.55), At: 1}},
		}, 0)
		p.Line(bx, scr.Y, bx, scr.Y+scr.H, 1.4*sc, ui.Hex("#A8F7E4"))
		for i, bp := range [][2]float32{{0.22, 0.35}, {0.54, 0.68}, {0.80, 0.42}} {
			dx, dy := scr.X+bp[0]*scr.W, scr.Y+bp[1]*scr.H
			al := float32(0.5 + 0.5*math.Sin(2*theta+float64(i)*1.7))
			p.Fill(ui.Rect{X: dx - 2*sc, Y: dy - 2*sc, W: 4 * sc, H: 4 * sc}, ui.Hex("#7FF5DC").Alpha(al), 2*sc)
		}
	})
	drawHeadingPNGTransformed(p, assets.settingsDataPawL, mx, my, sc, 36, 65, 0, float32(math.Sin(theta)*0.6)*sc, 0, 1, 1, 1)
	drawHeadingPNGTransformed(p, assets.settingsDataPawR, mx, my, sc, 80, 65, 0, float32(math.Sin(theta+1.5)*0.7)*sc, 0, 1, 1, 1)

	// Right flowing data-packet stream traveling into the JSON cache badge.
	px0 := mx + 128*sc
	px1 := min(r.X+r.W-180*sc, mx+230*sc)
	if px1 > px0+24*sc {
		py := r.Y + 46*sc
		p.Line(px0, py, px1, py, 1.2*sc, ui.Hex("#1A8E8B").Alpha(0.24))
		pktCols := [3]ui.Color{ui.Hex("#199B9D"), ui.Hex("#FFB64A"), ui.Hex("#2455B8")}
		for i := 0; i < 3; i++ {
			t := float32(math.Mod(u+float64(i)/3.0, 1.0))
			if !animate {
				t = float32(i+1) * 0.25
			}
			px := px0 + (px1-px0)*t
			pr := 3.6 * sc
			p.Fill(ui.Rect{X: px - pr, Y: py - pr, W: pr * 2, H: pr * 2}, pktCols[i], pr)
		}
	}
}

// Tab 4 · Shortcuts: Champagne-slate blueprint dot-grid, cascading sculpted 3D keycaps & tapping mechanical keyboard.
func drawSettingsShortcutsBg(p *ui.Painter, r ui.Rect, assets headingAssets, animate bool, hBoost float64) {
	sc := r.H / headingHeight
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FAF6EE"), At: 0},
			{Color: ui.Hex("#F1EFF7"), At: 0.5},
			{Color: ui.Hex("#F8F3EA"), At: 1},
		},
	}, headingRadius)
	// Fine blueprint dot-matrix grid.
	dotCol := ui.Hex("#6C6378").Alpha(0.14)
	for x := r.X + 162*sc; x < r.X+r.W-145*sc; x += 16 * sc {
		for y := r.Y + 14*sc; y < r.Y+r.H-10*sc; y += 16 * sc {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, dotCol, 0.75)
		}
	}
	if r.W < 620 {
		return
	}
	mx := settingsHeroX(r, sc)
	my := r.Y
	_, theta := headingClock(p, animate, 3000*time.Millisecond)

	// Sculpted 3D floating keycaps flanking left and right.
	drawCap := func(cx, cy, w, h, rot float32, accent ui.Color, ph float64) {
		if cx < r.X+156*sc || cx > r.X+r.W-162*sc {
			return
		}
		press := float32(max(0, math.Sin(theta+ph))*(3.2+1.5*hBoost)) * sc
		if !animate {
			press = 0
		}
		rect := ui.Rect{X: cx - w/2, Y: cy - h/2 + press, W: w, H: h}
		p.Transform(ui.Rotation(rot), cx, cy+press, func() {
			p.Shadow(rect, 5*sc, 0, max(1.0, 3.2*sc-press*0.7), 0, 0, ui.Hex("#C5BDB4"))
			p.Fill(rect, ui.Hex("#FFFEFB"), 5*sc)
			p.Stroke(rect, ui.Hex("#DDD4C9"), 5*sc, 0.9)
			p.Fill(ui.Rect{X: rect.X + 5*sc, Y: rect.Y + 5*sc, W: w - 10*sc, H: 3.2 * sc}, accent, 1.6*sc)
		})
	}
	drawCap(mx-118*sc, r.Y+34*sc, 24*sc, 20*sc, -9, ui.Hex("#E85A3A"), 0.0)
	drawCap(mx-84*sc, r.Y+60*sc, 26*sc, 20*sc, 6, ui.Hex("#FFB64A"), 1.6)
	drawCap(mx-48*sc, r.Y+30*sc, 22*sc, 19*sc, -5, ui.Hex("#289D97"), 3.1)
	drawCap(mx+154*sc, r.Y+32*sc, 24*sc, 20*sc, 8, ui.Hex("#6C63B5"), 0.8)
	drawCap(mx+188*sc, r.Y+58*sc, 26*sc, 20*sc, -6, ui.Hex("#289D97"), 2.4)
	drawCap(mx+222*sc, r.Y+34*sc, 24*sc, 20*sc, 7, ui.Hex("#E85A3A"), 4.2)

	glowR := 40 * sc
	p.Fill(ui.Rect{X: mx + 58*sc - glowR, Y: r.Y + 46*sc - glowR, W: glowR * 2, H: glowR * 2}, ui.Hex("#EAE5F6").Alpha(0.75), glowR)

	bodyRot := float32(math.Sin(theta) * (2.0 + 1.0*hBoost))
	bodyDY := float32(-math.Abs(math.Sin(theta))*(1.1+0.6*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsKeyBody, mx, my, sc, 58, 70, 0, bodyDY, bodyRot, 1, 1, 1)
	drawHeadingPNG(p, assets.settingsKeyProp, mx, my, sc)

	// Rhythmic glowing highlight on pressed mini keycaps.
	if animate {
		active := int(math.Mod(theta/(math.Pi*2)*5, 5))
		keyX := [5]float32{31, 42, 53, 64, 75}
		p.Fill(ui.Rect{X: mx + keyX[active]*sc, Y: my + 68*sc, W: 9 * sc, H: 6 * sc}, ui.Hex("#FFE0B8").Alpha(0.85), 1.6*sc)
	}
	pawLDY := float32(max(0, math.Sin(theta))*(1.4+0.8*hBoost)) * sc
	pawRDY := float32(max(0, math.Sin(theta+math.Pi))*(1.4+0.8*hBoost)) * sc
	drawHeadingPNGTransformed(p, assets.settingsKeyPawL, mx, my, sc, 36, 65, 0, pawLDY, 0, 1, 1, 1)
	drawHeadingPNGTransformed(p, assets.settingsKeyPawR, mx, my, sc, 80, 65, 0, pawRDY, 0, 1, 1, 1)

	// Tiny click sparkles.
	spS := float32(1 + (0.24+0.08*hBoost)*math.Sin(2*theta+0.5))
	p.Transform(ui.Rotation(float32(math.Sin(theta)*16)), mx+14*sc, r.Y+24*sc, func() {
		drawSparkle4(p, mx+14*sc, r.Y+24*sc, 3.8*sc*spS, ui.Hex("#FFB648"))
	})
	p.Transform(ui.Rotation(float32(-math.Sin(theta)*16)), mx+108*sc, r.Y+24*sc, func() {
		drawSparkle4(p, mx+108*sc, r.Y+24*sc, 3.6*sc*spS, ui.Hex("#6C63B5"))
	})
}

// drawMiniHeart draws a smooth symmetrical vector heart centered at (cx, cy).
func drawMiniHeart(p *ui.Painter, cx, cy, sz float32, col ui.Color) {
	w := sz * 0.52
	h := sz * 0.46
	var heart ui.Path
	heart.MoveTo(cx, cy+h).
		CubeTo(cx-w*1.15, cy+h*0.18, cx-w*1.15, cy-h*0.88, cx-w*0.42, cy-h*0.88).
		CubeTo(cx-w*0.12, cy-h*0.88, cx, cy-h*0.58, cx, cy-h*0.38).
		CubeTo(cx, cy-h*0.58, cx+w*0.12, cy-h*0.88, cx+w*0.42, cy-h*0.88).
		CubeTo(cx+w*1.15, cy-h*0.88, cx+w*1.15, cy+h*0.18, cx, cy+h).
		Close()
	p.FillPath(&heart, col)
}

// Tab 5 · Credits: Warm sunlit honey-rose banner with cheering 66pt mascot,
// floating hearts, twinkling golden sparkles & celebratory confetti pills.
func drawSettingsCreditsBg(p *ui.Painter, r ui.Rect, assets headingAssets, animate bool, hBoost float64) {
	sc := r.H / headingHeight
	p.FillGradient(r, ui.LinearGradient{
		Angle: 90,
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FFF6EB"), At: 0},
			{Color: ui.Hex("#FDEEE9"), At: 0.5},
			{Color: ui.Hex("#FAF1E6"), At: 1},
		},
	}, headingRadius)
	if r.W < 620 {
		return
	}
	mx := settingsHeroX(r, sc)
	my := r.Y
	_, theta := headingClock(p, animate, 4200*time.Millisecond)

	// Warm celebratory halo behind mascot.
	glowR := 41 * sc
	p.Fill(ui.Rect{X: mx + 58*sc - glowR, Y: r.Y + 46*sc - glowR, W: glowR * 2, H: glowR * 2}, ui.Hex("#FFE2CE").Alpha(0.76), glowR)

	// Gentle floating confetti pills on both flanks.
	confetti := []struct {
		dx, by, w, h, rot float32
		phase             float64
		col               ui.Color
	}{
		{-132, 30, 12, 5, -24, 0.2, ui.Hex("#E85A3A")},
		{-94, 62, 10, 4.5, 18, 1.5, ui.Hex("#FFB64A")},
		{-54, 24, 9, 4.5, -14, 2.8, ui.Hex("#289D97")},
		{154, 28, 12, 5, 22, 0.9, ui.Hex("#7B5EA7")},
		{192, 60, 10, 4.5, -20, 2.2, ui.Hex("#289D97")},
		{226, 32, 11, 4.5, 16, 3.6, ui.Hex("#FFB64A")},
	}
	for _, cf := range confetti {
		cx := mx + cf.dx*sc
		if cx < r.X+156*sc || cx > r.X+r.W-120*sc {
			continue
		}
		cy := r.Y + cf.by*sc + float32(math.Sin(theta+cf.phase)*(2.4+1.2*hBoost))*sc
		rot := cf.rot + float32(math.Sin(theta+cf.phase)*8)
		rect := ui.Rect{X: cx - cf.w*sc/2, Y: cy - cf.h*sc/2, W: cf.w * sc, H: cf.h * sc}
		p.Transform(ui.Rotation(rot), cx, cy, func() {
			p.Fill(rect, cf.col.Alpha(0.78), cf.h*sc/2)
		})
	}

	// Floating vector hearts.
	hearts := []struct {
		dx, by, sz float32
		phase      float64
		col        ui.Color
	}{
		{-108, 36, 13, 0.4, ui.Hex("#E85A3A")},
		{-42, 58, 10, 2.0, ui.Hex("#F28B72")},
		{138, 56, 11, 1.2, ui.Hex("#F28B72")},
		{178, 30, 14, 2.9, ui.Hex("#E85A3A")},
	}
	for _, h := range hearts {
		hx := mx + h.dx*sc
		if hx < r.X+156*sc || hx > r.X+r.W-120*sc {
			continue
		}
		hy := r.Y + h.by*sc - float32(math.Sin(theta+h.phase)*(3.0+1.6*hBoost))*sc
		pulse := float32(1 + (0.08+0.05*hBoost)*math.Sin(2*theta+h.phase))
		drawMiniHeart(p, hx, hy, h.sz*sc*pulse, h.col.Alpha(0.88))
	}

	// Centered canonical 66pt winking mascot + sealed thank-you envelope + perched round paws.
	bodyRot := float32(math.Sin(theta) * (2.4 + 1.3*hBoost))
	bodyDY := float32(-math.Abs(math.Sin(theta))*(1.4+0.7*hBoost)) * sc
	pawLDY := float32(math.Sin(theta*2)*(0.8+0.5*hBoost)) * sc
	pawRDY := float32(math.Sin(theta*2+math.Pi)*(0.8+0.5*hBoost)) * sc
	sealPulse := float32(1)
	if animate {
		sealPulse = float32(1 + (0.09+0.06*hBoost)*math.Sin(2*theta))
	}
	drawHeadingPNGTransformed(p, assets.settingsArtBody, mx, my, sc, 58, 70, 0, bodyDY, bodyRot, 1, 1, 1)
	drawHeadingPNG(p, assets.settingsCreditsProp, mx, my, sc)
	drawMiniHeart(p, mx+58*sc, my+75.8*sc, 6.2*sc*sealPulse, ui.Hex("#FFFBF5"))
	drawHeadingPNGTransformed(p, assets.settingsArtPawL, mx, my, sc, 35, 64, 0, pawLDY, 0, 1, 1, 1)
	drawHeadingPNGTransformed(p, assets.settingsArtPawR, mx, my, sc, 81, 64, 0, pawRDY, 0, 1, 1, 1)

	// Twinkling golden sparkles.
	spS := float32(1 + (0.24+0.09*hBoost)*math.Sin(2*theta+0.3))
	p.Transform(ui.Rotation(float32(math.Sin(theta)*16)), mx+14*sc, r.Y+24*sc, func() {
		drawSparkle4(p, mx+14*sc, r.Y+24*sc, 4.4*sc*spS, ui.Hex("#FFB648"))
	})
	p.Transform(ui.Rotation(float32(-math.Sin(theta)*16)), mx+106*sc, r.Y+22*sc, func() {
		drawSparkle4(p, mx+106*sc, r.Y+22*sc, 4.0*sc*spS, ui.Hex("#E85A3A"))
	})
	p.Transform(ui.Rotation(float32(math.Sin(theta+1.5)*14)), mx-74*sc, r.Y+28*sc, func() {
		drawSparkle4(p, mx-74*sc, r.Y+28*sc, 3.2*sc*spS, ui.Hex("#FFB648"))
	})
}

// mapHeading renders Figma P4 (92:3830 / 93:5496) with living travel postcard
// motion: drifting clouds, bobbing pin sticker, curious map-reading mascot,
// gliding paper plane, pulsing route waypoints + traveling beacon, and
// twinkling sparkles.
func (a *App) mapHeading(c *ui.Context, st mapStats) {
	assets := loadHeadingAssets()
	animate := !c.Preferences().ReduceMotion
	region := locales.MapNational()
	if a.mapPref != "" && a.mapPref != mapUnknown {
		region = prefLabel(a.mapPref)
	} else if a.mapPref == mapUnknown {
		region = locales.MapUnknown()
	}

	root := ui.Row(c.Key("heading-map")).FillWidth().Height(headingHeight).Radius(headingRadius).Clip().
		Shadow(0, 3, 9, -1, ui.RGBA(83, 53, 35, 0.07)).
		Padding(0, 16, 0, 28).Gap(12).AlignItems(ui.Center)
	hBoost := headingHoverBoost(root, animate)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		s := r.H / figmaBannerH
		p.Clip(r, headingRadius, func() {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#E5F6F5"), At: 0},
					{Color: ui.Hex("#E1F5F3"), At: 0.333},
					{Color: ui.Hex("#BEEAE5"), At: 0.667},
					{Color: ui.Hex("#ECF7EE"), At: 1},
				},
			}, headingRadius)

			// Six subtle diagonal accordion map-fold bands (Figma 92:3832..3837).
			foldW := 203 * s
			foldH := 200 * s
			for i := 0; i < 7; i++ {
				fx := r.X + (-32+float32(i)*204)*s
				fy := r.Y - 35*s
				p.Transform(ui.Rotation(12), fx+foldW/2, fy+foldH/2, func() {
					p.FillGradient(ui.Rect{X: fx, Y: fy, W: foldW, H: foldH}, ui.LinearGradient{
						Angle: 90,
						Stops: []ui.GradientStop{
							{Color: ui.Hex("#00696F").Alpha(0.065), At: 0},
							{Color: ui.RGBA(255, 255, 255, 0.065), At: 0.5},
							{Color: ui.Hex("#00696F").Alpha(0.065), At: 1},
						},
					}, 0)
				})
			}

			// Cartographic grid starting clear of left subtitle.
			gridCol := ui.Hex("#02776F").Alpha(0.09)
			gx0 := r.X + max(258, r.W*0.26)
			gx1 := r.X + r.W*0.76
			gStep := 24 * s
			for x := gx0; x < gx1; x += gStep {
				p.Line(x, r.Y, x, r.Y+r.H, 0.7, gridCol)
			}
			for y := r.Y + 12*s; y < r.Y+r.H; y += gStep {
				p.Line(gx0, y, gx1, y, 0.7, gridCol)
			}

			// Modular animated travel scene: center hero (184x92, locked QuillsW = 66pt)
			// never shrinks on narrow windows; only flanking Pin & Torii tuck inward.
			if r.W >= 680 {
				ms := r.H / headingHeight
				leftLimit := r.X + 235
				rightLimit := r.X + r.W - 235
				midX := leftLimit + (rightLimit-leftLimit)/2
				heroX := midX - 92*ms
				heroY := r.Y
				flankDX := min(148*ms, max(108*ms, (rightLimit-leftLimit-90*ms)/2))
				pinCX := midX - flankDX
				pinCY := r.Y + 46*ms
				toriiX := midX + flankDX - 42*ms
				toriiY := r.Y
				u, theta := headingClock(p, animate, 5400*time.Millisecond)

				// Connecting dashed teal route curves (Pin -> Hero, Hero -> Torii).
				drawDashedQuad := func(x0, y0, cx, cy, x1, y1 float32) {
					const steps = 18
					col := ui.Hex("#199B9D").Alpha(0.38)
					for i := 0; i < steps; i += 2 {
						t0 := float32(i) / steps
						t1 := float32(min(steps, i+1)) / steps
						pt := func(t float32) (float32, float32) {
							mt := 1 - t
							return mt*mt*x0 + 2*mt*t*cx + t*t*x1, mt*mt*y0 + 2*mt*t*cy + t*t*y1
						}
						ax, ay := pt(t0)
						bx, by := pt(t1)
						drawSeg(p, ax, ay, bx, by, max(1.0, 1.3*ms), col)
					}
				}
				drawDashedQuad(pinCX+14*ms, pinCY+4*ms, (pinCX+heroX+50*ms)/2, pinCY+16*ms, heroX+50*ms, r.Y+54*ms)
				rx0, ry0 := heroX+134*ms, r.Y+52*ms
				rxC, ryC := (rx0+toriiX+20*ms)/2, r.Y+30*ms
				rx1, ry1 := toriiX+16*ms, r.Y+48*ms
				drawDashedQuad(rx0, ry0, rxC, ryC, rx1, ry1)

				drawHeadingPNG(p, assets.mapBack, heroX, heroY, ms)

				// Drifting cloud bars.
				cloudDX := float32(math.Sin(theta)*(4.5+2.2*hBoost)) * ms
				drawHeadingPNGTransformed(p, assets.mapClouds, heroX, heroY, ms, 92, 40, cloudDX, 0, 0, 1, 1, 1)

				// Buoyant white map-pin sticker (flanking left).
				pinDY := float32(-(0.5-0.5*math.Cos(2*theta))*(3.2+1.8*hBoost)) * ms
				pinRot := float32(math.Sin(theta) * (3.6 + 1.8*hBoost))
				drawHeadingPNGTransformed(p, assets.mapPin, pinCX-28*ms, pinCY-28*ms, ms, 28, 28, 0, pinDY, pinRot, 1, 1, 1)

				// Peeking map-reader mascot behind unfolded atlas (pure round paws, no severed arms).
				readerRot := float32(math.Sin(theta) * (2.8 + 1.4*hBoost))
				readerDY := float32(-math.Abs(math.Sin(theta))*(1.2+0.7*hBoost)) * ms
				drawHeadingPNGTransformed(p, assets.mapReader, heroX, heroY, ms, 92, 62, 0, readerDY, readerRot, 1, 1, 1)

				// Crisp unfolded Japan atlas (real GSI silhouette) + left round paw.
				drawHeadingPNG(p, assets.mapAtlas, heroX, heroY, ms)

				// Live rotating compass needle centered on the atlas dial (63.43, 68.29).
				ncx, ncy := heroX+63.43*ms, heroY+68.29*ms
				needleDeg := float32(-12 + math.Sin(theta)*24)
				p.Transform(ui.Rotation(needleDeg), ncx, ncy, func() {
					var top, bot ui.Path
					top.MoveTo(ncx, ncy-4.2*ms).LineTo(ncx+1.8*ms, ncy).LineTo(ncx-1.8*ms, ncy).Close()
					bot.MoveTo(ncx, ncy+4.2*ms).LineTo(ncx+1.8*ms, ncy).LineTo(ncx-1.8*ms, ncy).Close()
					p.FillPath(&bot, ui.Hex("#43AAA2"))
					p.FillPath(&top, ui.Hex("#E85A3A"))
				})

				// Right round paw tracing gently along the atlas fold.
				pawDX := float32((-1.2+1.8*math.Sin(theta))*(1+0.4*hBoost)) * ms
				drawHeadingPNGTransformed(p, assets.mapPawR, heroX, heroY, ms, 109, 58, pawDX, 0, 0, 1, 1, 1)

				// Gliding coral paper plane.
				planeDX := float32(math.Sin(theta)*(4.2+2.2*hBoost)) * ms
				planeDY := float32(-math.Sin(2*theta)*(2.4+1.3*hBoost)) * ms
				planeRot := float32(math.Cos(2*theta) * (5.0 + 2.6*hBoost))
				drawHeadingPNGTransformed(p, assets.mapPlane, heroX, heroY, ms, 146, 24, planeDX, planeDY, planeRot, 1, 1, 1)

				// Right flanking vermilion Torii gate.
				drawHeadingPNG(p, assets.mapTorii, toriiX, toriiY, ms)

				// Waypoint dots + smooth traveling coral beacon along right route curve.
				pts := [3]struct {
					t   float32
					col ui.Color
				}{
					{0.22, ui.Hex("#199B9D")},
					{0.52, ui.Hex("#F26748")},
					{0.80, ui.Hex("#FFB64A")},
				}
				curvePt := func(t float32) (float32, float32) {
					mt := 1 - t
					return mt*mt*rx0 + 2*mt*t*rxC + t*t*rx1, mt*mt*ry0 + 2*mt*t*ryC + t*t*ry1
				}
				for i, wp := range pts {
					px, py := curvePt(wp.t)
					dr := 2.7 * ms
					p.Fill(ui.Rect{X: px - dr, Y: py - dr, W: dr * 2, H: dr * 2}, wp.col, dr)
					if animate {
						pulse := float32(0.5 + 0.5*math.Sin(2*theta+float64(i)*1.4))
						hr := (4.0 + 3.0*pulse) * ms
						p.Stroke(ui.Rect{X: px - hr, Y: py - hr, W: hr * 2, H: hr * 2},
							wp.col.Alpha(0.38*(1-pulse*0.65)), hr, max(0.8, 1.0*ms))
					}
				}
				if animate {
					bt := float32(u)
					bx, by := curvePt(bt)
					fade := float32(math.Sin(u * math.Pi))
					br := 2.6 * ms
					p.Fill(ui.Rect{X: bx - br*1.9, Y: by - br*1.9, W: br * 3.8, H: br * 3.8},
						ui.Hex("#F26748").Alpha(0.28*fade), br*1.9)
					p.Fill(ui.Rect{X: bx - br, Y: by - br, W: br * 2, H: br * 2},
						ui.Hex("#F26748").Alpha(0.90*fade), br)
				}

				// Two staggered golden sparkles in open space.
				s1 := float32(1 + (0.24+0.10*hBoost)*math.Sin(2*theta+1.2))
				s2 := float32(1 + (0.24+0.10*hBoost)*math.Sin(2*theta+3.2))
				sx1, sy1 := pinCX+32*ms, r.Y+20*ms
				sx2, sy2 := toriiX+68*ms, r.Y+24*ms
				p.Transform(ui.Rotation(float32(math.Sin(theta)*16)), sx1, sy1, func() {
					drawSparkle4(p, sx1, sy1, 3.8*ms*s1, ui.Hex("#FFB648"))
				})
				p.Transform(ui.Rotation(float32(-math.Sin(theta)*16)), sx2, sy2, func() {
					drawSparkle4(p, sx2, sy2, 4.2*ms*s2, ui.Hex("#FFB648"))
				})
			}

			// Left diagonal airmail stripe (Figma 92:3869), clipped cleanly inside rounded corners.
			stripeW := 15 * s
			p.Clip(ui.Rect{X: r.X, Y: r.Y, W: stripeW, H: r.H}, 0, func() {
				coral := ui.Hex("#F26748").Alpha(0.85)
				teal := ui.Hex("#199B9D").Alpha(0.85)
				idx := 0
				for y := -16 * s; y < r.H+24*s; y += 16 * s {
					col := coral
					if idx%2 == 1 {
						col = teal
					}
					rx := r.X - 9*s
					ry := r.Y + y
					rw := 26 * s
					rh := 9 * s
					p.Transform(ui.Rotation(-34), rx+rw/2, ry+rh/2, func() {
						p.Fill(ui.Rect{X: rx, Y: ry, W: rw, H: rh}, col, 0)
					})
					idx++
				}
			})
		})
	}).Children(func() {
		// Left title + hairline-separated stats (Figma 93:5685).
		ui.Column(c).Gap(4).Shrink(1).MinWidth(0).Children(func() {
			ui.Text(c, locales.MapHeadingTitle()).FontSize(22).
				FontWeight(theme.WeightBold).TextColor(ui.Hex("#153E3D")).SingleLine()
			ui.Row(c).Gap(9).AlignItems(ui.Center).Tooltip(locales.MapStatsTooltip() + "  " + locales.MapSource()).Children(func() {
				ui.Text(c, region).FontSize(theme.FontCaption).FontWeight(theme.WeightMedium).
					TextColor(ui.Hex("#35635D")).SingleLine()
				headingHairline(c, ui.Hex("#35635D").Alpha(0.32))
				ui.Text(c, locales.ShowsFullCount(st.total)).FontSize(theme.FontCaption).
					FontWeight(theme.WeightBold).TextColor(ui.Hex("#35635D")).SingleLine()
				headingHairline(c, ui.Hex("#35635D").Alpha(0.32))
				ui.Text(c, locales.MapHeadingPrefs(len(st.prefs()))).FontSize(theme.FontCaption).
					FontWeight(theme.WeightMedium).TextColor(ui.Hex("#35635D")).SingleLine()
			})
		})

		ui.Spacer(c)

		// Right deep-teal date scope switcher (Figma 93:5693).
		headingPillSegmented(
			c, &a.mapScope, scopeLabels(),
			ui.Hex("#0A7772"), ui.Hex("#FFFFFF"), ui.Hex("#385858"),
			ui.RGBA(255, 255, 255, 0.69), ui.Hex("#074841").Alpha(0.18),
			locales.MapDateRange(), nil,
		)
	})
}

// artistsHeading renders Figma P5 (92:4018 / 93:6110) with continuous turntable
// vinyl spin, specular sheen, rhythmic winking mascot, waving paw, swaying mic,
// floating coral notes, and twinkling golden sparkles.
func (a *App) artistsHeading(c *ui.Context, sums []catalog.ArtistSummary) {
	assets := loadHeadingAssets()
	animate := !c.Preferences().ReduceMotion
	pinned := 0
	for _, s := range sums {
		if a.pins[s.Artist.ID] {
			pinned++
		}
	}

	root := ui.Row(c.Key("heading-artists")).FillWidth().Height(headingHeight).Radius(headingRadius).Clip().
		Shadow(0, 3, 9, -1, ui.RGBA(83, 53, 35, 0.07)).
		Padding(0, 16, 0, 28).Gap(12).AlignItems(ui.Center)
	hBoost := headingHoverBoost(root, animate)

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		s := r.H / figmaBannerH
		p.Clip(r, headingRadius, func() {
			p.FillGradient(r, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#FCEDE3"), At: 0},
					{Color: ui.Hex("#FFDDD4"), At: 0.333},
					{Color: ui.Hex("#FFC5AD"), At: 0.667},
					{Color: ui.Hex("#FFECE3"), At: 1},
				},
			}, headingRadius)

			// Left 3-color silk-screen ribbon (Figma 92:4116), clipped to rounded corners.
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 4 * s, H: r.H}, ui.Hex("#E95839"), 0)
			p.Fill(ui.Rect{X: r.X + 5*s, Y: r.Y, W: 4 * s, H: r.H}, ui.Hex("#FFAF4E"), 0)
			p.Fill(ui.Rect{X: r.X + 10*s, Y: r.Y, W: 4 * s, H: r.H}, ui.Hex("#12A59C"), 0)

			// Flowing 5-line wavy musical staff behind the vinyl (Figma 92:4019).
			_, theta := headingClock(p, animate, 3200*time.Millisecond)
			staffPhase := 0.0
			if animate {
				staffPhase = 0.16 * math.Sin(theta) * (1 + 0.5*hBoost)
			}
			staffCol := ui.Hex("#97394C").Alpha(0.16)
			sx0 := r.X + r.W*0.17
			sx1 := r.X + r.W*0.78
			const staffSteps = 64
			for i := 0; i < 5; i++ {
				var wp ui.Path
				baseY := float64(58 + float32(i)*8.5)
				linePhase := -0.35 + float64(i)*0.08 + staffPhase
				for step := 0; step <= staffSteps; step++ {
					t := float64(step) / staffSteps
					px := sx0 + (sx1-sx0)*float32(t)
					wy := baseY - 22.0*t + 9.5*math.Sin(2*math.Pi*1.45*t+linePhase)
					py := r.Y + float32(wy)*s
					if step == 0 {
						wp.MoveTo(px, py)
					} else {
						wp.LineTo(px, py)
					}
				}
				p.StrokePath(&wp, max(0.9, 1.0*s), staffCol)
			}

			if r.W >= 700 {
				uSpin, _ := headingClock(p, animate, 10*time.Second)
				sc := r.H / headingHeight

				// Center balanced turntable vinyl + QuillsW = 66pt winking mascot in middle gap.
				cx := r.X + r.W*0.50
				minCX := r.X + 200 + 116*sc
				maxCX := r.X + r.W - 210 - 112*sc
				if minCX <= maxCX {
					cx = min(max(cx, minCX), maxCX)
				}
				fx := func(offset float32) float32 { return cx + offset*sc }

				// Floating notes flanking cleanly outside disc & mascot.
				rightSafe := r.X + r.W - 208
				notes := [][5]float32{
					{-138, 44, -11, 1.15, 0.0},
					{118, 52, 13, 1.25, 1.8},
					{152, 26, -12, 0.90, 3.6},
				}
				for _, n := range notes {
					nx, ny := fx(n[0]), r.Y+n[1]*sc
					if nx > rightSafe {
						continue
					}
					ph := float64(n[4])
					dy := float32(-math.Sin(theta+ph)*(3.8+2.2*hBoost)) * sc
					rot := n[2] + float32(math.Sin(theta+ph*1.2)*(8.0+4.0*hBoost))
					p.Transform(ui.Rotation(rot), nx, ny+dy, func() {
						drawMusicNote(p, nx, ny+dy, n[3]*sc, ui.Hex("#F15B3A"))
					})
				}

				// Five golden sparkles with staggered twinkle.
				sparks := [][4]float32{
					{-164, 68, 4.2, 0.3},
					{-118, 22, 3.6, 1.5},
					{142, 66, 4.0, 2.8},
					{-152, 28, 2.6, 4.1},
					{106, 22, 3.6, 5.0},
				}
				for _, sp := range sparks {
					spx, spy := fx(sp[0]), r.Y+sp[1]*sc
					if spx > rightSafe {
						continue
					}
					ph := float64(sp[3])
					scSp := float32(1 + (0.24+0.10*hBoost)*math.Sin(2*theta+ph))
					rotSp := float32(math.Sin(theta+ph) * 18)
					p.Transform(ui.Rotation(rotSp), spx, spy, func() {
						drawSparkle4(p, spx, spy, sp[2]*sc*scSp, ui.Hex("#FFB648"))
					})
				}

				// Balanced 122pt spinning vinyl disc (vScale = 0.61 * sc) + stationary shadow & sheen.
				vScale := 0.61 * sc
				discR := 61 * sc
				vcx := cx - 32*sc
				vcy := r.Y + 48*sc
				vx := vcx - 112*vScale
				vy := vcy - 112*vScale
				discRect := ui.Rect{X: vcx - discR, Y: vcy - discR, W: discR * 2, H: discR * 2}
				p.Shadow(discRect, discR, 3*sc, 4*sc, 8*sc, 0, ui.RGBA(68, 28, 32, 0.22))
				spinDeg := float32(uSpin * 360.0)
				drawHeadingPNGTransformed(p, assets.artistsVinylFull, vx, vy, vScale, 112, 112, 0, 0, spinDeg, 1, 1, 1)
				p.Clip(discRect, discR, func() {
					p.Transform(ui.Rotation(32), vcx, vcy, func() {
						p.Fill(ui.Rect{X: vcx - 8*sc, Y: vcy - 68*sc, W: 18 * sc, H: 136 * sc}, ui.RGBA(255, 248, 236, 0.08), 0)
						p.Fill(ui.Rect{X: vcx + 14*sc, Y: vcy - 68*sc, W: 5 * sc, H: 136 * sc}, ui.RGBA(255, 248, 236, 0.05), 0)
					})
				})

				// Plump low-seated mascot (132x108 bleed) + snugly tucked waving paw + slim mic with round paw.
				mx, my := cx-10*sc, r.Y
				bodyRot := float32(math.Sin(theta) * (1.8 + 1.0*hBoost))
				bodyDY := float32(-math.Abs(math.Sin(theta))*(1.0+0.6*hBoost)) * sc
				pawRot := float32(math.Sin(2*theta-0.3) * (8.0 + 4.5*hBoost))
				pawDY := float32(-math.Abs(math.Sin(theta))*(0.8+0.5*hBoost)) * sc
				micRot := float32(math.Sin(theta-0.5) * (2.0 + 1.2*hBoost))
				micDY := float32(-math.Sin(theta-0.5)*(0.8+0.5*hBoost)) * sc

				drawHeadingPNGTransformed(p, assets.artistsBody, mx, my, sc, 62, 96, 0, bodyDY, bodyRot, 1, 1, 1)
				drawHeadingPNGTransformed(p, assets.artistsPawL, mx, my, sc, 35, 83.5, 0, pawDY, pawRot, 1, 1, 1)
				drawHeadingPNGTransformed(p, assets.artistsMic, mx, my, sc, 91, 96, 0, micDY, micRot, 1, 1, 1)
			}
		})
	}).Children(func() {
		// Left title + real Figma 3 mini vinyls (gentle hover rock) + counts.
		ui.Column(c).Gap(4).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, locales.NavArtists()).FontSize(22).
					FontWeight(theme.WeightBold).TextColor(ui.Hex("#2E2828")).SingleLine()
				s := headingHeight / figmaBannerH
				ui.Box(c).Size(61.6*s, 30.8*s).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
					_, theta := headingClock(p, animate && hBoost > 0.02, 2600*time.Millisecond)
					rot := float32(math.Sin(theta) * 4.5 * hBoost)
					p.Transform(ui.Rotation(rot), r.X+r.W/2, r.Y+r.H/2, func() {
						p.ImageRegion(assets.artistsMiniVinyls, ui.Rect{}, r, ui.ImageOptions{})
					})
				})
			})
			ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Text(c, locales.ArtistsHeadingCount(len(sums))).FontSize(theme.FontCaption).
					FontWeight(theme.WeightMedium).TextColor(ui.Hex("#66504B")).SingleLine()
				headingHairline(c, ui.Hex("#66504B").Alpha(0.28))
				ui.Row(c).Gap(3).AlignItems(ui.Center).Shrink(0).Children(func() {
					icons.Draw(c, icons.PinActive, 13, theme.LiveCoral).Shrink(0)
					ui.Text(c, locales.ArtistsHeadingPinned(pinned)).FontSize(theme.FontCaption).
						FontWeight(theme.WeightMedium).TextColor(ui.Hex("#66504B")).SingleLine()
				})
			})
		})

		ui.Spacer(c)

		// Right frosted hide-ended toggle switch pill (Figma 93:6237).
		tip := locales.ArtistHideEnded()
		if a.hideEnded {
			tip = locales.ArtistShowEnded()
		}
		pillBG := ui.RGBA(255, 255, 255, 0.76)
		if !a.usesGlassVisual() {
			pillBG = theme.CloudWhite
		}
		sw := ui.ToggleBase(c.Key("artists-hide-ended"), &a.hideEnded).Row().Height(36).
			Padding(0, 10, 0, 13).Gap(9).Radius(theme.RadiusFull).AlignItems(ui.Center).
			Background(pillBG).
			Shadow(0, 2, 5, 0, ui.RGBA(72, 48, 34, 0.06)).
			Label(locales.ArtistHideEnded()).Tooltip(tip).Shrink(0)
		if sw.Hovered() {
			sw.Background(ui.RGBA(255, 255, 255, 0.92))
		}
		prog := sw.AnimateTo("hide-sw", b2f(a.hideEnded), ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.14}})
		press := sw.AnimateTo("hide-press", b2f(sw.Pressed()), ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut})
		hov := sw.AnimateTo("hide-hov", b2f(sw.Hovered()), ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})
		if sw.Children(func() {
			eye := icons.View
			if a.hideEnded {
				eye = icons.ViewDisabled
			}
			icons.Draw(c, eye, theme.IconMD, ui.Hex("#5C473E")).Shrink(0)
			ui.Text(c, locales.ArtistHideEnded()).FontSize(theme.FontCaption).
				FontWeight(theme.WeightMedium).TextColor(ui.Hex("#2E2828")).SingleLine()
			ui.Box(c).Size(38, 20).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				paintLiquidSwitch(p, r, prog, press, hov, ui.Hex("#D4C8C8"), ui.Hex("#D34D2D"), theme.ControlBorder, false)
			})
		}).Clicked() {
			a.tourPickOpen = false
		}
	})
}
