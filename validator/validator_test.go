package validator

import (
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/parser"
	"github.com/tidjee-dev/goxmlview/registry"
)

const testNS = "https://github.com/tidjee-dev/goxmlview"

func testConfig() goxmlview.Config     { return goxmlview.DefaultConfig() }
func testRegistry() *registry.Registry { return registry.Default() }

// validateDoc runs the real pipeline: parse, then validate. Most tests go
// through both stages exactly as the engine will drive them.
func validateDoc(t *testing.T, doc string) (definition.Document, []*goxmlview.Error) {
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

// TestValidateSpecInvalidFixtures maps every §16.3 invalid example to the
// rule that fires. Namespace, text, and DOCTYPE die in the parser — those
// three assert pipeline rejection, not a validator rule.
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
		viewWrap(`<button label-key="common.save" action="contacts.save" visible="a &lt; b &lt; c"/>`),
		"at most one comparison")
}

func TestValidateAssignment(t *testing.T) {
	expectInvalid(t, "assignment",
		viewWrap(`<input value='data.contact.name = "x"'/>`),
		"assignments are not supported")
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
