package sources

import (
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	dropRe  = regexp.MustCompile(`(?is)<(script|style|noscript|svg|iframe)\b.*?</(script|style|noscript|svg|iframe)>|<!--.*?-->`)
	breakRe = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|li|h[1-6]|tr|td|th|dt|dd|section|article|table|ul|ol)>|<(p|li|tr|h[1-6])\b[^>]*>`)
	tagRe   = regexp.MustCompile(`(?s)<[^>]+>`)
	spaceRe = regexp.MustCompile(`[ \t\f\v\x{3000}]+`)
	blankRe = regexp.MustCompile(`\n{3,}`)
	// A post's date and its category labels share a paragraph on some
	// sites: "2026.10.09<span class="category">suis</span>". The labels
	// are not part of the date.
	categoryRe   = regexp.MustCompile(`(?i)<span\b[^>]*\bclass\s*=\s*["'][^"']*\bcategory\b[^"']*["'][^>]*>`)
	imgAltRe     = regexp.MustCompile(`(?is)<img\b[^>]*\balt\s*=\s*(?:"([^"]+)"|'([^']+)')[^>]*>`)
	imgAltDateRe = regexp.MustCompile(`20\d{2}\s*[./年-]\s*\d{1,2}\s*[./月-]\s*\d{1,2}`)        // i18n:ignore Japanese announcement pattern
	imgAltLiveRe = regexp.MustCompile(`(?i)open|start|開場|開演|公演|ホール|アリーナ|ドーム|BUNTAI|フォーラム|会場`) // i18n:ignore Japanese announcement pattern
)

// HTMLText turns an HTML fragment into plain text with one line per
// paragraph or <br>.
func HTMLText(s string) string {
	s = expandTableRowspans(s)
	s = dropRe.ReplaceAllString(s, "")
	s = categoryRe.ReplaceAllString(s, "\n")
	s = breakRe.ReplaceAllString(s, "\n")
	s = imgAltRe.ReplaceAllStringFunc(s, func(tag string) string {
		m := imgAltRe.FindStringSubmatch(tag)
		if m == nil {
			return ""
		}
		alt := m[1]
		if alt == "" {
			alt = m[2]
		}
		alt = strings.TrimSpace(html.UnescapeString(alt))
		if imgAltDateRe.MatchString(alt) && imgAltLiveRe.MatchString(alt) {
			return "\n" + alt + "\n"
		}
		return ""
	})
	s = tagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(spaceRe.ReplaceAllString(l, " "))
	}
	s = strings.Join(lines, "\n")
	return strings.TrimSpace(blankRe.ReplaceAllString(s, "\n\n"))
}

// between returns the part of s after start and before the next end; ok is
// false when start is missing. An empty start means the beginning, an
// empty or missing end the end.
func between(s, start, end string) (string, bool) {
	if start != "" {
		i := strings.Index(s, start)
		if i < 0 {
			return "", false
		}
		s = s[i+len(start):]
	}
	if end != "" {
		if j := strings.Index(s, end); j >= 0 {
			s = s[:j]
		}
	}
	return s, true
}

var (
	tableTagRe   = regexp.MustCompile(`(?is)</?table\b[^>]*>`)
	tableTokenRe = regexp.MustCompile(`(?is)<(?:tbody|thead|tfoot)\b[^>]*>|</(?:tbody|thead|tfoot)\s*>|<tr\b[^>]*>.*?</tr>`)
	trOpenRe     = regexp.MustCompile(`(?is)^<tr\b[^>]*>`)
	cellRe       = regexp.MustCompile(`(?is)<(td|th)\b([^>]*)>(.*?)</(?:td|th)\s*>`)
	rowspanRe    = regexp.MustCompile(`(?i)\browspan\s*=\s*(?:"(\d+)"|'([^']*)'|(\d+))`)
	colspanRe    = regexp.MustCompile(`(?i)\bcolspan\s*=\s*(?:"(\d+)"|'([^']*)'|(\d+))`)
	stripRowRe   = regexp.MustCompile(`(?i)\s*\browspan\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
)

const maxTableSpan = 20

type carriedCell struct {
	remaining int
	colspan   int
	html      string
}

// expandTableRowspans duplicates <td|th rowspan="N"> cells into the
// following N-1 rows of the same table section so HTMLText keeps venue and
// prefecture lines on multi-day tour schedules.
func expandTableRowspans(s string) string {
	if !strings.Contains(strings.ToLower(s), "rowspan") {
		return s
	}
	var out strings.Builder
	pos := 0
	for {
		idx := tableTagRe.FindStringIndex(s[pos:])
		if idx == nil {
			out.WriteString(s[pos:])
			break
		}
		start := pos + idx[0]
		openEnd := pos + idx[1]
		tag := strings.ToLower(s[start:openEnd])
		if strings.HasPrefix(tag, "</") {
			out.WriteString(s[pos:openEnd])
			pos = openEnd
			continue
		}
		// Find the matching </table>, skipping outer tables that nest another <table>.
		depth := 1
		nested := false
		scan := openEnd
		closeStart, closeEnd := -1, -1
		for depth > 0 {
			next := tableTagRe.FindStringIndex(s[scan:])
			if next == nil {
				break
			}
			ns, ne := scan+next[0], scan+next[1]
			nt := strings.ToLower(s[ns:ne])
			if strings.HasPrefix(nt, "</") {
				depth--
				if depth == 0 {
					closeStart, closeEnd = ns, ne
				}
			} else {
				depth++
				nested = true
			}
			scan = ne
		}
		if closeStart < 0 {
			out.WriteString(s[pos:])
			break
		}
		if nested {
			out.WriteString(s[pos:openEnd])
			pos = openEnd
			continue
		}
		out.WriteString(s[pos:openEnd])
		inner := s[openEnd:closeStart]
		if strings.Contains(strings.ToLower(inner), "rowspan") {
			out.WriteString(expandSectionRowspans(inner))
		} else {
			out.WriteString(inner)
		}
		out.WriteString(s[closeStart:closeEnd])
		pos = closeEnd
	}
	return out.String()
}

func expandSectionRowspans(tableBody string) string {
	carried := map[int]carriedCell{}
	return tableTokenRe.ReplaceAllStringFunc(tableBody, func(tok string) string {
		if !trOpenRe.MatchString(tok) {
			clear(carried)
			return tok
		}
		openLoc := trOpenRe.FindStringIndex(tok)
		openTag := tok[:openLoc[1]]
		endIdx := strings.LastIndex(strings.ToLower(tok), "</tr>")
		if endIdx < openLoc[1] {
			return tok
		}
		rowInner := tok[openLoc[1]:endIdx]
		closeTag := tok[endIdx:]
		cells := cellRe.FindAllStringSubmatch(rowInner, -1)
		if len(cells) == 0 && len(carried) == 0 {
			return tok
		}
		var b strings.Builder
		b.WriteString(openTag)
		nextCarried := map[int]carriedCell{}
		col := 0
		flushAt := func(at int) {
			if c, ok := carried[at]; ok {
				delete(carried, at)
				b.WriteString(c.html)
				c.remaining--
				if c.remaining > 0 {
					nextCarried[at] = c
				}
				col += c.colspan
			}
		}
		for _, m := range cells {
			for {
				if _, ok := carried[col]; !ok {
					break
				}
				flushAt(col)
			}
			tag, attrs, body := m[1], m[2], m[3]
			rs := spanAttr(rowspanRe, attrs)
			cs := spanAttr(colspanRe, attrs)
			cleanAttrs := stripRowRe.ReplaceAllString(attrs, "")
			cellHTML := "<" + tag + cleanAttrs + ">" + body + "</" + tag + ">"
			b.WriteString(cellHTML)
			if rs > 1 {
				nextCarried[col] = carriedCell{remaining: rs - 1, colspan: cs, html: cellHTML}
			}
			col += cs
		}
		if len(carried) > 0 {
			keys := make([]int, 0, len(carried))
			for k := range carried {
				keys = append(keys, k)
			}
			sort.Ints(keys)
			for _, k := range keys {
				c := carried[k]
				delete(carried, k)
				b.WriteString(c.html)
				c.remaining--
				if c.remaining > 0 {
					nextCarried[k] = c
				}
			}
		}
		carried = nextCarried
		b.WriteString(closeTag)
		return b.String()
	})
}

func spanAttr(re *regexp.Regexp, attrs string) int {
	m := re.FindStringSubmatch(attrs)
	if m == nil {
		return 1
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	if raw == "" {
		raw = m[3]
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		return 1
	}
	if n > maxTableSpan {
		return maxTableSpan
	}
	return n
}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func htmlTitle(s string) string {
	if m := titleRe.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(html.UnescapeString(m[1]))
	}
	return ""
}

// names splits an artist list ("macico, マコトコンドウ" or one per line).
func names(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		for _, n := range strings.Split(l, ",") {
			n = strings.TrimSpace(n)
			if n != "" && len([]rune(n)) <= 60 {
				out = append(out, n)
			}
		}
	}
	return out
}
