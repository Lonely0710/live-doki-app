// Package parser extracts shows and ticket rounds from the text of a
// Japanese live announcement.
//
// It reads what the text states and nothing more: a show without a time
// keeps no time, a round without a deadline keeps no deadline, and
// anything ambiguous is reported in Notes for review instead of guessed.
// It understands the common layout of official and news announcements:
//
//	▼ツアー情報
//	"Example TOUR 2027"
//	2月4日(木) 広島 広島LIVE VANQUISH
//	OPEN 17:30 / START 18:30
//	▼チケット情報
//	【オフィシャル最速先行(抽選)】
//	受付期間:10月20日(火)12:00~11月1日(日)23:59
//	当落発表:11月5日(木)18:00
package parser

import (
	"regexp"
	"strings"
	"time"
	"unicode"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
	"livedoki/locales"
)

// Input is one announcement to read.
type Input struct {
	Title       string
	Text        string
	ArtistHints []string
	Published   time.Time
	// Schedule reads the text as an artist's own live schedule: every
	// dated line is a show, and the lines under it give its time and
	// venue (see scheduleLines).
	Schedule bool
	// Locale is the language of the notes the parse writes; "" is the
	// source language, zh-Hans.
	Locale string
}

// Event is a show the text states.
type Event struct {
	Tour       string
	Date       domain.Date
	OpenAt     *domain.Clock
	StartAt    *domain.Clock
	Venue      string
	Prefecture string
	Type       domain.EventType
	Status     domain.Status // "" when the text says nothing
	Notes      []string      // needs review
	Info       []string      // stated facts worth showing, as 振替公演
	TicketURL  string        // a sales page given with the show
	Line       string
}

// Round is a ticket round the text states.
type Round struct {
	Name      string
	Type      domain.RoundType
	Lottery   bool
	ShowDates []domain.Date // Explicit ticket block for one stop of a tour
	OpensAt   *domain.Moment
	ClosesAt  *domain.Moment
	ResultAt  *domain.Moment
	URL       string
	Notes     []string
}

// Result is what one announcement says.
type Result struct {
	Events        []Event
	Rounds        []Round
	Tour          string
	Artists       []string
	ArtistGuessed bool
	Status        domain.Status // stated in the title
	Notes         []string
}

type section int

const (
	secNone section = iota
	secLive
	secTicket
	secOther
)

type roundField int

const (
	rfNone roundField = iota
	rfApply
	rfResult
	rfIgnore
)

var (
	plainHeadRe        = regexp.MustCompile(`^(?:公演|開催)?(?:日程|日時)\s*(?:[・/／&＆]\s*(?:会場|場所))?\s*[:：]?$|^(?i:schedule(?:schedule)?|date\s*[&/]\s*venue)$`)
	ticketHeadRe       = regexp.MustCompile(`^(?i:TICKET(?:チケット|情報)?)\s*[:：]?$`)
	liveHeadRe         = regexp.MustCompile(`^(?:追加)?公演詳細\s*[:：]?$`)
	headerRe           = regexp.MustCompile(`^(?:[▼■◆●★☆□◇]+\s*(.+)|<([^>]{1,50})>|\[([^\]]{1,50})\]|【([^】]{1,50})】|-([A-Z]{4,})-)$`)
	venueLabelRe       = regexp.MustCompile(`^会場\s*:\s*(.*)$`)
	applyLabelRe       = regexp.MustCompile(`^(?:[■◆●・*\-]\s*)?(?:受付|申込|申込み|申し込み|エントリー|抽選受付|応募|発売)期間\s*:?$`)
	resultLabelRe      = regexp.MustCompile(`^(?:[■◆●・*\-]\s*)?(?:当落|当選|抽選結果|結果)(?:発表|確認|通知)(?:[・/／](?:入金|お?支払い?|決済)(?:期間|日時|日)?)?\s*:?$`)
	ignoreRoundLabelRe = regexp.MustCompile(`^(?:[■◆●・*\-]\s*)?(?:入金|支払|支払い|決済|引換|発券)(?:期間|日時|開始|日)\s*:?(.*)$`)
	roundNoteTailRe    = regexp.MustCompile(`\s*※.*$`)
	roundTagRe         = regexp.MustCompile(`^[■◆●・*\-]*\s*【([^】]{1,40})】\s*(.*)$`)
	fieldRe            = regexp.MustCompile(`^[^:]{1,20}:\s*\S`)
	roundAngleRe       = regexp.MustCompile(`^<([^<>]{1,40})>\s*(.*)$`)
	roundKVRe          = regexp.MustCompile(`^[■◆●・*\-]*\s*([^:]{0,40}?(?:先行|一般発売|一般販売|先着販売|抽選販売|抽選受付|プレリザーブ|プレオーダー))\s*(?:受付|日)?\s*:\s*(.*)$`)
	eventRe            = regexp.MustCompile(`^(?:(?:FC|ファンクラブ)限定(?:追加)?公演\s+|追加公演\s+)?(?:(?:日程|日時|公演日時|公演日|開催日時|開催日|振替公演|振替日|DATE|Date)\s*:\s*)?[・■◆●*\-]?\s*(?:(\d{4})\s*[年./-]\s*)?(\d{1,2})\s*[月/.]\s*(\d{1,2})\s*日?\s*(\([^)]{1,8}\))?\s*(.*)$`)
	extraDayRe         = regexp.MustCompile(`^(?:[・,、&/]\s*(?:(\d{4})\s*[年/]\s*)?(?:(\d{1,2})\s*[月/]\s*)?(\d{1,2})\s*日?\s*(\([^)]{1,8}\))?|\s*(\d{1,2})\s*日?\s*(\((?i:[月火水木金土日]|mon|tue|wed|thu|fri|sat|sun)[^)]{0,6}\))|-\s*(\d{1,2})\s*日?\s*(\([^)]{1,8}\))?)\s*`)
	openRe             = regexp.MustCompile(`(?i)(?:OPEN|開場)(?:[/／]|\s*:)?\s*(\d{1,2}\s*(?::|時)\s*\d{0,2})\s*分?\s*(AM|PM)?\b`)
	startRe            = regexp.MustCompile(`(?i)(?:START|開演|スタート)(?:[/／]|\s*:)?\s*(\d{1,2}\s*(?::|時)\s*\d{0,2})\s*分?\s*(AM|PM)?\b`)
	bareTimeRe         = regexp.MustCompile(`(\d{1,2}:\d{2})\s*(?:~|開演|スタート)?`)
	emptyAngleRe       = regexp.MustCompile(`<[\s/~-]*>`)
	bracketRe          = regexp.MustCompile(`【[^】]*】|\[[^\]]*\]|※.*$`)
	urlRe              = regexp.MustCompile(`https?://[^\s"'<>)）]+`)
	momentRe           = regexp.MustCompile(`(?:(\d{4})\s*[年./-]\s*)?(\d{1,2})\s*[月/.]\s*(\d{1,2})\s*日?\s*(\([^)]{1,8}\))?\s*(?:(\d{1,2})\s*(?::|時)\s*(\d{2})?\s*分?)?`)
	dayOnlyRe          = regexp.MustCompile(`^\s*(\d{1,2})\s*日\s*(\([^)]{1,8}\))?\s*(?:(\d{1,2})\s*(?::|時)\s*(\d{2})?)?`)
	timeOnlyRe         = regexp.MustCompile(`^\s*(\d{1,2})\s*(?::|時)\s*(\d{2})?`)
	quoteRe            = regexp.MustCompile(`^(?:「([^「」]+)」|『([^『』]+)』|“([^“”]+)”|"([^"]+)")$`)
	venueHeadRe        = regexp.MustCompile(`^[<＜〈]\s*([^<>＜＞〈〉]{2,5})\s*[>＞〉]\s*(\S.{1,60})$`)
	listVenueRe        = regexp.MustCompile(`^[・•●]\s*([^/／]{1,12})\s*[/／]\s*(\S.{1,60})$`)
	postStampRe        = regexp.MustCompile(`^\d{4}\.\d{1,2}\.\d{1,2}\s+\d{1,2}:\d{2}$`)
	newsBadgeRe        = regexp.MustCompile(`(?i)^new[!！]*$`)
	weekdayLineRe      = regexp.MustCompile(`^[(（]?(?:(?i:sun|mon|tue|wed|thu|fri|sat)[a-z]*\.?|[月火水木金土日](?:[・/][祝休])?)[)）]?$`)
	kagiRe             = regexp.MustCompile(`「([^「」]{3,80})」`)
	tourWordRe         = regexp.MustCompile(`(?i)tour|live|ツアー|ライブ|ライヴ|ワンマン|公演|fes`)
	titleQRe           = regexp.MustCompile(`["“『]([^"”』]{3,80})["”』]`)
	guestRe            = regexp.MustCompile(`ゲスト(?:として|で)?出演`)
)

func (p *state) curTour() string {
	if p.tour != "" {
		return p.tour
	}
	return p.postTour
}

// bracketTour is the name in 「」 of a post's title, if any.
func bracketTour(l string) string {
	if m := kagiRe.FindStringSubmatch(l); m != nil && !momentRe.MatchString(m[1]) {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// guestElsewhere reports whether a schedule page's title announces the
// artist (or one of its members) as a guest at someone else's show, whose
// dates and tour name are the host's, not the artist's.
func guestElsewhere(title string, hints []string) bool {
	if !guestRe.MatchString(title) {
		return false
	}
	for _, h := range hints {
		if h != "" && strings.Contains(title, h) {
			return false // the artist itself is the guest: still its appearance
		}
	}
	return true
}

// tourIn reads a tour's name from a title: the whole name in 「」, as
// "「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」香川公演"; the words of a
// tour before its name, as "なとり ONE-MAN LIVE TOUR「行進」 愛知県芸術劇場…"
// or "RADWIMPS Official Fan Club Tour 2026 “ユーリンチー”"; or a quoted
// name that is a tour's, as "“milet Asia Tour 2027”".
func tourIn(t string) string {
	if m := kagiRe.FindStringSubmatch(t); m != nil && tourWordRe.MatchString(m[1]) {
		return strings.TrimSpace(m[1])
	}
	if loc := kagiTourRe.FindStringSubmatchIndex(t); loc != nil {
		from := loc[2]
		if before := t[:from]; strings.HasSuffix(before, "』") {
			if i := strings.LastIndex(before, "『"); i >= 0 {
				from = i // "『ユイカ』TOUR「Anemone」"
			}
		}
		if s := trimLead(t[from:loc[3]]); len([]rune(s)) <= 80 && !momentRe.MatchString(s) {
			return s
		}
	}
	if m := quotedTourRe.FindStringSubmatch(t); m != nil {
		if q := strings.Trim(m[2], `"“”『』`); tourWordRe.MatchString(q) {
			return q
		}
		if s := trimLead(m[1]); len([]rune(s)) <= 60 && !momentRe.MatchString(s) {
			return s + " " + m[2]
		}
	}
	if m := labelTailRe.FindStringSubmatch(t); m != nil && len([]rune(m[1])) >= 4 {
		return strings.TrimSpace(m[1]) // "one room party vol.8【山形】（＊FC会員限定ライブ）"
	}
	return ""
}

// proseTitle reports whether a title is a sentence about a tour, as
// "…アジアツアーが開催決定!", not the tour's name.
func proseTitle(t string) bool {
	return proseWordRe.MatchString(t) || strings.ContainsAny(t, "。!！")
}

// trimLead drops a label and a date before a tour's name: "【SOLD OUT】",
// "6月27(土)、28日(日)".
func trimLead(s string) string {
	s = leadLabelRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

var (
	labelTailRe  = regexp.MustCompile(`^([^【】「」『』]+?)\s*【[^】]{1,8}】\s*(?:[(（][^)）]*[)）])?$`)
	kagiTourRe   = regexp.MustCompile(`(?i)((?:[^\s、,!！()（）「」『』]+\s+)*[^\s、,!！()（）「」『』]*(?:tour|live|ツアー|ライブ|ライヴ|ワンマン)[^\s「」『』]*(?:\s+[^\s「」『』]+)*?\s*「[^「」]{1,40}」)`)
	quotedTourRe = regexp.MustCompile(`(?i)^([^「」『』“”"]*?(?:tour|live|ツアー|ライブ|ライヴ|ワンマン)[^「」『』“”"]*?)\s*(["“『][^"”』]{2,60}["”』])`)
	leadLabelRe  = regexp.MustCompile(`^(?:\s*【[^】]*】)+|^\d{1,2}\s*[/月][\d/月日()（）火水木金土祝・、,\s]*`)
)

// tourLineIn finds a line naming the tour in a page whose title does not,
// as "Vaundy ASIA ARENA TOUR 2026 "HORO"" under a show titled by its venue:
// a short line with a tour word and a year or quotes, no date and no prose.
func tourLineIn(lines []string) string {
	for _, l := range lines {
		if i := strings.IndexAny(l, "|｜"); i > 0 {
			l = strings.TrimSpace(l[:i]) // a page's title: "… TOUR 2026 | Site"
		}
		if isNote(l) || strings.Contains(l, "ロゴ") || strings.HasSuffix(l, "、") {
			continue
		}
		n := len([]rune(l))
		if n < 8 || n > 80 || !tourWordRe.MatchString(l) || urlRe.MatchString(l) || momentRe.MatchString(l) {
			continue
		}
		if !yearRe.MatchString(l) && !strings.ContainsAny(l, "「“\"『") {
			continue
		}
		if strings.ContainsAny(l, ":：。!！?？") || proseWordRe.MatchString(l) || strings.Contains(l, "場合") || strings.Contains(l, "申込") || strings.Contains(l, "申し込") {
			continue
		}
		if t := tourIn(l); t != "" {
			return t
		}
		return strings.TrimSpace(l)
	}
	return ""
}

var (
	yearRe      = regexp.MustCompile(`20\d\d`)
	proseWordRe = regexp.MustCompile(`(?i)please|apply|詳細|チケット|受付|先行|販売|発売|配信|お知らせ|決定|開催|ご案内|について|グッズ|GOODS|STREAMING|ARCHIVE`)
)

// Parse reads one announcement.
func Parse(in Input) Result {
	title := normalize.Text(in.Title)
	text := normalize.Text(in.Text)
	ref := in.Published
	if ref.IsZero() {
		ref = time.Now()
	}
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	p := &state{ref: ref, title: title, res: Result{Status: statusIn(title)}, schedule: in.Schedule, msgs: locales.In(in.Locale)}
	p.titleMinY, p.titleMaxY = titleYears(title)
	if in.Schedule && guestElsewhere(title, in.ArtistHints) {
		// A member's guest appearance at another artist's show: the dates
		// on the page belong to the host's tour, not to this artist.
		return Result{Artists: clean(in.ArtistHints)}
	}
	if in.Schedule {
		lines = scheduleLines(lines)
		p.sec, p.secType = secLive, domain.TypeLive
	}
	hasHeaders := in.Schedule
	for _, l := range lines {
		if _, ok := header(l); ok {
			hasHeaders = true
			break
		}
	}
	if !hasHeaders && liveWords.MatchString(title) {
		p.sec = secLive
		p.prose = true
	}
	for i := 0; i < len(lines); {
		// Explicit application blocks can occur below an unrelated section.
		if i+1 < len(lines) && !p.sales && (strings.HasPrefix(lines[i], "◆") || lines[i] == "【一般発売】") && (strings.HasPrefix(lines[i+1], "【受付期間】") || strings.HasPrefix(lines[i+1], "受付期間 ")) {
			name := strings.Trim(lines[i], "◆【】 ")
			if bareRoundName(name) && momentRe.MatchString(lines[i+1]) {
				p.flushRound()
				p.round = newRound(name)
				p.roundLine(lines[i+1])
				i += 2
				if i < len(lines) && strings.HasPrefix(lines[i], "【当落/入金期間】") {
					p.roundLine(lines[i])
					i++
				}
				if i < len(lines) && urlRe.MatchString(lines[i]) {
					p.round.URL = urlRe.FindString(lines[i])
					i++
				}
				p.flushRound()
				continue
			}
		}
		if lines[i] == "先行名" {
			if n := p.ticketTable(lines[i:]); n > 0 {
				i += n
				continue
			}
		}
		if p.schedule {
			if lines[i] == "【変更後】" && i+2 < len(lines) && strings.EqualFold(lines[i+1], "open / start") && timePairRe.MatchString(lines[i+2]) {
				i++
				continue
			}
			if lines[i] == "インフォメーション" && len(p.res.Events) > 0 && i+1 < len(lines) && (slashDateLineRe.MatchString(lines[i+1]) || strings.HasSuffix(strings.ToLower(lines[i+1]), "new")) {
				p.flushRound()
				p.sec = secOther
			}
			if saleOfGoods.MatchString(lines[i]) {
				p.flushRound()
				p.sec = secOther
				p.sales = true
			}
			if pref, venue, ok := scheduleVenueHeaderAt(lines[i:]); ok {
				p.flushRound()
				p.sec, p.secType, p.sales = secLive, domain.TypeLive, false
				p.venueHead = [2]string{pref, venue}
				p.block = nil
				i++
				continue
			}
			if p.sec == secOther && liveBlockAt(lines[i:]) {
				p.sec, p.secType, p.sales = secLive, domain.TypeLive, false
			}
			if p.sec == secTicket && !p.sales {
				if liveBlockAt(lines[i:]) || (p.round == nil && p.cleanScheduleShowLine(lines[i])) {
					p.flushRound()
					p.sec, p.secType = secLive, domain.TypeLive
				}
			}
		}
		p.line(lines[i])
		// A local ticket block follows each individual venue's dates.
		if p.schedule && p.round != nil && i > 0 && lines[i-1] == "チケット申し込み" && strings.Contains(lines[i], "※日本公演のみ") && len(p.res.Events) > 0 && p.afterDate <= 6 {
			last := p.res.Events[len(p.res.Events)-1]
			for j := len(p.res.Events) - 1; j >= 0 && p.res.Events[j].Line == last.Line; j-- {
				p.round.ShowDates = append(p.round.ShowDates, p.res.Events[j].Date)
			}
		}
		i++
	}
	p.flushRound()
	if p.schedule {
		p.festivalSlots(lines)
		p.onlyAppearanceDays()
		p.dropBareDates()
	}
	p.dedupEvents()
	if p.schedule {
		for i, l := range lines {
			if l == "【OPEN/START】" {
				p.ordinalTimes(lines[i:])
			}
		}
	}

	res := &p.res
	p.resolveArchivedYear()
	p.roundsBeforeShows()
	if res.Tour == "" && (len(res.Events) > 0 || len(res.Rounds) > 0) {
		res.Tour = tourIn(title)
		if res.Tour == "" && len(res.Events) > 0 && (!tourWordRe.MatchString(title) || proseTitle(title)) {
			res.Tour = tourLineIn(lines)
		}
		if res.Tour == "" {
			if m := titleQRe.FindStringSubmatch(title); m != nil {
				res.Tour = m[1]
			}
		}
		if res.Tour == "" && tourWordRe.MatchString(title) && !proseTitle(title) {
			res.Tour = title
		}
	}
	for i := range res.Events {
		if res.Events[i].Tour == "" {
			res.Events[i].Tour = res.Tour
		}
	}
	switch {
	case len(in.ArtistHints) > 0:
		res.Artists = clean(in.ArtistHints)
	case len(p.performers) > 0:
		res.Artists = p.performers
	default:
		if a := guessArtist(title); a != "" {
			res.Artists = []string{a}
			res.ArtistGuessed = true
		}
	}
	if res.Status != "" {
		for i := range res.Events {
			e := &res.Events[i]
			if e.Status == "" && !strings.Contains(e.Line, "振替") {
				e.Status = res.Status
			}
		}
	}
	if p.prose && len(res.Events) > 0 {
		res.Notes = append(res.Notes, p.msgs.NoteProseDates())
	}
	return *res
}

type state struct {
	ref             time.Time
	sec             section
	secType         domain.EventType
	prose           bool
	tour            string
	block           []int // events since the last time line
	round           *Round
	roundField      roundField
	roundOpenEnd    bool
	explicitMoments map[domain.Date]bool
	performers      []string
	res             Result

	year      int // the year of a "2026年" line above, for the dates under it
	yearMonth int // the month of the first date under it

	title           string           // the announcement's own title
	titleMinY       int              // earliest 4-digit year in title (0 if none)
	titleMaxY       int              // latest 4-digit year in title (0 if none)
	sawExplicitYear bool             // whether any event line stated a 4-digit year
	prevNews        bool             // whether the previous line was literally "NEWS"
	msgs            locales.Messages // the language of the notes
	schedule        bool
	postTour        string        // the tour of a schedule page's post, from its title
	venueHead       [2]string     // prefecture and venue of a "<大阪>NHK大阪ホール" over its dates
	sales           bool          // the lines are a goods block's pickups and sales hours
	appear          []domain.Date // the days a festival's text says the artist plays
	appearNext      bool          // "出演日：" asked for its days
	venueNext       bool          // "会場：" asked for the hall's name
	stamped         bool          // the last line was a post's "2026.10.02 13:00"
	last            []int         // events of the last dated line (schedule)
	afterDate       int           // lines read since the last dated line
	since           int           // lines read since it
}

var (
	liveWords      = regexp.MustCompile(`(?i)ライヴ|ライブ|LIVE|ツアー|TOUR|公演|ワンマン|フェス|FES|イベント|EVENT|出演|開催|日程|スケジュール|SCHEDULE|\bDATE\b|\bVENUE\b`)
	ticketWords    = regexp.MustCompile(`(?i)チケット|TICKET|先行|抽選|受付|一般発売|一般販売|先着|プレイガイド|当落|発売開始`)
	otherWords     = regexp.MustCompile(`(?i)リリース|RELEASE|配信|CD|DVD|Blu-ray|グッズ|GOODS|特典|放送|配布|書籍|プロフィール`)
	ticketURLWords = regexp.MustCompile(`(?i)チケット|TICKET|LivePocket|ぴあ|イープラス|e\+|ローチケ|ローソン|ZAIKO|tiget|teket|購入|予約`)
	festWords      = regexp.MustCompile(`(?i)フェス|FES|対バン|イベント|EVENT`)
	// salesHeadRe and salesLabelRe mark a goods block and its windows —
	// pickup days, sales hours — which pages write under a show's name
	// ("■ 台北公演（Taipei Arena）") and with dates that look like shows.
	salesHeadRe      = regexp.MustCompile(`(?i)グッズ|GOODS|物販|受け取り|受取|販売時間|販売日|販売場所|整理券`)
	salesLabelRe     = regexp.MustCompile(`^(?i)(?:予約)?販売(?:期間|時間|日|場所)|会場販売|オンラインストア|グッズ|物販|受け取り?(?:日程|日時|時間|場所|方法)|受取(?:日程|日時|時間|場所|方法)`)
	ampmRe           = regexp.MustCompile(`(?i)\d{1,2}(?::\d{2})?\s*(?:AM|PM)`)
	openStartWordRe  = regexp.MustCompile(`(?i)OPEN|START|開場|開演`)
	spaceDateLineRe  = regexp.MustCompile(`^(20\d{2})\s+(\d{1,2})\s+(\d{1,2})$`)
	slashDateLineRe  = regexp.MustCompile(`^(20\d{2})[./](\d{1,2})[./](\d{1,2})$`)
	soldOutLineRe    = regexp.MustCompile(`(?i)^【?\s*(?:thank\s+you!?\s*)?sold\s*out\s*】?$`)
	soldOutTagRe     = regexp.MustCompile(`(?i)\b(?:thank\s+you!?\s*)?sold\s*out\b`)
	addedShowNoteRe  = regexp.MustCompile(`(?i)\s*\([^)]*(?:追加公演|振替公演|added\s+show)[^)]*\)`)
	goodsMapRestRe   = regexp.MustCompile(`^(?:公演)?\s*:\s*\d{1,2}[./月]\d{1,2}`)
	showFieldLabelRe = regexp.MustCompile(`^(?:【[^】]+】\s*)?(?:日程|日時|公演日時|公演日|開催日時|開催日|会場|時間)\s*:`)
	roundExampleRe   = regexp.MustCompile(`落選対象例|申込例|申し込み例|1申込目|2申込目|例:`)
	venueTrailerRe   = regexp.MustCompile(`(?i)チケットは|チケット料金|https?://|お問合せ|お問い合わせ|-TICKET-`)
	venueNewTailRe   = regexp.MustCompile(`\s+NEW[!！]*$`)
	angleOnlyRe      = regexp.MustCompile(`^[<＜]([^<>＜＞]{2,50})[>＞]$`)
)

func titleYears(title string) (minY, maxY int) {
	for _, s := range yearRe.FindAllString(title, -1) {
		y := normalize.Atoi(s)
		if minY == 0 || y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}
	return minY, maxY
}

func scheduleVenueHeaderAt(lines []string) (pref, venue string, ok bool) {
	if len(lines) < 2 {
		return "", "", false
	}
	m := angleOnlyRe.FindStringSubmatch(strings.TrimSpace(lines[0]))
	if m == nil {
		return "", "", false
	}
	inner := strings.TrimSpace(m[1])
	if liveWords.MatchString(inner) || ticketWords.MatchString(inner) || otherWords.MatchString(inner) ||
		salesHeadRe.MatchString(inner) || containsAny(inner, "日程", "会場", "時間", "コメント") || isRoundName(inner) || !venueLike(inner) {
		return "", "", false
	}
	for i := 1; i < min(len(lines), 3); i++ {
		if em := eventRe.FindStringSubmatch(lines[i]); em != nil && em[1] != "" {
			p, v := normalize.SplitPrefecture(inner)
			return p, v, true
		}
	}
	return "", "", false
}

func (p *state) cleanScheduleShowLine(l string) bool {
	m := eventRe.FindStringSubmatch(l)
	if m == nil {
		return false
	}
	if m[1] == "" && m[4] == "" {
		return false
	}
	month, day := normalize.Atoi(m[2]), normalize.Atoi(m[3])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	rest := m[5]
	if strings.Contains(rest, "~") || ticketWords.MatchString(rest) || rangeRe.MatchString(rest) ||
		scheduleVolRestRe.MatchString(strings.TrimSpace(rest)) || newsBadgeRe.MatchString(strings.TrimSpace(rest)) {
		return false
	}
	for {
		x := extraDayRe.FindStringSubmatch(rest)
		if x == nil {
			break
		}
		next := rest[len(x[0]):]
		if !validExtraDay(x, day, next) {
			break
		}
		rest = next
	}
	if !openStartWordRe.MatchString(rest) && scheduleProseRestRe.MatchString(strings.TrimSpace(rest)) {
		return false
	}
	venue := cleanVenueFragment(rest)
	return venue != "" && venueLike(strings.Trim(venue, "/ "))
}

func validExtraDay(x []string, firstDay int, next string) bool {
	if (strings.HasPrefix(next, ":") && x[4] == "" && x[6] == "" && x[8] == "") || strings.HasPrefix(next, "時") || strings.HasPrefix(next, "年") {
		return false
	}
	if len(next) > 0 && next[0] >= '0' && next[0] <= '9' {
		return false
	}
	if x[7] != "" {
		if strings.HasPrefix(next, "/") || strings.HasPrefix(next, ".") {
			return false
		}
		ed := normalize.Atoi(x[7])
		return ed > firstDay && ed <= 31
	}
	return true
}

func cleanVenueFragment(rest string) string {
	venue := rest
	venue = endingClock.ReplaceAllString(venue, "")
	venue = timePhraseRe.ReplaceAllString(venue, "")
	venue = endTimePhraseRe.ReplaceAllString(venue, "")
	venue = timeWordRe.ReplaceAllString(venue, "")
	venue = tzNoteRe.ReplaceAllString(venue, "")
	venue = dayListRe.ReplaceAllString(venue, "")
	venue = enDaysRe.ReplaceAllString(venue, "")
	venue = openRe.ReplaceAllString(venue, "")
	venue = startRe.ReplaceAllString(venue, "")
	venue = bareTimeRe.ReplaceAllString(venue, "")
	venue = soldOutTagRe.ReplaceAllString(venue, "")
	venue = addedShowNoteRe.ReplaceAllString(venue, "")
	venue = bracketRe.ReplaceAllString(venue, "")
	venue = emptyAngleRe.ReplaceAllString(venue, "")
	venue = strings.ReplaceAll(venue, "()", "")
	if loc := venueTrailerRe.FindStringIndex(venue); loc != nil {
		venue = venue[:loc[0]]
	}
	venue = strings.Trim(strings.TrimSpace(venue), "/~ :・")
	for _, suf := range []string{" 延期", " 中止", " 公演中止", "公演", "にて開催", "にて"} {
		venue = strings.TrimSpace(strings.TrimSuffix(venue, suf))
	}
	return venue
}

func header(l string) (string, bool) {
	if plainHeadRe.MatchString(l) {
		return "日程", true // "日程・会場" on a line of its own
	}
	if ticketHeadRe.MatchString(l) {
		return "TICKET", true
	}
	if liveHeadRe.MatchString(l) {
		return "公演詳細", true
	}
	m := headerRe.FindStringSubmatch(l)
	if m == nil {
		return "", false
	}
	for _, g := range m[1:] {
		if g != "" {
			return g, true
		}
	}
	return "", false
}

func (p *state) line(l string) {
	p.afterDate++
	if p.schedule && p.sec == secLive && p.dayTimes(l) {
		return
	}
	wasNews := p.prevNews
	p.prevNews = strings.EqualFold(strings.TrimSpace(l), "NEWS")
	if len(p.res.Events) == 0 && len(p.res.Rounds) == 0 {
		if m := spaceDateLineRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			y, mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
			if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
				p.ref = time.Date(y, time.Month(mo), d, 12, 0, 0, 0, domain.Tokyo)
				return
			}
		}
		if wasNews {
			if m := slashDateLineRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				y, mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
				if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
					p.ref = time.Date(y, time.Month(mo), d, 12, 0, 0, 0, domain.Tokyo)
					return
				}
			}
		}
	}
	if m := appearProseRe.FindStringSubmatch(l); p.schedule && m != nil && len(p.res.Events) > 0 {
		// "YOASOBIは、8月6日(土)に出演します。": a festival's other days
		// are not the artist's.
		p.appear = append(p.appear, p.daysIn(m[1])...)
		return
	}

	if p.schedule {
		// A page of posts: "2026.10.02 13:00" over the post's title, as
		// "美波「Timesick Traveler 2027」国内・アジアツアーの開催が決定".
		if p.stamped {
			p.postTour = bracketTour(l)
		}
		p.stamped = postStampRe.MatchString(l)
	}
	if p.round != nil {
		trimmed := strings.TrimSpace(l)
		if applyLabelRe.MatchString(trimmed) || resultLabelRe.MatchString(trimmed) || ignoreRoundLabelRe.MatchString(trimmed) {
			p.roundLine(l)
			return
		}
	}
	if soldOutLineRe.MatchString(strings.TrimSpace(l)) {
		for _, i := range p.last {
			if i < len(p.res.Events) {
				p.res.Events[i].Status = domain.StatusSoldOut
			}
		}
		return
	}
	if h, ok := header(l); ok && p.round != nil && fieldRe.MatchString(h) && p.roundLine(h) {
		return // "■受付期間：9月21日(月・祝)21:30〜" under a round's name
	}
	if h, ok := header(l); ok && !((strings.HasPrefix(l, "【") || strings.HasPrefix(l, "<")) && isRoundName(h)) {
		if h == "会場" {
			p.venueNext = true
			return
		}
		if h == "時間" || h == "開場・開演" {
			p.sec = secLive
			return
		}
		p.flushRound()
		if p.sec == secTicket && (strings.Contains(h, "注意") || strings.Contains(h, "ご注意") || strings.Contains(h, "はこちら") || strings.Contains(h, "お問い合わせ") || strings.Contains(h, "よくある質問") || overseasTicketHeadRe.MatchString(h)) && !otherWords.MatchString(h) && !salesHeadRe.MatchString(h) {
			return // notice, FAQ, or overseas-reception sub-heading inside TICKET keeps us in secTicket
		}
		p.tour, p.block, p.prose, p.last = "", nil, false, nil
		p.sales = salesHeadRe.MatchString(h)
		if !plainHeadRe.MatchString(l) {
			// "日程・会場" under a "<大阪>NHK大阪ホール" keeps it.
			p.venueHead = [2]string{}
		}
		switch {
		case ticketWords.MatchString(h) && !otherWords.MatchString(h):
			p.sec = secTicket
		case p.sales:
			// "＜受け取り日程＞": a goods block's pickup days, not shows,
			// even though the words hold 日程.
			p.sec = secOther
		case liveWords.MatchString(h):
			p.sec = secLive
			p.secType = domain.TypeLive
			if festWords.MatchString(h) {
				p.secType = domain.TypeFestival
			}
		default:
			p.sec = secOther
		}
		return
	}
	if l == "会場" && len(p.last) > 0 {
		first := p.last[0]
		for first > 0 && p.res.Events[first-1].Venue == "" && p.res.Events[first-1].Date.AddDays(1) == p.res.Events[first].Date && p.res.Events[first-1].StartAt != nil {
			first--
			p.last = append(p.last, first)
		}
		p.venueNext = true
		return
	}
	if p.venueLine(l) {
		return
	}
	if p.venueNext {
		// "▪️会場：" over "幕張メッセ国際展示場": the hall of the shows above.
		p.venueNext = false
		pref, venue := normalize.SplitPrefecture(l)
		last := p.last
		if len(last) == 0 && len(p.res.Events) > 0 {
			last = []int{len(p.res.Events) - 1}
		}
		for _, i := range last {
			if i < len(p.res.Events) && p.res.Events[i].Venue == "" {
				p.res.Events[i].setVenue(pref, venue, p.msgs)
			}
		}
		return
	}
	if p.appearNext {
		// "▪️出演日：" over "12月26日(土)": the days the artist plays.
		p.appearNext = false
		p.appear = append(p.appear, p.daysIn(l)...)
		return
	}
	if m := appearRe.FindStringSubmatch(label(l)); p.schedule && m != nil {
		p.appear = append(p.appear, p.daysIn(m[1])...)
		p.appearNext = strings.TrimSpace(m[1]) == ""
		return
	}
	if p.sec == secOther && venueHeadRe.MatchString(l) {
		// "<埼玉>大宮ソニックシティ" after "<『ユイカ』コメント>": the shows again.
		if m := venueHeadRe.FindStringSubmatch(l); normalize.Prefecture(m[1]) != "" {
			p.sec, p.secType = secLive, domain.TypeLive
		}
	}
	if p.sec == secOther {
		return
	}
	if m := venueHeadRe.FindStringSubmatch(l); m != nil {
		if pref := normalize.Prefecture(m[1]); pref != "" && venueLike(m[2]) {
			p.flushRound() // a venue ends the round above it
			p.venueHead = [2]string{pref, strings.TrimSpace(m[2])}
			p.block = nil
			return
		}
	}
	if m := yearLineRe.FindStringSubmatch(l); m != nil {
		p.year, p.yearMonth = normalize.Atoi(m[1]), 0 // "2026年" over the dates
		return
	}
	if name, rest, ok := roundStart(l); ok && !p.headline(l) {
		p.flushRound()
		p.round = newRound(name)
		if rest != "" {
			p.roundLine(rest)
		}
		return
	}
	if bareRoundName(l) && !p.headline(l) {
		// A round's name on a line of its own, its dates below:
		// "ゆーりんち限定最速先行(抽選)" over "受付期間:7月25日(土)21:00~".
		// The page's own headline is never a round, even when it says
		// 抽選受付: the date under it is the day it was posted.
		p.flushRound()
		p.round = newRound(l)
		return
	}
	if p.round != nil && p.roundLine(l) {
		return
	}
	if p.round == nil && salesLabelRe.MatchString(l) {
		// "受け取り日程：" / "会場販売時間：" under a show's name: the
		// dates below are goods pickups or sales hours, not shows.
		p.flushRound()
		p.sales = true
		if !p.schedule {
			p.sec = secOther
		}
		return
	}
	if p.sec == secTicket || (p.sec == secNone && ticketWords.MatchString(l)) {
		// A ticket line outside a round, as "一般発売日:12月5日(土)10:00~".
		if strings.Contains(l, "一般") && strings.Contains(l, "発売") {
			p.flushRound()
			p.round = newRound("一般発売")
			p.roundLine(l)
		}
		return
	}
	if p.sec != secLive {
		return
	}
	if m := quoteRe.FindStringSubmatch(l); m != nil {
		// A whole line in one pair of quotes: "「…」北海道公演 -… 「Ringo Jam」"
		// opens and closes with quotes, but of two pairs.
		p.tour = strings.Join(m[1:], "")
		if p.res.Tour == "" {
			p.res.Tour = p.tour
		}
		p.block = nil
		return
	}
	if names, ok := performers(l); ok {
		p.performers = appendUnique(p.performers, names...)
		return
	}
	if evs, ok := p.eventLine(l); ok {
		allBare := true
		for _, e := range evs {
			if e.Venue != "" || e.StartAt != nil {
				allBare = false
				break
			}
		}
		if allBare && len(p.last) > 0 && p.since == 0 && p.res.Events[p.last[0]].Venue == "" && p.res.Events[p.last[0]].StartAt == nil {
			for _, e := range evs {
				p.last = append(p.last, len(p.res.Events))
				p.res.Events = append(p.res.Events, e)
				p.block = append(p.block, len(p.res.Events)-1)
			}
			p.afterDate = 0
			return
		}
		p.last, p.since, p.afterDate = nil, 0, 0
		for _, e := range evs {
			p.last = append(p.last, len(p.res.Events))
			p.res.Events = append(p.res.Events, e)
			if e.StartAt == nil {
				p.block = append(p.block, len(p.res.Events)-1)
			}
		}
		return
	}
	if p.schedule && p.continuation(l) {
		return
	}
	if p.schedule && !ticketWords.MatchString(l) {
		clean := strings.TrimSpace(bracketRe.ReplaceAllString(l, ""))
		if pref, v := normalize.SplitPrefecture(clean); pref != "" && v != "" && strings.HasPrefix(clean, pref) && venueLike(v) {
			p.venueHead = [2]string{pref, v}
			p.block = nil
			return
		}
	}
	if p.prose {
		if evs := p.proseEvents(l); len(evs) > 0 {
			p.res.Events = append(p.res.Events, evs...)
			return
		}
	}
	if open, start, ok := times(l); ok && len(p.block) > 0 {
		for _, i := range p.block {
			p.res.Events[i].OpenAt, p.res.Events[i].StartAt = open, start
		}
		p.block = nil
		return
	}
	if u := urlRe.FindString(l); u != "" && len(p.res.Events) > 0 && ticketURLWords.MatchString(l) {
		for i := len(p.res.Events) - 1; i >= 0 && p.res.Events[i].TicketURL == ""; i-- {
			if p.res.Events[i].Tour != p.tour {
				break
			}
			p.res.Events[i].TicketURL = u
		}
		return
	}

	if m := listVenueRe.FindStringSubmatch(l); m != nil {
		// "・台北 / Taipei Arena" over the tour's dates: the venue of the
		// shows below, written as a city and a hall on one line.
		if city := strings.TrimSpace(m[1]); len([]rune(city)) <= 12 && !hasDigit(city) {
			if venue := strings.TrimSpace(m[2]); venueLike(venue) {
				p.venueHead = [2]string{normalize.Prefecture(city), venue}
				p.block = nil
			}
		}
	}
}

// venueLine reads "会場：…" and "▪️会場：" over the hall's name, giving it to
// the shows above it, or to the ones below when their dates follow.
func (p *state) venueLine(l string) bool {
	m := venueLabelRe.FindStringSubmatch(label(l))
	if m == nil {
		return false
	}
	v := m[1]
	if strings.TrimSpace(v) == "" {
		p.venueNext = true // "▪️会場：" over the hall's name
		return true
	}
	pref, venue := normalize.SplitPrefecture(strings.TrimSpace(v))
	open := 0
	for _, i := range p.last {
		if i < len(p.res.Events) && p.res.Events[i].Venue == "" {
			open++
		}
	}
	if open == 0 {
		// "会場：KSPO DOME" over "日時：" over the dates: the hall of the
		// shows below, not a second naming of the ones above.
		p.venueHead = [2]string{pref, venue}
		if n := len(p.res.Events); p.afterDate <= 3 && n > 0 && p.res.Events[n-1].Venue == "" {
			// "8月20日(土) 21日(日)" then "会場：東京ドーム".
			p.res.Events[n-1].setVenue(pref, venue, p.msgs)
		}
		return true
	}
	for _, i := range p.last {
		if i < len(p.res.Events) && p.res.Events[i].Venue == "" {
			p.res.Events[i].setVenue(pref, venue, p.msgs)
		}
	}
	return true
}

// label drops a bullet before a field's name, as "▪️会場：".
func label(l string) string {
	return strings.TrimLeft(l, "▪️■◆●☆★・ 　")
}

// appearRe is a festival's "出演日：12月26日(土)": the only day of it the
// artist plays, whatever the festival's own dates are. appearProseRe is
// the same fact in a sentence: "YOASOBIは、8月6日(土)に出演します。".
var (
	appearRe      = regexp.MustCompile(`^出演日\s*[:：]?\s*(.*)$`)
	appearProseRe = regexp.MustCompile(`は、?\s*((?:\d{4}年)?\d{1,2}月\d{1,2}日(?:\([^)]{1,8}\))?)[^。]{0,40}?出演`)
)

// daysIn reads the days of a "12月26日(土)・27日(日)" list.
func (p *state) daysIn(s string) []domain.Date {
	var out []domain.Date
	for _, m := range p.moments(s) {
		out = append(out, m.Date)
	}
	return out
}

// onlyAppearanceDays keeps the shows of the days the text says the artist
// plays: a festival's other days are not its shows.
func (p *state) onlyAppearanceDays() {
	if len(p.appear) == 0 {
		return
	}
	var keep []Event
	for _, e := range p.res.Events {
		for _, d := range p.appear {
			if d.Month == e.Date.Month && d.Day == e.Date.Day {
				keep = append(keep, e)
				break
			}
		}
	}
	p.res.Events = keep
}

// hasDigit reports whether a string holds an ASCII digit.
func hasDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func (e *Event) setVenue(pref, venue string, msgs locales.Messages) {
	if pref != "" && e.Prefecture == "" {
		e.Prefecture = pref
	}
	venue = venueURLRe.ReplaceAllString(venue, "") // "GLION ARENA KOBE(https://www.totteikobe.jp/)"
	if m := trailingAddrRe.FindStringSubmatch(venue); m != nil {
		if e.Prefecture == "" {
			e.Prefecture = normalize.Prefecture(m[2])
		}
		venue = strings.TrimSpace(venue[:len(venue)-len(m[0])])
	}
	venue = venueNewTailRe.ReplaceAllString(venue, "")
	venue = strings.Join(strings.Fields(strings.Trim(venue, "/|｜ ・…")), " ")
	if venue == "" {
		return
	}
	e.Venue = venue
	var notes []string
	for _, n := range e.Notes {
		if n != msgs.NoteNoVenue() {
			notes = append(notes, n)
		}
	}
	e.Notes = notes
}

func (p *state) eventLine(l string) ([]Event, bool) {
	m := eventRe.FindStringSubmatch(l)
	if m == nil {
		return nil, false
	}
	month, day := normalize.Atoi(m[2]), normalize.Atoi(m[3])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return nil, false
	}
	rest := m[5]
	if closingTime.MatchString(strings.TrimSpace(rest)) || newsBadgeRe.MatchString(strings.TrimSpace(rest)) {
		return nil, false // an information list's date followed by its "new" badge, not a show
	}
	if p.schedule && (strings.HasPrefix(rest, "現在") || strings.HasPrefix(rest, "時点")) {
		return nil, false // "2026年3月3日現在の…": a page's date, not a show
	}
	if p.schedule && rangeRe.MatchString(rest) {
		return nil, false // "2027.01.15(Fri)~2027.05.23(Sun)": a tour's period, not a show
	}
	if p.schedule && scheduleVolRestRe.MatchString(strings.TrimSpace(rest)) {
		return nil, false // "2026.10.01vol.1...": a bulletin/newsletter entry, not a show
	}
	if goodsMapRestRe.MatchString(strings.TrimSpace(rest)) {
		return nil, false // "12/10(木)公演：12/3(木)18:00〜": goods numbered-ticket schedule
	}
	if ampmRe.MatchString(rest) && !openStartWordRe.MatchString(rest) {
		// "8月7日(金) 2:00 PM ~ 8:00 PM": goods or a ticket window, which
		// overseas pages write in a 12-hour clock; shows are 24-hour.
		return nil, false
	}
	if ticketWords.MatchString(rest) && !liveWords.MatchString(rest) && !openStartWordRe.MatchString(rest) {
		return nil, false // "2/4(木)より受付開始" is not a show
	}
	type md struct {
		year, month, day int
		wd               string
	}
	days := []md{{0, month, day, m[4]}}
	for {
		x := extraDayRe.FindStringSubmatch(rest)
		if x == nil {
			break
		}
		next := rest[len(x[0]):]
		if !validExtraDay(x, day, next) {
			break
		}
		var ey, em, ed int
		var ew string
		switch {
		case x[5] != "": // "2/12(水) 13(木)": the weekday tells it is a day
			em, ed, ew = month, normalize.Atoi(x[5]), x[6]
		case x[7] != "": // "2027/4/14-15": day range within the same month
			em, ed, ew = month, normalize.Atoi(x[7]), x[8]
		default:
			if x[1] != "" {
				ey = normalize.Atoi(x[1])
			}
			em = month
			if x[2] != "" {
				em = normalize.Atoi(x[2])
			}
			ed, ew = normalize.Atoi(x[3]), x[4]
		}
		if em < 1 || em > 12 || ed < 1 || ed > 31 {
			break
		}
		days = append(days, md{ey, em, ed, ew})
		rest = next
	}
	if !openStartWordRe.MatchString(rest) && scheduleProseRestRe.MatchString(strings.TrimSpace(rest)) {
		return nil, false // prose sentence starting with a date, not a schedule row
	}
	base := Event{Line: l, Type: p.secType}
	if strings.Contains(l, "振替") {
		base.Info = append(base.Info, "振替公演")
	}
	if base.Type == "" {
		base.Type = domain.TypeLive
	}
	base.Status = statusIn(rest)
	base.OpenAt, base.StartAt, _ = times(rest)
	if base.StartAt == nil && base.OpenAt == nil {
		if t := bareTimeRe.FindStringSubmatch(rest); t != nil {
			if c, ok := normalize.ParseClock(t[1]); ok {
				base.StartAt = &c
			}
		}
	}
	venue := cleanVenueFragment(rest)
	if venue != "" && (notVenueRe.MatchString(strings.Trim(venue, "/ ")) || (p.schedule && !venueLike(strings.Trim(venue, "/ ")))) {
		venue = ""
	}
	pref, v := normalize.SplitPrefecture(venue)
	if v == "" && p.venueHead[1] != "" {
		pref, v = p.venueHead[0], p.venueHead[1] // the "<大阪>NHK大阪ホール" above
	}
	base.setVenue(pref, v, p.msgs)
	if base.Venue == "" {
		base.Notes = append(base.Notes, p.msgs.NoteNoVenue())
	}
	base.Tour = p.curTour()
	var out []Event
	for _, d := range days {
		e := base
		e.Notes = append([]string(nil), base.Notes...)
		e.Info = append([]string(nil), base.Info...)
		var y int
		if d.year != 0 {
			y = d.year
			p.sawExplicitYear = true
			p.year, p.yearMonth = y, d.month
		} else if m[1] != "" {
			y = normalize.Atoi(m[1])
			p.sawExplicitYear = true
			if d.month < month {
				y++ // "2026年12月31日(木)・1月1日(金)"
			}
			p.year, p.yearMonth = y, d.month
		} else if p.year != 0 {
			y = p.underYear(time.Month(d.month), d.day, d.wd)
		} else if p.titleMinY > 0 {
			var wd *time.Weekday
			if w, ok := normalize.Weekday(d.wd); ok {
				wd = &w
			}
			var ok bool
			y, ok = p.titleYear(time.Month(d.month), d.day, wd)
			if !ok {
				e.Notes = append(e.Notes, p.msgs.NoteWeekdayMismatch())
			}
		} else {
			var wd *time.Weekday
			if w, ok := normalize.Weekday(d.wd); ok {
				wd = &w
			}
			var ok bool
			y, ok = normalize.InferYear(time.Month(d.month), d.day, wd, p.ref)
			if !ok {
				e.Notes = append(e.Notes, p.msgs.NoteWeekdayMismatch())
			}
		}
		e.Date = domain.Date{Year: y, Month: time.Month(d.month), Day: d.day}
		if e.Date.Time(domain.Tokyo).Day() != d.day {
			continue
		}
		out = append(out, e)
	}
	return out, true
}

func (p *state) titleYear(month time.Month, day int, wd *time.Weekday) (int, bool) {
	if p.titleMinY == p.titleMaxY {
		d := domain.Date{Year: p.titleMinY, Month: month, Day: day}
		if d.Time(time.UTC).Day() == day && (wd == nil || d.Weekday() == *wd) {
			return p.titleMinY, true
		}
		return p.titleMinY, false
	}
	if p.titleMaxY == p.titleMinY+1 {
		if wd != nil {
			for _, y := range []int{p.titleMinY, p.titleMaxY} {
				d := domain.Date{Year: y, Month: month, Day: day}
				if d.Time(time.UTC).Day() == day && d.Weekday() == *wd {
					return y, true
				}
			}
		} else {
			ref := domain.DateOf(p.ref, domain.Tokyo)
			d0 := domain.Date{Year: p.titleMinY, Month: month, Day: day}
			d1 := domain.Date{Year: p.titleMaxY, Month: month, Day: day}
			diff0 := ref.DaysUntil(d0)
			if diff0 < 0 {
				diff0 = -diff0
			}
			diff1 := ref.DaysUntil(d1)
			if diff1 < 0 {
				diff1 = -diff1
			}
			if diff1 < diff0 {
				return p.titleMaxY, true
			}
			return p.titleMinY, true
		}
	}
	return normalize.InferYear(month, day, wd, p.ref)
}

func (p *state) resolveArchivedYear() {
	if p.sawExplicitYear || p.titleMinY > 0 || len(p.res.Events) == 0 {
		return
	}
	// Multi-event schedule page (e.g. King Gnu Dome/Asia Tour) where no year was stated.
	if p.schedule && len(p.res.Events) >= 2 {
		mismatchNote := p.msgs.NoteWeekdayMismatch()
		var withWD []int
		mismatches := 0
		for i, e := range p.res.Events {
			m := eventRe.FindStringSubmatch(e.Line)
			if m == nil {
				continue
			}
			if _, ok := normalize.Weekday(m[4]); ok {
				withWD = append(withWD, i)
				for _, n := range e.Notes {
					if n == mismatchNote {
						mismatches++
						break
					}
				}
			}
		}
		if len(withWD) >= 2 && mismatches*5 >= len(withWD)*4 {
			for y := p.ref.Year(); y >= p.ref.Year()-5; y-- {
				allMatch := true
				for _, i := range withWD {
					m := eventRe.FindStringSubmatch(p.res.Events[i].Line)
					wd, _ := normalize.Weekday(m[4])
					d := domain.Date{Year: y, Month: p.res.Events[i].Date.Month, Day: p.res.Events[i].Date.Day}
					if d.Time(time.UTC).Day() != d.Day || d.Weekday() != wd {
						allMatch = false
						break
					}
				}
				if allMatch {
					for i := range p.res.Events {
						p.res.Events[i].Date.Year = y
						var keep []string
						for _, n := range p.res.Events[i].Notes {
							if n != mismatchNote {
								keep = append(keep, n)
							}
						}
						p.res.Events[i].Notes = keep
					}
					return
				}
			}
		}
	}
	// Single undated event whose weekday mismatched, anchored by ticket rounds with explicit years.
	if len(p.res.Events) == 1 && len(p.res.Rounds) > 0 {
		mismatchNote := p.msgs.NoteWeekdayMismatch()
		e := &p.res.Events[0]
		hasMismatch := false
		for _, n := range e.Notes {
			if n == mismatchNote {
				hasMismatch = true
				break
			}
		}
		if !hasMismatch {
			return
		}
		m := eventRe.FindStringSubmatch(e.Line)
		if m == nil {
			return
		}
		wd, ok := normalize.Weekday(m[4])
		if !ok {
			return
		}
		maxRY := 0
		for _, r := range p.res.Rounds {
			for _, mo := range []*domain.Moment{r.OpensAt, r.ClosesAt, r.ResultAt} {
				if mo != nil && mo.Date.Year > maxRY {
					maxRY = mo.Date.Year
				}
			}
		}
		if maxRY == 0 {
			return
		}
		for _, y := range []int{maxRY, maxRY + 1} {
			d := domain.Date{Year: y, Month: e.Date.Month, Day: e.Date.Day}
			if d.Time(time.UTC).Day() == d.Day && d.Weekday() == wd {
				e.Date.Year = y
				var keep []string
				for _, n := range e.Notes {
					if n != mismatchNote {
						keep = append(keep, n)
					}
				}
				e.Notes = keep
				return
			}
		}
	}
}

// liveBlockAt reports whether lines begins a dated show block with explicit
// OPEN/START times, used to recover secLive after unrelated headings in a
// schedule page.
func liveBlockAt(lines []string) bool {
	if len(lines) == 0 {
		return false
	}
	m := eventRe.FindStringSubmatch(lines[0])
	if m == nil {
		return false
	}
	month, day := normalize.Atoi(m[2]), normalize.Atoi(m[3])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	rest := m[5]
	trimmed := strings.TrimSpace(rest)
	if newsBadgeRe.MatchString(trimmed) || strings.HasPrefix(rest, "現在") || strings.HasPrefix(rest, "時点") ||
		rangeRe.MatchString(rest) || scheduleVolRestRe.MatchString(trimmed) ||
		(ticketWords.MatchString(rest) && !liveWords.MatchString(rest)) {
		return false
	}
	for {
		x := extraDayRe.FindStringSubmatch(rest)
		if x == nil {
			break
		}
		next := rest[len(x[0]):]
		if !validExtraDay(x, day, next) {
			break
		}
		rest = next
	}
	if !openStartWordRe.MatchString(rest) && scheduleProseRestRe.MatchString(strings.TrimSpace(rest)) {
		return false
	}
	for i := 0; i < min(len(lines), 6); i++ {
		if i > 0 {
			if soldOutLineRe.MatchString(strings.TrimSpace(lines[i])) {
				continue
			}
			if _, ok := header(lines[i]); ok || eventRe.MatchString(lines[i]) {
				break
			}
		}
		if _, _, ok := times(lines[i]); ok {
			return true
		}
	}
	return false
}

// underYear is the year of a date written under a "2026年" line: that
// year, or the next once the months wrap around (a tour from November to
// February), as the weekday tells when given.
func (p *state) underYear(month time.Month, day int, wd string) int {
	if p.yearMonth == 0 {
		p.yearMonth = int(month)
	}
	y := p.year
	if int(month) < p.yearMonth {
		y++
	}
	if w, ok := normalize.Weekday(wd); ok {
		for _, c := range []int{y, p.year, p.year + 1} {
			if (domain.Date{Year: c, Month: month, Day: day}).Weekday() == w {
				return c
			}
		}
	}
	return y
}

var (
	proseDateRe  = regexp.MustCompile(`(?:(\d{4})年)?(\d{1,2})月(\d{1,2})日\s*(\([^)]{1,8}\))?`)
	proseVenueRe = regexp.MustCompile(`([^、。,]{2,30}?)(?:にて|で開催|で行われる)`)
)

// proseEvents reads shows from a sentence such as "12月12日(土)に渋谷WWWにて
// ワンマンを開催する". Everything it returns is marked for review.
func (p *state) proseEvents(l string) []Event {
	if !liveWords.MatchString(l) || otherWords.MatchString(l) {
		return nil
	}
	var out []Event
	for _, m := range proseDateRe.FindAllStringSubmatchIndex(l, -1) {
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return l[m[2*i]:m[2*i+1]]
		}
		month, day := normalize.Atoi(g(2)), normalize.Atoi(g(3))
		if month < 1 || month > 12 || day < 1 || day > 31 {
			continue
		}
		e := Event{Line: l, Type: domain.TypeLive, Tour: p.curTour()}
		y := normalize.Atoi(g(1))
		if y == 0 {
			var wd *time.Weekday
			if w, ok := normalize.Weekday(g(4)); ok {
				wd = &w
			}
			y, _ = normalize.InferYear(time.Month(month), day, wd, p.ref)
		}
		e.Date = domain.Date{Year: y, Month: time.Month(month), Day: day}
		rest := strings.TrimPrefix(l[m[1]:], "に")
		if v := proseVenueRe.FindStringSubmatch(rest); v != nil {
			e.Prefecture, e.Venue = normalize.SplitPrefecture(strings.TrimSpace(v[1]))
		} else {
			e.Notes = append(e.Notes, p.msgs.NoteNoVenue())
		}
		e.OpenAt, e.StartAt, _ = times(rest)
		e.Status = statusIn(rest)
		out = append(out, e)
	}
	return out
}

func parseClockAMPM(s, ampm string) (domain.Clock, bool) {
	c, ok := normalize.ParseClock(s)
	if !ok {
		return c, false
	}
	switch strings.ToUpper(ampm) {
	case "PM":
		if c.Hour >= 1 && c.Hour < 12 {
			c.Hour += 12
		}
	case "AM":
		if c.Hour == 12 {
			c.Hour = 0
		}
	}
	return c, true
}

func times(s string) (open, start *domain.Clock, ok bool) {
	if afterStyle(s) {
		// "17:00開場／18:00開演": each time before its word.
		for _, m := range timeWordRe.FindAllStringSubmatch(s, -1) {
			if c, k := normalize.ParseClock(m[1]); k {
				if m[2] == "開場" {
					open, ok = &c, true
				} else {
					start, ok = &c, true
				}
			}
		}
		return
	}
	if m := openRe.FindStringSubmatch(s); m != nil {
		if c, k := parseClockAMPM(m[1], m[2]); k {
			open, ok = &c, true
		}
	}
	if m := startRe.FindStringSubmatch(s); m != nil {
		if c, k := parseClockAMPM(m[1], m[2]); k {
			start, ok = &c, true
		}
	}
	return
}

var (
	clockRe     = regexp.MustCompile(`\d{1,2}(?::\d{2}|時(?:\d{1,2}分)?)`)
	timeWordRe  = regexp.MustCompile(`(\d{1,2}(?::\d{2}|時(?:\d{1,2}分)?))\s*(開場|開演)`)
	wordTimeRe  = regexp.MustCompile(`(?i)(?:OPEN|START|開場|開演|スタート)\s*:?\s*$`)
	wordAfterRe = regexp.MustCompile(`^\s*(?:開場|開演)`)
	// timePhraseRe is a time with its word, as "開場/17:30" or "OPEN 17:30".
	timePhraseRe    = regexp.MustCompile(`(?i)(?:OPEN|START|開場|開演|スタート)(?:[/／]|\s*:)?\s*\d{1,2}\s*(?::|時)\s*\d{0,2}\s*分?\s*(?:AM|PM)?\b`)
	endTimePhraseRe = regexp.MustCompile(`(?i)(?:終演|終了)(?:予定)?\s*(?:\d{1,2}\s*(?::|時)\s*\d{0,2}\s*分?)?\s*(?:[(（]予定[)）])?`)
	// dayListRe is what is left of a festival's dates on a show's line:
	// "/11日(木・祝)・12日(金)" after the day the line starts with.
	dayListRe = regexp.MustCompile(`[／/・]\s*\d{1,2}\s*日(?:[(（][^)）]{1,8}[)）])?(?:\s*[／/・]\s*\d{1,2}\s*日(?:[(（][^)）]{1,8}[)）])?)*`)
	// enDaysRe is a hall's weekday group: "(Thu, Sat, Sun)".
	enDaysRe = regexp.MustCompile(`[(（](?i:mon|tue|wed|thu|fri|sat|sun)[a-z]*\.?(?:\s*[,、・]\s*(?i:mon|tue|wed|thu|fri|sat|sun)[a-z]*\.?)*[)）]`)
	// tzNoteRe is the zone note of an overseas show: "(現地時間)".
	tzNoteRe = regexp.MustCompile(`[(（]\s*(?:現地時間|日本時間|現地時刻|当地时间|現地)\s*[)）]`)
)

// afterStyle reports whether a line's first time is followed by its word,
// as "17:00開場", and not preceded by one, as "開場17:00".
func afterStyle(s string) bool {
	loc := clockRe.FindStringIndex(s)
	return loc != nil && wordAfterRe.MatchString(s[loc[1]:]) && !wordTimeRe.MatchString(s[:loc[0]])
}

func performers(l string) ([]string, bool) {
	for _, k := range []string{"出演者:", "出演:", "LINE UP:", "LINEUP:", "ACT:"} {
		if v, ok := strings.CutPrefix(l, k); ok {
			return splitNames(v), true
		}
	}
	return nil, false
}

func splitNames(v string) []string {
	v = regexp.MustCompile(`\(※[^)]*\)|※.*$`).ReplaceAllString(v, "")
	parts := regexp.MustCompile(`\s*/\s*|、|,\s*`).Split(v, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		low := strings.ToLower(p)
		if p == "" || low == "and more" || low == "and more..." || p == "ほか" || p == "他" || strings.HasPrefix(p, "...") {
			continue
		}
		out = append(out, p)
	}
	return out
}

// Rounds.

var (
	inlinePresale   = regexp.MustCompile(`^[〇○](.{1,85}先行)受付期間:\s*(.+)$`)
	roundWordRe     = regexp.MustCompile(`先行|抽選|一般発売|一般販売|先着|プレリザーブ|プレオーダー|受付`)
	roundExactLblRe = regexp.MustCompile(`^(受付期間|受付|当落発表|当選発表|結果発表|抽選結果発表)$`)
	roundRejectRe   = regexp.MustCompile(`入場整理番号は受付時に抽選|情報は下記をご覧|受付対象外|対象外|受付終了|受付方法|について|ご案内|お問い合わせ|注意事項|ご注意|の公演|となる公演`)
)

func isRoundName(s string) bool {
	return roundWordRe.MatchString(s) && !roundExactLblRe.MatchString(s) && !roundRejectRe.MatchString(s)
}

// roundsBeforeShows puts back a year the ticket dates read past the last
// show: written without a year, "7月25日" in a list published without a
// date reads as next July, but tickets are sold before the show.
func (p *state) roundsBeforeShows() {
	var last domain.Date
	for _, e := range p.res.Events {
		if e.Date.After(last) {
			last = e.Date
		}
	}
	if last.Year == 0 {
		return
	}
	limit := last.AddDays(31) // a deadline may follow a festival's first day
	back := func(m *domain.Moment) {
		if m != nil && p.explicitMoments[m.Date] {
			return
		}
		for i := 0; m != nil && m.Date.After(limit) && i < 3; i++ {
			m.Date = m.Date.AddMonths(-12)
		}
	}
	for i := range p.res.Rounds {
		r := &p.res.Rounds[i]
		back(r.OpensAt)
		back(r.ClosesAt)
		back(r.ResultAt)
	}
}

// headline reports whether a line is the announcement's own title.
func (p *state) headline(l string) bool {
	return p.title != "" && normalize.Key(l) == normalize.Key(p.title)
}

// bareRoundName reports whether a line is only a round's name: short, with
// a round's word and no date.
func bareRoundName(l string) bool {
	limit := 55
	if strings.HasPrefix(l, "○") || strings.HasPrefix(l, "〇") {
		limit = 100
	}
	return len([]rune(l)) <= limit && isRoundName(l) && bareRoundRe.MatchString(l) && !momentRe.MatchString(l) &&
		!strings.ContainsAny(l, ":。、!") && !strings.HasPrefix(l, "受付") && !strings.HasPrefix(l, "終了した") &&
		!strings.Contains(l, "はこちら") && !particleEndRe.MatchString(l) && !bareRoundBadEndRe.MatchString(l)
}

var (
	bareRoundRe       = regexp.MustCompile(`先行|抽選|一般発売|一般販売|先着|プレリザーブ|プレオーダー`)
	bareRoundBadEndRe = regexp.MustCompile(`(?:開始|スタート|決定|お知らせ|ご案内)$`)
	particleEndRe     = regexp.MustCompile(`[をにはがでのてもへと]$`)
)

func roundStart(l string) (name, rest string, ok bool) {
	if m := inlinePresale.FindStringSubmatch(l); m != nil {
		return m[1], m[2], true
	}
	if m := roundTagRe.FindStringSubmatch(l); m != nil && isRoundName(m[1]) {
		return m[1], m[2], true
	}
	if m := roundKVRe.FindStringSubmatch(l); m != nil && isRoundName(m[1]) {
		return m[1], m[2], true
	}
	if m := roundAngleRe.FindStringSubmatch(l); m != nil && isRoundName(m[1]) {
		return m[1], m[2], true // "<オフィシャル最速先行>"
	}
	return "", "", false
}

func newRound(name string) *Round {
	name = roundNoteTailRe.ReplaceAllString(name, "")
	name = strings.NewReplacer("<", "", ">", "", "《", "", "》", "", "〈", "", "〉", "", "≪", "", "≫", "").Replace(name)
	name = strings.TrimLeft(strings.TrimSpace(name), "○〇●◎・*■◆□◇ ")
	r := &Round{Name: strings.Join(strings.Fields(name), " ")}
	low := strings.ToLower(name)
	switch {
	case containsAny(low, "fc", "ファンクラブ", "会員", "モバイル", "fan club"):
		r.Type = domain.RoundFanClub
	case containsAny(low, "オフィシャル", "official", "hp", "公式", "最速"):
		r.Type = domain.RoundOfficial
	case containsAny(low, "プレイガイド", "ぴあ", "イープラス", "e+", "ローチケ", "ローソン", "livepocket", "プレリザーブ"):
		r.Type = domain.RoundPlayguide
	case strings.Contains(low, "一般"):
		r.Type = domain.RoundGeneral
	default:
		r.Type = domain.RoundOther
	}
	r.Lottery = strings.Contains(name, "抽選") || (r.Type != domain.RoundGeneral && !strings.Contains(name, "先着") && strings.Contains(name, "先行"))
	return r
}

func (p *state) flushRound() {
	p.roundField = rfNone
	p.roundOpenEnd = false
	if p.round == nil {
		return
	}
	r := p.round
	p.round = nil
	if r.OpensAt == nil && r.ClosesAt == nil && r.ResultAt == nil && r.URL == "" {
		return
	}
	p.res.Rounds = append(p.res.Rounds, *r)
}

// ticketTable reads a flattened three-column table. Without the column
// headings, the last date of each row looks like another opening time.
func (p *state) ticketTable(lines []string) int {
	if len(lines) < 6 || lines[1] != "受付期間" || lines[2] != "当落発表" {
		return 0
	}
	i := 3
	for i+2 < len(lines) {
		name := lines[i]
		if !bareRoundName(name) && !strings.HasSuffix(name, "会員") {
			break
		}
		open, close, _ := p.span(lines[i+1])
		results := p.moments(lines[i+2])
		if open == nil || close == nil || len(results) != 1 {
			break
		}
		p.flushRound()
		row := newRound(name)
		row.OpensAt, row.ClosesAt, row.ResultAt = open, close, &results[0]
		row.Lottery = true
		// The table can abbreviate 年・月会員先行 to 年月会員.
		// Reuse only a matching name with the identical application window.
		matched := false
		for j := range p.res.Rounds {
			r := &p.res.Rounds[j]
			if r.OpensAt == nil || r.ClosesAt == nil || !r.OpensAt.Equal(*open) || !r.ClosesAt.Equal(*close) {
				continue
			}
			if strings.TrimSuffix(normalize.Key(r.Name), "先行") == strings.TrimSuffix(normalize.Key(name), "先行") {
				r.ResultAt = row.ResultAt
				r.Lottery = true
				matched = true
			}
		}
		if !matched {
			p.res.Rounds = append(p.res.Rounds, *row)
		}
		i += 3
		if i < len(lines) && lines[i] == "詳細" {
			i++
		}
	}
	if i == 3 {
		return 0
	}
	// Later ticket issuance and trade dates are not additional shows.
	p.sec = secTicket
	return i
}

// roundLine reads a line into the current round, reporting whether it was
// about it.
func (p *state) roundLine(l string) bool {
	if openStartWordRe.MatchString(l) {
		p.flushRound()
		return false
	}
	r := p.round
	trimmed := strings.TrimSpace(l)
	if showFieldLabelRe.MatchString(trimmed) {
		p.flushRound()
		return false
	}
	if roundExampleRe.MatchString(trimmed) {
		return true
	}
	if applyLabelRe.MatchString(trimmed) {
		p.roundField = rfApply
		p.roundOpenEnd = false
		return true
	}
	if resultLabelRe.MatchString(trimmed) {
		p.roundField = rfResult
		p.roundOpenEnd = false
		return true
	}
	if ignoreRoundLabelRe.MatchString(trimmed) {
		p.roundField = rfIgnore
		p.roundOpenEnd = false
		return true
	}
	if p.roundField == rfIgnore {
		if len(p.moments(l)) > 0 || strings.HasSuffix(trimmed, "~") {
			return true
		}
		p.roundField = rfNone
		return false
	}
	if p.roundField == rfResult {
		if ms := p.moments(l); len(ms) > 0 {
			r.ResultAt = &ms[0]
			if strings.HasSuffix(trimmed, "~") {
				p.roundField = rfIgnore
			} else {
				p.roundField = rfNone
			}
			return true
		}
		return false
	}
	if p.roundOpenEnd && r.OpensAt != nil && r.ClosesAt == nil {
		p.roundOpenEnd = false
		if pos := momentRe.FindStringIndex(trimmed); pos != nil && pos[0] == 0 {
			if ms := p.moments(l); len(ms) > 0 {
				r.ClosesAt = &ms[0]
				p.roundOpenEnd = false
				p.roundField = rfNone
				return true
			}
		}
	}
	if u := urlRe.FindString(l); u != "" && !momentRe.MatchString(strings.Replace(l, u, "", 1)) {
		if r.URL == "" {
			r.URL = u
		}
		return true
	}
	if containsAny(l, "当落", "当選発表", "結果発表", "抽選結果", "当選結果") {
		if ms := p.moments(l); len(ms) > 0 {
			r.ResultAt = &ms[0]
			if strings.HasSuffix(trimmed, "~") {
				p.roundField = rfIgnore
			}
			return true
		}
		return false
	}
	opens, closes, ms := p.span(l)
	if len(ms) == 0 && opens == nil {
		return false
	}
	switch {
	case opens != nil && closes != nil:
		r.OpensAt, r.ClosesAt = opens, closes
		p.roundOpenEnd = false
		p.roundField = rfNone
	case containsAny(l, "まで", "締切", "〆切", "締め切り") && len(ms) > 0:
		r.ClosesAt = &ms[len(ms)-1]
		p.roundOpenEnd = false
		p.roundField = rfNone
	case opens != nil && (r.OpensAt == nil || (!isNote(l) && !(r.ClosesAt != nil && p.roundField == rfNone && !applyLabelRe.MatchString(trimmed)))):
		r.OpensAt = opens
		p.roundOpenEnd = strings.HasSuffix(trimmed, "~")
		if !p.roundOpenEnd {
			p.roundField = rfNone
		}
	}
	if r.OpensAt != nil && r.ClosesAt != nil && r.ClosesAt.Date.Before(r.OpensAt.Date) && r.ClosesAt.Date.Year < r.OpensAt.Date.Year {
		// "2026/8/20(木)12:00~2025/9/21(日)23:59": a typo in the year
		c := *r.ClosesAt
		for c.Date.Before(r.OpensAt.Date) {
			c.Date = c.Date.AddMonths(12)
		}
		r.ClosesAt = &c
	}
	if u := urlRe.FindString(l); u != "" && r.URL == "" {
		r.URL = u
	}
	return true
}

// isNote reports whether a line is a remark, as "*11/13公演のみの受付となります。".
func isNote(l string) bool {
	return strings.HasPrefix(l, "*") || strings.HasPrefix(l, "※") || strings.HasPrefix(l, "注")
}

// dedupEvents drops a show listed twice in one announcement, as a feed's
// structured dates followed by the same dates in its free text.
func (p *state) dedupEvents() {
	key := func(e Event) string {
		v := strings.NewReplacer(" ", "", "|", "", "・", "").Replace(e.Venue)
		return e.Date.String() + "|" + v
	}
	seen := map[string][]int{}
	var out []Event
next:
	for _, e := range p.res.Events {
		k := key(e)
		for _, i := range seen[k] {
			f := &out[i]
			if f.StartAt != nil && e.StartAt != nil && *f.StartAt != *e.StartAt {
				continue
			}
			if f.StartAt == nil {
				f.StartAt = e.StartAt
			}
			if f.OpenAt == nil {
				f.OpenAt = e.OpenAt
			}
			if f.Prefecture == "" {
				f.Prefecture = e.Prefecture
			}
			if f.TicketURL == "" {
				f.TicketURL = e.TicketURL
			}
			continue next
		}
		seen[k] = append(seen[k], len(out))
		out = append(out, e)
	}
	p.res.Events = out
}

// span reads "A~B" (B may be "8日(日)23:59" or "23:59"), or a single moment.
func (p *state) span(l string) (opens, closes *domain.Moment, all []domain.Moment) {
	left, right, isRange := strings.Cut(l, "~")
	lm := p.moments(left)
	if !isRange {
		if len(lm) > 0 {
			return &lm[0], nil, lm
		}
		return nil, nil, nil
	}
	if len(lm) == 0 {
		if strings.TrimSpace(left) == "" && strings.Contains(right, "まで") {
			if deadlines := p.moments(right); len(deadlines) == 1 {
				return nil, &deadlines[0], deadlines
			}
		}
		return nil, nil, nil
	}
	o := lm[len(lm)-1]
	ref := p.ref
	if yearRe.MatchString(left) {
		ref = o.Date.Time(domain.Tokyo)
	}
	rm := p.momentsWithRef(right, ref)
	all = append(lm, rm...)
	switch {
	case len(rm) > 0:
		return &o, &rm[0], all
	default:
		if m := dayOnlyRe.FindStringSubmatch(right); m != nil {
			d := domain.Date{Year: o.Date.Year, Month: o.Date.Month, Day: normalize.Atoi(m[1])}
			if d.Before(o.Date) {
				d = d.AddMonths(1)
				d.Day = normalize.Atoi(m[1])
			}
			c := domain.Moment{Date: d}
			if m[3] != "" {
				c.Clock = &domain.Clock{Hour: normalize.Atoi(m[3]), Minute: normalize.Atoi(m[4])}
			}
			return &o, &c, append(all, c)
		}
		if m := timeOnlyRe.FindStringSubmatch(right); m != nil {
			c := domain.Moment{Date: o.Date, Clock: &domain.Clock{Hour: normalize.Atoi(m[1]), Minute: normalize.Atoi(m[2])}}
			return &o, &c, append(all, c)
		}
	}
	return &o, nil, all // "10:00~": open-ended
}

func (p *state) moments(s string) []domain.Moment {
	return p.momentsWithRef(s, p.ref)
}

func (p *state) momentsWithRef(s string, ref time.Time) []domain.Moment {
	var out []domain.Moment
	for _, m := range momentRe.FindAllStringSubmatchIndex(s, -1) {
		if m[0] > 0 {
			prev := s[m[0]-1]
			if prev >= '0' && prev <= '9' {
				continue
			}
		}
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return s[m[2*i]:m[2*i+1]]
		}
		month, day := normalize.Atoi(g(2)), normalize.Atoi(g(3))
		if month < 1 || month > 12 || day < 1 || day > 31 {
			continue
		}
		var y int
		if g(1) != "" {
			y = normalize.Atoi(g(1))
		} else {
			var wd *time.Weekday
			if w, ok := normalize.Weekday(g(4)); ok {
				wd = &w
			}
			y, _ = normalize.InferYear(time.Month(month), day, wd, ref)
		}
		mo := domain.Moment{Date: domain.Date{Year: y, Month: time.Month(month), Day: day}}
		if mo.Date.Time(domain.Tokyo).Day() != day {
			continue
		}
		if g(1) != "" {
			if p.explicitMoments == nil {
				p.explicitMoments = map[domain.Date]bool{}
			}
			p.explicitMoments[mo.Date] = true
		}
		if g(5) != "" {
			h, mi := normalize.Atoi(g(5)), normalize.Atoi(g(6))
			if h <= 29 && mi <= 59 {
				mo.Clock = &domain.Clock{Hour: h, Minute: mi}
			}
		}
		out = append(out, mo)
	}
	return out
}

// Helpers.

func statusIn(s string) domain.Status {
	low := strings.ToLower(s)
	switch {
	case containsAny(s, "中止", "開催見合わせ", "公演取りやめ", "開催取りやめ") || strings.Contains(low, "cancel"):
		return domain.StatusCancelled
	case strings.Contains(s, "延期") || strings.Contains(low, "postpone"):
		return domain.StatusPostponed
	case containsAny(low, "sold out", "soldout", "完売", "ソールドアウト", "売り切れ"):
		return domain.StatusSoldOut
	}
	return ""
}

func guessArtist(title string) string {
	for _, sep := range []string{"、", " ", "が", "の"} {
		if a, _, ok := strings.Cut(title, sep); ok {
			if n := len([]rune(a)); n >= 2 && n <= 30 && !liveWords.MatchString(a) {
				return a
			}
			break
		}
	}
	return ""
}

func clean(xs []string) []string {
	var out []string
	for _, x := range xs {
		out = appendUnique(out, splitNames(normalize.Text(x))...)
	}
	return out
}

func appendUnique(xs []string, ys ...string) []string {
	for _, y := range ys {
		dup := false
		for _, x := range xs {
			if normalize.Key(x) == normalize.Key(y) {
				dup = true
				break
			}
		}
		if !dup && y != "" {
			xs = append(xs, y)
		}
	}
	return xs
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

// Schedules.

var (
	yearLineRe           = regexp.MustCompile(`^(\d{4})\s*[年.]?$`)
	packedRe             = regexp.MustCompile(`^(\d{4})(\d{2})\.(\d{2})\s*([日月火水木金土][・祝休]*)?(.*)$`)
	enWeekdayRe          = regexp.MustCompile(`^(\d{4}\s*[./]\s*\d{1,2}\s*[./]\s*\d{1,2}|\d{1,2}\s*[./]\s*\d{1,2})\s*\[?((?i:sun|mon|tue|wed|thu|fri|sat)[a-z]*\.?)\]?(\s|$)`)
	rangeRe              = regexp.MustCompile(`^\s*(?:\([^)]{1,8}\))?\s*(?:(?i:sun|mon|tue|wed|thu|fri|sat)[a-z]*)?\s*[~-]\s*(?:\d{4}\s*[./年]\s*)?\d{1,2}\s*[./月]\s*\d{1,2}`)
	navRe                = regexp.MustCompile(`(?i)^(?:tweet|シェア|venue|back|list|top|news|topics|info|release|media|live|event|live/event|update|more|close|menu|schedule|goods|home|page top|go top|back to list|view more|日本語|english|한국어|中文)(?:\s|/|$)`)
	dayCountRe           = regexp.MustCompile(`\d{1,2}\s*日?\s*\([^)]{1,6}\)`)
	timePairRe           = regexp.MustCompile(`^(?:OPEN\s*/\s*START\s*[:：]?\s*)?(\d{1,2}:\d{2})\s*/\s*(\d{1,2}:\d{2})$`)
	venueURLRe           = regexp.MustCompile(`\s*[(（]\s*https?://[^)）]*[)）]`)
	notVenueRe           = regexp.MustCompile(`(?i)^テキストが入ります|^会場|^NEW[!！]*$|立ち見|着席|SOLD ?OUT|https?:|OPEN|START|開場|開演|終演|終了|後日発表|発表予定|未公表|詳細|MORE|SHARE|お問い合わせ|問合せ|INFO|決定|発表|受付|販売|発売|チケット|TICKET|TOUR|ツアー|公演|presents|配信|放送|はこちら|確認中|未定|TBD|\bTBA\b|[:：]$|[。!?「」『』“”"]|^[(\[].*[)\]]$|^[~-]$|(?:standard|premium|free|vip)\s+area|¥\s*\d|\d\s*円|税込|\btax\b`)
	overseasTicketHeadRe = regexp.MustCompile(`(?i)overseas\s+reception|pre-?sale`)
	scheduleProseRestRe  = regexp.MustCompile(`^(?:の|に|は|を|が|で|から|より|まで|以降)|。$`)
	scheduleVolRestRe    = regexp.MustCompile(`(?i)^vol\.?\s*\d`)
	addressPrefRe        = regexp.MustCompile(`^(北海道|東京都|京都府|大阪府|[^\s]{2,3}県)[^\s]{1,12}[市区町村郡]`)
	trailingAddrRe       = regexp.MustCompile(`\s*[(（]((北海道|東京都|京都府|大阪府|[^\s]{2,3}県)[^)）]*[市区町村郡][^)）]*)[)）]\s*$`)
)

// scheduleLines joins what a site's layout splits over lines, so that each
// show starts on a line of its own: "2022" over "12.17" (a year above the
// day), "2026." over "10.01", "202708.14土" (a packed year), and adds the
// parentheses of English weekdays, as "2021.12.31 Fri".
var (
	packedVenueRe       = regexp.MustCompile(`^(\d{1,2}\.\d{1,2})\(?(MON|TUE|WED|THU|FRI|SAT|SUN)\)?(\S.+?)(北海道|東京都|京都府|大阪府|(?:青森|岩手|宮城|秋田|山形|福島|茨城|栃木|群馬|埼玉|千葉|神奈川|新潟|富山|石川|福井|山梨|長野|岐阜|静岡|愛知|三重|滋賀|兵庫|奈良|和歌山|鳥取|島根|岡山|広島|山口|徳島|香川|愛媛|高知|福岡|佐賀|長崎|熊本|大分|宮崎|鹿児島|沖縄)県)\s*(OPEN\s*\d{1,2}:\d{2}\s*/\s*START\s*\d{1,2}:\d{2})`)
	wrappedPackedHeadRe = regexp.MustCompile(`^\d{1,2}\.\d{1,2}\(?(?:MON|TUE|WED|THU|FRI|SAT|SUN)\)?\S`)
)

// Some inline schedules have no separator between the field and value.
var inlineShowDate = regexp.MustCompile(`^▼公演日時\s*([0-9]{4}年[0-9]{1,2}月[0-9]{1,2}日.*)$`)

func scheduleLines(in []string) []string {
	var out []string
	for i := 0; i < len(in); i++ {
		l := in[i]
		if m := splitScheduleDate.FindStringSubmatch(l); m != nil && i+2 < len(in) && cityHeading.MatchString(in[i+1]) && venueLike(in[i+2]) {
			l = m[1] + "." + m[2] + " " + in[i+2]
			i += 2
		}
		if m := scheduleIndex.FindStringSubmatch(l); m != nil {
			l = m[1]
		}
		if m := festivalRange.FindStringSubmatch(l); m != nil && i+2 < len(in) {
			if a := performerDay.FindStringSubmatch(in[i+2]); a != nil && strings.HasPrefix(in[i+1], "【会場】") {
				l = m[1] + a[1]
			}
		}
		if m := inlineField.FindStringSubmatch(l); m != nil {
			l = m[1] + ":" + m[2]
		}
		if strings.HasPrefix(l, "✦ ") {
			l = strings.TrimSpace(strings.TrimPrefix(l, "✦ "))
		}
		if slashDateLineRe.MatchString(l) && i+1 < len(in) && ((i+2 < len(in) && in[i+2] == "Tweet" && (i == 0 || in[i-1] != "NEWS")) || i > 0 && in[i-1] == in[i+1]) {
			continue
		}
		if m := inlineShowDate.FindStringSubmatch(l); m != nil {
			l = m[1]
			if i+1 < len(in) {
				if v, ok := strings.CutPrefix(in[i+1], "▼会場"); ok && strings.TrimSpace(v) != "" {
					out = append(out, l)
					l = "会場:" + strings.TrimSpace(v)
					i++
				}
			}
		}
		// "■会場:" over the venue: a field's label, not a section.
		if h, ok := header(l); ok && strings.HasSuffix(h, ":") && i+1 < len(in) {
			label := strings.TrimSuffix(h, ":")
			switch {
			case strings.Contains(label, "期間") || dayCountRe.FindAllStringIndex(in[i+1], -1) != nil && len(dayCountRe.FindAllStringIndex(in[i+1], -1)) >= 3:
				i++ // a festival's days: the artist plays one of them
				continue
			case strings.Contains(label, "会場"):
				l = "会場:" + in[i+1]
				i++
			default:
				continue
			}
		}
		if m := packedRe.FindStringSubmatch(l); m != nil {
			l = m[1] + "." + m[2] + "." + m[3]
			if m[4] != "" {
				l += "(" + m[4] + ")"
			}
			l += " " + strings.TrimSpace(m[5])
		}
		// "01.26TUESGCホール有明東京都OPEN 18:00 / START 19:00ホットスタッフ…":
		// date, weekday, venue, prefecture, times and the promoter's phone.
		if wrappedPackedHeadRe.MatchString(l) && !packedVenueRe.MatchString(l) && i+1 < len(in) {
			joined := l + " " + in[i+1]
			if packedVenueRe.MatchString(joined) {
				l = joined
				i++
			}
		}
		if m := packedVenueRe.FindStringSubmatch(l); m != nil {
			l = m[1] + "(" + m[2] + ") " + m[4] + " " + strings.TrimSpace(m[3]) + " " + m[5]
		}
		if m := enWeekdayRe.FindStringSubmatchIndex(l); m != nil {
			l = l[:m[3]] + "(" + l[m[4]:m[5]] + ")" + l[m[6]:]
		}
		out = append(out, strings.TrimSpace(l))
	}
	return out
}

// continuation reads the lines under a dated line of a schedule: its
// times ("17:00 / 18:00"), its prefecture and its venue, each on a line
// of its own. It reports whether the line was one of them.
func (p *state) continuation(l string) bool {
	if len(p.last) == 0 {
		return false
	}
	p.since++
	if p.since > 5 {
		p.last = nil
		return false
	}
	evs := p.res.Events
	if weekdayLineRe.MatchString(l) {
		return true // "SAT" under "03.21"
	}
	if m := timePairRe.FindStringSubmatch(l); m != nil {
		o, ok1 := normalize.ParseClock(m[1])
		s, ok2 := normalize.ParseClock(m[2])
		if ok1 && ok2 {
			for _, i := range p.last {
				if evs[i].StartAt == nil {
					evs[i].OpenAt, evs[i].StartAt = &o, &s
				}
			}
			for _, i := range p.block {
				if evs[i].StartAt == nil {
					evs[i].OpenAt, evs[i].StartAt = &o, &s
				}
			}
			p.block = nil
			return true
		}
	}
	if strings.EqualFold(l, "VENUE") || strings.EqualFold(l, "OPEN / START") {
		return true
	}
	if evs[p.last[0]].Venue != "" {
		if evs[p.last[0]].Prefecture == "" {
			if pref := addressPrefecture(l); pref != "" {
				for _, i := range p.last {
					evs[i].setVenue(pref, "", p.msgs)
				}
				return true
			}
		}
		return false
	}
	if pref := normalize.Prefecture(l); pref != "" && len([]rune(l)) <= 4 {
		for _, i := range p.last {
			evs[i].setVenue(pref, "", p.msgs)
		}
		return true
	}
	if !venueLike(l) {
		return false
	}
	pref, venue := normalize.SplitPrefecture(l)
	for _, i := range p.last {
		evs[i].setVenue(pref, venue, p.msgs)
	}
	return true
}

func venueLike(l string) bool {
	if isNote(l) {
		return false
	}
	n := len([]rune(l))
	if n < 2 || n > 64 || notVenueRe.MatchString(l) || navRe.MatchString(l) || eventRe.MatchString(l) {
		return false
	}
	if sentenceRe.MatchString(l) {
		return false
	}
	digits, letters := 0, 0
	for _, r := range l {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case unicode.IsLetter(r):
			letters++
		}
	}
	return digits*3 < n && letters >= 2
}

// addressPrefecture extracts the prefecture from a street address line
// such as "奈良県奈良市佐紀町528-1".
func addressPrefecture(l string) string {
	if m := addressPrefRe.FindStringSubmatch(l); m != nil {
		return normalize.Prefecture(m[1])
	}
	return ""
}

// sentenceRe matches lines of prose, not names: ending in a period or a
// comma, an English sentence, polite notices, or a fan's guide (参戦心得).
var sentenceRe = regexp.MustCompile(`[.,、，]$|^[A-Z][a-z]+(?: [a-z]+){3,}|心得|注意事項|ご案内|(?i)(?:^|\s)vol\.?\s*\d|ください|下さい|ご確認|お願い`)

// dropBareDates removes the dated lines that are not shows, as the date a
// page was posted: in a schedule where some shows give a venue, a date
// without one is not a show.
func (p *state) dropBareDates() {
	var keep []Event
	for _, e := range p.res.Events {
		if e.Venue != "" || e.StartAt != nil && (openStartWordRe.MatchString(e.Line) || e.OpenAt != nil) || strings.Contains(e.Line, " TBA") {
			keep = append(keep, e)
		}
	}
	if len(keep) > 0 {
		p.res.Events = keep
		return
	}
	for _, e := range p.res.Events {
		if e.OpenAt == nil && e.StartAt == nil && slashDateLineRe.MatchString(strings.TrimSpace(e.Line)) {
			continue
		}
		keep = append(keep, e)
	}
	p.res.Events = keep
}
