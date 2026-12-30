package crawler

import (
	"livedoki/internal/domain"
	"testing"
	"time"
)

func TestArchiveKeepsLiveDatesAndTicketChanges(t *testing.T) {
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, domain.Tokyo)
	a := domain.PublicAnnouncement{SourceID: "official-yonezu", Title: "米津玄師 2025 TOUR", Schedule: true, PublishedAt: now.AddDate(-2, 0, 0), RawText: "2025年1月9日(木) 東京 東京ドーム"}
	if !ArchivedSchedule(a, now) || ArchivedSchedule(a, now.AddDate(-1, 0, 0)) {
		t.Fatal("age window")
	}
	for _, line := range []string{"2027年1月10日(日) 大阪 大阪城ホール", "2026年1月10日(土) 大阪 大阪城ホール", "【一般発売】\n受付期間 2027年1月10日(日)10:00～"} {
		b := a
		b.RawText += "\n" + line
		if ArchivedSchedule(b, now) {
			t.Errorf("wrongly archived %q", line)
		}
	}
	a.Title += " 延期"
	if ArchivedSchedule(a, now) {
		t.Fatal("postponement lost")
	}
}
