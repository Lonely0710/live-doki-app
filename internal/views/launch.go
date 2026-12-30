package views

import (
	"embed"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/buildinfo"
	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/resources/appicons"
)

//go:embed launchart/*.png
var launchArtwork embed.FS

type launchStyle uint8

const (
	launchTicket launchStyle = iota
	launchWink
	launchStyleCount
)

const (
	launchTicketHandoff = 870 // milliseconds
	launchWinkHandoff   = 650
)

// Only the selected artwork lives for the duration of the cold start.
// No ticker, retained window snapshot, or network image is needed.
type launchScene struct {
	style                            launchStyle
	primed                           bool
	start                            time.Time
	duration                         time.Duration
	target                           ui.Handle
	holdTarget                       bool
	stubWidth                        float32
	body, left, right, ticket, waves *ui.Bitmap
	open, wink                       *ui.Bitmap
	month, day                       string
}

func newLaunchScene(style launchStyle, date domain.Date) *launchScene {
	s := &launchScene{style: style}
	load := func(name string) *ui.Bitmap {
		data, err := launchArtwork.ReadFile("launchart/" + name + ".png")
		if err == nil {
			var b *ui.Bitmap
			b, err = ui.DecodeBitmap(data)
			if err == nil {
				return b
			}
		}
		log.Printf("launch artwork %s: %v", name, err)
		return nil
	}
	switch style {
	case launchTicket:
		s.duration = 960 * time.Millisecond
		s.body, s.left, s.right = load("body"), load("left"), load("right")
		s.ticket, s.waves = load("ticket"), load("waves")
		if s.body == nil || s.ticket == nil {
			return nil
		}
		s.month = fmt.Sprintf("%04d / %02d", date.Year, date.Month)
		s.day = fmt.Sprintf("%02d", date.Day)
	case launchWink:
		s.duration = 700 * time.Millisecond
		s.open, s.wink = load("open"), load("wink")
		if s.open == nil || s.wink == nil {
			return nil
		}
	default:
		return nil
	}
	return s
}

// FinishLaunch drops the one-shot overlay on hide, minimize or direct navigation.
func (a *App) FinishLaunch() {
	if a.launch == nil {
		return
	}
	a.launch = nil
	if a.invalidate != nil {
		a.invalidate()
	}
}

func (a *App) launchOverlay(c *ui.Context, surface ui.Element) {
	s := a.launch
	// Let the first calendar layout, font uploads and window presentation
	// finish before starting the clock. Otherwise a slow cold start can
	// advance past the wink before the user sees the second frame.
	remaining := s.duration
	if !s.primed {
		s.primed = true
		c.AnimationFrame()
	} else {
		if s.start.IsZero() {
			s.start = c.Now()
		}
		remaining -= c.Now().Sub(s.start)
	}
	if remaining <= 0 || c.Preferences().ReduceMotion || len(c.KeysDown()) > 0 ||
		a.section != SectionCalendar || a.entryID != "" || a.inspectorShown() || a.filterOpen || a.query != "" || a.opt.ConfigErr != nil {
		a.launch = nil
		return
	}

	// Observe the real controls. The first click, key or scroll still reaches
	// the calendar, including a click through to another section.
	surface.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown, ui.InputKeyDown, ui.InputText, ui.InputCompose, ui.InputCommand:
			a.FinishLaunch()
		}
	}).HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputScroll || ev.Kind == ui.InputZoom {
			a.FinishLaunch()
		}
		return false
	})

	// Keep the destination in layout but hide its ink until the moving
	// artwork arrives. Otherwise two wordmarks cross near the sidebar.
	handoff := launchWinkHandoff * time.Millisecond
	if s.style == launchTicket {
		handoff = launchTicketHandoff * time.Millisecond
	}
	until := handoff - (s.duration - remaining)
	s.holdTarget = until > 0
	if s.holdTarget {
		c.After(until)
	}
	dst := s.target.Bounds(c)
	if dst.W <= 0 && remaining > s.duration/2 {
		c.After(100 * time.Millisecond)
	}
	c.After(remaining)
	var custom *ui.Bitmap
	if s.style == launchWink && a.appIcon != appicons.Default {
		custom = a.iconThumb(a.appIcon)
	}
	compact := a.sideHide
	surface.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if a.launch != s {
			return
		}
		var elapsed time.Duration
		if !s.start.IsZero() {
			elapsed = p.Now().Sub(s.start)
		}
		if elapsed >= s.duration || r.W <= 0 || r.H <= 0 {
			return
		}
		ms := max(18, float32(elapsed)/float32(time.Millisecond))
		scale := min(1, r.W/1120, r.H/790)
		if s.style == launchTicket {
			s.paintTicket(p, r, dst, ms, scale)
		} else {
			s.paintWink(p, r, dst, ms, scale, compact, custom)
		}
		if p.Accelerated() {
			p.AnimationFrame()
		} else {
			p.AnimationFrameRate(60)
		}
	})
}

// The two scores share the same millisecond time base and easing functions.
func launchPhase(t, lo, hi float32) float32 { return min(1, max(0, (t-lo)/(hi-lo))) }
func launchEase(t, lo, hi float32) float32  { x := launchPhase(t, lo, hi); return x * x * (3 - 2*x) }
func launchOut(t, lo, hi float32) float32   { x := 1 - launchPhase(t, lo, hi); return 1 - x*x*x }
func launchGlide(t, lo, hi float32) float32 {
	x := launchPhase(t, lo, hi)
	y := 1 - x
	return x * x * x / (x*x*x + y*y*y)
}
func launchSpring(t, lo, hi float32) float32 {
	x := float64(launchPhase(t, lo, hi))
	return 1 - float32(math.Exp(-6.1*x)*(math.Cos(8*x)+.65*math.Sin(8*x))*(1-x*x))
}
func launchArc(x float32) float32       { return float32(math.Sin(float64(x) * math.Pi)) }
func launchMix(a, b, t float32) float32 { return a + (b-a)*t }

func launchAt(p *ui.Painter, x, y, angle, scale float32, fn func()) {
	p.Transform(ui.Scaling(scale, scale).Then(ui.Rotation(angle)).Then(ui.Translation(x, y)), 0, 0, fn)
}
func launchImage(p *ui.Painter, b *ui.Bitmap, r ui.Rect, alpha float32) {
	if b == nil || alpha <= .002 {
		return
	}
	p.ImageRegion(b, ui.Rect{}, r, ui.ImageOptions{Tint: ui.RGB(255, 255, 255).Alpha(min(1, alpha))})
}
func launchPaper(p *ui.Painter, r ui.Rect, a float32) {
	if a <= 0 {
		return
	}
	p.FillRadialGradient(r, ui.RadialGradient{
		Center: ui.Point{X: .5, Y: .46},
		Stops: []ui.GradientStop{
			{Color: ui.Hex("#FFFDF8").Alpha(a), At: 0},
			{Color: ui.Hex("#FDF8EF").Alpha(a), At: .57},
			{Color: ui.Hex("#F5EDE0").Alpha(a), At: 1},
		},
	}, 0)
}
func launchLabel(p *ui.Painter, x, y float32, span ui.Span) {
	w, h := p.MeasureText(0, span)
	p.RichText(x-w/2, y-h/2, 0, span)
}

func (s *launchScene) paintWink(p *ui.Painter, r, dst ui.Rect, t, k float32, compact bool, custom *ui.Bitmap) {
	lift, reveal := launchSpring(t, -30, 216), launchOut(t, 60, 270)
	dock := launchGlide(t, 305, 675)
	launchPaper(p, r, 1-launchEase(t, 359, 686))
	if dst.W <= 0 {
		dst = ui.Rect{X: r.X + 23, Y: r.Y + 73, W: 24, H: 24}
	}
	x := launchMix(r.X+r.W/2-155*k*reveal, dst.X+dst.W/2, dock) + 54*k*launchArc(dock)
	y := launchMix(r.Y+r.H/2+k*(-6+14*(1-lift)-7*launchArc(launchEase(t, 243, 315))), dst.Y+dst.H/2, dock) - 30*k*launchArc(dock)
	size := launchMix(91*k*(.77+.23*lift), dst.W, dock)
	alpha := launchOut(t, -25, 90) * (1 - launchEase(t, launchWinkHandoff, 693))
	angle := (-15*(1-lift) - 7*launchArc(launchEase(t, 183, 251)) + 3*launchArc(launchEase(t, 243, 315))) * (1 - dock)
	icon := s.open
	if t >= 205 {
		icon = s.wink
	}
	launchAt(p, x, y, angle, 1, func() {
		box := ui.Rect{X: -size / 2, Y: -size / 2, W: size, H: size}
		p.Shadow(box, size*.23, 0, size*.08, size*.16, 0, theme.InkCharcoal.Alpha(.15*alpha*(1-dock)))
		swap := float32(0)
		if custom != nil {
			swap = launchEase(t, 360, 531)
		}
		launchImage(p, icon, box, alpha*(1-swap))
		launchImage(p, custom, box, alpha*swap)
	})
	// Scale a fixed-size text layout so docking never shapes a fresh font
	// size for each display frame. Both halves use the sidebar's typeface.
	wordAlpha := alpha * reveal
	if compact {
		wordAlpha *= 1 - launchEase(t, 324, 501)
	}
	if wordAlpha > 0 {
		left, right, _ := strings.Cut(buildinfo.Name, "Doki")
		font := ui.Span{Text: left, Font: theme.FontBrand, Size: 68, LetterSpacing: -2.92, Color: theme.InkCharcoal.Alpha(wordAlpha)}
		pw, h := p.MeasureText(0, font)
		trail := launchEase(t, 69, 213)
		tx := x + size/2 + launchMix(18*k, 8, dock) - 26*k*(1-reveal)
		launchAt(p, tx, y, 0, launchMix(k, 21.0/68, dock), func() {
			p.RichText(0, -h/2, 0, font)
			if trail > 0 {
				font.Text = "Doki" + right
				font.Color = theme.LiveCoral.Alpha(wordAlpha * trail)
				p.RichText(pw, -h/2+12*(1-trail), 0, font)
			}
		})
	}
	q := launchEase(t, 183, 393)
	if q > 0 && q < 1 {
		v := launchArc(q)
		drawSparkle4(p, x-k*(48+12*q), y-k*(42+17*q), 14*k*v, theme.StatusWarning.Alpha(v))
		drawSparkle4(p, x-k*(9+4*q), y-k*(52+28*q), 8*k*v, ui.Hex("#259C94").Alpha(v))
		p.Fill(ui.Rect{X: x - k*(67+14*q), Y: y - 21*k, W: 8 * k, H: 8 * k}, theme.LiveCoral.Alpha(v), 4*k)
	}
}
