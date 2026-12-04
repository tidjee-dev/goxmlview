// Package validator checks a parsed document against the registry and
// the GXV rules (docs/GXV-SPEC.md §12). It collects every problem it
// finds instead of failing fast, so one run surfaces the whole list.
//
// Split of duties, stated once: the parser proves shape (structure,
// attribute slots, malformed values); the validator judges meaning
// (names, patterns, enums, ranges, pairs, bindings, expression syntax).
// Either stage runs standalone on hand-built input — neither trusts the
// other — which is what makes each independently testable.
package validator

import (
	"fmt"
	"strings"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

// Validate checks doc against reg under cfg's limits (expression source
// length) and returns every diagnostic found. A nil registry means the
// built-ins. The result is a typed slice — callers need Element/Line
// access for reporting, which []error would bury behind unwrapping.
// A nil result means valid.
func Validate(doc definition.Document, cfg core.Config, reg *registry.Registry) []*core.Error {
	if err := cfg.Validate(); err != nil {
		return []*core.Error{{Msg: fmt.Sprintf("invalid config: %v", err)}}
	}
	if reg == nil {
		reg = registry.Default()
	}
	v := &validator{cfg: cfg, reg: reg}
	v.view(doc.View)
	return v.errs
}

type validator struct {
	cfg  core.Config
	reg  *registry.Registry
	errs []*core.Error
}

// at records a diagnostic. Locations come from the AST node at hand;
// hand-built nodes with zero locations still format (fields omit).
func (v *validator) at(line, col int, element, format string, args ...any) {
	v.errs = append(v.errs, &core.Error{
		Line:    line,
		Column:  col,
		Element: element,
		Msg:     fmt.Sprintf(format, args...),
	})
}

// view checks the root: id pattern, type enum, then the tree. Version
// was enforced by the parser; patterns and enums live here.
func (v *validator) view(view definition.View) {
	if !validViewID(view.ID) {
		v.at(view.Line, view.Column, "view", "invalid view id %q", view.ID)
	}
	switch view.Type {
	case "generic", "list", "form", "detail", "kanban":
	default:
		v.at(view.Line, view.Column, "view", "unknown view type %q", view.Type)
	}
	if view.Root.Component == "" {
		v.at(view.Line, view.Column, "view", "view must contain exactly one root component")
		return
	}
	v.node(&view.Root, nil)
}

// node checks one element: name, properties, bindings, span, children.
func (v *validator) node(n *definition.Node, parent *definition.Node) {
	def, ok := v.reg.Lookup(n.Component)
	if !ok {
		v.at(n.Line, n.Column, n.Component, "unknown component %q", n.Component)
		// Still walk children: one run should surface the whole list,
		// and children are independent of their parent's existence.
		for i := range n.Children {
			v.node(&n.Children[i], n)
		}
		return
	}
	v.properties(n, &def)
	v.bindings(n, &def)
	v.span(n, parent)
	for i := range n.Children {
		c := &n.Children[i]
		if !def.Children.Allows(c.Component) {
			v.at(c.Line, c.Column, c.Component, "%q may not appear inside %q", c.Component, n.Component)
		}
		v.node(c, n)
	}
	if n.Component == "table" && len(n.Children) == 0 {
		v.at(n.Line, n.Column, "table", "table requires at least one column")
	}
}

// lookupProp finds a declared property by exact name.
func lookupProp(def *registry.ComponentDefinition, name string) (registry.PropertyDefinition, bool) {
	for _, p := range def.Properties {
		if p.Name == name {
			return p, true
		}
	}
	return registry.PropertyDefinition{}, false
}

// isPairMember reports whether name belongs to a translatable pair: the
// base is declared with a translatable kind (the twin may be declared
// too, or implied via Resolve).
func isPairMember(def *registry.ComponentDefinition, name string) bool {
	base := name
	if strings.HasSuffix(base, "-key") {
		base = base[:len(base)-4]
	}
	bd, ok := lookupProp(def, base)
	if !ok || bd.Kind != definition.KindTranslatable {
		return false
	}
	return true
}
