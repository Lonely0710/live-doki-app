// Package updater manages LiveDoki's signed auto-update lifecycle and
// release-note parsing, independent of any webview or generic plugin UI.
package updater

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// BlockKind identifies a Markdown block element in release notes.
type BlockKind uint8

const (
	BlockParagraph BlockKind = iota
	BlockHeading
	BlockList
	BlockQuote
	BlockCode
	BlockRule
)

// Block represents a parsed block of release notes.
type Block struct {
	Kind    BlockKind
	Level   int
	Inlines []Inline
	Text    string
	Ordered bool
	Items   [][]Block
	Blocks  []Block
}

// InlineKind identifies an inline run within a paragraph or heading.
type InlineKind uint8

const (
	InlineText InlineKind = iota
	InlineCodeSpan
	InlineEmphasis
	InlineStrong
	InlineLink
)

// Inline represents a formatted inline run.
type Inline struct {
	Kind     InlineKind
	Text     string
	Children []Inline
	URL      string
}

// ParseMarkdown parses release notes (headings, paragraphs, lists, quotes,
// fenced code, rules, emphasis, code spans, and safe links). Raw HTML stays
// literal text and unsafe URL schemes are stripped to plain text.
func ParseMarkdown(src string) []Block {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\t", "    ")
	return parseBlocks(strings.Split(src, "\n"))
}

// SafeURL reports whether u is allowed to open from release notes.
func SafeURL(u string) bool {
	l := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(l, "https://") ||
		strings.HasPrefix(l, "http://") ||
		strings.HasPrefix(l, "mailto:")
}

func parseBlocks(lines []string) []Block {
	var blocks []Block
	var para []string
	flush := func() {
		if len(para) > 0 {
			blocks = append(blocks, Block{
				Kind:    BlockParagraph,
				Inlines: parseInline(strings.Join(para, "\n")),
			})
			para = nil
		}
	}
	for i := 0; i < len(lines); {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			flush()
			i++
		case isFence(trimmed):
			flush()
			fence := trimmed[:3]
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence); i++ {
				code = append(code, lines[i])
			}
			i++
			blocks = append(blocks, Block{Kind: BlockCode, Text: strings.Join(code, "\n")})
		case headingLevel(trimmed) > 0:
			flush()
			n := headingLevel(trimmed)
			text := strings.TrimRight(strings.TrimSpace(trimmed[n:]), "#")
			blocks = append(blocks, Block{
				Kind:    BlockHeading,
				Level:   n,
				Inlines: parseInline(strings.TrimSpace(text)),
			})
			i++
		case isRule(trimmed):
			flush()
			blocks = append(blocks, Block{Kind: BlockRule})
			i++
		case strings.HasPrefix(trimmed, ">"):
			flush()
			var quote []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q := strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")
				quote = append(quote, strings.TrimPrefix(q, " "))
			}
			blocks = append(blocks, Block{Kind: BlockQuote, Blocks: parseBlocks(quote)})
		default:
			if _, _, ok := listMarker(line); ok && (len(para) == 0 || startsList(line)) {
				flush()
				var list Block
				list, i = parseList(lines, i)
				blocks = append(blocks, list)
				continue
			}
			para = append(para, trimmed)
			i++
		}
	}
	flush()
	return blocks
}

func parseList(lines []string, i int) (Block, int) {
	indent, ordered, _ := listMarker(lines[i])
	list := Block{Kind: BlockList, Ordered: ordered}
	for i < len(lines) {
		ind, ord, ok := listMarker(lines[i])
		if !ok || ind != indent || ord != ordered {
			break
		}
		width := markerWidth(lines[i])
		item := []string{lines[i][width:]}
		blank := false
	linesLoop:
		for i++; i < len(lines); i++ {
			line := lines[i]
			if strings.TrimSpace(line) == "" {
				blank = true
				item = append(item, "")
				continue
			}
			ind := leadingSpaces(line)
			_, _, marker := listMarker(line)
			switch {
			case ind >= width:
				item = append(item, line[width:])
			case ind > indent && marker:
				item = append(item, line[ind:])
			case !blank && !marker && !isBlockStart(line):
				item = append(item, strings.TrimSpace(line))
			default:
				break linesLoop
			}
			blank = false
		}
		for len(item) > 0 && item[len(item)-1] == "" {
			item = item[:len(item)-1]
		}
		list.Items = append(list.Items, parseBlocks(item))
	}
	return list, i
}

func listMarker(line string) (indent int, ordered, ok bool) {
	indent = leadingSpaces(line)
	rest := line[indent:]
	if len(rest) >= 2 && strings.ContainsRune("-*+", rune(rest[0])) && rest[1] == ' ' {
		return indent, false, !isRule(strings.TrimSpace(rest))
	}
	n := 0
	for n < len(rest) && n < 9 && rest[n] >= '0' && rest[n] <= '9' {
		n++
	}
	if n > 0 && len(rest) > n+1 && (rest[n] == '.' || rest[n] == ')') && rest[n+1] == ' ' {
		return indent, true, true
	}
	return 0, false, false
}

func markerWidth(line string) int {
	w := leadingSpaces(line)
	for w < len(line) && line[w] != ' ' {
		w++
	}
	start := w
	for w < len(line) && line[w] == ' ' && w-start < 4 {
		w++
	}
	return w
}

func startsList(line string) bool {
	_, ordered, ok := listMarker(line)
	if !ok {
		return false
	}
	return !ordered || strings.HasPrefix(strings.TrimSpace(line), "1")
}

func isBlockStart(line string) bool {
	t := strings.TrimSpace(line)
	return headingLevel(t) > 0 || isFence(t) || isRule(t) || strings.HasPrefix(t, ">")
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func headingLevel(t string) int {
	n := 0
	for n < len(t) && n < 7 && t[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || (len(t) > n && t[n] != ' ') {
		return 0
	}
	return n
}

func isFence(t string) bool {
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

func isRule(t string) bool {
	if len(t) < 3 || !strings.ContainsRune("-*_", rune(t[0])) {
		return false
	}
	n := 0
	for _, c := range t {
		switch {
		case c == rune(t[0]):
			n++
		case c != ' ':
			return false
		}
	}
	return n >= 3
}

type inlineList []Inline

func (in *inlineList) text(s string) {
	if n := len(*in); n > 0 && (*in)[n-1].Kind == InlineText {
		(*in)[n-1].Text += s
		return
	}
	*in = append(*in, Inline{Kind: InlineText, Text: s})
}

func (in *inlineList) link(href string, children []Inline) {
	if !SafeURL(href) {
		for _, c := range children {
			if c.Kind == InlineText {
				in.text(c.Text)
			} else {
				*in = append(*in, c)
			}
		}
		return
	}
	*in = append(*in, Inline{Kind: InlineLink, URL: strings.TrimSpace(href), Children: children})
}

func parseInline(s string) []Inline {
	var in inlineList
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && isPunct(s[i+1]):
			in.text(s[i+1 : i+2])
			i += 2
			continue
		case c == '\n':
			in.text(" ")
			i++
			continue
		case c == '`':
			n := runLen(s[i:], '`')
			if end := strings.Index(s[i+n:], s[i:i+n]); end >= 0 {
				code := strings.TrimSpace(strings.ReplaceAll(s[i+n:i+n+end], "\n", " "))
				in = append(in, Inline{Kind: InlineCodeSpan, Text: code})
				i += n + end + n
				continue
			}
			in.text(s[i : i+n])
			i += n
			continue
		case c == '[' || c == '!' && strings.HasPrefix(s[i:], "!["):
			image := c == '!'
			start := i
			if image {
				start++
			}
			if text, href, n, ok := parseLink(s[start:]); ok {
				var children []Inline
				if image {
					children = []Inline{{Kind: InlineText, Text: text}}
				} else {
					children = parseInline(text)
				}
				in.link(href, children)
				i = start + n
				continue
			}
		case c == '<':
			if end := strings.IndexByte(s[i:], '>'); end > 0 {
				if u := s[i+1 : i+end]; !strings.ContainsAny(u, " <") && SafeURL(u) {
					in.link(u, []Inline{{Kind: InlineText, Text: u}})
					i += end + 1
					continue
				}
			}
		case c == '*' || c == '_':
			n := min(runLen(s[i:], c), 2)
			if c == '_' && i > 0 && isWordByte(s[i-1]) {
				break
			}
			delim := s[i : i+n]
			rest := s[i+n:]
			if rest != "" && rest[0] != ' ' && rest[0] != '\n' {
				if end := closingDelim(rest, delim); end > 0 {
					kind := InlineEmphasis
					if n == 2 {
						kind = InlineStrong
					}
					in = append(in, Inline{Kind: kind, Children: parseInline(rest[:end])})
					i += n + end + n
					continue
				}
			}
			in.text(delim)
			i += n
			continue
		case c == 'h' && (i == 0 || !isWordByte(s[i-1])) && (strings.HasPrefix(s[i:], "https://") || strings.HasPrefix(s[i:], "http://")):
			end := i
			for end < len(s) && s[end] > ' ' && s[end] != '<' {
				end++
			}
			u := strings.TrimRight(s[i:end], ".,:;!?\"')")
			if strings.Count(u, "(") > strings.Count(u, ")") && end > i+len(u) && s[i+len(u)] == ')' {
				u += ")"
			}
			in.link(u, []Inline{{Kind: InlineText, Text: u}})
			i += len(u)
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		in.text(s[i : i+size])
		i += size
	}
	return in
}

func parseLink(s string) (text, href string, n int, ok bool) {
	depth := 0
	end := -1
	for i := 0; i < len(s) && end < 0; i++ {
		switch s[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				end = i
			}
		}
	}
	if end < 0 || !strings.HasPrefix(s[end+1:], "(") {
		return "", "", 0, false
	}
	closeIdx := strings.IndexByte(s[end+2:], ')')
	if closeIdx < 0 {
		return "", "", 0, false
	}
	dest := strings.TrimSpace(s[end+2 : end+2+closeIdx])
	// Handle one level of balanced parentheses in URLs such as javascript:alert(1).
	if strings.Count(dest, "(") > strings.Count(dest, ")") {
		rest := s[end+2+closeIdx+1:]
		if extra := strings.IndexByte(rest, ')'); extra >= 0 {
			closeIdx += 1 + extra
			dest = strings.TrimSpace(s[end+2 : end+2+closeIdx])
		}
	}
	if sp := strings.IndexAny(dest, " \n"); sp >= 0 {
		dest = dest[:sp]
	}
	dest = strings.TrimSuffix(strings.TrimPrefix(dest, "<"), ">")
	return s[1:end], dest, end + 2 + closeIdx + 1, true
}

func closingDelim(s, delim string) int {
	for i := 1; i+len(delim) <= len(s); i++ {
		switch {
		case s[i] == '`':
			n := runLen(s[i:], '`')
			if end := strings.Index(s[i+n:], s[i:i+n]); end >= 0 {
				i += n + end + n - 1
			}
		case s[i] == '\\':
			i++
		case strings.HasPrefix(s[i:], delim) && s[i-1] != ' ' && s[i-1] != '\n':
			if len(delim) == 1 && i+1 < len(s) && s[i+1] == delim[0] {
				i++
				continue
			}
			if delim[0] == '_' && i+len(delim) < len(s) && isWordByte(s[i+len(delim)]) {
				continue
			}
			return i
		}
	}
	return -1
}

func runLen(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

func isPunct(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// FormatMegabytes formats a byte count as decimal megabytes with one decimal place.
func FormatMegabytes(n int64) string {
	return strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64)
}
