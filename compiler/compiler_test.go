package compiler

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/parser"
	"github.com/tidjee-dev/goxmlview/registry"
	"github.com/tidjee-dev/goxmlview/validator"
)

var update = flag.Bool("update", false, "regenerate testdata/compiled golden files (verify the diff by hand before committing)")

// compileFixture runs the full pipeline on a valid fixture: parse,
// validate, compile. Goldens pin the end-to-end contract, not just the
// compiler in isolation — pipeline drift breaks them loudly.
func compileFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", "valid", name+".xml"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := parser.ParseBytes(data, core.DefaultConfig(), nil)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	if errs := validator.Validate(doc, core.DefaultConfig(), nil); len(errs) != 0 {
		t.Fatalf("fixture %s invalid: %v", name, errs)
	}
	view, err := Compile(doc, nil)
	if err != nil {
		t.Fatalf("compile %s: %v", name, err)
	}
	got, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(got, '\n')
}

func TestCompileGolden(t *testing.T) {
	for _, name := range []string{"list", "form", "detail"} {
		t.Run(name, func(t *testing.T) {
			got := compileFixture(t, name)
			path := filepath.Join("..", "testdata", "compiled", name+".json")
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("golden missing (run with -update, verify, commit): %v", err)
			}
			if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
				t.Errorf("golden mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
			}
		})
	}
}

func TestCompileSpanHandBuilt(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component: "grid",
		Properties: []definition.Property{
			{Name: "columns", Kind: definition.KindInteger, Value: "2"},
			{Name: "gap", Kind: definition.KindInteger, Value: "4"},
		},
		Children: []definition.Node{{
			Component:  "card",
			Properties: []definition.Property{{Name: "title", Kind: definition.KindTranslatable, Key: "sales.top"}},
			Span:       2,
			HasSpan:    true,
		}},
	}}}
	view, err := Compile(doc, registry.Default())
	if err != nil {
		t.Fatal(err)
	}
	span, ok := view.Root.Children[0].Properties["span"]
	if !ok {
		t.Fatal("span missing from compiled properties")
	}
	got, _ := json.Marshal(span)
	if string(got) != `{"kind":"integer","value":2}` {
		t.Errorf("span = %s", got)
	}
	if _, ok := view.Root.Properties["data"]; ok {
		t.Error("grid should not gain undeclared properties")
	}
}

func TestCompileUnknownComponent(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{Component: "frobnicate"}}}
	if _, err := Compile(doc, nil); err == nil {
		t.Error("expected unknown component error, got nil")
	}
}

func TestCompileMissingRequired(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component:  "heading",
		Properties: []definition.Property{{Name: "level", Kind: definition.KindInteger, Value: "1"}},
	}}}
	if _, err := Compile(doc, nil); err == nil {
		t.Error("expected missing text error, got nil")
	}
}

func TestCompileUnconvertibleInt(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component: "heading",
		Properties: []definition.Property{
			{Name: "level", Kind: definition.KindInteger, Value: "1"},
			{Name: "text", Kind: definition.KindTranslatable, Key: "t.hi"},
		},
	}}}
	// Sanity: a valid hand-built node compiles (validator would also pass it).
	if _, err := Compile(doc, nil); err != nil {
		t.Fatalf("valid hand-built node: %v", err)
	}
	bad := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component: "heading",
		Properties: []definition.Property{
			{Name: "text", Kind: definition.KindTranslatable, Key: "t.hi"},
			{Name: "level", Kind: definition.KindInteger, Value: "high"},
		},
	}}}
	if _, err := Compile(bad, nil); err == nil {
		t.Error("expected integer conversion error, got nil")
	}
}
