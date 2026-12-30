package views

import (
	"time"

	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
	"livedoki/locales"
)

type ticketStep struct {
	kind  domain.EntryKind
	label string
	at    *domain.Moment
}

// The same milestones appear in the live detail card and in the ticket
// inspector. A sale has no implicit closing or result date.
func ticketSteps(r domain.PublicTicketRound) []ticketStep {
	start := ticketStep{domain.EntryLotteryOpen, locales.EntryKindLotteryOpen(), r.OpensAt}
	if !r.Lottery {
		start.kind = domain.EntrySaleOpen
		start.label = start.kind.Label(lang())
	}
	steps := []ticketStep{start}
	if r.Lottery || r.ClosesAt != nil {
		label := locales.EntryKindLotteryClose()
		if !r.Lottery {
			label = locales.InspectorDeadline()
		}
		steps = append(steps, ticketStep{domain.EntryLotteryClose, label, r.ClosesAt})
	}
	if r.Lottery || r.ResultAt != nil {
		steps = append(steps, ticketStep{domain.EntryResult, locales.LegendResult(), r.ResultAt})
	}
	return steps
}

func ticketTimeline(c *ui.Context, r domain.PublicTicketRound, active domain.EntryKind, now time.Time) {
	steps := ticketSteps(r)
	ui.Column(c).FillWidth().Children(func() {
		for i, step := range steps {
			focus := step.kind == active
			col := theme.TextSecondary
			if focus || step.kind == domain.EntryLotteryClose {
				col = theme.CoralText
			}
			ui.Row(c).FillWidth().AlignItems(ui.Stretch).Gap(6).Children(func() {
				ui.Box(c).Width(12).Shrink(0).Draw(func(p *ui.Painter, b ui.Rect) {
					x, y := b.X+6, b.Y+12
					if i > 0 {
						p.Line(x, b.Y, x, y-3, 1, theme.MistGray)
					}
					if i < len(steps)-1 {
						p.Line(x, y+3, x, b.Y+b.H, 1, theme.MistGray)
					}
					if focus {
						p.Fill(ui.Rect{X: x - 6, Y: y - 6, W: 12, H: 12}, col.Alpha(.15), 6)
					}
					p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, col, 3)
				})
				ui.Row(c).Grow(1).Shrink(1).Wrap().Padding(4, 0).Gap(6).AlignItems(ui.Center).Children(func() {
					label := caption(c, step.label).SingleLine()
					if focus {
						label.FontWeight(theme.WeightMedium).TextColor(col)
					}
					t := ui.Text(c, momentLabel(step.at)).Font(theme.FontMono).FontSize(theme.FontCaption)
					if step.at == nil {
						t.TextColor(theme.TextSecondary)
					} else if focus || step.kind == domain.EntryLotteryClose {
						t.FontWeight(theme.WeightSemi).TextColor(col)
					}
					if step.at != nil && step.kind != domain.EntryResult && (active != "" || step.kind == domain.EntryLotteryClose) {
						if cd := countdown(step.at, now); cd != "" {
							if focus || step.kind == domain.EntryLotteryClose {
								pillTagSM(c, cd, theme.LiveCoral)
							} else {
								caption(c, cd).Font(theme.FontMono).SingleLine()
							}
						}
					}
				})
			})
		}
	})
}
