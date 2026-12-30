package dedup

import (
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
)

func at(day, hour int) time.Time { return time.Date(2026, 10, day, hour, 0, 0, 0, domain.Tokyo) }

func ann(src, url, title, text string, published time.Time) domain.PublicAnnouncement {
	return domain.PublicAnnouncement{SourceID: src, URL: url, Title: title, RawText: text, PublishedAt: published, FetchedAt: published}
}

const first = `▼ツアー情報
"ステラリウム TOUR 2026「残光」"
11月3日（火・祝）大阪 BIGCAT
11月8日（日）東京 Spotify O-EAST（東京）
▼チケット情報
【オフィシャル最速先行（抽選）】
受付期間：10月12日（月）12:00～10月20日（火）23:59
当落発表：10月23日（金）18:00`

// One page can hold several announcements; the anchor is what keeps them
// apart, so they must not collapse into one.
func TestStoreAnchorsOnOnePage(t *testing.T) {
	s := NewStore()
	page := "https://example.com/news/"
	a := ann("x", page, "CM song", "body a", at(2, 9))
	a.Anchor = "i-aaa"
	b := ann("x", page, "Tour", "body b", at(1, 9))
	b.Anchor = "i-bbb"
	if s.Put(a) != New || s.Put(b) != New {
		t.Fatal("two anchors on one page are two announcements")
	}
	if got := len(s.All()); got != 2 {
		t.Fatalf("stored = %d, want 2", got)
	}
	// The same anchor twice is the same announcement.
	c := a
	c.RawText = "body a, updated"
	if s.Put(c) != Updated || len(s.All()) != 2 {
		t.Fatal("the same anchor should update its own announcement")
	}
	if !strings.HasPrefix(strings.TrimSpace(a.URL), page) {
		t.Fatal("the page stays the link a reader opens")
	}
}

func TestStoreRevisions(t *testing.T) {
	s := NewStore()
	a := ann("x", "https://example.com/n/1/?utm_source=rss", "t", "body", at(1, 9))
	if s.Put(a) != New {
		t.Fatal("first put should be new")
	}
	b := a
	b.URL = "https://example.com/n/1"
	if s.Put(b) != Unchanged {
		t.Fatal("same text under the same URL should be unchanged")
	}
	b.RawText = "body updated"
	if s.Put(b) != Updated || s.All()[0].Revision != 2 {
		t.Fatal("changed text should be a new revision")
	}
	meta := b
	meta.RawText, meta.MetadataOnly = "", true
	if s.Put(meta) != Unchanged || s.All()[0].RawText != "body updated" {
		t.Fatal("title-only copy must not replace the body")
	}
}

func TestRestoredCopyKeepsRevision(t *testing.T) {
	s := NewStore()
	a := ann("x", "https://example.com/n/2", "t", "body", at(2, 9))
	a.Revision = 4
	if s.Put(a) != New || s.All()[0].Revision != 4 {
		t.Fatalf("restored revision = %d, want 4", s.All()[0].Revision)
	}
	b := a
	b.RawText = "body updated"
	if s.Put(b) != Updated || s.All()[0].Revision != 5 {
		t.Fatalf("next revision = %d, want 5", s.All()[0].Revision)
	}
}

func TestMergeAcrossAnnouncements(t *testing.T) {
	anns := []domain.PublicAnnouncement{
		ann("a", "https://a.example/1", "ステラリウム、全国ツアー開催", first, at(10, 12)),
		// Another source repeats the Tokyo show with the time and a venue
		// spelled differently, and adds a round.
		ann("b", "https://b.example/9", "ステラリウム、東京公演の詳細発表", `▼公演情報
"ステラリウム TOUR 2026「残光」"
11月8日（日）東京 Spotify O-EAST
OPEN 17:00 / START 18:00
▼チケット情報
【プレイガイド先行（抽選）】
受付期間：10月24日（土）12:00～11月1日（日）23:59`, at(11, 12)),
		// The official round's deadline moves.
		ann("a", "https://a.example/2", "ステラリウム、最速先行の受付期間延長", `▼ツアー情報
"ステラリウム TOUR 2026「残光」"
▼チケット情報
【オフィシャル最速先行（抽選）】
受付期間：10月12日（月）12:00～10月22日（木）23:59`, at(15, 12)),
		ann("a", "https://a.example/3", "ステラリウム、大阪公演の延期を発表", `▼公演情報
11月3日（火・祝）大阪 BIGCAT 延期
振替公演：1月16日（土）大阪 BIGCAT`, at(20, 12)),
	}
	opt := Options{Artists: []domain.Artist{{Name: "ステラリウム", Aliases: []string{"Stellarium"}}}}
	res := Build(anns, opt)
	if len(res.Events) != 3 {
		for _, e := range res.Events {
			t.Logf("%s %s %s", e.StartDate, e.VenueName, e.Title)
		}
		t.Fatalf("events = %d, want 3 (Osaka, Tokyo, 振替)", len(res.Events))
	}
	var tokyo, osaka *domain.PublicEvent
	for i := range res.Events {
		switch res.Events[i].StartDate.String() {
		case "2026-11-08":
			tokyo = &res.Events[i]
		case "2026-11-03":
			osaka = &res.Events[i]
		}
	}
	if tokyo == nil || tokyo.StartAt == nil || tokyo.StartAt.String() != "18:00" || len(tokyo.SourceIDs) != 2 {
		t.Fatalf("tokyo = %+v", tokyo)
	}
	if len(tokyo.Changes) == 0 || tokyo.Changes[0].Old != "未公布" {
		t.Errorf("tokyo changes = %+v", tokyo.Changes)
	}
	if osaka == nil || osaka.Status != domain.StatusPostponed || len(osaka.Changes) != 1 {
		t.Fatalf("osaka = %+v", osaka)
	}
	if len(res.Rounds) != 2 {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
	fast := res.Rounds[0]
	if fast.ClosesAt.String() != "2026-10-22 23:59" || len(fast.Changes) != 1 || fast.Changes[0].Old != "2026-10-20 23:59" {
		t.Errorf("deadline change = %+v %+v", fast.ClosesAt, fast.Changes)
	}
	if len(fast.EventIDs) != 2 {
		t.Errorf("fast round shows = %v", fast.EventIDs)
	}
	if len(res.Rounds[1].EventIDs) != 1 || res.Rounds[1].EventIDs[0] != tokyo.ID {
		t.Errorf("playguide round shows = %v", res.Rounds[1].EventIDs)
	}
	kinds := map[domain.EntryKind]int{}
	for _, e := range res.Entries {
		kinds[e.Kind]++
	}
	if kinds[domain.EntryLive] != 3 || kinds[domain.EntryLotteryOpen] != 2 || kinds[domain.EntryLotteryClose] != 2 || kinds[domain.EntryResult] != 1 {
		t.Errorf("entry kinds = %v", kinds)
	}
	for _, e := range res.Entries {
		if e.Kind == domain.EntryLotteryClose && e.RoundID == fast.ID && !e.Changed {
			t.Error("moved deadline should be marked changed")
		}
		if !strings.Contains(e.Search, "stellarium") {
			t.Errorf("alias not searchable: %q", e.Search)
		}
	}
}

func TestSameDayDifferentVenueNeedsReview(t *testing.T) {
	res := Build([]domain.PublicAnnouncement{
		ann("a", "https://a.example/1", "夜光クラゲ、ワンマン開催", "▼ライヴ情報\n12月5日（土）東京 Spotify O-EAST", at(1, 9)),
		ann("b", "https://b.example/1", "夜光クラゲ、イベント出演", "▼イベント情報\n12月5日（土）東京 渋谷CLUB QUATTRO", at(2, 9)),
	}, Options{Artists: []domain.Artist{{Name: "夜光クラゲ"}}})
	if len(res.Events) != 2 || !res.Events[0].NeedsReview || !res.Events[1].NeedsReview {
		t.Fatalf("events = %+v", res.Events)
	}
}

func TestCompatibilityIdeographVenueMerges(t *testing.T) {
	res := Build([]domain.PublicAnnouncement{
		ann("a", "https://a.example/1", "ステラリウム、愛知公演の詳細", `"ステラリウム TOUR 2026「残光」"
11月8日（日）愛知 日本ガイシホール
OPEN 17:00 / START 18:00`, at(10, 12)),
		// The feature page spells the venue with a KANGXI radical (⽇).
		ann("b", "https://b.example/1", "ステラリウム、全国ツアー開催", `"ステラリウム TOUR 2026「残光」"
11月8日（日）愛知 ⽇本ガイシホール`, at(11, 12)),
	}, Options{Artists: []domain.Artist{{Name: "ステラリウム"}}})
	if len(res.Events) != 1 || len(res.Events[0].SourceIDs) != 2 || res.Events[0].VenueName != "日本ガイシホール" {
		t.Fatalf("events = %+v", res.Events)
	}
}

func TestIncludeFilter(t *testing.T) {
	res := Build([]domain.PublicAnnouncement{
		ann("demo", "https://a.example/1", "夜光クラゲ、ワンマン開催", "▼ライヴ情報\n12月5日（土）東京 Spotify O-EAST", at(1, 9)),
	}, Options{Include: func(id string) bool { return id != "demo" }})
	if len(res.Events) != 0 {
		t.Fatal("excluded source should not build events")
	}
}

func TestSamePageCancellationKeepsPriorChanges(t *testing.T) {
	s := NewStore()
	a := ann("site", "https://example.org/tour", "ステラリウム TOUR 2026", "▼公演情報\n11月8日（日）東京 Spotify O-EAST\nOPEN 17:00 / START 18:00", at(1, 9))
	a.ArtistHints = []string{"ステラリウム"}
	s.Put(a)
	a.RawText = strings.Replace(a.RawText, "18:00", "19:00", 1)
	a.FetchedAt = at(1, 10)
	s.Put(a)
	a.Title = "【公演中止】" + a.Title
	a.FetchedAt = at(1, 11)
	s.Put(a)
	if s.Put(a) != Unchanged {
		t.Fatal("duplicate created a new revision")
	}
	for _, locale := range []string{"zh-Hans", "ja", "en"} {
		res := Build(s.All(), Options{Locale: locale})
		if len(res.Events) != 1 {
			t.Fatalf("expected one show: %+v", res.Events)
		}
		e := res.Events[0]
		if e.Status != domain.StatusCancelled || len(e.Changes) != 2 || e.Changes[0].Old != "18:00" || e.Changes[0].New != "19:00" || e.Changes[1].New != domain.StatusCancelled.Label(locale) || !e.Changes[1].At.Equal(a.FetchedAt) {
			t.Fatalf("edits for %s: %+v", locale, e)
		}
	}
}

func TestConflictingOfficialClocksRequireReview(t *testing.T) {
	a := ann("schedule", "https://example.org/live", "DOME TOUR", "2028.04.01(土) 北海道 大和ハウス プレミストドーム\n15:00 / 17:00", at(1, 9))
	a.ArtistHints = []string{"Official髭男dism"}
	a.Schedule = true
	b := a
	b.URL = "https://example.org/tour"
	b.RawText = strings.Replace(a.RawText, "15:00 / 17:00", "15:30 / 17:30", 1)
	r := Build([]domain.PublicAnnouncement{a, b}, Options{})
	if len(r.Events) != 1 || !r.Events[0].NeedsReview || len(r.Events[0].AnnouncementIDs) != 2 || len(r.Events[0].Changes) != 2 {
		t.Fatalf("%+v", r.Events)
	}
}

func TestLinkRoundsSubstringTourMatch(t *testing.T) {
	show := ann("live", "https://example.org/party", "one room party vol.8【東京】（＊FC会員限定ライブ）", "2027.09.02(木) 東京 豊洲PIT\nOPEN 18:00 / START 19:00", at(1, 9))
	show.ArtistHints = []string{"back number"}
	show.Schedule = true
	ticket := ann("live", "https://example.org/party_ticket", "back number fanclub tour 2027 one room party vol.8", "◆チケット情報\nFC会員様限定受付（抽選制）\n受付期間\n2026年11月24日（火）18:00 ～\n2026年12月4日（金）18:59\n当選発表\n2026年12月24日（木）12:00", at(1, 10))
	ticket.ArtistHints = []string{"back number"}
	ticket.Schedule = true
	r := Build([]domain.PublicAnnouncement{show, ticket}, Options{Artists: []domain.Artist{{Name: "back number"}}})
	if len(r.Events) != 1 || len(r.Rounds) != 1 {
		t.Fatalf("events=%d rounds=%d", len(r.Events), len(r.Rounds))
	}
	if len(r.Rounds[0].EventIDs) != 1 || r.Rounds[0].EventIDs[0] != r.Events[0].ID {
		t.Fatalf("round not linked: %+v", r.Rounds[0])
	}
	if tourMatch("tour 2026", "my tour 2026") {
		t.Fatal("short generic tour name must not substring-match")
	}
}

func TestStoreDeleteAndPruneSources(t *testing.T) {
	s := NewStore()
	s.Put(ann("keep", "https://a.example/1", "t1", "b1", at(1, 9)))
	s.Put(ann("drop", "https://b.example/1", "t2", "b2", at(1, 10)))
	s.Put(ann("demo", "https://c.example/1", "t3", "b3", at(1, 11)))
	if n := s.DeleteSource("drop"); n != 1 {
		t.Fatalf("DeleteSource = %d, want 1", n)
	}
	if n := s.PruneSources(func(id string) bool { return id == "keep" }); n != 1 {
		t.Fatalf("PruneSources = %d, want 1", n)
	}
	if got := s.All(); len(got) != 1 || got[0].SourceID != "keep" {
		t.Fatalf("remaining = %+v", got)
	}
}

func TestRoundDedupModeSuffix(t *testing.T) {
	a := ann("live", "https://example.org/a", "OFFICIAL HIGE DANDISM DOME TOUR 2027-2028", "▼チケット受付情報\n≪年・月会員先行≫\n受付期間:2027年1月28日(木)12:00~2027年2月19日(金)23:59", at(1, 9))
	a.ArtistHints = []string{"Official髭男dism"}
	a.Schedule = true
	b := ann("live", "https://example.org/b", "OFFICIAL HIGE DANDISM DOME TOUR 2027-2028", "▼チケット受付情報\n【年・月会員先行(抽選受付)】\n受付期間:2027年1月28日(木)12:00~2027年2月19日(金)23:59", at(1, 10))
	b.ArtistHints = []string{"Official髭男dism"}
	b.Schedule = true
	r := Build([]domain.PublicAnnouncement{a, b}, Options{Artists: []domain.Artist{{Name: "Official髭男dism"}}})
	if len(r.Rounds) != 1 {
		t.Fatalf("expected 1 merged round, got %d: %+v", len(r.Rounds), r.Rounds)
	}
}

func TestSameVenueMatineeAndRepeat(t *testing.T) {
	if venueMatch("東京ドーム", "東京ドームシティホール") || !venueMatch("東京ドーム", "TOKYO DOME") || !venueMatch("京セラドーム大阪", "Kyocera Dome Osaka") || !venueMatch("広島グリーンアリーナ", "Hiroshima Green Arena (広島グリーンアリーナ)") {
		t.Fatal("venue alias boundary")
	}
	a := ann("live", "https://a.example/1", "フィルムコンサート", `2026年8月1日(土) 神奈川 パシフィコ横浜 開場11:30 開演13:00
2026年8月1日(土) 神奈川 パシフィコ横浜 開場16:30 開演18:00`, at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"milet"}
	b := a
	b.URL = "https://a.example/2"
	b.RawText = strings.Split(a.RawText, "\n")[1]
	r := Build([]domain.PublicAnnouncement{a, b}, Options{})
	if len(r.Events) != 2 || r.Events[0].ID == r.Events[1].ID || len(r.Events[1].AnnouncementIDs) != 2 || len(r.Events[0].Changes) > 0 {
		t.Fatalf("%+v", r.Events)
	}
}

func TestScopedSalesAndSeparateApplications(t *testing.T) {
	a := ann("live", "https://a.example/1", "Vaundy JAPAN ARENA TOUR 2027-2028", `2027年5月1日(土) 大阪 大阪城ホール
2028年2月11日(金・祝) 東京 国立代々木競技場 第一体育館
VAWS先行
12月21日(月)12:00～12月27日(日)23:59`, at(1, 9))
	a.Schedule = true
	a.ArtistHints = []string{"Vaundy"}
	b := a
	b.URL = "https://a.example/2"
	b.RawText = strings.Replace(a.RawText, "VAWS先行", "VAWS先行東京公演", 1)
	c := b
	c.URL = "https://a.example/3"
	c.RawText = strings.Replace(b.RawText, "12月21日(月)12:00～12月27日(日)23:59", "3月2日(月)12:00～3月16日(月)23:59", 1)
	for _, aa := range [][]domain.PublicAnnouncement{{a, b, c}, {c, b, a}} {
		r := Build(aa, Options{})
		if len(r.Rounds) != 2 || r.Rounds[0].ID == r.Rounds[1].ID {
			t.Fatalf("rounds %+v", r.Rounds)
		}
		for _, sale := range r.Rounds {
			if len(sale.EventIDs) != 1 || sale.EventIDs[0] != r.Events[1].ID {
				t.Fatalf("scope %+v", sale)
			}
		}
	}
}

func TestVenueCheckFollowsRevisionAndTokyoDate(t *testing.T) {
	a := ann("live", "https://a.example/tour", "WORLD TOUR", `2027/02/04(Thu) Oakland OAKLAND ARENA`, at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"米津玄師"}
	local := time.Date(2027, 2, 4, 20, 0, 0, 0, time.FixedZone("PST", -8*3600))
	a.Checks = []domain.ScheduleCheck{{Date: domain.DateOf(local, local.Location()), Venue: "Oakland OAKLAND ARENA", URL: "https://venue.example/event", FetchedAt: at(2, 1), Text: "8:00 PM", Start: &local}}
	s := NewStore()
	s.Put(a)
	b := a
	b.Checks = nil
	s.Put(b)
	r := Build(s.All(), Options{})
	if len(r.Events) != 1 || r.Events[0].StartDate.String() != "2027-02-05" || r.Events[0].StartAt == nil || r.Events[0].StartAt.String() != "13:00" || len(r.Announcements) != 2 || len(r.Events[0].AnnouncementIDs) != 2 || len(r.Events[0].Changes) == 0 {
		t.Fatalf("%+v", r.Events)
	}
	b.RawText += "\nSTART 18:00"
	s.Put(b)
	r = Build(s.All(), Options{})
	if len(r.Announcements) != 1 || r.Events[0].StartDate.String() != "2027-02-04" || r.Events[0].StartAt == nil || r.Events[0].StartAt.String() != "18:00" {
		t.Fatalf("stale check: %+v", r.Events)
	}
	a.Checks[0].Venue = "A different hall"
	if e := Build([]domain.PublicAnnouncement{a}, Options{}).Events[0]; e.StartAt != nil {
		t.Fatalf("wrong venue: %+v", e)
	}
}

func TestVerifiedFestivalDays(t *testing.T) {
	a := ann("live", "https://a.example/tour", "NUMBER SHOT", `2026.08.01(土) 福岡 みずほPayPayドーム福岡
2026.08.02(日) 福岡 みずほPayPayドーム福岡`, at(1, 1))
	a.Schedule = true
	a.ArtistHints = []string{"なとり"}
	a.Checks = []domain.ScheduleCheck{{Date: domain.Date{Year: 2026, Month: 8, Day: 1}, Venue: "みずほPayPayドーム福岡", URL: "https://organizer.example/timetable", FetchedAt: at(2, 1), Text: "8/1 なとり", OnlyAppearance: true}}
	c := make(ParseCache)
	if r := c.Build([]domain.PublicAnnouncement{a}, Options{}); len(r.Events) != 1 || r.Events[0].StartDate.Day != 1 {
		t.Fatalf("%+v", r.Events)
	}
	a.Checks = nil
	if r := c.Build([]domain.PublicAnnouncement{a}, Options{}); len(r.Events) != 2 {
		t.Fatal("check modified cached parse")
	}
}

func TestLinkedNoticeWithOneRemainingShow(t *testing.T) {
	a := ann("schedule", "https://example.org/special/", "Aimer 15th Anniversary PROJECT “NORANEKO”", `2026.11.3(火・祝) 横浜BUNTAI open 16:30 / start 17:30
2027.1.23(土) 東京国際フォーラム ホールA open 16:30 / start 17:30
NIGHT OWLS 最速先行
11月14日(土)12:00～11月23日(月・祝)23:59
15周年“NORANEKO”ロゴとライブロゴを、`, at(1, 9))
	a.ArtistHints = []string{"Aimer"}
	a.Schedule = true
	b := a
	b.URL = "https://example.org/news"
	b.Title = "Sing like a Stray Cat"
	b.RawText = `▼特設サイトはこちら
https://example.org/special/
【チケット情報】
NIGHT OWLS 海外会員最速先行
11月14日(土)12:00～11月23日(月・祝)23:59`
	r := Build([]domain.PublicAnnouncement{a, b}, Options{})
	if len(r.Events) != 2 || len(r.Rounds) != 2 || strings.Contains(r.Events[0].Title, "ロゴ") {
		t.Fatalf("shows: %+v, rounds: %+v", r.Events, r.Rounds)
	}
	for _, round := range r.Rounds {
		if len(round.EventIDs) != 1 || round.EventIDs[0] != r.Events[1].ID {
			t.Fatalf("scope: %+v", round)
		}
	}
}
