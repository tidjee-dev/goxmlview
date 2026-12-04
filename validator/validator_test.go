package validator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/parser"
	"github.com/tidjee-dev/goxmlview/registry"
)

const testNS = "https://github.com/tidjee-dev/goxmlview"

func testConfig() core.Config          { return core.DefaultConfig() }
func testRegistry() *registry.Registry { return registry.Default() }

// validateDoc runs the real pipeline: parse, then validate. Most tests go
// through both stages exactly as the engine will drive them.
func validateDoc(t *testing.T, doc string) (definition.Document, []*core.Error) {
	t.Helper()
	parsed, err := parser.ParseString(doc, testConfig(), testRegistry())
	if err != nil {
		t.Fatalf("parse failed, cannot test validation: %v", err)
	}
	return parsed, Validate(parsed, testConfig(), testRegistry())
}

func expectValid(t *testing.T, name, doc string) {
	t.Helper()
	_, errs := validateDoc(t, doc)
	if len(errs) != 0 {
		t.Errorf("%s: expected valid, got:", name)
		for _, e := range errs {
			t.Errorf("  %v", e)
		}
	}
}

func expectInvalid(t *testing.T, name, doc, substr string) {
	t.Helper()
	_, errs := validateDoc(t, doc)
	if len(errs) == 0 {
		t.Fatalf("%s: expected error containing %q, got none", name, substr)
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Error(), substr) {
			found = true
		}
	}
	if !found {
		t.Errorf("%s: no error contains %q, got:", name, substr)
		for _, e := range errs {
			t.Errorf("  %v", e)
		}
	}
}

func viewWrap(inner string) string {
	return `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic">` + inner + `</view>`
}

func TestValidateValidFormView(t *testing.T) {
	expectValid(t, "form", `<view xmlns="`+testNS+`" version="1" id="contacts.form" type="form">`+
		`<flex direction="vertical" gap="4">`+
		`<heading level="1" text-key="contacts.editTitle"/>`+
		`<input bind:value="ui.name" placeholder-key="contacts.name" required="true"/>`+
		`<input bind:value="ui.email" placeholder-key="contacts.email" input-type="email"/>`+
		`<flex direction="horizontal" align="center" justify="end" gap="4">`+
		`<button label-key="common.cancel" action="contacts.cancel"/>`+
		`<button label-key="common.save" variant="primary" action="contacts.save" disabled="state.saving"/>`+
		`</flex></flex></view>`)
}

func TestValidateValidDetailView(t *testing.T) {
	expectValid(t, "detail", `<view xmlns="`+testNS+`" version="1" id="contacts.detail" type="detail">`+
		`<flex direction="vertical" gap="4">`+
		`<heading level="1" text-key="contacts.detailTitle"/>`+
		`<text text="Fallback literal (prototype only)"/>`+
		`<field field="name" label-key="contacts.name"/>`+
		`<field field="email" label-key="contacts.email" visible="permissions.contacts.viewEmail"/>`+
		`<button label-key="common.edit" action="contacts.edit" visible="permissions.contacts.edit"/>`+
		`</flex></view>`)
}

func TestValidateValidListView(t *testing.T) {
	expectValid(t, "list", `<view xmlns="`+testNS+`" version="1" id="contacts.list" type="list">`+
		`<flex direction="vertical" gap="4">`+
		`<flex direction="horizontal" align="center" justify="between">`+
		`<heading level="1" text-key="contacts.title"/>`+
		`<button label-key="common.create" variant="primary" action="contacts.create"/>`+
		`</flex>`+
		`<input placeholder-key="contacts.search" bind:value="ui.search"/>`+
		`<table data="contacts">`+
		`<column field="name" label-key="contacts.name"/>`+
		`<column field="email" label-key="contacts.email"/>`+
		`</table></flex></view>`)
}

// TestValidateInvalidFixtures walks testdata/invalid: every §16.3 fixture
// must be rejected somewhere in the pipeline. Namespace, text content,
// and DOCTYPE die in the parser; the rest die here. The map pins which
// rule fires per file — and the count check forces it to stay in sync
// when fixtures are added: an unmapped file fails the test on purpose,
// so coverage grows without touching test code (fuzz seed corpus next).
func TestValidateInvalidFixtures(t *testing.T) {
	expected := map[string]string{
		"wrong-namespace.xml":      "GXV",
		"text-content.xml":         "mixed text",
		"both-label-and-key.xml":   "mutually exclusive",
		"column-outside-table.xml": "may not appear",
		"two-way-to-data.xml":      "two-way",
		"expr-call.xml":            "function calls",
		"doctype.xml":              "DOCTYPE",
	}
	entries, err := os.ReadDir("../testdata/invalid")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".xml") {
			files = append(files, e.Name())
		}
	}
	if len(files) != len(expected) {
		t.Fatalf("fixture count %d != mapped %d: map every new fixture", len(files), len(expected))
	}
	for _, name := range files {
		substr, ok := expected[name]
		if !ok {
			t.Fatalf("unmapped fixture %q: add its rule to the map", name)
		}
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../testdata/invalid", name))
			if err != nil {
				t.Fatal(err)
			}
			doc, err := parser.ParseString(string(data), testConfig(), testRegistry())
			if err != nil {
				if !strings.Contains(err.Error(), substr) {
					t.Fatalf("parse error %q does not contain %q", err.Error(), substr)
				}
				return
			}
			errs := Validate(doc, testConfig(), testRegistry())
			if len(errs) == 0 {
				t.Fatalf("fixture %q accepted, want error containing %q", name, substr)
			}
			for _, e := range errs {
				if strings.Contains(e.Error(), substr) {
					return
				}
			}
			t.Errorf("no error contains %q, got:", substr)
			for _, e := range errs {
				t.Errorf("  %v", e)
			}
		})
	}
}

// TestValidateSpecInvalidFixtures keeps the inline rule-level cases: the
// fixtures above prove pipeline rejection, these pin exact validator
// messages against hand-written minimal docs.
func TestValidateSpecInvalidFixtures(t *testing.T) {
	tests := []struct{ name, doc, substr string }{
		{"both literal and key",
			viewWrap(`<button label="Save" label-key="common.save" action="contacts.save"/>`),
			"mutually exclusive"},
		{"column outside table",
			viewWrap(`<flex direction="vertical" gap="4"><column field="name"/></flex>`),
			"may not appear inside"},
		{"two-way to business data",
			viewWrap(`<flex direction="vertical" gap="4"><input bind:value="data.contact.name"/></flex>`),
			"two-way"},
		{"expression with call",
			viewWrap(`<flex direction="vertical" gap="4"><button label-key="common.save" action="contacts.save" disabled="isSaving()"/></flex>`),
			"function calls"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			expectInvalid(t, tc.name, tc.doc, tc.substr)
		})
	}
}

func TestValidateUnknownComponent(t *testing.T) {
	expectInvalid(t, "unknown component",
		viewWrap(`<frobnicate blah="1"/>`), "unknown component")
}

func TestValidateBadEnum(t *testing.T) {
	expectInvalid(t, "bad enum",
		viewWrap(`<button label-key="common.save" action="contacts.save" variant="mega"/>`),
		"must be one of")
}

func TestValidateBadInteger(t *testing.T) {
	expectInvalid(t, "bad integer",
		viewWrap(`<heading level="x" text-key="contacts.title"/>`),
		"must be an integer")
}

func TestValidateIntegerRange(t *testing.T) {
	expectInvalid(t, "level range",
		viewWrap(`<heading level="9" text-key="contacts.title"/>`),
		"between 1 and 6")
}

func TestValidateBadBoolean(t *testing.T) {
	expectInvalid(t, "bad boolean",
		viewWrap(`<input required="yes"/>`),
		"true or false")
}

func TestValidateMissingRequired(t *testing.T) {
	expectInvalid(t, "missing label",
		viewWrap(`<button action="contacts.save"/>`),
		"requires")
}

func TestValidateTranslatableBoth(t *testing.T) {
	// Same rule as the spec fixture, on a different component.
	expectInvalid(t, "text both forms",
		viewWrap(`<text text="hi" text-key="common.hi"/>`),
		"mutually exclusive")
}

func TestValidateBadActionPattern(t *testing.T) {
	expectInvalid(t, "action without namespace",
		viewWrap(`<button label-key="common.save" action="save"/>`),
		"invalid action name")
}

func TestValidateBadTranslationKey(t *testing.T) {
	expectInvalid(t, "key without namespace",
		viewWrap(`<heading level="1" text-key="title"/>`),
		"invalid translation key")
}

func TestValidateBadExpressionRoot(t *testing.T) {
	expectInvalid(t, "unknown namespace",
		viewWrap(`<button label-key="common.save" action="contacts.save" visible="foo.bar"/>`),
		"unknown namespace")
}

func TestValidateChainedComparison(t *testing.T) {
	expectInvalid(t, "chained comparison",
		viewWrap(`<button label-key="common.save" action="contacts.save" visible="data.a &lt; data.b &lt; data.c"/>`),
		"at most one comparison")
}

func TestValidateAssignment(t *testing.T) {
	expectInvalid(t, "assignment",
		viewWrap(`<input value='data.contact.name = "x"'/>`),
		"assignments are not supported")
}

func TestValidateParensImbalance(t *testing.T) {
	// The real parser reports the exact shape; the stub only knew
	// "unbalanced". This pins the upgrade.
	expectInvalid(t, "missing paren",
		viewWrap(`<button label-key="common.save" action="contacts.save" visible="((state.saving)"/>`),
		"missing closing parenthesis")
}

func TestValidateBindNotBareRef(t *testing.T) {
	// Parses fine (valid Or expression) but is not a writable reference.
	expectInvalid(t, "compound two-way target",
		viewWrap(`<flex direction="vertical" gap="4"><input bind:value="ui.search || ui.backup"/></flex>`),
		"must target bare")
}

func TestValidateExpressionColumnReported(t *testing.T) {
	doc, err := parser.ParseString(
		viewWrap(`<button label-key="common.save" action="contacts.save" visible="state.ok &amp;&amp; foo.bar"/>`),
		testConfig(), testRegistry())
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	errs := Validate(doc, testConfig(), testRegistry())
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %v", errs)
	}
	if !strings.Contains(errs[0].Error(), "at column 13") {
		t.Errorf("expected expression column in %q", errs[0].Error())
	}
}

func TestValidateSpanExceeds(t *testing.T) {
	expectInvalid(t, "span exceeds columns",
		viewWrap(`<grid columns="2"><card title="a" span="5"/></grid>`),
		"exceeds parent columns")
}

func TestValidateEmptyTable(t *testing.T) {
	expectInvalid(t, "empty table",
		viewWrap(`<table data="contacts"></table>`),
		"at least one column")
}

func TestValidateBadViewType(t *testing.T) {
	doc := viewWrap(`<flex/>`)
	parsed, err := parser.ParseString(doc, testConfig(), testRegistry())
	if err != nil {
		t.Fatal(err)
	}
	parsed.View.Type = "wizard"
	if errs := Validate(parsed, testConfig(), testRegistry()); len(errs) == 0 {
		t.Error("expected unknown view type error")
	}
}

func TestValidateExpressionTooLong(t *testing.T) {
	cfg := testConfig()
	cfg.MaxExpressionLength = 8
	doc := viewWrap(`<button label-key="common.save" action="contacts.save" visible="state.saving"/>`)
	parsed, err := parser.ParseString(doc, testConfig(), testRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if errs := Validate(parsed, cfg, testRegistry()); len(errs) == 0 {
		t.Error("expected length error")
	}
}

// Hand-built ASTs prove the validator runs standalone: it re-checks what
// the parser would have caught, instead of trusting pipeline invariants.
func TestValidateHandBuiltUnknownProperty(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component:  "flex",
		Properties: []definition.Property{{Name: "bogus", Kind: definition.KindString, Value: "1"}},
	}}}
	errs := Validate(doc, testConfig(), testRegistry())
	if len(errs) == 0 {
		t.Fatal("expected unknown property error")
	}
	if !strings.Contains(errs[0].Error(), "unknown property") {
		t.Errorf("got %v", errs[0])
	}
}

func TestValidateHandBuiltWrongKind(t *testing.T) {
	doc := definition.Document{View: definition.View{ID: "a.b", Type: "generic", Root: definition.Node{
		Component:  "flex",
		Properties: []definition.Property{{Name: "direction", Kind: definition.KindInteger, Value: "1"}},
	}}}
	if errs := Validate(doc, testConfig(), testRegistry()); len(errs) == 0 {
		t.Error("expected wrong-kind error")
	}
}

func TestValidateNilRegistry(t *testing.T) {
	doc, err := parser.ParseString(viewWrap(`<flex/>`), testConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if errs := Validate(doc, testConfig(), nil); len(errs) != 0 {
		t.Errorf("nil registry should mean built-ins, got %v", errs)
	}
}

func singleBaseRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	r := registry.New()
	err := r.Register(registry.ComponentDefinition{
		Name:     "card",
		Category: "container",
		Properties: []registry.PropertyDefinition{
			{Name: "title", Kind: definition.KindTranslatable, Required: true},
		},
		Children: registry.ChildrenRule{Kind: registry.ChildrenNone},
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestValidateSingleDeclaredPair(t *testing.T) {
	// The brief's §10 shape: only the base is declared. Literal, key,
	// and required-satisfied-by-key all validate; both at once fails.
	r := singleBaseRegistry(t)
	for _, tc := range []struct{ name, inner string }{
		{"literal", `<card title="Sales"/>`},
		{"key", `<card title-key="sales.title"/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parser.ParseString(viewWrap(tc.inner), testConfig(), r)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if errs := Validate(doc, testConfig(), r); len(errs) != 0 {
				t.Errorf("expected valid, got %v", errs)
			}
		})
	}
	doc, err := parser.ParseString(viewWrap(`<card title="Sales" title-key="sales.title"/>`), testConfig(), r)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if errs := Validate(doc, testConfig(), r); len(errs) == 0 {
		t.Error("expected mutual-exclusion error, got nil")
	}
}
