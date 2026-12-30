package bulletin

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/parser"
)

//go:embed vision.js
var visionScript string

type box struct {
	Text string
	X, Y float64
}

func recognize(ctx context.Context, kind string, data []byte) ([][]box, error) {
	if runtime.GOOS != "darwin" {
		return nil, fmt.Errorf("Vision OCR: %s", runtime.GOOS)
	}
	if kind == "cdj" {
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width > 5000 || cfg.Height > 6000 {
			return nil, errNoMatch
		}
		kind = "png"
	} else if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, errNoMatch
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", visionScript, kind)
	cmd.Stdin = bytes.NewReader(data)
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Vision OCR: %w", err)
	}
	var pages [][]box
	if err = json.Unmarshal(raw, &pages); err != nil {
		return nil, err
	}
	return pages, nil
}

func festival(t task) string {
	switch {
	case strings.Contains(t.a.RawText, "https://countdownjapan.jp/") && strings.Contains(t.a.Title, "COUNTDOWN JAPAN"):
		return "cdj"
	case strings.Contains(t.a.RawText, "https://rsr.wess.co.jp/") && strings.Contains(t.a.Title, "RISING SUN"):
		return "rsr"
	case strings.Contains(t.a.RawText, "https://numbershot.jp/") && strings.Contains(t.a.Title, "NUMBER SHOT"):
		return "ns"
	}
	return ""
}

var (
	graphicLink = regexp.MustCompile(`(?:src|href)="([^"]+)"`)
	tableDate   = regexp.MustCompile(`^(\d{1,2})\.(\d{1,2})(?:\D|$)`)
	tableClock  = regexp.MustCompile(`^(\d{1,2}:[0-5]\d)\s*[～~-]`)
	gateTime    = regexp.MustCompile(`(\d{1,2})日>?\s*(?:開場|Open)\s*(\d{1,2}:\d{2})`) // i18n:ignore Japanese schedule data
)

func (r reader) festival(t task, events []parser.Event) (Result, error) {
	kind, d := festival(t), t.e.Date
	var index, base, needle string
	year := strconv.Itoa(d.Year)
	day := d.Time(domain.Tokyo).Format("0102")
	switch kind {
	case "ns":
		index = "https://numbershot.jp/" + year + "/"
		base = index + "images/"
		needle = "ns" + year + "-timetable.pdf"
	case "rsr":
		index = "https://rsr.wess.co.jp/" + year + "/artists/timetable/"
		base = "https://media.rsr.wess.co.jp/" + year + "/img/artists/timetable/"
		needle = "timetable_" + day + ".pdf"
	case "cdj":
		season := fmt.Sprintf("%02d%02d", d.Year%100, (d.Year+1)%100)
		index = "https://countdownjapan.jp/" + season + "/timetable/"
		base = "https://countdownjapan.s3.amazonaws.com/" + season + "/img/timetable/"
		needle = "/tt_" + day + "_"
	default:
		return Result{}, errNoMatch
	}
	p, err := r.page(index)
	if err != nil {
		return Result{}, err
	}
	var target string
	for _, m := range graphicLink.FindAllStringSubmatch(p.Text, -1) {
		u, ok := trusted(base, m[1])
		if !ok || !strings.Contains(u, needle) {
			continue
		}
		if _, q, has := strings.Cut(m[1], "?"); has && len(q) < 40 {
			u += "?" + q
		}
		if target != "" && target != u {
			return Result{}, errNoMatch
		}
		target = u
	}
	if target == "" {
		return Result{}, fmt.Errorf("%s %w", index, errNoMatch)
	}
	doc, err := r.page(target)
	if err != nil {
		return Result{}, err
	}
	pages, err := recognize(r.ctx, kind, doc.Body)
	if err != nil {
		return Result{}, fmt.Errorf("%s %w", target, err)
	}
	if kind == "cdj" {
		target = index
	}
	return r.readTable(t, events, pages, target)
}

// OCR coordinates use top-left origin. A time is printed directly above
// its own artist. Reject conflicting labels instead of picking the first.
func slot(kind string, rows []box, artist string) string {
	var clock string
	for _, row := range rows {
		if row.Text != artist {
			continue
		}
		for _, b := range rows {
			dx, dy := row.X-b.X, row.Y-b.Y
			if dy < 0.004 || dy > 0.034 {
				continue
			}
			switch kind {
			case "cdj":
				if math.Abs(dx) > 0.075 {
					continue
				}
			case "rsr":
				if dx < 0.018 || dx > 0.079 {
					continue
				}
			case "ns":
				if dx < 0.025 || dx > 0.11 {
					continue
				}
			}
			match := tableClock.FindStringSubmatch(b.Text)
			if match == nil {
				continue
			}
			if clock != "" && clock != match[1] {
				return ""
			}
			clock = match[1]
		}
	}
	return clock
}
func tableDay(rows []box, d domain.Date) bool {
	for _, b := range rows {
		if b.Y > 0.16 {
			continue
		}
		if m := tableDate.FindStringSubmatch(b.Text); m != nil {
			month, _ := strconv.Atoi(m[1])
			day, _ := strconv.Atoi(m[2])
			if month == int(d.Month) && day == d.Day {
				return true
			}
		}
	}
	return false
}
func (r reader) readTable(t task, events []parser.Event, pages [][]box, target string) (Result, error) {
	kind := festival(t)
	var out Result
	var artists []string
	for name := range r.artists {
		if name != t.artist {
			artists = append(artists, name)
		}
	}
	slices.Sort(artists)
	matched := map[domain.Date]bool{}
	complete := true
	for _, rows := range pages {
		for _, event := range events {
			d := event.Date
			if !tableDay(rows, d) {
				continue
			}
			if matched[d] {
				return Result{}, errNoMatch
			}
			matched[d] = true
			if len(rows) < 20 {
				complete = false
			}
			if slot(kind, rows, t.artist) == "" && slices.ContainsFunc(rows, func(b box) bool { return b.Text == t.artist }) {
				complete = false
			}
			if clock := slot(kind, rows, t.artist); clock != "" {
				c := domain.ScheduleCheck{Date: d, Venue: event.Venue, URL: target, FetchedAt: r.now, Start: stamp(d, clock, domain.Tokyo)}
				for _, gate := range gateTime.FindAllStringSubmatch(t.a.RawText, -1) {
					if gate[1] == strconv.Itoa(d.Day) {
						c.Open = stamp(d, gate[2], domain.Tokyo)
					}
				}
				c.Text = fmt.Sprintf("%s | %s | %s %s", t.a.Title, d, clock, t.artist)
				if c.Open != nil {
					c.Text += " | OPEN " + c.Open.Format("15:04")
				}
				if c.Start != nil {
					out.Checks = append(out.Checks, Check{t.a, c})
				}
			}
			for _, name := range artists {
				clock := slot(kind, rows, name)
				if stamp(d, clock, domain.Tokyo) == nil {
					continue
				}
				a := domain.PublicAnnouncement{URL: target, SourceID: r.artists[name], ArtistHints: []string{name}, Title: t.a.Title, Schedule: true, FetchedAt: r.now}
				// Multiple acts can share one PDF and may be on different days.
				a.Anchor = d.String() + "/" + name
				a.RawText = fmt.Sprintf("%s %s %s\n開演 %s", jp(d), event.Prefecture, event.Venue, clock) // i18n:ignore Japanese schedule data
				out.Pages = append(out.Pages, a)
			}
		}
	}
	if len(out.Checks) == 0 {
		return out, fmt.Errorf("%s %w", target, errNoMatch)
	}
	// NUMBER SHOT's artist feed lists both festival dates. Only remove a
	// placeholder after checking both complete daily grids.
	if kind == "ns" && complete && len(matched) == len(events) && len(events) == len(pages) && len(out.Checks) == 1 {
		out.Checks[0].Proof.OnlyAppearance = true
	}
	return out, nil
}
