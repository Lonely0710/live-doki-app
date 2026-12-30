package config

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	"livedoki/internal/atomicfile"
	"livedoki/locales"
)

// editSources validates the edited text before replacing the original file.
func editSources(path string, edit func([]byte) ([]byte, error), invalid func(string) string) (string, error) {
	target := path
	data := embedded
	write := atomicfile.Write
	var err error
	switch {
	case path == Embedded:
		target, err = UserPath()
		if err != nil {
			return "", err
		}
		// The defaults may be in use because the user's file is broken.
		write = atomicfile.Create
	case strings.HasPrefix(path, Embedded):
		return "", errors.New(locales.ConfigBadFile())
	default:
		data, err = os.ReadFile(path)
		if err != nil {
			return "", err
		}
	}
	out, err := edit(data)
	if err != nil {
		return "", err
	}
	if _, err := Parse(out); err != nil {
		return "", errors.New(invalid(err.Error()))
	}
	if err := write(target, out, 0o644); err != nil {
		if path == Embedded && errors.Is(err, fs.ErrExist) {
			return "", errors.New(locales.ConfigBadFile())
		}
		return "", err
	}
	return target, nil
}

// sourceList locates the list and the first line of the following key.
// Line-based edits leave unrelated YAML and comments untouched.
func sourceList(b []byte) (key, seq *yaml.Node, next int, err error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, nil, 0, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, 0, errors.New(locales.ConfigNotMapping())
	}
	fields := doc.Content[0].Content
	for i := 0; i+1 < len(fields); i += 2 {
		if fields[i].Value != "sources" {
			continue
		}
		if i+2 < len(fields) {
			next = fields[i+2].Line
		}
		return fields[i], fields[i+1], next, nil
	}
	return nil, nil, 0, errors.New(locales.ConfigNoSources())
}

func isComment(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "#") }

func isBlankOrComment(l string) bool { return strings.TrimSpace(l) == "" || isComment(l) }
