// Package catalogsrc loads feature-scoped, multi-locale YAML copy files
// from locales/catalog/ and renders canonical ARB-style JSON files for MyGo.
//
// Adding a new feature requires only dropping a new <feature>.yaml file in
// locales/catalog/ — no hardcoded file list or locale list lives in code.
package catalogsrc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Meta configures the catalog from catalog/_meta.yaml.
type Meta struct {
	Source         string          `yaml:"source"`
	Locales        []string        `yaml:"locales"`
	PriorityFiles  []string        `yaml:"priority_files"`
	ForbiddenTerms []ForbiddenTerm `yaml:"forbidden_terms"`
}

// ForbiddenTerm flags deprecated wording in the source locale.
type ForbiddenTerm struct {
	Term   string `yaml:"term"`
	Prefer string `yaml:"prefer"`
}

// Arg declares a message placeholder and its generated Go type ("String" or "int").
type Arg struct {
	Name string
	Type string
}

// Entry is one message key across all configured locales.
type Entry struct {
	File       string
	Key        string
	Note       string
	Args       []Arg
	AllowDup   bool
	AllowEmpty bool
	Values     map[string]string
}

// File represents one feature YAML file in load order.
type File struct {
	Name    string
	Entries []Entry
}

// Catalog holds the parsed metadata, ordered files, and flat entry list.
type Catalog struct {
	Meta    Meta
	Files   []File
	Entries []Entry
}

// Load reads _meta.yaml and every non-underscore *.yaml file in dir.
func Load(dir string) (*Catalog, error) {
	metaPath := filepath.Join(dir, "_meta.yaml")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", metaPath, err)
	}
	var meta Meta
	if err := yaml.Unmarshal(metaBytes, &meta); err != nil {
		return nil, fmt.Errorf("parse %s: %w", metaPath, err)
	}
	if meta.Source == "" {
		return nil, errors.New("_meta.yaml: source is required")
	}
	if len(meta.Locales) == 0 {
		return nil, errors.New("_meta.yaml: locales must not be empty")
	}
	if !slices.Contains(meta.Locales, meta.Source) {
		return nil, fmt.Errorf("_meta.yaml: source %q is not listed in locales %v", meta.Source, meta.Locales)
	}
	localeSet := make(map[string]bool, len(meta.Locales))
	for _, loc := range meta.Locales {
		if loc == "" {
			return nil, errors.New("_meta.yaml: locale tag must not be empty")
		}
		if localeSet[loc] {
			return nil, fmt.Errorf("_meta.yaml: duplicate locale %q", loc)
		}
		localeSet[loc] = true
	}

	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read catalog dir %s: %w", dir, err)
	}
	var names []string
	for _, de := range dirEntries {
		name := de.Name()
		if de.IsDir() || strings.HasPrefix(name, "_") || filepath.Ext(name) != ".yaml" {
			continue
		}
		names = append(names, name)
	}
	priority := make(map[string]int, len(meta.PriorityFiles))
	for i, name := range meta.PriorityFiles {
		priority[name] = i
	}
	sort.Slice(names, func(i, j int) bool {
		pi, oki := priority[names[i]]
		pj, okj := priority[names[j]]
		switch {
		case oki && okj:
			return pi < pj
		case oki:
			return true
		case okj:
			return false
		default:
			return names[i] < names[j]
		}
	})

	cat := &Catalog{Meta: meta}
	seenKeys := map[string]string{}
	for _, name := range names {
		f, err := loadFile(filepath.Join(dir, name), name, meta.Locales, localeSet, seenKeys)
		if err != nil {
			return nil, err
		}
		cat.Files = append(cat.Files, f)
		cat.Entries = append(cat.Entries, f.Entries...)
	}
	return cat, nil
}

func loadFile(path, name string, locales []string, localeSet map[string]bool, seenKeys map[string]string) (File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("read %s: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return File{}, fmt.Errorf("parse %s: %w", name, err)
	}
	f := File{Name: name}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return f, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return File{}, fmt.Errorf("%s: top level must be a mapping", name)
	}
	for i := 0; i < len(root.Content); i += 2 {
		keyNode, valNode := root.Content[i], root.Content[i+1]
		key := keyNode.Value
		if prev, dup := seenKeys[key]; dup {
			return File{}, fmt.Errorf("%s:%s: duplicate key (already defined in %s)", name, key, prev)
		}
		if key == "" || strings.HasPrefix(key, "@") {
			return File{}, fmt.Errorf("%s:%s: invalid key name", name, key)
		}
		entry, err := parseEntry(name, key, valNode, locales, localeSet)
		if err != nil {
			return File{}, err
		}
		seenKeys[key] = name
		f.Entries = append(f.Entries, entry)
	}
	return f, nil
}

func parseEntry(file, key string, node *yaml.Node, locales []string, localeSet map[string]bool) (Entry, error) {
	if node.Kind != yaml.MappingNode {
		return Entry{}, fmt.Errorf("%s:%s: entry must be a mapping", file, key)
	}
	e := Entry{
		File:   file,
		Key:    key,
		Values: make(map[string]string, len(locales)),
	}
	seenFields := map[string]bool{}
	for i := 0; i < len(node.Content); i += 2 {
		fk, fv := node.Content[i], node.Content[i+1]
		field := fk.Value
		if seenFields[field] {
			return Entry{}, fmt.Errorf("%s:%s: duplicate field %q", file, key, field)
		}
		seenFields[field] = true
		switch {
		case field == "note":
			if fv.Kind != yaml.ScalarNode {
				return Entry{}, fmt.Errorf("%s:%s: note must be a string", file, key)
			}
			e.Note = fv.Value
		case field == "allow_dup":
			var v bool
			if err := fv.Decode(&v); err != nil {
				return Entry{}, fmt.Errorf("%s:%s: allow_dup must be a bool: %w", file, key, err)
			}
			e.AllowDup = v
		case field == "allow_empty":
			var v bool
			if err := fv.Decode(&v); err != nil {
				return Entry{}, fmt.Errorf("%s:%s: allow_empty must be a bool: %w", file, key, err)
			}
			e.AllowEmpty = v
		case field == "args":
			if fv.Kind != yaml.MappingNode {
				return Entry{}, fmt.Errorf("%s:%s: args must be a mapping", file, key)
			}
			for j := 0; j < len(fv.Content); j += 2 {
				an, at := fv.Content[j].Value, fv.Content[j+1].Value
				if at != "String" && at != "int" {
					return Entry{}, fmt.Errorf("%s:%s: arg %q has invalid type %q (want String or int)", file, key, an, at)
				}
				e.Args = append(e.Args, Arg{Name: an, Type: at})
			}
		case localeSet[field]:
			if fv.Kind != yaml.ScalarNode || fv.Tag == "!!null" {
				return Entry{}, fmt.Errorf("%s:%s: locale %q must be a string", file, key, field)
			}
			e.Values[field] = fv.Value
		default:
			return Entry{}, fmt.Errorf("%s:%s: unknown field %q", file, key, field)
		}
	}
	declared := make(map[string]bool, len(e.Args))
	for _, a := range e.Args {
		declared[a.Name] = true
	}
	for _, loc := range locales {
		val, ok := e.Values[loc]
		if !ok {
			return Entry{}, fmt.Errorf("%s:%s: missing locale %q", file, key, loc)
		}
		if val == "" && !e.AllowEmpty {
			return Entry{}, fmt.Errorf("%s:%s: locale %q must not be empty", file, key, loc)
		}
		refs := extractPlaceholders(val)
		for ref := range refs {
			if !declared[ref] {
				return Entry{}, fmt.Errorf("%s:%s: locale %q references undeclared arg %q", file, key, loc, ref)
			}
		}
		for _, a := range e.Args {
			if !refs[a.Name] {
				return Entry{}, fmt.Errorf("%s:%s: locale %q does not use declared arg %q", file, key, loc, a.Name)
			}
		}
	}
	return e, nil
}

// extractPlaceholders returns top-level ICU placeholder names used in msg,
// handling both "{name}" and "{name, plural, one {# item} other {# items}}".
func extractPlaceholders(msg string) map[string]bool {
	out := map[string]bool{}
	depth := 0
	for i := 0; i < len(msg); i++ {
		switch msg[i] {
		case '{':
			if depth == 0 {
				j := i + 1
				for j < len(msg) && isIdentByte(msg[j]) {
					j++
				}
				if j > i+1 {
					k := j
					for k < len(msg) && (msg[k] == ' ' || msg[k] == '\t') {
						k++
					}
					if k < len(msg) && (msg[k] == '}' || msg[k] == ',') {
						out[msg[i+1:j]] = true
					}
				}
			}
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		}
	}
	return out
}

func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// RenderJSON renders deterministic ARB-style JSON bytes for every configured locale.
func (c *Catalog) RenderJSON() (map[string][]byte, error) {
	out := make(map[string][]byte, len(c.Meta.Locales))
	for _, loc := range c.Meta.Locales {
		b, err := c.renderLocale(loc)
		if err != nil {
			return nil, err
		}
		out[loc] = b
	}
	return out, nil
}

func (c *Catalog) renderLocale(loc string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	writeKV := func(k string, v any, comma bool) error {
		kb, err := json.Marshal(k)
		if err != nil {
			return err
		}
		var vb []byte
		switch tv := v.(type) {
		case string:
			vb, err = jsonString(tv)
		default:
			vb, err = json.MarshalIndent(tv, "  ", "  ")
		}
		if err != nil {
			return err
		}
		buf.WriteString("  ")
		buf.Write(kb)
		buf.WriteString(": ")
		buf.Write(vb)
		if comma {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
		return nil
	}

	// Collect metadata entries for the source locale only.
	var metas []Entry
	if loc == c.Meta.Source {
		for _, e := range c.Entries {
			if e.Note != "" || len(e.Args) > 0 {
				metas = append(metas, e)
			}
		}
	}

	total := 1 + len(c.Entries) + len(metas)
	idx := 0
	nextComma := func() bool {
		idx++
		return idx < total
	}
	if err := writeKV("@@locale", loc, nextComma()); err != nil {
		return nil, err
	}
	for _, e := range c.Entries {
		if err := writeKV(e.Key, e.Values[loc], nextComma()); err != nil {
			return nil, err
		}
	}
	for _, e := range metas {
		mb, err := renderMeta(e)
		if err != nil {
			return nil, err
		}
		kb, err := json.Marshal("@" + e.Key)
		if err != nil {
			return nil, err
		}
		buf.WriteString("  ")
		buf.Write(kb)
		buf.WriteString(": ")
		buf.Write(mb)
		if nextComma() {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

func renderMeta(e Entry) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	hasNote := e.Note != ""
	hasArgs := len(e.Args) > 0
	if hasNote {
		vb, err := jsonString(e.Note)
		if err != nil {
			return nil, err
		}
		buf.WriteString("    \"description\": ")
		buf.Write(vb)
		if hasArgs {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	if hasArgs {
		buf.WriteString("    \"placeholders\": {\n")
		for i, a := range e.Args {
			kb, err := json.Marshal(a.Name)
			if err != nil {
				return nil, err
			}
			tb, err := json.Marshal(a.Type)
			if err != nil {
				return nil, err
			}
			buf.WriteString("      ")
			buf.Write(kb)
			buf.WriteString(": {\n        \"type\": ")
			buf.Write(tb)
			buf.WriteString("\n      }")
			if i+1 < len(e.Args) {
				buf.WriteByte(',')
			}
			buf.WriteByte('\n')
		}
		buf.WriteString("    }\n")
	}
	buf.WriteString("  }")
	return buf.Bytes(), nil
}

func jsonString(s string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
