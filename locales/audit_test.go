package locales_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"livedoki/locales"
	"livedoki/locales/internal/catalogsrc"
)

func TestSystemLanguageOption(t *testing.T) {
	for tag, want := range map[string]string{"zh-Hans": "系统", "ja": "システム", "en": "System"} {
		if got := locales.In(tag).LangFollowSystem(); got != want {
			t.Errorf("%s language option = %q, want %q", tag, got, want)
		}
	}
}

func TestCalendarViewTooltips(t *testing.T) {
	m := locales.In("en")
	for i, view := range []struct{ short, full string }{
		{m.ModeMonth(), "Month"}, {m.ModeWeek(), "Week"}, {m.ModeDay(), "Day"}, {m.ModeAgenda(), "List"},
	} {
		shortcut := "Ctrl+" + strconv.Itoa(i+1)
		if got := m.ToolbarViewLabel(view.short, shortcut); got != view.full+" view ("+shortcut+")" {
			t.Errorf("tooltip for %q = %q", view.short, got)
		}
	}
}

// The split-flap boards draw the number separately. The inspector uses
// a complete phrase for the same counts.
func TestEnglishCalendarCounts(t *testing.T) {
	m := locales.In("en")
	for _, tc := range []struct {
		n              int
		shows, tickets string
	}{
		{0, "shows", "ticket dates"},
		{1, "show", "ticket date"},
		{2, "shows", "ticket dates"},
	} {
		if m.StatShows(tc.n) != tc.shows || m.StatTickets(tc.n) != tc.tickets {
			t.Errorf("units for %d = %q, %q", tc.n, m.StatShows(tc.n), m.StatTickets(tc.n))
		}
		prefix := strconv.Itoa(tc.n) + " "
		if m.InspectorDayLives(tc.n) != prefix+tc.shows || m.InspectorDayTickets(tc.n) != prefix+tc.tickets {
			t.Errorf("inspector counts for %d = %q, %q", tc.n, m.InspectorDayLives(tc.n), m.InspectorDayTickets(tc.n))
		}
	}
}

// TestCatalogSync ensures generated locales/<tag>.json files always match
// locales/catalog/*.yaml so nobody edits generated JSON directly.
func TestCatalogSync(t *testing.T) {
	cat, err := catalogsrc.Load("catalog")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	want, err := cat.RenderJSON()
	if err != nil {
		t.Fatalf("render catalog: %v", err)
	}
	for _, loc := range cat.Meta.Locales {
		path := loc + ".json"
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v (run: go generate ./locales)", path, err)
		}
		if !bytes.Equal(got, want[loc]) {
			t.Errorf("%s is out of sync with locales/catalog/*.yaml; run: go generate ./locales", path)
		}
	}
}

// TestCatalogQuality enforces uniqueness, glossary rules from _meta.yaml,
// and zero orphan keys by checking generated accessors against Go source.
func TestCatalogQuality(t *testing.T) {
	cat, err := catalogsrc.Load("catalog")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	// 1. Exact multi-locale duplicate detection.
	seen := map[string]catalogsrc.Entry{}
	for _, e := range cat.Entries {
		parts := make([]string, len(cat.Meta.Locales))
		for i, loc := range cat.Meta.Locales {
			parts[i] = e.Values[loc]
		}
		sig := strings.Join(parts, "\x00")
		if prev, ok := seen[sig]; ok && !e.AllowDup && !prev.AllowDup {
			t.Errorf("duplicate message across all locales: %s:%s and %s:%s (%q); consolidate or set allow_dup: true",
				prev.File, prev.Key, e.File, e.Key, e.Values[cat.Meta.Source])
			continue
		}
		seen[sig] = e
	}

	// 2. Forbidden terms in source locale.
	for _, e := range cat.Entries {
		src := e.Values[cat.Meta.Source]
		for _, f := range cat.Meta.ForbiddenTerms {
			if f.Term != "" && strings.Contains(src, f.Term) {
				t.Errorf("%s:%s uses forbidden term %q (prefer %q): %q", e.File, e.Key, f.Term, f.Prefer, src)
			}
		}
	}

	// 3. Orphan generated accessor detection (exact AST scan of catalog_gen.go).
	fset := token.NewFileSet()
	genFile, err := parser.ParseFile(fset, "catalog_gen.go", nil, 0)
	if err != nil {
		t.Fatalf("parse catalog_gen.go: %v", err)
	}
	var funcs []string
	for _, decl := range genFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Name.Name == "In" {
			continue
		}
		funcs = append(funcs, fn.Name.Name)
	}
	repoRoot := filepath.Clean("..")
	var allGo strings.Builder
	err = filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repoRoot, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch rel {
			case "build", ".mygo", ".git", ".agents", "exports", "locales/internal":
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || rel == "locales/catalog_gen.go" || rel == "locales/audit_test.go" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		allGo.Write(b)
		allGo.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}
	haystack := allGo.String()
	for _, name := range funcs {
		re := regexp.MustCompile(`\.` + regexp.QuoteMeta(name) + `\b`)
		if !re.MatchString(haystack) {
			t.Errorf("orphan catalog accessor %q is never called in Go source; remove it from locales/catalog/*.yaml and run go generate ./locales", name)
		}
	}
}

var asciiWordRe = regexp.MustCompile(`[A-Za-z]{2,}`)

// TestNoHardcodedCopyAST blocks new hardcoded Chinese strings and literal
// English ui.Text labels in application code outside explicit data packages.
func TestNoHardcodedCopyAST(t *testing.T) {
	repoRoot := filepath.Clean("..")
	skipPrefixes := []string{
		"locales/",
		"internal/parser/",
		"internal/normalize/",
		"internal/geo/",
		"internal/sources/_audit/",
		"cmd/export/",
		"exports/",
		".agents/",
		"build/",
		".mygo/",
		".git/",
	}
	skipFiles := map[string]bool{
		"internal/sources/demo.go": true,
		"internal/sources/api.go":  true,
		"internal/views/places.go": true,
	}
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repoRoot, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			for _, p := range skipPrefixes {
				if rel+"/" == p || strings.HasPrefix(rel+"/", p) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") || skipFiles[rel] {
			return nil
		}
		checkFileAST(t, path, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}
}

func checkFileAST(t *testing.T, path, rel string) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("read %s: %v", rel, err)
		return
	}
	lines := strings.Split(string(src), "\n")
	ignored := func(line int) bool {
		return line >= 1 && line <= len(lines) && strings.Contains(lines[line-1], "i18n:ignore")
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		t.Errorf("parse %s: %v", rel, err)
		return
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BasicLit:
			if x.Kind != token.STRING {
				return true
			}
			pos := fset.Position(x.Pos())
			if ignored(pos.Line) {
				return true
			}
			val, err := strconv.Unquote(x.Value)
			if err != nil {
				return true
			}
			if containsHan(val) {
				t.Errorf("%s:%d: hardcoded Han string %q; move to locales/catalog/*.yaml (or annotate // i18n:ignore if non-UI data)", rel, pos.Line, val)
			}
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Text" || len(x.Args) != 2 {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "ui" {
				return true
			}
			lit, ok := x.Args[1].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			pos := fset.Position(lit.Pos())
			if ignored(pos.Line) {
				return true
			}
			val, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if asciiWordRe.MatchString(val) {
				t.Errorf("%s:%d: hardcoded ui.Text literal %q; move to locales/catalog/*.yaml (or annotate // i18n:ignore)", rel, pos.Line, val)
			}
		}
		return true
	})
}

func containsHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
