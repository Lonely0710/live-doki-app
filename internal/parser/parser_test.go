package parser

import (
	"strings"
	"testing"
	"time"

	"livedoki/internal/domain"
)

var published = time.Date(2026, 10, 15, 12, 0, 0, 0, domain.Tokyo)

func clock(c *domain.Clock) string {
	if c == nil {
		return "-"
	}
	return c.String()
}

func moment(m *domain.Moment) string {
	if m == nil {
		return "-"
	}
	return m.String()
}

func TestTourList(t *testing.T) {
	res := Parse(Input{
		Title:       "ザ・クロマニヨンズ、全国ツアー開催決定",
		ArtistHints: []string{"ザ・クロマニヨンズ"},
		Published:   published,
		Text: `ザ・クロマニヨンズが、来年2月より全国ツアーを開催する。
▼ツアー情報
"ザ・クロマニヨンズ ツアー Hola! Leopardo 2027"
2月4日（木）広島 広島LIVE VANQUISH
2月6日（土）・7日（日）福岡 DRUM LOGOS
OPEN 17:30 / START 18:30
▼リリース情報
3月3日（水）リリース
NEW ALBUM『Hola! Leopardo』`,
	})
	if len(res.Events) != 3 {
		t.Fatalf("events = %d: %+v", len(res.Events), res.Events)
	}
	e := res.Events[0]
	if e.Date.String() != "2027-02-04" || e.Prefecture != "広島" || e.Venue != "広島LIVE VANQUISH" {
		t.Errorf("first = %+v", e)
	}
	if e.Tour != "ザ・クロマニヨンズ ツアー Hola! Leopardo 2027" {
		t.Errorf("tour = %q", e.Tour)
	}
	if res.Events[2].Date.String() != "2027-02-07" || res.Events[2].Venue != "DRUM LOGOS" {
		t.Errorf("extra day = %+v", res.Events[2])
	}
	for _, e := range res.Events {
		if clock(e.OpenAt) != "17:30" || clock(e.StartAt) != "18:30" {
			t.Errorf("times of %s = %s/%s", e.Date, clock(e.OpenAt), clock(e.StartAt))
		}
	}
	if len(res.Artists) != 1 || res.Artists[0] != "ザ・クロマニヨンズ" || res.ArtistGuessed {
		t.Errorf("artists = %v guessed=%v", res.Artists, res.ArtistGuessed)
	}
}

func TestTimeNotAnnouncedStaysEmpty(t *testing.T) {
	res := Parse(Input{
		Title:     "Yu Seki、ワンマン・ライヴ開催決定",
		Published: published,
		Text: `▼ライヴ情報
"Yu Seki ONE-MAN LIVE"
10月28日（水）Zepp Shinjuku (TOKYO)
11月12日（木）大阪市内某所　18:00～`,
	})
	if len(res.Events) != 2 {
		t.Fatalf("events = %+v", res.Events)
	}
	a, b := res.Events[0], res.Events[1]
	if a.Venue != "Zepp Shinjuku (TOKYO)" || a.StartAt != nil || a.OpenAt != nil {
		t.Errorf("first = %+v", a)
	}
	if a.Date.String() != "2026-10-28" {
		t.Errorf("date = %s", a.Date)
	}
	if clock(b.StartAt) != "18:00" || b.Venue != "大阪市内某所" {
		t.Errorf("second = %+v start=%s", b, clock(b.StartAt))
	}
	if res.Artists[0] != "Yu Seki" || !res.ArtistGuessed {
		t.Errorf("artists = %v", res.Artists)
	}
}

func TestPerformersAndOpenStart(t *testing.T) {
	res := Parse(Input{
		Title:     "macico、マコトコンドウとのツーマン・イベント開催",
		Published: published,
		Text: `▼イベント情報
"macico × マコトコンドウ 2MAN"
12月20日（日）東京 下北沢SHELTER
OPEN 12:00 / START 12:30
出演：macico / マコトコンドウ
LivePocket：https://livepocket.jp/e/example`,
	})
	if len(res.Events) != 1 {
		t.Fatalf("events = %+v", res.Events)
	}
	e := res.Events[0]
	if e.Type != domain.TypeFestival || clock(e.OpenAt) != "12:00" || clock(e.StartAt) != "12:30" {
		t.Errorf("event = %+v", e)
	}
	if e.TicketURL != "https://livepocket.jp/e/example" {
		t.Errorf("ticket url = %q", e.TicketURL)
	}
	if strings.Join(res.Artists, ",") != "macico,マコトコンドウ" || res.ArtistGuessed {
		t.Errorf("artists = %v", res.Artists)
	}
}

func TestTicketRounds(t *testing.T) {
	res := Parse(Input{
		Title:     "夜光クラゲ、ワンマン公演開催",
		Published: published,
		Text: `■公演情報
"夜光クラゲ ONE-MAN LIVE「深海」"
12月5日（土）東京 Spotify O-EAST
OPEN 17:00 / START 18:00
■チケット情報
【オフィシャル最速先行（抽選）】
受付期間：10月16日（金）12:00～10月25日（日）23:59
当落発表：10月28日（水）18:00
https://example.com/ticket/fast
【プレイガイド先行（先着）】
受付期間：11月1日（日）10:00～8日（日）23:59
一般発売日：11月21日（土）10:00～`,
	})
	if len(res.Events) != 1 || res.Events[0].Venue != "Spotify O-EAST" {
		t.Fatalf("events = %+v", res.Events)
	}
	if len(res.Rounds) != 3 {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
	fast, pg, gen := res.Rounds[0], res.Rounds[1], res.Rounds[2]
	if fast.Type != domain.RoundOfficial || !fast.Lottery ||
		moment(fast.OpensAt) != "2026-10-16 12:00" || moment(fast.ClosesAt) != "2026-10-25 23:59" ||
		moment(fast.ResultAt) != "2026-10-28 18:00" || fast.URL != "https://example.com/ticket/fast" {
		t.Errorf("fast = %+v %s %s %s", fast, moment(fast.OpensAt), moment(fast.ClosesAt), moment(fast.ResultAt))
	}
	if pg.Type != domain.RoundPlayguide || pg.Lottery || moment(pg.ClosesAt) != "2026-11-08 23:59" {
		t.Errorf("playguide = %+v closes=%s", pg, moment(pg.ClosesAt))
	}
	if gen.Type != domain.RoundGeneral || moment(gen.OpensAt) != "2026-11-21 10:00" || gen.ClosesAt != nil {
		t.Errorf("general = %+v opens=%s", gen, moment(gen.OpensAt))
	}
}

func TestPostponed(t *testing.T) {
	res := Parse(Input{
		Title:     "ステラリウム、大阪公演の延期を発表",
		Published: published,
		Text: `▼公演情報
11月3日（火・祝）大阪 BIGCAT 延期
振替公演：1月16日（土）大阪 BIGCAT`,
	})
	if len(res.Events) < 1 || res.Events[0].Status != domain.StatusPostponed {
		t.Fatalf("events = %+v", res.Events)
	}
	if res.Status != domain.StatusPostponed {
		t.Errorf("title status = %q", res.Status)
	}
}

func TestReleaseOnlyHasNoEvents(t *testing.T) {
	res := Parse(Input{
		Title:     "白昼夢ポスト、ニュー・シングル配信リリース",
		Published: published,
		Text: `▼リリース情報
11月11日（水）配信リリース
DIGITAL SINGLE「ひかり」`,
	})
	if len(res.Events) != 0 || len(res.Rounds) != 0 {
		t.Errorf("got %+v %+v", res.Events, res.Rounds)
	}
}

func TestProseNeedsReview(t *testing.T) {
	res := Parse(Input{
		Title:     "Neon Orchard、初のワンマン・ライヴ開催",
		Published: published,
		Text:      `Neon Orchardが、12月12日（土）に渋谷WWWにて初のワンマン・ライヴを開催する。`,
	})
	if len(res.Notes) == 0 {
		t.Errorf("prose should need review: %+v", res)
	}
}

func TestGuestAppearanceIsNotTheArtistsSchedule(t *testing.T) {
	res := Parse(Input{
		Title:     "TK from 凛として時雨の日本武道館公演にsuisがゲスト出演。",
		Published: published, Schedule: true, ArtistHints: []string{"ヨルシカ"},
		Text: `2026.10.09
suis
12月27日（日）に日本武道館にて行われるTK from 凛として時雨のライブにsuisがゲスト出演することが決定しました。
TK from 凛として時雨「TOUR 2026 生癖 -seiheki-」
15th Anniversary FINAL
12月27日 (日) 東京・日本武道館`,
	})
	if len(res.Events) != 0 || res.Tour != "" {
		t.Fatalf("a member's guest appearance is not the artist's schedule: events=%+v tour=%q", res.Events, res.Tour)
	}
	res = Parse(Input{
		Title:     "ヨルシカ、ROCK FES 2027にゲスト出演決定",
		Published: published, Schedule: true, ArtistHints: []string{"ヨルシカ"},
		Text: "2027.07.18(日) 千葉 幕張メッセ",
	})
	if len(res.Events) != 1 {
		t.Fatalf("the artist's own festival appearance: events=%+v", res.Events)
	}
}

func TestScheduleDateAsOfIsNotAShow(t *testing.T) {
	res := Parse(Input{
		Title: "ヨルシカ LIVE TOUR 2026「一人称」", Published: published, Schedule: true, ArtistHints: []string{"ヨルシカ"},
		Text: `2026年3月3日現在のイメージレイアウトとなります。予めご了承ください。
2026.10.09(金) 東京 渋谷WWW`,
	})
	if len(res.Events) != 1 || res.Events[0].Date.String() != "2026-10-09" || res.Events[0].Venue != "渋谷WWW" {
		t.Fatalf("events = %+v", res.Events)
	}
}

func TestScheduleNewsBadgeIsNotAShow(t *testing.T) {
	res := Parse(Input{
		Title: "ZUTOMAYO Hall Tour 2027 「アピクラ電機」LÚ.NIM.LÀL", Published: published, Schedule: true, ArtistHints: []string{"ZUTOMAYO"},
		Text: `2026.10.16new
HALL TOUR 2027 「アピクラ電機」LÚ.NIM.LÀL 開催決定
01.15(FRI) 広島県 広島文化学園HBGホール OPEN 17:00 / START 18:00`,
	})
	if len(res.Events) != 1 || res.Events[0].Date.String() != "2027-01-15" || res.Events[0].Venue != "広島文化学園HBGホール" {
		t.Fatalf("events = %+v", res.Events)
	}
}

func TestScheduleYearDaysAndDuplicates(t *testing.T) {
	res := Parse(Input{
		Title: "ZEPP TOUR 2027", Published: published, Schedule: true, ArtistHints: []string{"X"},
		Text: `ZEPP TOUR 2027
<日程・会場>
2027年
2/12(金) 13(土) 大阪 Zepp Osaka Bayside
2/20(土) 仙台 宮城・仙台GIGS <Open 17:00 / Start 18:00>
2/20(土) 宮城 | 仙台GIGS
<チケット>
〈オフィシャル最速先行(抽選)〉
受付期間:1月5日(火)12:00~1月11日(月)23:59
*2/20公演のみの受付となります。
プレイガイド先行
受付期間:2026/8/20(木)12:00~2025/9/21(月)23:59`,
	})
	var got []string
	for _, e := range res.Events {
		got = append(got, e.Date.String()+" "+e.Prefecture+" "+e.Venue+" "+clock(e.StartAt))
	}
	want := []string{
		"2027-02-12 大阪 Zepp Osaka Bayside -",
		"2027-02-13 大阪 Zepp Osaka Bayside -",
		"2027-02-20 宮城 仙台GIGS 18:00",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(res.Rounds) != 2 {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
	fast, pg := res.Rounds[0], res.Rounds[1]
	if fast.Name != "オフィシャル最速先行(抽選)" || !fast.Lottery || moment(fast.OpensAt) != "2027-01-05 12:00" || moment(fast.ClosesAt) != "2027-01-11 23:59" {
		t.Errorf("a round named on its own line, its note kept out: %+v %s %s", fast, moment(fast.OpensAt), moment(fast.ClosesAt))
	}
	if moment(pg.ClosesAt) != "2026-09-21 23:59" {
		t.Errorf("a deadline before its opening is a typo in the year: %s", moment(pg.ClosesAt))
	}
}

func TestRoundsBeforeShows(t *testing.T) {
	res := Parse(Input{
		Title: "YURIN LIVE", Published: published, Schedule: true, ArtistHints: []string{"優里"},
		Text: `YURIN LIVE
2026.10.27(火) 大阪府 大阪城ホール
18:00 / 19:00
■チケット・公演情報
ゆーりんち限定最速先行(抽選)
受付期間:7月25日(土)21:00~8月2日(日)23:59`,
	})
	if len(res.Events) != 1 || len(res.Rounds) != 1 {
		t.Fatalf("events=%+v rounds=%+v", res.Events, res.Rounds)
	}
	if r := res.Rounds[0]; moment(r.OpensAt) != "2026-07-25 21:00" || moment(r.ClosesAt) != "2026-08-02 23:59" {
		t.Errorf("tickets are sold before the show: %s ~ %s", moment(r.OpensAt), moment(r.ClosesAt))
	}
}

func TestQuotedTourNeedsOnePair(t *testing.T) {
	res := Parse(Input{
		Title: "「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」北海道公演", Published: published, Schedule: true, ArtistHints: []string{"Mrs. GREEN APPLE"},
		Text: `「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」北海道公演 -Mrs. GREEN APPLE OFFICIAL SITE|OFFICIAL FAN CLUB「Ringo Jam」
2026.11.03(火) 北海道 真駒内セキスイハイムアイスアリーナ
「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」`,
	})
	if res.Tour != "Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”" {
		t.Errorf("tour = %q", res.Tour)
	}
}

func TestTourFromTitleAndBody(t *testing.T) {
	cases := []struct{ title, text, want string }{
		{"「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」香川公演", "開催日時：2026年10月1日(木)\n開場 17:00 / 開演 18:00\n会場：あなぶきアリーナ香川", "Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”"},
		{"RADWIMPS Official Fan Club Tour 2026 “ユーリンチー”", "2026年5月29日(金) Zepp Haneda", "RADWIMPS Official Fan Club Tour 2026 “ユーリンチー”"},
		{"北九州メッセ（福岡県）", "LIVE STREAMING\nTOUR\nVaundy ASIA ARENA TOUR 2026 \"HORO\"\n＜公演詳細＞\n会場 : 北九州メッセ（福岡県）\n日時 : 2026年10月24日(土) 16:30 開場 / 18:00 開演", "Vaundy ASIA ARENA TOUR 2026 \"HORO\""},
	}
	for _, c := range cases {
		res := Parse(Input{Title: c.title, Text: c.text, Published: published, ArtistHints: []string{"X"}})
		if res.Tour != c.want || len(res.Events) == 0 {
			t.Errorf("%s: tour = %q (%d events), want %q", c.title, res.Tour, len(res.Events), c.want)
		}
	}
}

func TestSchedulePostsAndSplitDays(t *testing.T) {
	res := Parse(Input{
		Title: "LIVE SCHEDULE", Published: published, Schedule: true, ArtistHints: []string{"美波"},
		Text: `2026.10.02 13:00
美波「Timesick Traveler 2027」国内・アジアツアーの開催が決定いたしました
【国内公演日程】
1月23日（土）愛知 / Niterra日本特殊陶業市民会館ビレッジホール
OPEN 17:00 / START 18:00`,
	})
	if len(res.Events) != 1 || res.Events[0].Tour != "Timesick Traveler 2027" {
		t.Fatalf("events = %+v", res.Events)
	}
	res = Parse(Input{
		Title: "ヨルシカ LIVE TOUR 2026「一人称」", Published: published, Schedule: true, ArtistHints: []string{"ヨルシカ"},
		Text: "2026\n03.21\nSAT\n宮城\nゼビオアリーナ仙台\nOPEN / START17:00 / 18:00\n2026\n07.29\nWED\n会場：横浜アリーナ（https://www.yokohama-arena.co.jp/）",
	})
	if len(res.Events) != 2 || res.Events[0].Venue != "ゼビオアリーナ仙台" || res.Events[0].Prefecture != "宮城" || res.Events[1].Venue != "横浜アリーナ" {
		t.Fatalf("events = %+v", res.Events)
	}
	// The same site's detail pages write "OPEN / START：17:00 / 18:00"
	// (full-width colon) under the venue.
	res = Parse(Input{
		Title: "LIVE TOUR 2026「一人称」", Published: published, Schedule: true, ArtistHints: []string{"ヨルシカ"},
		Text: "日程：2026年3月21日(土)\n会場：ゼビオアリーナ仙台（\nhttps://www.xebioarena.com/\n）\nOPEN / START：17:00 / 18:00",
	})
	if len(res.Events) != 1 || res.Events[0].OpenAt == nil || res.Events[0].OpenAt.String() != "17:00" ||
		res.Events[0].StartAt == nil || res.Events[0].StartAt.String() != "18:00" {
		t.Fatalf("full-width colon times = %+v", res.Events)
	}
}

func TestTourIn(t *testing.T) {
	cases := map[string]string{
		"6月27(土)、28日(日)なとり ONE-MAN LIVE TOUR「行進」 愛知県芸術劇場 大ホール公演実施に関するご案内": "なとり ONE-MAN LIVE TOUR「行進」",
		"【SOLD OUT】あたらよ ASIA TOUR 2026 『夕立が去ったその後で』":                      "あたらよ ASIA TOUR 2026 『夕立が去ったその後で』",
		"milet 2年ぶり2度目のアジアツアー “milet Asia Tour 2027”の開催が決定!":              "milet Asia Tour 2027",
		"back number \"Grateful Yesterdays Tour 2026\"Live at 東京ドーム":      "",
		"2026年 全国ホールツアー 『なとり ONE-MAN LIVE TOUR「行進」』開催決定":                  "なとり ONE-MAN LIVE TOUR「行進」",
		"one room party vol.8【山形】（＊FC会員限定ライブ）":                            "one room party vol.8",
		"「ゆーりんち」限定!初の日本武道館公演開催決定!":                                        "",
	}
	for in, want := range cases {
		if got := tourIn(in); got != want {
			t.Errorf("tourIn(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestVenueAboveDates(t *testing.T) {
	res := Parse(Input{
		Title: "『ユイカ』TOUR「Anemone」開催決定!", Published: published, Schedule: true, ArtistHints: []string{"『ユイカ』"},
		Text: `09.21
『ユイカ』TOUR「Anemone」開催決定！
2026.09.21
LIVE/EVENT
2027年3月より、『ユイカ』TOUR「Anemone」の開催が決定しました！
<『ユイカ』コメント>
まだまだビッグになるために進化していくので、ぜひAnemoneツアーでお会いしましょう！
本日(14日)より、『ユイカ』TOUR「Anemone」のオフィシャル最速先行がスタートしました！
『ユイカ』TOUR「Anemone」
<埼玉>大宮ソニックシティ
2027年3月13日(土)17:00開場／18:00開演
<大阪>NHK大阪ホール
2027年3月20日(土)17:00開場／18:00開演
2027年3月21日(日)15:00開場／16:00開演
【チケット料金】
全席指定 7,700円(税込)
<ファンクラブ先行>
■受付期間：2026年9月21日(月・祝)21:30〜2026年10月4日(日)23:59`,
	})
	if len(res.Events) != 3 {
		t.Fatalf("events = %+v", res.Events)
	}
	want := []string{"大宮ソニックシティ", "NHK大阪ホール", "NHK大阪ホール"}
	for i, e := range res.Events {
		if e.Venue != want[i] || e.OpenAt == nil || e.StartAt == nil || e.StartAt.Hour-e.OpenAt.Hour != 1 || e.Tour != "『ユイカ』TOUR「Anemone」" {
			t.Errorf("event %d = %+v", i, e)
		}
	}
	if res.Events[0].Prefecture != "埼玉" {
		t.Errorf("pref = %q", res.Events[0].Prefecture)
	}
	var fc *Round
	for i := range res.Rounds {
		if res.Rounds[i].Name == "ファンクラブ先行" {
			fc = &res.Rounds[i]
		}
	}
	if fc == nil || fc.OpensAt == nil || fc.ClosesAt == nil || fc.ClosesAt.Date.String() != "2026-10-04" {
		t.Errorf("rounds = %+v", res.Rounds)
	}
}

// A page that names a hall above its dates, as an overseas show does with
// "会場：" then "日時：", and writes the times as "開場/17:30・開演/19:00".
func TestVenueAboveDatesAndSlashTimes(t *testing.T) {
	res := Parse(Input{
		Title:     "ASIA TOUR 2026",
		Published: published,
		Text: `【公演情報】
会場：KSPO DOME
日時：
2026年8月8日(土) 開場/17:30・開演/19:00 (現地時間)
2026年8月9日(日) 開場/17:30・開演/19:00 (現地時間)`,
	})
	if len(res.Events) != 2 {
		t.Fatalf("events = %+v", res.Events)
	}
	for _, e := range res.Events {
		if e.Venue != "KSPO DOME" || clock(e.OpenAt) != "17:30" || clock(e.StartAt) != "19:00" {
			t.Errorf("event = %+v open=%s start=%s", e, clock(e.OpenAt), clock(e.StartAt))
		}
	}
}

// A tour list that names each stop's hall on its own line: the dates under
// it are that hall's.
func TestTourListVenueLine(t *testing.T) {
	res := Parse(Input{
		Title:     "ASIA TOUR 2026",
		Published: published,
		Text: `▼ツアー日程
・ソウル / KSPO DOME
2026年8月8日(土)・9日(日)
・台北 / Taipei Arena
2026年8月29日(土)・30日(日)`,
	})
	if len(res.Events) != 4 {
		t.Fatalf("events = %+v", res.Events)
	}
	want := []string{"KSPO DOME", "KSPO DOME", "Taipei Arena", "Taipei Arena"}
	for i, e := range res.Events {
		if e.Venue != want[i] {
			t.Errorf("event %d venue = %q, want %q", i, e.Venue, want[i])
		}
	}
}

// The goods block of a tour page: pickup days and sales hours are dated
// lines that look like shows, and a 12-hour clock is not a show time.
func TestGoodsWindowsAreNotShows(t *testing.T) {
	res := Parse(Input{
		Title:     "ASIA TOUR 2026",
		Published: published,
		Text: `【会場販売情報】
■ 台北公演（Taipei Arena）
予約販売期間：
7月31日(金) 12:00 PM 〜 8月14日(金) 11:59 PM (TST)
受け取り日程：
8月27日(金)・28日(土)・29日(日) 11:00 AM 〜 9:00 PM
会場販売時間：
8月28日(土)・29日(日)
・11:00 AM 〜 2:00 PM ※チケットをお持ちの方のみ
【公演情報】
会場：Taipei Arena
日時：
2026年8月29日(土) 開場/17:00・開演/18:00 (現地時間)`,
	})
	if len(res.Events) != 1 {
		t.Fatalf("events = %+v", res.Events)
	}
	e := res.Events[0]
	if e.Date.String() != "2026-08-29" || e.Venue != "Taipei Arena" || clock(e.StartAt) != "18:00" {
		t.Errorf("event = %+v start=%s", e, clock(e.StartAt))
	}
}

// A schedule page of an artist: a dated line is a show, but the goods
// block under it is not.
func TestScheduleGoodsBlock(t *testing.T) {
	res := Parse(Input{
		Title:     "ASIA TOUR 2026",
		Published: published,
		Schedule:  true,
		Text: `2026.08.08(sat)
18:00 / 19:00
KSPO DOME
【グッズ販売・CD/DVD販売】
■事前予約グッズ会場受取
＜受け取り場所＞
KSPO DOME
＜受け取り日程＞
・8月7日(金) 2:00 PM 〜 8:00 PM
・8月8日(土) 12:00 PM 〜 9:30 PM`,
	})
	if len(res.Events) != 1 {
		t.Fatalf("events = %+v", res.Events)
	}
	e := res.Events[0]
	if e.Date.String() != "2026-08-08" || e.Venue != "KSPO DOME" || clock(e.OpenAt) != "18:00" || clock(e.StartAt) != "19:00" {
		t.Errorf("event = %+v", e)
	}
}

// A festival page: the festival's own dates are several, the artist plays
// one of them, and the page says which ("★…は、8月6日(土)に出演します。").
func TestFestivalAppearanceDay(t *testing.T) {
	res := Parse(Input{
		Title:     "ROCK IN JAPAN FESTIVAL 2022",
		Published: published,
		Schedule:  true,
		Text: `ROCK IN JAPAN FESTIVAL 2022
2022.08.06(土) 千葉県 千葉市蘇我スポーツ公園
■チケット・公演情報
★YOASOBIは、8月6日(土)に出演します。
【公演概要】
開催日:2022年8月6日(土)・7日(日)/11日(木・祝)・12日(金)・13日(土)
会場:千葉市蘇我スポーツ公園`,
	})
	if len(res.Events) != 1 {
		t.Fatalf("events = %+v", res.Events)
	}
	if e := res.Events[0]; e.Date.String() != "2022-08-06" || e.Venue != "千葉市蘇我スポーツ公園" {
		t.Errorf("event = %+v", e)
	}
}

// "▪️会場：" on a line of its own, the hall's name under it.
func TestVenueLabelOnItsOwnLine(t *testing.T) {
	res := Parse(Input{
		Title:     "COUNTDOWN JAPAN 26/27",
		Published: published,
		Schedule:  true,
		Text: `2026.12.29(tue)
▪️会場：
幕張メッセ国際展示場
▪️出演日：
12月29日(火)`,
	})
	if len(res.Events) != 1 {
		t.Fatalf("events = %+v", res.Events)
	}
	if e := res.Events[0]; e.Venue != "幕張メッセ国際展示場" {
		t.Errorf("event = %+v", e)
	}
}

// A news article whose headline says 抽選受付: the headline is not a round's
// name, and the date under it is the day the article was posted.
func TestHeadlineIsNotARound(t *testing.T) {
	res := Parse(Input{
		Title:     "Prema World Tour 日本公演のチケット2次抽選受付決定！",
		Published: published,
		Schedule:  true,
		Text: `Prema World Tour 日本公演のチケット2次抽選受付決定！
Prema World Tour 日本公演のチケット2次抽選受付決定！ 2026.08.10
🎫 Prema World Tourチケット2次抽選受付 ※日本公演のみ
受付期間：8/14(金)12:00～8/23(日)23:59まで`,
	})
	if len(res.Rounds) != 1 {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
	r := res.Rounds[0]
	o, c := r.OpensAt, r.ClosesAt
	if o == nil || c == nil || o.Date.Month != 8 || o.Date.Day != 14 || o.Clock == nil || o.Clock.Hour != 12 ||
		c.Date.Day != 23 || c.Clock == nil || c.Clock.Minute != 59 {
		t.Errorf("round = %+v (%s – %s)", r, moment(o), moment(c))
	}
}

// A week's dates with the English weekday group in front of the hall.
func TestEnglishWeekdayGroupInVenue(t *testing.T) {
	res := Parse(Input{
		Title:     "Prema World Tour",
		Published: published,
		Schedule:  true,
		Text:      `2026/12/10,12,13 (Thu, Sat, Sun)：KYOCERA DOME OSAKA`,
	})
	if len(res.Events) != 3 {
		t.Fatalf("events = %+v", res.Events)
	}
	for _, e := range res.Events {
		if e.Venue != "KYOCERA DOME OSAKA" {
			t.Errorf("%s venue = %q", e.Date, e.Venue)
		}
	}
}

func TestInlineLiveFieldLabels(t *testing.T) {
	text := `【OFFICIAL HIGE DANDISM DOME TOUR 2027-2028】
▼ツアートレーラー
▼公演日時2027年11月13日(土) 開場16:00 / 開演18:00
▼会場福岡・みずほPayPayドーム福岡
▼ツアー特設サイト`
	res := Parse(Input{Schedule: true, Title: "福岡・みずほPayPayドーム福岡", Text: text, Published: published})
	if len(res.Events) != 1 || !strings.Contains(res.Tour, "DOME TOUR 2027-2028") {
		t.Fatal(res)
	}
	e := res.Events[0]
	if e.Date.String() != "2027-11-13" || e.Venue != "みずほPayPayドーム福岡" || e.Prefecture != "福岡" || clock(e.OpenAt) != "16:00" || clock(e.StartAt) != "18:00" {
		t.Fatal(e)
	}
}

func TestSchedulePlaceholderIsNotVenue(t *testing.T) {
	r := Parse(Input{Schedule: true, Title: "DOME TOUR", Text: "2026.12.21\nテキストが入りますテキストが入ります\n2027.11.13(土) 福岡 みずほPayPayドーム福岡", Published: published})
	if len(r.Events) != 1 || r.Events[0].Date.String() != "2027-11-13" {
		t.Fatal(r.Events)
	}
}

func TestTicketTableSeparatesResultFromOpening(t *testing.T) {
	text := `▼チケット受付情報
≪年・月会員先行≫
受付期間：2027年1月28日(木)12:00～2027年2月19日(金)23:59
券売スケジュール
先行名
受付期間
当落発表
W会員先行
2026年12月21日(月)20:00～2027年1月12日(火)23:59
2027年1月27日(水)18:00～
詳細
年月会員
2027年1月28日(木)12:00～2027年2月19日(金)23:59
2027年3月6日(土)18:00～
詳細
電子チケット発券・チケットトレード
4月4日(土)
仙台サンプラザホール`
	r := Parse(Input{Text: text, Schedule: true, Published: published})
	if len(r.Rounds) != 2 || len(r.Events) != 0 {
		t.Fatalf("%+v", r)
	}
	for _, round := range r.Rounds {
		want := []string{"2027-01-28 12:00", "2027-02-19 23:59", "2027-03-06 18:00"}
		if strings.Contains(round.Name, "W会員") {
			want = []string{"2026-12-21 20:00", "2027-01-12 23:59", "2027-01-27 18:00"}
		}
		if moment(round.OpensAt) != want[0] || moment(round.ClosesAt) != want[1] || moment(round.ResultAt) != want[2] {
			t.Fatalf("%+v", round)
		}
	}
}

func TestVaundyTicketSectionAndNotice(t *testing.T) {
	text := `TICKETチケット
指定席
9,900円(税込)
【立見/ステージサイドバック立見についての注意事項】
※会場によっては立ち位置指定でのご観覧となります。
Vaundy JAPAN ARENA TOUR 2027-2028
ぴあ最速抽選先行＜東京公演＞
受付期間
2026年12月28日（月）12:00 〜 2027年1月5日（火）23:59
当落発表・入金期間
2027年1月12日（火）18:00 〜 2027年1月14日（木）23:59
終了した＜東京公演＞チケット先行はこちら
【日本在住の方】Vaundy JAPAN ARENA TOUR 2027-2028
VAWS先行＜東京公演＞ ※受付は終了しました
受付期間
2026年12月21日（月）12:00 〜 2026年12月27日（日）23:59
当落発表・入金期間
2027年1月9日（土）18:00 〜 2027年1月11日（月・祝）23:59`
	r := Parse(Input{Title: "Vaundy JAPAN ARENA TOUR 2027-2028", Text: text, Schedule: true, Published: published})
	if len(r.Rounds) != 2 {
		t.Fatalf("rounds = %+v", r.Rounds)
	}
	pia, vaws := r.Rounds[0], r.Rounds[1]
	if pia.Name != "ぴあ最速抽選先行東京公演" || moment(pia.OpensAt) != "2026-12-28 12:00" || moment(pia.ClosesAt) != "2027-01-05 23:59" || moment(pia.ResultAt) != "2027-01-12 18:00" {
		t.Fatalf("pia = %+v", pia)
	}
	if strings.Contains(vaws.Name, "受付は終了") || moment(vaws.OpensAt) != "2026-12-21 12:00" || moment(vaws.ClosesAt) != "2026-12-27 23:59" || moment(vaws.ResultAt) != "2027-01-09 18:00" {
		t.Fatalf("vaws = %+v", vaws)
	}
}

func TestVaundyNewsAndDetailVenue(t *testing.T) {
	news := `【追加公演VAWS先行受付開始！】Vaundy JAPAN ARENA TOUR 2027-2028 開催決定！
2026/12/21
VAWS先行受付開始！
追加公演詳細
東京・国立代々木競技場 第一体育館
2028年2月11日(金・祝) 開場17:00 / 開演18:00
2028年2月12日(土) 開場15:00 / 開演16:00
VAWS先行
12月21日(月)12:00～12月27日(日)23:59
https://member.vaundy.jp/news/detail/11363
公演詳細
Vaundy JAPAN ARENA TOUR 2027-2028
兵庫・GLION ARENA KOBE
2027年8月14日(土) 開場17:00 / 開演18:00`
	ref := time.Date(2026, 12, 21, 12, 0, 0, 0, domain.Tokyo)
	r := Parse(Input{Title: "【追加公演VAWS先行受付開始！】Vaundy JAPAN ARENA TOUR 2027-2028 開催決定！", Text: news, Schedule: true, Published: ref})
	if len(r.Events) != 3 {
		t.Fatalf("events = %+v", r.Events)
	}
	if len(r.Rounds) != 1 || r.Rounds[0].Name != "VAWS先行" || moment(r.Rounds[0].OpensAt) != "2026-12-21 12:00" || moment(r.Rounds[0].ClosesAt) != "2026-12-27 23:59" {
		t.Fatalf("rounds = %+v", r.Rounds)
	}

	detail := `＜公演詳細＞
Vaundy JAPAN ARENA TOUR 2027-2028
会場 : GLION ARENA KOBE（兵庫県）
日時 : 2027年8月14日(土) 17:00 開場 / 18:00 開演`
	dr := Parse(Input{Title: "GLION ARENA KOBE（兵庫県）", Text: detail, Schedule: true, Published: ref})
	if len(dr.Events) != 1 || dr.Events[0].Prefecture != "兵庫" || dr.Events[0].Venue != "GLION ARENA KOBE" || clock(dr.Events[0].OpenAt) != "17:00" || clock(dr.Events[0].StartAt) != "18:00" {
		t.Fatalf("detail = %+v", dr.Events)
	}

	// Trailing-paren promoter name like iYUMEBANCHI(広島) must not become a venue heading,
	// and 【追加公演】 on a pref・venue heading must still update venueHead.
	mix := `公演詳細
Vaundy JAPAN ARENA TOUR 2027-2028
202710.16土
17:00 / 18:00
広島
広島グリーンアリーナ
iYUMEBANCHI(広島)
202710.17日
15:00 / 16:00
広島
広島グリーンアリーナ
千葉・LaLa arena TOKYO-BAY【追加公演】
2027年12月4日(土) 開場17:00 / 開演18:00`
	mr := Parse(Input{Title: "Vaundy JAPAN ARENA TOUR 2027-2028", Text: mix, Schedule: true, Published: ref})
	if len(mr.Events) != 3 {
		t.Fatalf("mix events = %+v", mr.Events)
	}
	if mr.Events[1].Venue != "広島グリーンアリーナ" || mr.Events[1].Prefecture != "広島" {
		t.Fatalf("promoter poisoned venue: %+v", mr.Events[1])
	}
	if mr.Events[2].Venue != "LaLa arena TOKYO-BAY" || mr.Events[2].Prefecture != "千葉" {
		t.Fatalf("追加公演 venueHead failed: %+v", mr.Events[2])
	}
}

func TestBackNumberDetailAndMultilineTicket(t *testing.T) {
	detail := `one room party vol.8【東京】（＊FC会員限定ライブ）
2027.09.03［fri］
＜会場＞
豊洲PIT
＜出演＞
back numberワンマン`
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	dr := Parse(Input{Title: "one room party vol.8【東京】（＊FC会員限定ライブ）", Text: detail, Schedule: true, Published: ref})
	if len(dr.Events) != 1 || dr.Events[0].Venue != "豊洲PIT" || dr.Events[0].Date.String() != "2027-09-03" {
		t.Fatalf("detail = %+v", dr.Events)
	}

	ticket := `◆チケット情報 ※今後のチケット受付スケジュールは未定です。
FC会員様限定受付（抽選制）
※受付は終了しました
受付期間
2026年11月24日（火）18:00 ～
2026年12月4日（金）18:59
当選発表
2026年12月24日（木）12:00
入金期間
2026年12月24日（木）12:00 ～
2026年12月27日（日）23:59`
	tr := Parse(Input{Title: "back number fanclub tour 2027 one room party vol.8", Text: ticket, Schedule: true, Published: ref})
	if len(tr.Rounds) != 1 {
		t.Fatalf("rounds = %+v", tr.Rounds)
	}
	rd := tr.Rounds[0]
	if moment(rd.OpensAt) != "2026-11-24 18:00" || moment(rd.ClosesAt) != "2026-12-04 18:59" || moment(rd.ResultAt) != "2026-12-24 12:00" {
		t.Fatalf("round = %+v", rd)
	}
}

func TestZutomayoFeaturePageAndPaymentPeriod(t *testing.T) {
	ref := time.Date(2026, 12, 29, 3, 29, 0, 0, domain.Tokyo)
	text := `「文禍伝雷」
10/10(土)・11(日)の会場内での落とし物は、10/14(水)以降に奈良警察署 会計課にお問い合わせください。
奈良警察署 会計課：0742-20-0110
※衛生上の観点から、警察への届け出は貴重品のみとさせていただきます。
参戦心得
ご来場前に必ずご確認ください
2026.10.01vol.1奈良の名巧の声を
お届けします。
最新号：10/9 配信
文禍伝雷 準備通信 vol.1｜10/1(木)
◆宴の小皿料理
■グッズ・チケット
2026年10月10日(土)・10月11日(日)
開場15:30 / 開演17:30
※雨天決行・荒天中止
平城宮跡歴史公園 中央区朝堂院 特設野外会場
〒630-8003
奈良県奈良市佐紀町528-1
10/10(土)
10/11(日)
SOLD OUT
Premium Area
＋¥3,000(TAX inc)
● チケットに関する注意事項
ZUTOMAYO PREMIUM会員限定最速先行
受付期間
6/17(水)21:30〜7/5(日)23:59
当落発表・支払期間
7/8(水)18:00〜7/11(土)23:59
● ZUTOMAYO PREMIUM Member-Exclusive Fastest Pre-sale (Overseas reception)
Application acceptance period
17 June 2026 (Wed) 21:30 to 5 July 2026 (Sun) 23:59 (JST)
ZUTOMAYO PREMIUM会員限定2次先行
受付期間
7/8(水)18:00〜7/12(日)23:59
当落発表・支払期間
7/16(木)18:00〜7/19(日)23:59
● Overseas reception
Application acceptance period
8 July 2026 (Wed) 18:00 to 12 July 2026 (Sun) 23:59 (JST)
一般最速先行
受付期間
7/16(木)18:00〜7/26(日)23:59
当落発表・支払期間
7/30(木)18:00〜8/2(日)23:59
● Overseas reception
Application acceptance period
16 July 2026 (Thu) 18:00 to 26 July 2026 (Sun) 23:59 (JST)
一般発売
発売期間
9/19(土)10:00〜先着
▼キョードーインフォメーション
2026年10月10日(土)・10月11日(日)
「文禍伝雷」祭Area 10:00〜17:30(予定)
名巧シリーズ 抽選販売
10/9(金)20:00〜10/14(水)23:59`

	res := Parse(Input{
		Title:       "LEGACY ZOMBIE LABO 「文禍伝雷」奈良・平城京",
		Text:        text,
		Published:   ref,
		Schedule:    true,
		ArtistHints: []string{"ZUTOMAYO"},
	})
	if len(res.Events) != 2 {
		t.Fatalf("events = %d: %+v", len(res.Events), res.Events)
	}
	wantDates := []string{"2026-10-10", "2026-10-11"}
	for i, e := range res.Events {
		if e.Date.String() != wantDates[i] || clock(e.OpenAt) != "15:30" || clock(e.StartAt) != "17:30" ||
			e.Prefecture != "奈良" || e.Venue != "平城宮跡歴史公園 中央区朝堂院 特設野外会場" || e.Tour != "文禍伝雷" {
			t.Errorf("event[%d] = %+v open=%s start=%s", i, e, clock(e.OpenAt), clock(e.StartAt))
		}
	}
	if len(res.Rounds) != 4 {
		t.Fatalf("rounds = %d: %+v", len(res.Rounds), res.Rounds)
	}
	wantRounds := []struct {
		name    string
		typ     domain.RoundType
		lottery bool
		opens   string
		closes  string
		result  string
	}{
		{"ZUTOMAYO PREMIUM会員限定最速先行", domain.RoundFanClub, true, "2026-06-17 21:30", "2026-07-05 23:59", "2026-07-08 18:00"},
		{"ZUTOMAYO PREMIUM会員限定2次先行", domain.RoundFanClub, true, "2026-07-08 18:00", "2026-07-12 23:59", "2026-07-16 18:00"},
		{"一般最速先行", domain.RoundOfficial, true, "2026-07-16 18:00", "2026-07-26 23:59", "2026-07-30 18:00"},
		{"一般発売", domain.RoundGeneral, false, "2026-09-19 10:00", "-", "-"},
	}
	for i, w := range wantRounds {
		r := res.Rounds[i]
		if r.Name != w.name || r.Type != w.typ || r.Lottery != w.lottery ||
			moment(r.OpensAt) != w.opens || moment(r.ClosesAt) != w.closes || moment(r.ResultAt) != w.result {
			t.Errorf("round[%d] = %+v (%s ~ %s, res %s), want %+v", i, r, moment(r.OpensAt), moment(r.ClosesAt), moment(r.ResultAt), w)
		}
	}
}

func TestExtraDayRepeatedMonth(t *testing.T) {
	ref := time.Date(2026, 10, 1, 12, 0, 0, 0, domain.Tokyo)
	cases := []struct {
		text string
		want []string
	}{
		{
			text: "2026年10月10日(土)・10月11日(日) 奈良 平城宮跡歴史公園",
			want: []string{"2026-10-10", "2026-10-11"},
		},
		{
			text: "2026年12月31日(木)・1月1日(金) 東京 日本武道館",
			want: []string{"2026-12-31", "2027-01-01"},
		},
	}
	for _, tc := range cases {
		res := Parse(Input{Title: "TEST LIVE", Text: tc.text, Published: ref, Schedule: true})
		if len(res.Events) != len(tc.want) {
			t.Fatalf("%q: got %d events: %+v", tc.text, len(res.Events), res.Events)
		}
		for i, w := range tc.want {
			if got := res.Events[i].Date.String(); got != w {
				t.Errorf("%q event[%d] = %s, want %s", tc.text, i, got, w)
			}
		}
	}
}

func TestArchivedYearsAndUSTourDateVenue(t *testing.T) {
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	// Explicit year in title keeps 2022 festival in 2022 and strips 終演(予定).
	kg22 := Parse(Input{
		Title: "音楽と髭達2022-My Home Town-", Published: ref, Schedule: true, ArtistHints: []string{"King Gnu"},
		Text: `日程:8/27(土)開場8:30 開演11:00 終演20:00(予定)
会場:HARD OFF ECO スタジアム新潟(新潟県新潟市中央区長潟570)`,
	})
	if len(kg22.Events) != 1 || kg22.Events[0].Date.String() != "2022-08-27" || kg22.Events[0].Prefecture != "新潟" || kg22.Events[0].Venue != "HARD OFF ECO スタジアム新潟" {
		t.Fatalf("kg22 = %+v", kg22.Events)
	}
	// Undated multi-event tour recovers 2024 from matching weekdays.
	kg24 := Parse(Input{
		Title: "King Gnu Dome Tour「THE GREATEST UNKNOWN」", Published: ref, Schedule: true, ArtistHints: []string{"King Gnu"},
		Text: `1月13日(土)大阪・京セラドーム大阪 開場 15:00 / 開演 17:00
1月14日(日)大阪・京セラドーム大阪 開場 14:00 / 開演 16:00
1月20日(土)名古屋・バンテリンドーム ナゴヤ 開場 15:00 / 開演 17:00`,
	})
	if len(kg24.Events) != 3 {
		t.Fatalf("kg24 len = %d: %+v", len(kg24.Events), kg24.Events)
	}
	for _, e := range kg24.Events {
		if e.Date.Year != 2024 {
			t.Errorf("kg24 expected year 2024, got %s", e.Date)
		}
	}
	// <Date/Venue> switches to secLive.
	us := Parse(Input{
		Title: "King Gnu US TOUR '27", Published: ref, Schedule: true, ArtistHints: []string{"King Gnu"},
		Text: `<Date/Venue>
2027
3/26(Fri) Los Angeles The Wiltern <Open 18:30 / Start 20:00> ※SOLD OUT
3/27(Sat) Los Angeles The Wiltern <Open 18:30 / Start 20:00> ※ADDITIONAL SHOW`,
	})
	if len(us.Events) != 2 || us.Events[0].Date.String() != "2027-03-26" || us.Events[1].Date.String() != "2027-03-27" {
		t.Fatalf("us = %+v", us.Events)
	}
}

func TestHoshinoGenSpaceDateAndEntryPeriod(t *testing.T) {
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	res := Parse(Input{
		Title: "『星野源のオールナイトニッポン in 日本武道館』YELLOW MAGAZINE＋チケット抽選受付",
		Text: `2026 01 15
星野源のオールナイトニッポン in 日本武道館
日程・会場
3月8日(日) 17:00開場／18:00開演
日本武道館
YELLOW MAGAZINE＋チケット抽選受付
●エントリー期間
2026年1月27日(火)27:00〜2026年2月9日(月)23:59
抽選結果発表・入金期間：2026年2月14日(土)15:00〜2026年2月17日(火)23:00`,
		Published: ref, Schedule: true, ArtistHints: []string{"星野源"},
	})
	if len(res.Events) != 1 || res.Events[0].Date.String() != "2026-03-08" {
		t.Fatalf("events = %+v", res.Events)
	}
	if len(res.Rounds) != 1 || moment(res.Rounds[0].OpensAt) != "2026-01-27 27:00" || moment(res.Rounds[0].ClosesAt) != "2026-02-09 23:59" || moment(res.Rounds[0].ResultAt) != "2026-02-14 15:00" {
		t.Fatalf("rounds = %+v", res.Rounds)
	}
}

func TestMiletEndTimeAndTaipeiAfterTicket(t *testing.T) {
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	matsuri := Parse(Input{
		Title: "matsuri '27", Published: ref, Schedule: true, ArtistHints: []string{"milet"},
		Text: `日時:2027年2月13日(土)開演18:00〜終演22:00(予定)
会場:UOB LIVE`,
	})
	if len(matsuri.Events) != 1 || matsuri.Events[0].Venue != "UOB LIVE" {
		t.Fatalf("matsuri = %+v", matsuri.Events)
	}
	asia := Parse(Input{
		Title: "milet Asia Tour 2027", Published: ref, Schedule: true, ArtistHints: []string{"milet"},
		Text: `milet Asia Tour 2027 in Singapore
2027年2月27日(土) シンガポール The Star Theatre
<チケット>
2026年9月18日(金) 12:00よりチケット発売開始!
milet Asia Tour 2027 in Taipei
2027年4月10日(土)、11日(日) 台北 Taipei Arena`,
	})
	if len(asia.Events) != 3 || asia.Events[1].Date.String() != "2027-04-10" || asia.Events[2].Date.String() != "2027-04-11" {
		t.Fatalf("asia = %+v", asia.Events)
	}
}

func TestRyokushakaAndNatoriAndYoasobiCleanups(t *testing.T) {
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	cs := Parse(Input{
		Title: "Cross-stage Vol.4: ももいろクローバーZ × 緑黄色社会", Published: ref, ArtistHints: []string{"緑黄色社会"},
		Text: `<最速先行受付 (チケットぴあ・抽選)>
受付期間:12月22日(火)18:00〜1月4日(月)23:59
【Cross-stage Vol.4: ももいろクローバーZ × 緑黄色社会】
日程:2027年2月20日(土)
時間:OPEN 17:00/START 18:00
会場:豊洲PIT`,
	})
	if len(cs.Rounds) != 1 || moment(cs.Rounds[0].OpensAt) != "2026-12-22 18:00" || moment(cs.Rounds[0].ClosesAt) != "2027-01-04 23:59" {
		t.Fatalf("cross-stage rounds = %+v", cs.Rounds)
	}
	br := Parse(Input{
		Title: "「BARIYOKA ROCK」出演決定!", Published: ref, ArtistHints: []string{"緑黄色社会"},
		Text: `2027年3月28日(日)に福岡国際センターにて開催される「BARIYOKA ROCK」への出演が決定いたしました。
<「BARIYOKA ROCK」オフィシャル最速先行>受付期間:12月25日(金)18:00〜1月5日(月)23:59受付URL:https://eplus.jp/bariyokarock/
【BARIYOKA ROCK】日程:2027年3月28日(日)時間:OPEN 15:00/START 16:00会場:福岡国際センター`,
	})
	if len(br.Rounds) != 1 || moment(br.Rounds[0].OpensAt) != "2026-12-25 18:00" || moment(br.Rounds[0].ClosesAt) != "2027-01-05 23:59" {
		t.Fatalf("bariyoka rounds = %+v", br.Rounds)
	}
	for _, e := range br.Events {
		if strings.Contains(e.Venue, "開催される") {
			t.Fatalf("prose leaked into venue: %+v", e)
		}
	}
	nat := Parse(Input{
		Title: "なとり Zepp TOUR 2027", Published: ref, ArtistHints: []string{"なとり"},
		Text: `【2F指定席が受付対象外となる公演】
2027年7月2日(金)公演
7/1(木)2(金) 東京 Zepp DiverCity(TOKYO)チケットは現在、札幌公演のみ2F後方立見席を販売中です。https://eplus.jp/natori27/`,
	})
	if len(nat.Rounds) != 0 {
		t.Fatalf("fake round kept: %+v", nat.Rounds)
	}
	for _, e := range nat.Events {
		if strings.Contains(e.Venue, "チケット") || strings.Contains(e.Venue, "https://") {
			t.Fatalf("venue trailer leaked: %+v", e)
		}
	}
	yo := Parse(Input{
		Title: "YOASOBI 2027", Published: ref, Schedule: true, ArtistHints: []string{"YOASOBI"},
		Text: `2027年4月17日(土) 会場後日発表予定`,
	})
	if len(yo.Events) != 1 || yo.Events[0].Venue != "" {
		t.Fatalf("TBA placeholder kept as venue: %+v", yo.Events)
	}
}

func TestFujiiKazeHigedanVaundyZutomayoAdoMinamiMGA(t *testing.T) {
	ref := time.Date(2026, 12, 28, 12, 0, 0, 0, domain.Tokyo)
	// Fujii Kaze: 2027/4/14-15 range, <Gocheok Sky Dome> venue header, [整理券受付日程] ignored.
	fk := Parse(Input{
		Title: "Fujii Kaze Prema World Tour", Published: ref, Schedule: true, ArtistHints: []string{"藤井風"},
		Text: `＜Gocheok Sky Dome＞
2027/1/9(Sat)
[整理券受付日程]
2026/12/10(Thu) 18:00〜2026/12/13(Sun) 23:59
▼追加公演
2027/4/14-15 東京ドーム`,
	})
	if len(fk.Events) != 3 {
		t.Fatalf("fk events = %+v", fk.Events)
	}
	if fk.Events[0].Venue != "Gocheok Sky Dome" || fk.Events[1].Date.String() != "2027-04-14" || fk.Events[2].Date.String() != "2027-04-15" || fk.Events[1].Venue != "東京ドーム" {
		t.Fatalf("fk unexpected: %+v", fk.Events)
	}
	// Higedan consecutive bare dates share venue & times.
	hg := Parse(Input{
		Title: "OFFICIAL HIGE DANDISM DOME TOUR 2027-2028", Published: ref, Schedule: true, ArtistHints: []string{"Official髭男dism"},
		Text: `SCHEDULE
2027
11.13SAT
11.14SUN
福岡
みずほPayPayドーム福岡
OPEN / START
16:00 / 18:00`,
	})
	if len(hg.Events) != 2 || hg.Events[0].Venue != "みずほPayPayドーム福岡" || hg.Events[1].Venue != "みずほPayPayドーム福岡" || hg.Events[0].StartAt == nil || hg.Events[1].StartAt == nil {
		t.Fatalf("hg = %+v", hg.Events)
	}
	// Vaundy: NEW badge stripped, VAWS先行受付開始! rejected, NEWS/2026/12/21 updates ref.
	vn := Parse(Input{
		Title: "Vaundy JAPAN ARENA TOUR 2027-2028", Published: ref, Schedule: true, ArtistHints: []string{"Vaundy"},
		Text: `NEWS
2026/12/21
VAWS先行受付開始!
2028年2月11日(金・祝) 東京・国立代々木競技場 第一体育館 NEW
2028年2月12日(土) 東京・国立代々木競技場 第一体育館 NEW`,
	})
	if len(vn.Rounds) != 0 {
		t.Fatalf("vn fake round: %+v", vn.Rounds)
	}
	if len(vn.Events) != 2 || vn.Events[0].Venue != "国立代々木競技場 第一体育館" {
		t.Fatalf("vn events: %+v", vn.Events)
	}
	// Zutomayo wrapped packed line (Iwaki).
	zt := Parse(Input{
		Title: "ZUTOMAYO Hall Tour 2027 「アピクラ電機」", Published: ref, Schedule: true, ArtistHints: []string{"ZUTOMAYO"},
		Text: `02.27SATいわき芸術文化交流館アリオス
アルパイン大ホール福島県OPEN 17:00 / START 18:00キョードー東北022-217-7788`,
	})
	if len(zt.Events) != 1 || zt.Events[0].Date.String() != "2027-02-27" || zt.Events[0].Prefecture != "福島" || zt.Events[0].Venue != "いわき芸術文化交流館アリオス アルパイン大ホール" {
		t.Fatalf("zt = %+v", zt.Events)
	}
	// Ado slash multi-day separator.
	ado := Parse(Input{
		Title: "「Adoの歌ってみたツアー2027」一般発売", Published: ref, Schedule: true, ArtistHints: []string{"Ado"},
		Text: `2027年1月10日(日) / 11日(月・祝)
東京・有明アリーナ`,
	})
	if len(ado.Events) != 2 || ado.Events[0].Date.String() != "2027-01-10" || ado.Events[1].Date.String() != "2027-01-11" {
		t.Fatalf("ado = %+v", ado.Events)
	}
	// Minami: Japan + Asia 12-hour times & recovery after 【チケット詳細】.
	mn := Parse(Input{
		Title: "美波「Timesick Traveler 2027」", Published: ref, Schedule: true, ArtistHints: []string{"美波"},
		Text: `【国内公演日程】
1月23日(土)愛知 / Niterra日本特殊陶業市民会館ビレッジホール
【THANK YOU! SOLD OUT】
OPEN 17:00 / START 18:00
【海外公演日程】
3月5日(金)シンガポール / The Theatre at Mediacorp
OPEN: 7:00PM START: 8:00PM
【チケット詳細】
販売:2026年12月11日(金)12:00~
3月7日(日)バンコク / SiamPic Hall
START: 6:00PM`,
	})
	if len(mn.Events) != 3 {
		t.Fatalf("mn events = %+v", mn.Events)
	}
	if clock(mn.Events[1].OpenAt) != "19:00" || clock(mn.Events[1].StartAt) != "20:00" || clock(mn.Events[2].StartAt) != "18:00" {
		t.Fatalf("mn 12h clocks wrong: %+v", mn.Events)
	}
	// MGA Harmony2: 落選対象例 does not overwrite round window.
	mga := Parse(Input{
		Title: "Mrs. GREEN APPLE on Harmony2", Published: ref, Schedule: true, ArtistHints: []string{"Mrs. GREEN APPLE"},
		Text: `Ticket
CD購入者限定先行
受付期間
2026年12月16日(水)21:00 ~2027年1月5日(火)23:59
当落発表・入金期間
2027年1月23日(土)20:00 ~2027年1月27日(水)23:59
落選対象例:2027年2月20日(土) Kアリーナ横浜`,
	})
	if len(mga.Rounds) != 1 || moment(mga.Rounds[0].OpensAt) != "2026-12-16 21:00" || moment(mga.Rounds[0].ClosesAt) != "2027-01-05 23:59" || moment(mga.Rounds[0].ResultAt) != "2027-01-23 20:00" {
		t.Fatalf("mga = %+v", mga.Rounds)
	}
}

func TestLiveProbeRegressions(t *testing.T) {
	ref := time.Date(2026, 12, 30, 12, 0, 0, 0, domain.Tokyo)

	// MGA Harmony2: doubled ScheduleSchedule after nav Ticket, 5-line show block,
	// and FAQ/inquiry ▼ headers inside Ticket must preserve all rounds.
	mga := Parse(Input{
		Title: "Mrs. GREEN APPLE on Harmony2", Published: ref, Schedule: true, ArtistHints: []string{"Mrs. GREEN APPLE"},
		Text: `Ticket
ScheduleSchedule
2027.
2.20
Sat
神奈川
Kアリーナ横浜
OPEN 16:30 / START 18:00
Ticket
CD購入者限定先行
受付期間
2026年12月16日(水)21:00 ~2027年1月5日(火)23:59
▼Pontaパスに関するよくある質問はこちら
▼Pontaパスに関するお問い合わせはこちら
OFFICIAL FAN CLUB「Ringo Jam」
全会員先行
受付期間
2026年11月11日(水)20:00 ~2026年11月23日(月・祝)23:59`,
	})
	if len(mga.Events) != 1 || mga.Events[0].Date.String() != "2027-02-20" || mga.Events[0].Venue != "Kアリーナ横浜" || clock(mga.Events[0].StartAt) != "18:00" {
		t.Fatalf("mga events = %+v", mga.Events)
	}
	if len(mga.Rounds) != 2 || moment(mga.Rounds[1].OpensAt) != "2026-11-11 20:00" {
		t.Fatalf("mga rounds = %+v", mga.Rounds)
	}

	// Aimer 15th: SOLD OUT stripped from venue, FC限定追加公演 prefix, -TICKET- trailer,
	// word joiner \u2060, -ATTENTION- flushing round before merch store line.
	aimer := Parse(Input{
		Title: "Aimer 15th Anniversary PROJECT NORANEKO", Published: ref, Schedule: true, ArtistHints: []string{"Aimer"},
		Text: `LIVE
2026.11.3（火・祝） SOLD OUT 横浜BUNTAI open 16:30 / start 17:30
FC限定追加公演 2027.1.23（土） SOLD OUT 東京国際フォーラム ホールA open 16:30 / start 17:30 -TICKET- 指定席 ¥9,500（税込）
NIGHT OWLS 二次先行
12月1日（火）18:00〜` + "\u2060" + `12月6日（日）23:59 【受付終了】
NIGHT OWLS 先着
12月12日（土）12:00` + "\u2060" + `〜 【Sold Out】
-ATTENTION-
注意事項
オンラインストア販売開始:2026年11月4日（水）20:00〜`,
	})
	if len(aimer.Events) != 2 {
		t.Fatalf("aimer events = %+v", aimer.Events)
	}
	if aimer.Events[0].Venue != "横浜BUNTAI" || aimer.Events[0].Status != domain.StatusSoldOut {
		t.Fatalf("aimer[0] = %+v", aimer.Events[0])
	}
	if aimer.Events[1].Date.String() != "2027-01-23" || aimer.Events[1].Venue != "東京国際フォーラム ホールA" || aimer.Events[1].Status != domain.StatusSoldOut {
		t.Fatalf("aimer[1] = %+v", aimer.Events[1])
	}
	if len(aimer.Rounds) != 2 || moment(aimer.Rounds[0].ClosesAt) != "2026-12-06 23:59" || moment(aimer.Rounds[1].OpensAt) != "2026-12-12 12:00" {
		t.Fatalf("aimer rounds = %+v", aimer.Rounds)
	}

	// Minami: NEW badge not parsed as venue, 【THANK YOU! SOLD OUT】 keeps times & sets sold_out,
	// Taipei added show recovers after 【チケット詳細】.
	mn := Parse(Input{
		Title: "美波「Timesick Traveler 2027」", Published: ref, Schedule: true, ArtistHints: []string{"美波"},
		Text: `2026.12.19 07:20
NEW
【国内公演日程】
1月23日（土）愛知 / Niterra日本特殊陶業市民会館ビレッジホール
【THANK YOU! SOLD OUT】
OPEN 17:00 / START 18:00
【チケット詳細】
販売:2026年12月11日(金)12:00~
3月21日（日）台北 /` + "\u00a0" + `Taipei Music Center（＊追加公演）
【THANK YOU! SOLD OUT】
START 18:00`,
	})
	if len(mn.Events) != 2 {
		t.Fatalf("mn events = %+v", mn.Events)
	}
	if mn.Events[0].Date.String() != "2027-01-23" || mn.Events[0].Status != domain.StatusSoldOut || clock(mn.Events[0].OpenAt) != "17:00" || clock(mn.Events[0].StartAt) != "18:00" {
		t.Fatalf("mn[0] = %+v", mn.Events[0])
	}
	if mn.Events[1].Date.String() != "2027-03-21" || mn.Events[1].Venue != "台北 / Taipei Music Center" || mn.Events[1].Status != domain.StatusSoldOut {
		t.Fatalf("mn[1] = %+v", mn.Events[1])
	}

	// Fujii Kaze goods numbered-ticket mapping line ignored.
	fk := Parse(Input{
		Title: "Fujii Kaze Prema World Tour", Published: ref, Schedule: true, ArtistHints: []string{"藤井風"},
		Text: `12/10(木)公演：12/3(木)18:00〜
12/19(土)：12/12(土)18:00〜`,
	})
	if len(fk.Events) != 0 {
		t.Fatalf("fk goods mapping emitted events: %+v", fk.Events)
	}

	// Bare article publication date dropped when no event has venue or time.
	ado := Parse(Input{
		Title: "Ado お知らせ", Published: ref, Schedule: true, ArtistHints: []string{"Ado"},
		Text: `2026.12.28
お知らせ本文です。`,
	})
	if len(ado.Events) != 0 {
		t.Fatalf("ado bare dateline emitted events: %+v", ado.Events)
	}

	// Vaundy: slash-separated full-year second date must not match "/ 20" as day 20.
	vn := Parse(Input{
		Title: "Vaundy JAPAN ARENA TOUR 2027-2028", Published: ref, Schedule: true, ArtistHints: []string{"Vaundy"},
		Text: `2027年08月28日(土)／2027年08月29日(日) 愛知・クロコくんホール（旧 日本ガイシホール）`,
	})
	if len(vn.Events) != 2 || vn.Events[0].Date.String() != "2027-08-28" || vn.Events[1].Date.String() != "2027-08-29" || vn.Events[0].Venue != "クロコくんホール(旧 日本ガイシホール)" {
		t.Fatalf("vn slash full-year = %+v", vn.Events)
	}

	// Aimer detail/23: explicit year on left of ~ anchors yearless right side.
	am := Parse(Input{
		Title: "NIGHT OWLS 二次先行", Published: ref, ArtistHints: []string{"Aimer"},
		Text: `▼チケット受付情報
《NIGHT OWLS＜海外会員＞二次先行》
受付期間：2026年9月28日(月)18:00～10月4日(日)23:59`,
	})
	if len(am.Rounds) != 1 || moment(am.Rounds[0].OpensAt) != "2026-09-28 18:00" || moment(am.Rounds[0].ClosesAt) != "2026-10-04 23:59" {
		t.Fatalf("aimer round year = %+v", am.Rounds)
	}

	// MGA FAQ line must not become tour title.
	if got := tourLineIn([]string{"同一の「Harmony CODE」を使用して複数の公演にお申し込みできる場合"}); got != "" {
		t.Fatalf("tourLineIn accepted FAQ line: %q", got)
	}
}

func TestOfficialScheduleTimes(t *testing.T) {
	for _, tt := range []struct{ name, body, want string }{
		{"paired dates", `【日程/会場】
2027年1月10日(日) / 11日(月・祝)
東京・有明アリーナ
2027年1月30日(土) / 31日(日)
大阪・Asueアリーナ大阪
【OPEN/START】
全日程
公演1日目 15:30 / 17:00
公演2日目 14:30 / 16:00`, "01-10 15:30/17:00,01-11 14:30/16:00,01-30 15:30/17:00,01-31 14:30/16:00"},
		{"no extrapolation", `2027年1月10日(日) 東京 有明アリーナ
2027年1月30日(土) 大阪 Asueアリーナ大阪
【OPEN/START】
全日程
公演1日目 15:30 / 17:00
公演2日目 14:30 / 16:00`, "01-10 -/-,01-30 -/-"},
		{"weekday table", `2026/12/10,12,13(Thu,Sat,Sun) KYOCERA DOME OSAKA
開場/開演
木：17:00 / 19:00 土,日：16:00 / 18:00`, "12-10 17:00/19:00,12-12 16:00/18:00,12-13 16:00/18:00"},
		{"English dates with colon", `2026/11/14,15 (Sat, Sun)：MIZUHO PayPay Dome FUKUOKA [Fukuoka]`, "11-14 -/-,11-15 -/-"},
		{"explicit ICT", `2027/5/1(Sat) National Stadium
Opens/Starts
5:00 PM / 7:00 PM [ICT]`, "05-01 19:00/21:00"},
		{"indexed Japanese dates", `4 9月23日(水・祝) 香川県・サンポートホール高松 大ホール(開場16:00開演17:00)
5 9月26日(土) 京都府・ロームシアター京都 メインホール(開場16:00開演17:00)`, "09-23 16:00/17:00,09-26 16:00/17:00"},
		{"split tour table", `2026 7.22 (Wed)
NAGOYA
Zepp Nagoya
SOLD OUT
OPEN 18:00 / START 19:00`, "07-22 18:00/19:00"},
		{"corrected time", `2026
04.25SAT
高知
高知県立県民文化ホール
オレンジホール
【変更後】
open / start
17:30 / 18:00`, "04-25 17:30/18:00"},
		{"artist slot", `2026.12.30(水) 千葉県 幕張メッセ国際展示場
2026.12.31(木) 千葉県 幕張メッセ国際展示場
※緑黄色社会は12月30日(水) 17:35~ EARTH STAGEに出演`, "12-30 -/17:35"},
		{"tweet date", `2026.08.19
TOUR
台北公演
Tweet
シェア
✦ 日時：2026年12月19日（土）
✦ 会場：台北流行音楽センター`, "12-19 -/-"},
		{"same venue repeated evening", `2026年8月1日(土) 神奈川 パシフィコ横浜 開場11:30 開演13:00
2026年8月1日(土) 神奈川 パシフィコ横浜 開場16:30 開演18:00
2026年8月1日(土) 神奈川 パシフィコ横浜 開場16:30 開演18:00`, "08-01 11:30/13:00,08-01 16:30/18:00"},
		{"invalid day and trade deadline", `2026年2月30日(月) 東京 東京ドーム
7/9(木)12:00まで`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := Parse(Input{Title: "LIVE TOUR", ArtistHints: []string{"緑黄色社会"}, Text: tt.body, Schedule: true, Published: published})
			var got []string
			for _, e := range r.Events {
				if strings.HasPrefix(e.Venue, ",") || e.Venue == "" {
					t.Errorf("bad venue: %+v", e)
				}
				got = append(got, e.Date.String()[5:]+" "+clock(e.OpenAt)+"/"+clock(e.StartAt))
			}
			if strings.Join(got, ",") != tt.want {
				t.Errorf("got %v, want %s", got, tt.want)
			}
		})
	}
}

func TestApplicationsAndMerchandise(t *testing.T) {
	r := Parse(Input{Published: published, Title: "なとり ARENA TOUR 2027", Text: `◆オフィシャル2次先行(抽選)
【受付期間】2026年12月23日(水)12:00~2027年1月11日(月・祝)23:59
【当落/入金期間】2027年1月16日(土)12:00~2027年1月19日(火)21:00
お申込みはこちら ⇒ https://eplus.jp/natori27/`})
	if len(r.Rounds) != 1 || moment(r.Rounds[0].ClosesAt) != "2027-01-11 23:59" || moment(r.Rounds[0].ResultAt) != "2027-01-16 12:00" || r.Rounds[0].URL != "https://eplus.jp/natori27/" {
		t.Fatalf("rounds: %+v", r.Rounds)
	}
	r = Parse(Input{Schedule: true, Published: published, Title: "ZUTOMAYO Hall Tour", Text: `2026年10月10日(土) 奈良 平城京 開場16:00 開演17:00
【一般発売】
受付期間 9/26(土)10:00～
抽選販売限定100点
抽選販売
受付期間：10月2日(金)12:00～10月6日(火)23:59
インフォメーション
2026.12.26new
全公演チケット完売のお知らせ`})
	if len(r.Events) != 1 || len(r.Rounds) != 1 || moment(r.Rounds[0].OpensAt) != "2026-09-26 10:00" || r.Rounds[0].ClosesAt != nil {
		t.Fatalf("merch or news leaked: %+v", r)
	}
}

func TestExplicitSalesYearIsNotShiftedToAnOldShow(t *testing.T) {
	r := Parse(Input{Schedule: true, Title: "TOUR 2025", Published: published, Text: `2025年1月9日(木) 東京 東京ドーム
【一般発売】
受付期間 2027年1月10日(日)10:00～`})
	if len(r.Rounds) != 1 || moment(r.Rounds[0].OpensAt) != "2027-01-10 10:00" {
		t.Fatal(r.Rounds)
	}
}

func TestTourStopApplicationsAndDeadlineOnly(t *testing.T) {
	r := Parse(Input{Schedule: true, Title: "Prema World Tour", Published: published, Text: `＜TOKYO DOME＞
2027/4/14,15(Wed,Thu)
開場/開演
17:00 / 19:00
チケット申し込み
チケット最速先行(抽選) ※日本公演のみ
12/21(月) 12:00 〜 2027/1/11(月) 23:59 まで`})
	if len(r.Rounds) != 1 || len(r.Rounds[0].ShowDates) != 2 {
		t.Fatalf("%+v", r.Rounds)
	}
	r = Parse(Input{Title: "「JAPAN JAM 2027」出演決定!", Published: published, Text: "〇チケット第1次抽選先行受付:~12/21(月)16:00まで先行詳細:https://japanjam.jp/"})
	if len(r.Rounds) != 1 || r.Rounds[0].OpensAt != nil || moment(r.Rounds[0].ClosesAt) != "2026-12-21 16:00" {
		t.Fatalf("%+v", r.Rounds)
	}
}
