package sources

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"livedoki/internal/normalize"
)

var (
	seriesBracketRe = regexp.MustCompile(`【[^】]*】`)
	seriesParenRe   = regexp.MustCompile(`\([^()]*\)\s*$`)
	seriesPrefRe    = buildSeriesPrefRe()

	featPackedDateRe = regexp.MustCompile(`(20\d{2})(\d{2})\.(\d{2})`)
	featFullDateRe   = regexp.MustCompile(`(20\d{2})\s*[年./-]\s*(\d{1,2})\s*[月./-]\s*(\d{1,2})`)                                                      // i18n:ignore Japanese date regex
	featMonthDayRe   = regexp.MustCompile(`(?i)(?:^|[^\d])(\d{1,2})\s*[月./]\s*(\d{1,2})(?:\s*日|\s*[\(\[]?(?:[日月火水木金土]|sun|mon|tue|wed|thu|fri|sat))`) // i18n:ignore Japanese date regex
	featYearRe       = regexp.MustCompile(`\b(20\d{2})\b`)
	linkFullDateRe   = regexp.MustCompile(`(20\d{2})\s*[年./-]\s*(\d{1,2})\s*[月./-]\s*(\d{1,2})`) // i18n:ignore Japanese date regex
	linkMDYearRe     = regexp.MustCompile(`(\d{1,2})\.(\d{1,2})\s+\S+\s+\.(20\d{2})`)
)

func buildSeriesPrefRe() *regexp.Regexp {
	prefs := normalize.Prefectures()
	parts := make([]string, 0, len(prefs))
	for _, p := range prefs {
		parts = append(parts, regexp.QuoteMeta(p))
	}
	return regexp.MustCompile(`(?:` + strings.Join(parts, "|") + `)(?:都|道|府|県)?公演\s*$`) // i18n:ignore Japanese tour suffix regex
}

// seriesKey reduces per-stop tour titles like:
//   - "one room party vol.8【東京】（＊FC会員限定ライブ）"
//   - "Vaundy JAPAN ARENA TOUR 2027-2028【追加公演】"
//   - "「Mrs. GREEN APPLE Ringo Jam Tour “SHADOWS”」兵庫公演"
//
// to a shared series key.
func seriesKey(title string) string {
	t := normalize.Text(title)
	t = seriesBracketRe.ReplaceAllString(t, "")
	for {
		cur := strings.TrimSpace(t)
		trimmed := seriesParenRe.ReplaceAllString(cur, "")
		if trimmed == cur {
			trimmed = seriesPrefRe.ReplaceAllString(cur, "")
		}
		if trimmed == cur {
			break
		}
		t = trimmed
	}
	k := normalize.Key(t)
	if len([]rune(k)) < 2 {
		return ""
	}
	return k
}

func extractFeatureDates(text string) []string {
	t := normalize.Text(text)
	set := map[string]bool{}
	for _, m := range featPackedDateRe.FindAllStringSubmatch(t, -1) {
		y, mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			set[fmt.Sprintf("%04d-%02d-%02d", y, mo, d)] = true
		}
	}
	for _, m := range featFullDateRe.FindAllStringSubmatch(t, -1) {
		y, mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			set[fmt.Sprintf("%04d-%02d-%02d", y, mo, d)] = true
		}
	}
	for _, m := range featMonthDayRe.FindAllStringSubmatch(t, -1) {
		mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			set[fmt.Sprintf("%02d-%02d", mo, d)] = true
		}
	}
	for _, m := range featYearRe.FindAllStringSubmatch(t, -1) {
		set[m[1]] = true
	}
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func linkDate(text string) (year, month, day int, ok bool) {
	t := normalize.Text(text)
	if m := linkFullDateRe.FindStringSubmatch(t); m != nil {
		y, mo, d := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return y, mo, d, true
		}
	}
	if m := linkMDYearRe.FindStringSubmatch(t); m != nil {
		mo, d, y := normalize.Atoi(m[1]), normalize.Atoi(m[2]), normalize.Atoi(m[3])
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			return y, mo, d, true
		}
	}
	return 0, 0, 0, false
}

func featureCoversLink(p PageCheck, l Link) bool {
	if !p.Feature || p.Checked.IsZero() || p.Deferred || len(p.Dates) == 0 {
		return false
	}
	var y, mo, d int
	var ok bool
	if l.Date != "" {
		y, mo, d, ok = linkDate(l.Date)
	}
	if !ok {
		y, mo, d, ok = linkDate(l.Text)
	}
	if !ok {
		return false
	}
	full := fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
	if slices.Contains(p.Dates, full) {
		return true
	}
	return slices.Contains(p.Dates, strconv.Itoa(y)) && slices.Contains(p.Dates, fmt.Sprintf("%02d-%02d", mo, d))
}

func (s *siteScan) markDirtyFeature(u string) {
	if s.dirtyFeatures == nil {
		s.dirtyFeatures = map[string]bool{}
	}
	s.dirtyFeatures[u] = true
}

// fetchCollapsed fetches one representative detail page per tour series,
// discovers/refreshes its tour feature page (plus 1-hop subpages), and
// skips sibling stops only when the fresh/reused feature page covers each
// sibling's date. Label changes and newly added listings force a refresh.
func (s *siteScan) fetchCollapsed(ctx context.Context, limit int, remaining *int) error {
	prevDetails := make(map[string]string, len(s.prev.Details))
	prevSeries := make(map[string]string, len(s.prev.Details))
	for _, l := range s.prev.Details {
		prevDetails[l.URL] = l.Text
		if l.Series != "" {
			prevSeries[l.URL] = l.Series
		}
	}
	nextSeries := make(map[string]string, len(s.next.Details))
	dirtySeries := map[string]bool{}
	for _, l := range s.next.Details {
		if l.Series == "" {
			continue
		}
		nextSeries[l.URL] = l.Series
		if s.env.Previous != nil {
			if oldText, wasListed := prevDetails[l.URL]; !wasListed || oldText != l.Text {
				dirtySeries[l.Series] = true
				if ps := prevSeries[l.URL]; ps != "" {
					dirtySeries[ps] = true
				}
			}
		}
	}
	for u, p := range s.prev.Pages {
		if p.Feature {
			continue
		}
		series := nextSeries[u]
		if series == "" {
			series = prevSeries[u]
		}
		if dirtySeries[series] {
			for _, fl := range p.Features {
				s.markDirtyFeature(fl.URL)
			}
		}
	}

	allJobs := s.jobs(s.next.Details, false, limit)
	coveredRep := map[string]bool{}
	for _, l := range s.next.Details {
		if l.Series == "" {
			continue
		}
		if p, ok := s.next.Pages[l.URL]; ok && !p.Feature && !p.Checked.IsZero() && len(p.Features) > 0 {
			coveredRep[l.Series] = true
		}
	}

	var primary, siblings []pageJob
	seenSeries := map[string]bool{}
	seenNewSeries := map[string]bool{}
	for _, job := range allJobs {
		oldText, wasListed := prevDetails[job.URL]
		switch {
		case job.Series == "" || job.urgent || job.old.Deferred || (wasListed && oldText != job.Text):
			primary = append(primary, job)
		case s.env.Previous != nil && !wasListed:
			if !seenNewSeries[job.Series] {
				seenNewSeries[job.Series] = true
				primary = append(primary, job)
			} else {
				siblings = append(siblings, job)
			}
		default:
			if !seenSeries[job.Series] && !coveredRep[job.Series] {
				seenSeries[job.Series] = true
				primary = append(primary, job)
			} else {
				siblings = append(siblings, job)
			}
		}
	}

	if err := s.fetchJobs(ctx, primary, false, limit); err != nil {
		return err
	}
	usedDetails := min(len(primary), limit)

	for _, l := range s.next.Details {
		if !dirtySeries[l.Series] {
			continue
		}
		if p, ok := s.next.Pages[l.URL]; ok && !p.Feature {
			for _, fl := range p.Features {
				s.markDirtyFeature(fl.URL)
			}
		}
	}
	if err := s.fetchFeatures(ctx, remaining); err != nil {
		return err
	}

	seriesFeatures := map[string][]string{}
	for _, l := range s.next.Details {
		if l.Series == "" {
			continue
		}
		if p, ok := s.next.Pages[l.URL]; ok && !p.Feature && !p.Checked.IsZero() {
			for _, fl := range p.Features {
				seriesFeatures[l.Series] = append(seriesFeatures[l.Series], fl.URL)
			}
		}
	}
	var uncovered []pageJob
	for _, sib := range siblings {
		covered := false
		for _, fu := range seriesFeatures[sib.Series] {
			if fp, ok := s.next.Pages[fu]; ok && featureCoversLink(fp, sib.Link) {
				covered = true
				break
			}
		}
		if !covered {
			uncovered = append(uncovered, sib)
		}
	}
	if len(uncovered) > 0 {
		if err := s.fetchJobs(ctx, uncovered, false, max(0, limit-usedDetails)); err != nil {
			return err
		}
		if *remaining > 0 {
			if err := s.fetchFeatures(ctx, remaining); err != nil {
				return err
			}
		}
	}
	return nil
}
