package parser

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

const testNS = "https://github.com/tidjee-dev/goxmlview"

func testConfig() core.Config {
	return core.DefaultConfig()
}

func validDoc() string {
	return `<view xmlns="` + testNS + `" version="1" id="contacts.list" type="list">` + "\n" +
		`  <flex direction="vertical" gap="4"/>` + "\n" +
		`</view>`
}

func mustParse(t *testing.T, s string) {
	t.Helper()
	if _, err := ParseString(s, testConfig(), nil); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
}

func mustFail(t *testing.T, s string, cfg core.Config, substr string) *core.Error {
	t.Helper()
	_, err := ParseString(s, cfg, nil)
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", substr)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Fatalf("error %q does not contain %q", err.Error(), substr)
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T, want *core.Error", err)
	}
	return target
}

func TestParseMinimalValid(t *testing.T) {
	doc, err := ParseString(validDoc(), testConfig(), nil)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	if doc.View.ID != "contacts.list" || doc.View.Type != "list" {
		t.Errorf("view = %+v", doc.View)
	}
	if doc.View.Line != 1 {
		t.Errorf("view line = %d, want 1", doc.View.Line)
	}
	root := doc.View.Root
	if root.Component != "flex" {
		t.Errorf("root = %q, want flex", root.Component)
	}
	if root.Line != 2 {
		t.Errorf("root line = %d, want 2", root.Line)
	}
	if root.Column != 3 {
		t.Errorf("root column = %d, want 3 (two-space indent)", root.Column)
	}
}

func TestParsePrefixedNamespace(t *testing.T) {
	s := `<gxv:view xmlns:gxv="` + testNS + `" version="1" id="a.b" type="generic"><gxv:flex/></gxv:view>`
	doc, err := ParseString(s, testConfig(), nil)
	if err != nil {
		t.Fatalf("prefixed namespace rejected: %v", err)
	}
	if doc.View.Root.Component != "flex" {
		t.Errorf("root = %q", doc.View.Root.Component)
	}
}

func TestParseWrongNamespace(t *testing.T) {
	s := `<view xmlns="http://example.com/other" version="1" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "GXV")
}

func TestParseNotAView(t *testing.T) {
	mustFail(t, `<flex/>`, testConfig(), "GXV")
}

func TestParseTwoRoots(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex/><flex/></view>`
	mustFail(t, s, testConfig(), "exactly one root")
}

func TestParseNoRoot(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"></view>`
	mustFail(t, s, testConfig(), "exactly one root")
}

func TestParseTextContent(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex>hello</flex></view>`
	mustFail(t, s, testConfig(), "mixed text")
}

func TestParseDoctypeRejected(t *testing.T) {
	s := `<?xml version="1.0"?>` + "\n" +
		`<!DOCTYPE view [ <!ENTITY xxe SYSTEM "file:///etc/passwd"> ]>` + "\n" +
		`<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "DOCTYPE")
}

func TestParseProcInstRejected(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><?php echo ?><flex/></view>`
	mustFail(t, s, testConfig(), "processing instructions")
}

func TestParseBadVersion(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="2" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "unsupported version")
}

func TestParseMissingID(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), `"id"`)
}

func TestParseOversized(t *testing.T) {
	cfg := testConfig()
	cfg.MaxDocumentSize = 64
	mustFail(t, validDoc(), cfg, "exceeds")
}

func TestParseDepthExceeded(t *testing.T) {
	cfg := testConfig()
	cfg.MaxNestingDepth = 3
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex><flex><flex/></flex></flex></view>`
	mustFail(t, s, cfg, "nesting depth")
}

func TestParseEmpty(t *testing.T) {
	mustFail(t, ``, testConfig(), "empty document")
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "view.xml")
	if err := os.WriteFile(path, []byte(validDoc()), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := ParseFile(path, testConfig(), nil)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if doc.View.ID != "contacts.list" {
		t.Errorf("ID = %q", doc.View.ID)
	}
}

func TestParseFileMissing(t *testing.T) {
	_, err := ParseFile(filepath.Join(t.TempDir(), "nope.xml"), testConfig(), nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T", err)
	}
	if target.File == "" {
		t.Error("missing File on file-open error")
	}
}

func TestParseFileStampsName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.xml")
	os.WriteFile(path, []byte(`<view/>`), 0o644)
	_, err := ParseFile(path, testConfig(), nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T", err)
	}
	if target.File != path {
		t.Errorf("File = %q, want %q", target.File, path)
	}
}

func TestParseCommentIgnored(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><!-- hi --><flex/><!-- bye --></view>`
	mustParse(t, s)
}

// TestParseValidFixtures parses every file in testdata/valid. Adding a
// fixture extends coverage without touching test code — the corpus is
// the seed for Phase 2 fuzzing.
func TestParseValidFixtures(t *testing.T) {
	entries, err := os.ReadDir("../testdata/valid")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no valid fixtures")
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".xml") {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			doc, err := ParseFile(filepath.Join("../testdata/valid", e.Name()), testConfig(), nil)
			if err != nil {
				t.Fatalf("valid fixture rejected: %v", err)
			}
			if doc.View.Root.Component == "" {
				t.Error("empty root")
			}
		})
	}
}

// fullDoc exercises every AST slot: translatable pairs, enums, booleans,
// one-way... (two-way here), dataset refs, field refs, expressions.
func fullDoc() string {
	return `<view xmlns="` + testNS + `" version="1" id="contacts.list" type="list">` + "\n" +
		`  <flex direction="vertical" gap="4">` + "\n" +
		`    <flex direction="horizontal" align="center" justify="between">` + "\n" +
		`      <heading level="1" text-key="contacts.title"/>` + "\n" +
		`      <button label-key="common.create" variant="primary" action="contacts.create"/>` + "\n" +
		`    </flex>` + "\n" +
		`    <input placeholder-key="contacts.search" bind:value="ui.search"/>` + "\n" +
		`    <table data="contacts">` + "\n" +
		`      <column field="name" label-key="contacts.name"/>` + "\n" +
		`      <column field="email" label-key="contacts.email"/>` + "\n" +
		`    </table>` + "\n" +
		`  </flex>` + "\n" +
		`</view>`
}

func propByName(t *testing.T, ps []definition.Property, name string) definition.Property {
	t.Helper()
	for _, p := range ps {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("property %q not found in %+v", name, ps)
	return definition.Property{}
}

func TestParseFullListView(t *testing.T) {
	doc, err := ParseString(fullDoc(), testConfig(), nil)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	kids := doc.View.Root.Children
	if len(kids) != 3 {
		t.Fatalf("root children = %d, want 3", len(kids))
	}

	inner := kids[0].Children
	if len(inner) != 2 || inner[0].Component != "heading" || inner[1].Component != "button" {
		t.Fatalf("inner row = %+v", kids[0].Children)
	}
	headingText := propByName(t, inner[0].Properties, "text-key")
	if headingText.Kind != definition.KindTranslatable || headingText.Key != "contacts.title" || headingText.Value != "" {
		t.Errorf("heading text = %+v", headingText)
	}
	btn := inner[1]
	if got := propByName(t, btn.Properties, "label-key"); got.Key != "common.create" {
		t.Errorf("button label = %+v", got)
	}
	if got := propByName(t, btn.Properties, "variant"); got.Value != "primary" || got.Kind != definition.KindString {
		t.Errorf("button variant = %+v", got)
	}
	if got := propByName(t, btn.Properties, "action"); got.Value != "contacts.create" || got.Kind != definition.KindAction {
		t.Errorf("button action = %+v", got)
	}

	input := kids[1]
	// No materialized defaults: the parser files what the source says;
	// input-type/required appear at compile time (§11.2).
	if len(input.Properties) != 1 {
		t.Errorf("input properties = %+v, want only placeholder-key", input.Properties)
	}
	if got := propByName(t, input.Properties, "placeholder-key"); got.Key != "contacts.search" {
		t.Errorf("placeholder = %+v", got)
	}
	if len(input.Bindings) != 1 {
		t.Fatalf("input bindings = %+v", input.Bindings)
	}
	b := input.Bindings[0]
	if b.Property != "value" || b.Ref != "ui.search" || b.Mode != definition.ModeTwoWay {
		t.Errorf("binding = %+v", b)
	}

	table := kids[2]
	if got := propByName(t, table.Properties, "data"); got.Kind != definition.KindDataset || got.Value != "contacts" {
		t.Errorf("table data = %+v", got)
	}
	cols := table.Children
	if len(cols) != 2 || cols[1].Component != "column" {
		t.Fatalf("columns = %+v", cols)
	}
	if got := propByName(t, cols[1].Properties, "field"); got.Kind != definition.KindField || got.Value != "email" {
		t.Errorf("column field = %+v", got)
	}

	// The compiler owns events: the parser files action attributes as
	// properties and leaves Events empty (documented in xml.go).
	if len(btn.Events) != 0 {
		t.Errorf("parser must not populate Events, got %+v", btn.Events)
	}
}

func TestParseBindDualAcceptance(t *testing.T) {
	body := "\n" + `  <flex direction="vertical">` + "\n" +
		`    <input bind:value="ui.search"/>` + "\n" +
		`  </flex>` + "\n"
	plain := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic">` + body + `</view>`
	declared := `<view xmlns="` + testNS + `" xmlns:bind="https://github.com/tidjee-dev/goxmlview/bind" version="1" id="a.b" type="generic">` + body + `</view>`
	a, err := ParseString(plain, testConfig(), nil)
	if err != nil {
		t.Fatalf("plain: %v", err)
	}
	b, err := ParseString(declared, testConfig(), nil)
	if err != nil {
		t.Fatalf("declared: %v", err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("wire forms differ:\nplain: %+v\ndeclared: %+v", a.View.Root.Children, b.View.Root.Children)
	}
}

func TestParseSpanAccepted(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic">` +
		`<grid columns="3"><card title="a" span="2"/><card title="b"/></grid></view>`
	doc, err := ParseString(s, testConfig(), nil)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	cards := doc.View.Root.Children
	if !cards[0].HasSpan || cards[0].Span != 2 {
		t.Errorf("card[0] span = %d/%v", cards[0].Span, cards[0].HasSpan)
	}
	if cards[1].HasSpan {
		t.Errorf("card[1] should not have span: %+v", cards[1])
	}
}

func TestParseSpanOutsideGrid(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex><card title="a" span="2"/></flex></view>`
	mustFail(t, s, testConfig(), "span")
}

func TestParseSpanNonInteger(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><grid columns="3"><card title="a" span="x"/></grid></view>`
	mustFail(t, s, testConfig(), "span")
}

func TestParseSpanZero(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><grid columns="3"><card title="a" span="0"/></grid></view>`
	mustFail(t, s, testConfig(), "span")
}

func TestParseSpanExceedsColumnsPasses(t *testing.T) {
	// Range against the parent's columns needs cross-node context: the
	// validator's job (§12 rule 7). The parser records and moves on.
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><grid columns="2"><card title="a" span="5"/></grid></view>`
	mustParse(t, s)
}

func TestParseUnknownAttribute(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex bogus="1"/></view>`
	mustFail(t, s, testConfig(), "unknown attribute")
}

func TestParseBindOnLiteralProp(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><button bind:label="ui.x" action="a.b"/></view>`
	mustFail(t, s, testConfig(), "two-way binding")
}

func TestParseValueAndBindValue(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><input value="a" bind:value="ui.search"/></view>`
	mustFail(t, s, testConfig(), "mutually exclusive")
}

func TestParseUnknownComponentPasses(t *testing.T) {
	// Names are the validator's territory: unknown components (and their
	// attributes, dropped opaquely) must survive parsing.
	doc, err := ParseString(`<view xmlns="`+testNS+`" version="1" id="a.b" type="generic"><frobnicate blah="1"/></view>`, testConfig(), nil)
	if err != nil {
		t.Fatalf("unknown component must parse: %v", err)
	}
	if doc.View.Root.Component != "frobnicate" {
		t.Errorf("root = %q", doc.View.Root.Component)
	}
}

func TestParseCustomComponent(t *testing.T) {
	r := registry.New()
	if err := r.Register(registry.ComponentDefinition{
		Name:     "chart",
		Category: "data",
		Properties: []registry.PropertyDefinition{
			{Name: "type", Kind: definition.KindString, Required: true},
			{Name: "title", Kind: definition.KindString},
		},
	}); err != nil {
		t.Fatal(err)
	}
	doc, err := ParseString(`<view xmlns="`+testNS+`" version="1" id="a.b" type="generic"><chart type="bar" title="Sales"/></view>`, testConfig(), r)
	if err != nil {
		t.Fatalf("custom component: %v", err)
	}
	root := doc.View.Root
	if got := propByName(t, root.Properties, "type"); got.Value != "bar" {
		t.Errorf("chart type = %+v", got)
	}
}

func TestParseTranslatableFallback(t *testing.T) {
	// A single-declared translatable base accepts the -key spelling;
	// the parser files it as a translation Key without a twin entry.
	r := registry.New()
	if err := r.Register(registry.ComponentDefinition{
		Name: "card",
		Properties: []registry.PropertyDefinition{
			{Name: "title", Kind: definition.KindTranslatable},
		},
	}); err != nil {
		t.Fatal(err)
	}
	doc, err := ParseString(`<view xmlns="`+testNS+`" version="1" id="a.b" type="generic"><card title-key="t.hi"/></view>`, testConfig(), r)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	got := propByName(t, doc.View.Root.Properties, "title-key")
	if got.Kind != definition.KindTranslatable || got.Key != "t.hi" || got.Value != "" {
		t.Errorf("fallback filed wrong: %+v", got)
	}
}

func TestParseTranslatableFallbackRejectsPlain(t *testing.T) {
	// A -key spelling on a non-translatable base is still unknown.
	r := registry.New()
	if err := r.Register(registry.ComponentDefinition{
		Name:       "box",
		Properties: []registry.PropertyDefinition{{Name: "gap", Kind: definition.KindInteger}},
	}); err != nil {
		t.Fatal(err)
	}
	_, err := ParseString(`<view xmlns="`+testNS+`" version="1" id="a.b" type="generic"><box gap-key="x"/></view>`, testConfig(), r)
	if err == nil {
		t.Fatal("expected unknown attribute error, got nil")
	}
}
