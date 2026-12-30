package config

import (
	"errors"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"livedoki/locales"
)

// RemoveSource deletes the source id from the configuration file at
// path, keeping the rest of the file, its comments included, as it was,
// and returns the file it wrote. A configuration read from the built-in
// copy is written, without the source, to UserPath, which Load then reads.
func RemoveSource(path, id string) (string, error) {
	return editSources(path, func(data []byte) ([]byte, error) {
		return removeSource(data, id)
	}, locales.ConfigInvalidAfterRemove)
}

// removeSource cuts the lines of one item of the sources list out of a
// sources.yaml: from the comments right above it to the comments right
// above what follows it, which belong to the next.
func removeSource(b []byte, id string) ([]byte, error) {
	_, seq, next, err := sourceList(b)
	if err != nil {
		return nil, err
	}
	if seq.Kind != yaml.SequenceNode {
		return nil, errors.New(locales.ConfigNoSources())
	}
	if seq.Style&yaml.FlowStyle != 0 {
		return nil, errors.New(locales.ConfigCannotLocate())
	}
	at := -1
	for i, item := range seq.Content {
		for j := 0; j+1 < len(item.Content); j += 2 {
			if item.Content[j].Value == "id" && item.Content[j+1].Value == id {
				at = i
			}
		}
	}
	if at < 0 {
		return nil, errors.New(locales.ConfigNoSourceId(id))
	}
	lines := strings.SplitAfter(string(b), "\n")
	end := len(lines) // exclusive, 0-based
	if at+1 < len(seq.Content) {
		end = seq.Content[at+1].Line - 1
	} else if next > 0 {
		end = next - 1
	}
	// Back over the comments and blank lines above what follows.
	for end > 0 && isBlankOrComment(lines[end-1]) {
		end--
	}
	start := seq.Content[at].Line - 1
	for start > 0 && isComment(lines[start-1]) {
		start--
	}
	// One blank line stays between the items left.
	for end < len(lines) && strings.TrimSpace(lines[end]) == "" && (start == 0 || strings.TrimSpace(lines[start-1]) == "") {
		end++
	}
	return []byte(strings.Join(slices.Delete(lines, start, end), "")), nil
}
