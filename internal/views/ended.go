package views

import (
	"github.com/egoist/mygo/ui"

	"livedoki/internal/domain"
	"livedoki/internal/theme"
)

// endedEvent reports whether a show's day is over.
func (a *App) endedEvent(ev domain.PublicEvent) bool { return ev.StartDate.Before(a.today()) }

// endedRound reports whether a ticket round has closed. A round with a
// result out but no stated close is over too; one with neither time stays
// open rather than guessing.
func (a *App) endedRound(r domain.PublicTicketRound) bool {
	now := a.opt.Now().In(theme.DisplayZone)
	switch {
	case r.ClosesAt != nil:
		return !now.Before(r.ClosesAt.Time(theme.DisplayZone))
	case r.ResultAt != nil:
		return !now.Before(r.ResultAt.Time(theme.DisplayZone))
	}
	return false
}

// endedVeil is the light layer over a finished card: it covers the card's
// own colors without changing its shape, and PassThrough keeps it
// clickable.
func endedVeil(c *ui.Context, radius float32) {
	ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Radius(radius).
		Background(theme.EndedVeil).PassThrough()
}
