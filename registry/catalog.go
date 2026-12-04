package registry

import "github.com/tidjee-dev/goxmlview/definition"

// openContainers is the nesting rule for flex, grid, card, and section:
// anything except the root, the table-only column, and the select-only
// option.
var openContainers = ChildrenRule{Kind: ChildrenOpen, Exclude: []string{"view", "column", "option"}}

func strProp(name string, values ...string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindString, Values: values}
}

func intRangeProp(name string, min, max int) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindInteger, Min: min, Max: max, HasRange: true}
}

func reqIntRangeProp(name string, min, max int) PropertyDefinition {
	p := intRangeProp(name, min, max)
	p.Required = true
	return p
}

func reqIntProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindInteger, Required: true}
}

func boolProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindBoolean}
}

// withDefault marks the spec default compiled in when the source omits
// the property (§11.2). The default rides the same literal syntax as
// source values, so the compiler interprets it with the same code path.
func withDefault(p PropertyDefinition, d string) PropertyDefinition {
	p.Default, p.HasDefault = d, true
	return p
}

func exprProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindExpression}
}

func bindProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindBinding}
}

func reqDatasetProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindDataset, Required: true}
}

func reqFieldProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindField, Required: true}
}

func reqActionProp(name string) PropertyDefinition {
	return PropertyDefinition{Name: name, Kind: definition.KindAction, Required: true}
}

// transPair declares a translatable literal/key pair (label/label-key),
// one line per attribute so the table below diffs cleanly against §6.
// Required marks the pair: exactly one of the two must be present.
func transPair(name string, required bool) []PropertyDefinition {
	return []PropertyDefinition{
		{Name: name, Kind: definition.KindTranslatable, Required: required},
		{Name: name + "-key", Kind: definition.KindTranslatable, Required: required},
	}
}

func withTransPairs(name string, required bool, rest ...PropertyDefinition) []PropertyDefinition {
	return append(transPair(name, required), rest...)
}

func leaf() ChildrenRule { return ChildrenRule{Kind: ChildrenNone} }

// span is intentionally absent from every component below: it is a
// grid-item hint validated structurally (§6.1, §12 rule 7), not a
// per-component property, so the registry has nothing to declare.

// builtins transcribes the §6 component catalog. Keep it in §6 order.
var builtins = []ComponentDefinition{
	{
		Name:     "flex",
		Category: "container",
		Properties: []PropertyDefinition{
			withDefault(strProp("direction", "vertical", "horizontal"), "vertical"),
			withDefault(strProp("align", "start", "center", "end", "stretch"), "start"),
			withDefault(strProp("justify", "start", "center", "end", "between", "around"), "start"),
			withDefault(intRangeProp("gap", 0, 12), "4"),
			exprProp("visible"),
		},
		Children: openContainers,
	},
	{
		Name:     "grid",
		Category: "container",
		Properties: []PropertyDefinition{
			reqIntRangeProp("columns", 1, 12),
			withDefault(intRangeProp("gap", 0, 12), "4"),
			exprProp("visible"),
		},
		Children: openContainers,
	},
	{
		Name:       "card",
		Category:   "container",
		Properties: withTransPairs("title", false, withDefault(intRangeProp("gap", 0, 12), "4"), exprProp("visible")),
		Children:   openContainers,
	},
	{
		Name:       "section",
		Category:   "container",
		Properties: withTransPairs("title", false, withDefault(intRangeProp("gap", 0, 12), "4"), exprProp("visible")),
		Children:   openContainers,
	},
	{
		Name:       "divider",
		Category:   "container",
		Properties: []PropertyDefinition{exprProp("visible")},
		Children:   leaf(),
	},
	{
		Name:     "heading",
		Category: "content",
		Properties: withTransPairs("text", true,
			reqIntRangeProp("level", 1, 6),
			exprProp("visible"),
		),
		Children: leaf(),
	},
	{
		Name:       "text",
		Category:   "content",
		Properties: withTransPairs("text", true, exprProp("visible")),
		Children:   leaf(),
	},
	{
		Name:     "button",
		Category: "action",
		Properties: withTransPairs("label", true,
			withDefault(strProp("variant", "primary", "secondary", "danger", "ghost"), "secondary"),
			reqActionProp("action"),
			exprProp("disabled"),
			exprProp("visible"),
		),
		Children: leaf(),
		Events:   []EventDefinition{{Name: "click", From: "action"}},
	},
	{
		Name:     "input",
		Category: "form",
		Properties: withTransPairs("placeholder", false,
			bindProp("value"),
			withDefault(strProp("input-type", "text", "number", "email", "password", "date"), "text"),
			withDefault(boolProp("required"), "false"),
			exprProp("disabled"),
			exprProp("visible"),
		),
		Children: leaf(),
		Events:   []EventDefinition{{Name: "change"}},
	},
	{
		Name:     "textarea",
		Category: "form",
		Properties: withTransPairs("placeholder", false,
			bindProp("value"),
			withDefault(boolProp("required"), "false"),
			exprProp("disabled"),
			exprProp("visible"),
		),
		Children: leaf(),
		Events:   []EventDefinition{{Name: "change"}},
	},
	{
		Name:     "select",
		Category: "form",
		Properties: []PropertyDefinition{
			bindProp("value"),
			withDefault(boolProp("required"), "false"),
			exprProp("disabled"),
			exprProp("visible"),
		},
		Children: ChildrenRule{Kind: ChildrenOnly, Only: []string{"option"}},
		Events:   []EventDefinition{{Name: "change"}},
	},
	{
		Name:     "option",
		Category: "form",
		Properties: withTransPairs("label", true,
			PropertyDefinition{Name: "value", Kind: definition.KindString, Required: true},
		),
		Children: leaf(),
	},
	{
		Name:     "checkbox",
		Category: "form",
		Properties: withTransPairs("label", false,
			bindProp("checked"),
			exprProp("disabled"),
			exprProp("visible"),
		),
		Children: leaf(),
		Events:   []EventDefinition{{Name: "change"}},
	},
	{
		Name:     "table",
		Category: "data",
		Properties: []PropertyDefinition{
			reqDatasetProp("data"),
			exprProp("visible"),
		},
		Children: ChildrenRule{Kind: ChildrenOnly, Only: []string{"column"}},
	},
	{
		Name:     "column",
		Category: "data",
		Properties: withTransPairs("label", false,
			reqFieldProp("field"),
		),
		Children: leaf(),
	},
	{
		Name:     "field",
		Category: "data",
		Properties: withTransPairs("label", false,
			reqFieldProp("field"),
			exprProp("value"),
			exprProp("visible"),
		),
		Children: leaf(),
	},
}

// Default returns a Registry with the 16 built-in components (§6)
// already registered. It panics on failure: a duplicate inside our own
// static table is a programmer bug, not a runtime condition — surfacing
// it as a startup crash beats an error return nobody checks. Application
// code paths (Register) still return errors.
func Default() *Registry {
	r := New()
	for _, d := range builtins {
		if err := r.Register(d); err != nil {
			panic("goxmlview: built-in catalog invalid: " + err.Error())
		}
	}
	return r
}
