package views

import (
	"testing"

	"livedoki/internal/domain"
	"livedoki/locales"
)

func TestTicketMilestones(t *testing.T) {
	open := &domain.Moment{Date: domain.Date{Year: 2026, Month: 12, Day: 12}}
	r := domain.PublicTicketRound{OpensAt: open}
	steps := ticketSteps(r)
	if len(steps) != 1 || steps[0].kind != domain.EntrySaleOpen || steps[0].at != open {
		t.Fatalf("sale should have one known milestone: %v", steps)
	}
	r.Lottery = true
	steps = ticketSteps(r)
	if len(steps) != 3 || steps[0].kind != domain.EntryLotteryOpen || steps[1].kind != domain.EntryLotteryClose || steps[2].kind != domain.EntryResult {
		t.Fatalf("missing lottery milestones: %v", steps)
	}
	if momentLabel(steps[1].at) != locales.CommonTba() || momentLabel(steps[2].at) != locales.CommonTba() {
		t.Fatal("unpublished dates should remain unknown")
	}
	r.Lottery = false
	r.ClosesAt = open
	r.ResultAt = open
	if steps = ticketSteps(r); len(steps) != 3 || steps[1].at != r.ClosesAt || steps[2].at != r.ResultAt {
		t.Fatal("known dates must not be hidden")
	}
}
