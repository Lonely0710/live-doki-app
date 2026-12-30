package bulletin

import (
	"fmt"
	"regexp"
	"strings"

	"livedoki/internal/domain"
)

const (
	tourBase = "https://atarayo-jp.com/contents/tour/"
	filmPage = "https://frieren-filmconcert.com/"
)

var (
	tourLink  = regexp.MustCompile(`^https://atarayo-jp\.com/contents/tour/[a-z0-9_-]*tour\d{4}/?$`)
	tourTitle = regexp.MustCompile(`あたらよ [A-Za-z ]*TOUR \d{4}『[^』]+』`)
	tourRow   = regexp.MustCompile(`(\S{2,4})公演\s*(?:\[[^\]]*公演\]\s*)?［日程］(\d{4}年\d{1,2}月\d{1,2}日)[(（]\w+[)）](?:\s+OPEN (\d{1,2}:\d{2}) / START (\d{1,2}:\d{2}))? ［会場］(.+?)\s+(?:\S{2,4}公演|-)`) // i18n:ignore Japanese tour rows
	filmRow   = regexp.MustCompile(`SCHEDULE 日程 (\d{4}年\d{1,2}月\d{1,2}日)\(.\) 昼公演\s*(\d{1,2}:\d\d) 開場 / (\d{1,2}:\d\d) 開演 夜公演\s*(\d{1,2}:\d\d) 開場 / (\d{1,2}:\d\d) 開演 会場 (.+?) Google map`)     // i18n:ignore Japanese schedule data
)

func (r reader) tours() (Result, error) {
	var res Result
	root, err := r.page("https://atarayo-jp.com/")
	if err != nil {
		return res, err
	}
	seen := map[string]bool{}
	for _, link := range anchorRE.FindAllStringSubmatch(root.Text, -1) {
		u, ok := trusted(tourBase, link[1])
		if !ok || !tourLink.MatchString(u) || seen[u] || len(seen) >= 3 {
			continue
		}
		seen[u] = true
		p, err := r.page(u)
		if err != nil {
			return res, err
		}
		text := flat(p.Text)
		title := tourTitle.FindString(text)
		if title == "" {
			continue
		}
		var lines []string
		for {
			ix := tourRow.FindStringSubmatchIndex(text)
			if ix == nil {
				break
			}
			part := func(n int) string { return text[ix[2*n]:ix[2*n+1]] }
			area := part(1) + " "
			if strings.HasPrefix(part(5), part(1)) {
				area = ""
			}
			lines = append(lines, part(2)+" "+area+part(5))
			if ix[6] >= 0 {
				lines = append(lines, "OPEN "+part(3)+" / START "+part(4))
			}
			text = text[ix[11]:]
		}
		if len(lines) > 0 {
			res.Pages = append(res.Pages, domain.PublicAnnouncement{SourceID: "official-atarayo-news", ArtistHints: []string{"あたらよ"}, Schedule: true, URL: u, Title: title, RawText: strings.Join(lines, "\n"), FetchedAt: r.now})
		}
	}
	if len(seen) > 0 && len(res.Pages) == 0 {
		return res, fmt.Errorf("%s %w", tourBase, errNoMatch)
	}
	return res, nil
}
func jp(d domain.Date) string { return fmt.Sprintf("%d年%d月%d日", d.Year, d.Month, d.Day) } // i18n:ignore Japanese schedule data
func (r reader) film(t task) (Result, error) {
	p, err := r.page(filmPage)
	if err != nil {
		return Result{}, err
	}
	text := flat(p.Text)
	if strings.Contains(text, t.artist) {
		for _, m := range filmRow.FindAllStringSubmatch(text, -1) {
			if m[1] != jp(t.e.Date) || m[6] != t.e.Venue {
				continue
			}
			line := m[1] + " " + t.e.Prefecture + "県 " + m[6] // i18n:ignore Japanese schedule data
			a := domain.PublicAnnouncement{SourceID: t.a.SourceID, Title: t.a.Title, ArtistHints: t.a.ArtistHints, Schedule: true, URL: filmPage, FetchedAt: r.now}
			a.RawText = fmt.Sprintf("%s\n開場 %s / 開演 %s\n%s\n開場 %s / 開演 %s", line, m[2], m[3], line, m[4], m[5]) // i18n:ignore Japanese schedule data
			return Result{Pages: []domain.PublicAnnouncement{a}}, nil
		}
	}
	return Result{}, fmt.Errorf("%s %w", filmPage, errNoMatch)
}
