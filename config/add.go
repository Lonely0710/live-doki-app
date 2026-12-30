package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"livedoki/internal/domain"
	"livedoki/locales"
)

// AddSource appends a source to the configuration file at path, keeping
// the rest of the file, its comments included, as it was, and returns the
// file it wrote. A configuration read from the built-in copy is written,
// with the source, to UserPath, which Load then reads.
func AddSource(path string, src domain.SourceConfig) (string, error) {
	return editSources(path, func(data []byte) ([]byte, error) {
		return addSource(data, src)
	}, locales.ConfigInvalidAfterAdd)
}

// addedSource is what AddSource writes: the fields an in-app source form
// sets, in the file's order. The omitempty tags keep the rest out.
type addedSource struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Kind     string `yaml:"kind"`
	Layer    string `yaml:"layer,omitempty"`
	Artist   string `yaml:"artist,omitempty"`
	URL      string `yaml:"url,omitempty"`
	Enabled  bool   `yaml:"enabled"`
	Interval string `yaml:"interval,omitempty"`
	Note     string `yaml:"note,omitempty"`
}

// addSource appends one item to the sources list of a sources.yaml.
func addSource(b []byte, src domain.SourceConfig) ([]byte, error) {
	if src.ID == "" {
		return nil, errors.New(locales.ConfigSourceNoId())
	}
	cur, err := Parse(b)
	if err != nil {
		return nil, err
	}
	for _, s := range cur.Sources {
		if s.ID == src.ID {
			return nil, errors.New(locales.ConfigSourceDupId(src.ID))
		}
	}
	f := addedSource{
		ID: src.ID, Name: src.Name, Kind: string(src.Kind), Layer: src.Layer, Artist: src.Artist,
		URL: src.URL, Enabled: src.Enabled, Interval: intervalText(src.Interval), Note: src.Note,
	}
	block, err := yaml.Marshal(f)
	if err != nil {
		return nil, err
	}

	key, seq, next, err := sourceList(b)
	if err != nil {
		return nil, err
	}
	if seq.Kind == yaml.SequenceNode && seq.Style&yaml.FlowStyle != 0 && len(seq.Content) > 0 {
		return nil, errors.New(locales.ConfigInlineSources())
	}
	lines := strings.SplitAfter(string(b), "\n")
	indent := "  "
	if seq.Kind == yaml.SequenceNode && len(seq.Content) > 0 {
		if line := nodeLine(lines, seq.Content[0].Line); line != "" {
			indent = line[:len(line)-len(strings.TrimLeft(line, " "))]
		}
	}
	item := indentBlock(block, indent)
	if seq.Kind != yaml.SequenceNode || len(seq.Content) == 0 {
		// sources: [] or a list with no items yet: write it below the key.
		line := key.Line - 1
		if line < 0 || line >= len(lines) {
			return nil, errors.New(locales.ConfigCannotLocate())
		}
		head := strings.TrimRight(lines[line], "\r\n")
		// Preserve a trailing comment when expanding an empty inline list.
		if seq.Kind == yaml.SequenceNode && seq.Style&yaml.FlowStyle != 0 {
			head = strings.TrimRight(strings.Replace(head, "[]", "", 1), " ")
		}
		lines[line] = head + "\n"
		lines = slices.Insert(lines, line+1, item...)
		return []byte(strings.Join(lines, "")), nil
	}

	// The new item goes after the last one, before the blank lines and
	// comments above the next top-level key (or at the end of the file).
	end := len(lines)
	last := seq.Content[len(seq.Content)-1].Line
	if next > 0 {
		end = next - 1
	}
	for end > last && isBlankOrComment(lines[end-1]) {
		end--
	}
	item = prependBlankIfNeeded(lines, end, item)
	return []byte(strings.Join(slices.Insert(lines, end, item...), "")), nil
}

// nodeLine returns the text of a 1-based YAML line, or "".
func nodeLine(lines []string, n int) string {
	if n < 1 || n > len(lines) {
		return ""
	}
	return strings.TrimSuffix(lines[n-1], "\n")
}

// indentBlock turns a marshaled mapping into a "- " item at indent.
func indentBlock(b []byte, indent string) []string {
	rows := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	out := make([]string, 0, len(rows))
	for i, row := range rows {
		if i == 0 {
			out = append(out, indent+"- "+row+"\n")
			continue
		}
		out = append(out, indent+"  "+row+"\n")
	}
	return out
}

// prependBlankIfNeeded keeps one blank line between the list and an item
// appended at the end of the file.
func prependBlankIfNeeded(lines []string, at int, item []string) []string {
	if at > 0 && strings.TrimSpace(lines[at-1]) == "" {
		return item
	}
	return append([]string{"\n"}, item...)
}

// intervalText writes a duration as the configuration writes it: 6h, 30m,
// or 0 for manual only.
func intervalText(d time.Duration) string {
	switch {
	case d <= 0:
		return "0"
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
	return d.String()
}
