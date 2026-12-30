package dedup

import (
	"livedoki/internal/domain"
	"testing"
	"time"
)

func TestDateOnlyThenClockKeepsIdentity(t *testing.T) {
	a := ann("live", "https://a.example/live/56034", "YOASOBI 2MAN ARENA TOUR 2027", "2027.11.06(土) 北海道 真駒内セキスイハイムアイスアリーナ", at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"YOASOBI"}
	s := NewStore()
	s.Put(a)
	parent := s.All()[0]
	before := Build(s.All(), Options{}).Events[0]
	c := domain.ScheduleCheck{Date: before.StartDate, Venue: before.VenueName, DateOnly: true, URL: "https://wess.jp/yoasobi/", FetchedAt: at(1, 2), Text: "OPEN / START"}
	if !s.Confirm(parent, c) || s.Confirm(parent, c) {
		t.Fatal("non-idempotent observation")
	}
	if got := Build(s.All(), Options{}); len(got.Events) != 1 || got.Events[0].StartAt != nil || len(got.Announcements) != 2 {
		t.Fatalf("%+v", got.Events)
	}
	ck := c
	ck.DateOnly = false
	start := time.Date(2027, 11, 6, 18, 0, 0, 0, domain.Tokyo)
	ck.Start = &start
	ck.Text = "START 18:00"
	ck.FetchedAt = at(2, 1)
	if !s.Confirm(parent, ck) || s.Confirm(parent, ck) {
		t.Fatal("non-idempotent clock")
	}
	c.FetchedAt = at(3, 1)
	if s.Confirm(parent, c) {
		t.Fatal("date-only response removed the start")
	}
	ck.NeedsReview = true
	if s.Confirm(parent, ck) {
		t.Fatal("unverified response displaced official proof")
	}
	r := Build(s.All(), Options{})
	if len(r.Events) != 1 || len(r.Entries) != 1 || r.Events[0].ID != before.ID || r.Events[0].StartAt.String() != "18:00" || len(s.All()[0].Checks) != 1 {
		t.Fatalf("%+v", r.Events)
	}
}

func TestTwoSourcesForLocalDate(t *testing.T) {
	a := ann("live", "https://a.example/tour", "WORLD TOUR", "2027/02/09(Tue) Mexico City SPORTS PALACE", at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"米津玄師"}
	x := time.Date(2027, 2, 9, 20, 0, 0, 0, time.FixedZone("CST", -6*3600))
	y := x.Add(time.Hour)
	proof := domain.ScheduleCheck{Date: domain.DateOf(x, x.Location()), Venue: "Mexico City SPORTS PALACE", URL: "https://a.example/calendar", Text: "20:00", Start: &x, FetchedAt: at(2, 1)}
	a.Checks = []domain.ScheduleCheck{proof}
	b := a
	b.URL = "https://b.example/bill"
	proof.URL = "https://b.example/calendar"
	proof.Start = &y
	proof.Text = "21:00"
	b.Checks = []domain.ScheduleCheck{proof}
	for _, anns := range [][]domain.PublicAnnouncement{{a, b}, {b, a}} {
		r := Build(anns, Options{})
		if len(r.Events) != 1 || r.Events[0].StartAt != nil || !r.Events[0].NeedsReview || len(r.Events[0].AnnouncementIDs) != 4 {
			t.Fatalf("conflicting sources %+v", r.Events)
		}
	}
	b.Checks[0].NeedsReview = true
	for _, anns := range [][]domain.PublicAnnouncement{{a, b}, {b, a}} {
		r := Build(anns, Options{})
		if len(r.Events) != 1 || len(r.Entries) != 1 || r.Events[0].StartDate.String() != "2027-02-10" || r.Events[0].StartAt.String() != "11:00" || r.Events[0].NeedsReview {
			t.Fatalf("wrong priority %+v", r.Events)
		}
	}
}

func TestMatineeWithEveningAndDateOnlyNotices(t *testing.T) {
	const date = "2026年8月1日(土) 神奈川 パシフィコ横浜"
	a := ann("live", "https://a.example/1", "フィルムコンサート", date+" 開場11:30 開演13:00\n"+date+" 開場16:30 開演18:00", at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"milet"}
	b, c := a, a
	b.URL = "https://a.example/2"
	b.RawText = date + " 開場16:30 開演18:00"
	c.URL = "https://a.example/3"
	c.RawText = date
	for _, seq := range [][]domain.PublicAnnouncement{{a, b, c}, {b, a, c}, {c, a, b}, {c, b, a}, {a, c, b}, {b, c, a}} {
		r := Build(seq, Options{})
		if len(r.Events) != 2 || r.Events[0].StartAt == nil || r.Events[1].StartAt == nil || r.Events[0].StartAt.Hour+r.Events[1].StartAt.Hour != 31 || r.Events[0].ID == r.Events[1].ID {
			t.Fatalf("%+v", r.Events)
		}
	}
}

func TestSameFeatureOwnedByLiveInBothOrders(t *testing.T) {
	a := ann("official-higedan", "https://event.higedan.com/feature/dometour2027_2028", "OFFICIAL HIGE DANDISM DOME TOUR 2027 - 2028", "2028.04.01(土) 北海道 大和ハウス プレミストドーム\n15:30 / 17:30", at(1, 2))
	a.ArtistHints = []string{"Official髭男dism"}
	a.Schedule = true
	b := a
	b.SourceID += "-news"
	b.URL += "/?utm_source=news"
	for _, seq := range [][]domain.PublicAnnouncement{{a, b, a}, {b, a, b}} {
		st := NewStore()
		for _, item := range seq {
			st.Put(item)
		}
		all := st.All()
		if len(all) != 1 || all[0].Revision != 1 || all[0].SourceID != a.SourceID || len(Build(all, Options{}).Events) != 1 {
			t.Fatalf("%+v", all)
		}
	}
}

func TestOnePostForSeveralShowsAndSources(t *testing.T) {
	const lines = "2027.10.19(火) 大阪府 大阪城ホール\n2027.10.20(水) 大阪府 大阪城ホール"
	a := ann("live", "https://a.example/live", "Band Arena Tour 2027", lines, at(1, 1))
	a.ArtistHints = []string{"Band"}
	a.Schedule = true
	b := a
	b.URL, b.SourceID = "https://a.example/news", "news"
	s := NewStore()
	s.Put(a)
	s.Put(b)
	old := s.All()
	const post = "https://x.com/band/status/1234567890123456789"
	link := domain.SocialLookup{Post: post, Query: a.Title, CheckedAt: at(2, 1)}
	for _, parent := range old {
		if !s.RecordLookup(parent, link) || s.RecordLookup(parent, link) {
			t.Fatal("non-idempotent social result")
		}
	}
	if old[0].Social != nil {
		t.Fatal("mutated previous snapshot")
	}
	got := Build(s.All(), Options{})
	if len(got.Events) != 2 || len(got.Entries) != 2 || len(got.Announcements) != 3 || len(got.Rounds) != 0 {
		t.Fatalf("%+v", got)
	}
	for _, e := range got.Events {
		if e.StartAt != nil || len(e.AnnouncementIDs) != 3 {
			t.Fatalf("%+v", e)
		}
	}
	a = old[0]
	a.RawText += "\n2027.11.01(月) 神奈川県 横浜アリーナ"
	a.ContentHash = ""
	s.Put(a)
	if s.RecordLookup(old[0], link) {
		t.Fatal("old search applied to new schedule")
	}
}
func TestTrimOnlyResolvedWarnings(t *testing.T) {
	b := builder{eventsByDate: map[domain.Date][]*domain.PublicEvent{}, confirmedSlots: map[*domain.PublicEvent]*domain.Clock{}}
	tm := domain.Clock{Hour: 18}
	e := &domain.PublicEvent{ArtistIDs: []string{"artist"}, VenueName: "大阪城ホール", StartAt: &tm}
	b.confirmedSlots[e] = &tm
	addNote(e, b.msgs().NoteVenueIncomplete())
	addNote(e, b.msgs().NoteProseDates())
	addNote(e, "conflict")
	b.eventsByDate[e.StartDate] = []*domain.PublicEvent{e, {ArtistIDs: e.ArtistIDs}}
	b.trimResolvedNotes()
	if len(e.ReviewNotes) != 3 {
		t.Fatal("ambiguous slot")
	}
	b.eventsByDate[e.StartDate] = []*domain.PublicEvent{e}
	b.trimResolvedNotes()
	if len(e.ReviewNotes) != 1 || e.ReviewNotes[0] != "conflict" || !e.NeedsReview {
		t.Fatal(e.ReviewNotes)
	}
}

func TestCancellationProofDoesNotCreateAnEvent(t *testing.T) {
	a := ann("live", "https://example.test/tour", "King Gnu CEN+RAL Tour 2026", "2026年\n6/13(土) 上海 TBA\n6/14(日) 上海 TBA\n6/20(土) ソウル KSPO DOME", at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"King Gnu"}
	st := NewStore()
	st.Put(a)
	parent := st.All()[0]
	before := Build(st.All(), Options{})
	for _, day := range []int{13, 14} {
		proof := domain.ScheduleCheck{Date: domain.Date{Year: 2026, Month: 6, Day: day}, CancelledAt: at(2, 1), FetchedAt: at(2, 2), URL: "https://example.test/news/3", Text: "上海公演中止のお知らせ\n2026年6月13日・14日"}
		if !st.Confirm(parent, proof) || st.Confirm(parent, proof) {
			t.Fatal("confirmation not idempotent")
		}
	}
	after := Build(st.All(), Options{})
	if len(after.Events) != 3 || len(after.Announcements) != 2 || len(after.Entries) != 3 {
		t.Fatalf("events=%d announcements=%d", len(after.Events), len(after.Announcements))
	}
	for i, e := range after.Events {
		if e.ID != before.Events[i].ID || (e.Status == domain.StatusCancelled) != (e.StartDate.Day != 20) {
			t.Fatal(e)
		}
		if e.Status == domain.StatusCancelled && (len(e.Changes) != 1 || e.NeedsReview || len(e.AnnouncementIDs) != 2) {
			t.Fatal(e)
		}
	}
}
