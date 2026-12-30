package views

import (
	"math"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/theme"
)

// Keep the paper, date and round paws in local ticket coordinates while the
// entire object travels. The live calendar underneath supplies the final frame.
func (s *launchScene) paintTicket(p *ui.Painter, r, dst ui.Rect, t, k float32) {
	settle := launchEase(t, 618, 920)
	launchPaper(p, r, 1-settle)
	if dst.W <= 0 {
		dst = ui.Rect{X: r.X + 20, Y: r.Y + 68, W: r.W - 40, H: headingHeight}
	}
	centerX, centerY := r.X+r.W/2, r.Y+r.H/2
	wave := launchEase(t, 0, 354) * (1 - settle)
	if wave > 0 {
		for _, direction := range []float32{-1, 1} {
			p.Transform(ui.Scaling(direction, 1).Then(ui.Translation(centerX, centerY+31*k)), 0, 0, func() {
				launchImage(p, s.waves, ui.Rect{Y: -100 * k, W: r.W / 2, H: 200 * k}, wave)
			})
		}
	}
	pop, gather := launchSpring(t, 5, 310), launchEase(t, 430, 565)
	fly, unfold := launchGlide(t, 525, 940), launchGlide(t, 645, 915)
	x := launchMix(centerX, dst.X+dst.W/2, fly)
	y := launchMix(centerY+k*(76+55*(1-pop)+13*gather), dst.Y+dst.H/2, fly)
	angle := -3.4*(1-launchEase(t, 477, 690)) + 11*(1-pop) + 1.6*launchArc(fly)
	scale := launchMix(k*(1-.17*(1-pop)), 1, unfold)
	opacity := launchOut(t, 0, 183)
	launchAt(p, x, y, angle, scale, func() {
		w, h := launchMix(476, dst.W, unfold), launchMix(160, dst.H, unfold)
		top := -h / 2
		if t < 645 {
			launchNotes(p, t)
		}
		peek := launchSpring(t, 80, 390)
		nod := launchArc(launchEase(t, 234, 458))
		mx := launchMix(-19, -dst.W/2+115, unfold)
		my := top - 60*peek + 43*(1-peek) + 6*nod + 51*unfold
		bodyAlpha := opacity * (1 - launchEase(t, 748, 806))
		if bodyAlpha > 0 {
			launchAt(p, mx, my, -8+10*nod+4*gather, .37*(1-.68*unfold), func() {
				// Crop the bottom behind the ticket, even during the first bounce.
				bw, bh := s.body.Size()
				p.ImageRegion(s.body, ui.Rect{W: float32(bw), H: float32(bh) * .82},
					ui.Rect{X: -300, Y: -300, W: 600, H: 660 * .82}, ui.ImageOptions{Tint: ui.RGB(255, 255, 255).Alpha(bodyAlpha)})
				blink := launchEase(t, 286, 329) * (1 - launchEase(t, 338, 399))
				gaze := 7 - 11*launchEase(t, 120, 255) + 3*gather
				drawUniguriEyes(p, blink, blink, gaze, bodyAlpha)
			})
		}
		s.paintPass(p, t, w, h, unfold, opacity)
		for i, paw := range []*ui.Bitmap{s.left, s.right} {
			side := float32(2*i - 1)
			grab := launchSpring(t, 129+29*float32(i), 357+35*float32(i))
			if grab <= 0 || t >= 799 {
				continue
			}
			launchAt(p, mx+side*67, top+4-16*(1-grab), side*9+27*(1-grab), grab*.91, func() {
				launchImage(p, paw, ui.Rect{X: -32, Y: -32, W: 64, H: 64}, 1-launchEase(t, 751, 799))
			})
		}
	})
}

// drawUniguriEyes uses the original Curious face coordinates for both the
// launch and appearance poses. Independent lids allow a one-sided wink.
func drawUniguriEyes(p *ui.Painter, left, right, gaze, alpha float32) {
	black := ui.Hex("#201E22").Alpha(alpha)
	for i, blink := range [2]float32{left, right} {
		side := float32(2*i - 1)
		x := 55 * side
		if blink > .83 {
			var arc ui.Path
			arc.MoveTo(x-20, -43).CubeTo(x-8, -54, x+8, -54, x+20, -43)
			p.StrokePath(&arc, 10, black)
			continue
		}
		// Stretch a circular primitive into each oval so the pupils blink
		// with the whites and stay round through the head tilt.
		p.Transform(ui.Scaling(1, 1-blink), x, -47, func() {
			p.Transform(ui.Scaling(1, 1.94), x, -47, func() {
				p.Fill(ui.Rect{X: x - 25.4, Y: -72.4, W: 50.8, H: 50.8}, theme.CloudWhite.Alpha(alpha), 25.4)
				p.Fill(ui.Rect{X: x - side*4 + gaze - 12.8, Y: -62.4, W: 25.6, H: 25.6}, black, 12.8)
			})
		})
	}
}

func (s *launchScene) paintPass(p *ui.Painter, t, w, h, unfold, opacity float32) {
	box := ui.Rect{X: -w / 2, Y: -h / 2, W: w, H: h}
	printing := opacity * (1 - launchEase(t, 718, 829))
	// Expand an unprinted ticket with the same notches as the actual header.
	// Its split follows the measured width of the localized mode controls.
	if t > 716 && t < 941 {
		a := launchEase(t, 716, 792) * (1 - launchEase(t, launchTicketHandoff, 941))
		split := w/2 - launchMix(135, s.stubWidth, unfold)
		path := ticketOutlinePath(box, split, h/figmaBannerH)
		p.FillPath(&path, ui.Hex("#FFF7E7").Alpha(a))
		p.Fill(ui.Rect{X: split + 2, Y: box.Y + 3, W: w/2 - split - 6, H: h - 6}, calendarTicketStyle.stubFill.Alpha(a), 10)
		p.StrokePath(&path, 1, calendarTicketStyle.outerStroke.Alpha(a))
	}
	if printing <= 0 {
		return
	}
	p.Shadow(box, 17, 0, 14, 29, 0, ui.Hex("#A8502C").Alpha(.19*printing))
	// Hold the lettering and date at a fixed aspect ratio during the handoff.
	scale := h / 160
	launchAt(p, 0, 0, 0, scale, func() {
		launchImage(p, s.ticket, ui.Rect{X: -238, Y: -80, W: 476, H: 164}, printing)
		launchLabel(p, 170, -52, ui.Span{Text: s.month, Font: theme.FontMono, Size: 13.4, Weight: theme.WeightSemi, Color: ui.Hex("#FFF7D8").Alpha(printing)})
		launchLabel(p, 170, -1, ui.Span{Text: s.day, Size: 53, Weight: theme.WeightBold, LetterSpacing: -1.2, Color: theme.CloudWhite.Alpha(printing)})
		if t > 240 && t < 552 {
			stop := launchEase(t, 240, 552)
			p.FillGradient(ui.Rect{X: -224, Y: -76, W: 448, H: 152}, ui.LinearGradient{Angle: 18, Stops: []ui.GradientStop{
				{At: max(0, stop-.17), Color: ui.Transparent},
				{At: stop, Color: theme.CloudWhite.Alpha(.25 * launchArc(stop))},
				{At: min(1, stop+.17), Color: ui.Transparent},
			}}, 12)
		}
	})
}

func launchNotes(p *ui.Painter, t float32) {
	fade := 1 - launchEase(t, 437, 644)
	gold, jade := ui.Hex("#FFB93F"), ui.Hex("#259C94")
	pieces := [...]struct {
		x, y, size float32
		color      ui.Color
	}{
		{-165, -15, 1.28, theme.LiveCoral}, {146, -12, 20, gold}, {198, 40, 1.12, jade},
		{-199, 56, 11, jade}, {123, -65, 6, theme.LiveCoral}, {-116, -66, 10, gold}, {-219, 14, 4, gold}, {167, 87, 6, theme.LiveCoral},
	}
	for i, d := range pieces {
		age := t - 118 - 12*float32(i)
		if age <= 0 {
			continue
		}
		e := launchOut(age, 0, 230)
		x := d.x*(.63+.37*e) - 15
		y := d.y - 185 + 85*(1-e) - 6*float32(math.Sin(float64(t-118)*.01+float64(2*i)))
		size := d.size * launchSpring(age, 0, 300)
		col := d.color.Alpha(fade)
		switch i {
		case 0:
			launchAt(p, x, y, -18+23*(1-e), size, func() {
				p.Fill(ui.Rect{X: -20, Y: 5, W: 14, H: 12}, col, 6)
				p.Fill(ui.Rect{X: 4, Y: 1, W: 14, H: 12}, col, 6)
				p.Fill(ui.Rect{X: -11, Y: -13, W: 5, H: 25}, col, 1)
				p.Fill(ui.Rect{X: 13, Y: -17, W: 5, H: 25}, col, 1)
				drawSeg(p, -9, -10, 15, -14, 7, col)
			})
		case 2:
			launchAt(p, x, y, 17+23*(1-e), size, func() { drawMusicNote(p, 0, 0, 2.24, col) })
		case 4, 6:
			p.Fill(ui.Rect{X: x - size, Y: y - size, W: 2 * size, H: 2 * size}, col, size)
		default:
			drawSparkle4(p, x, y, size, col)
		}
	}
}
