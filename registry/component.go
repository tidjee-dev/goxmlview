package registry

import (
	"slices"
	"strings"

	"github.com/tidjee-dev/goxmlview/definition"
)

// ChildrenKind selects how a component constrains its children.
type ChildrenKind string

const (
	// ChildrenNone forbids children (leaves). It is also the zero
	// value: forgetting a rule fails closed (loud rejection), never open.
	ChildrenNone ChildrenKind = "none"
	// ChildrenOnly allows exactly the components in Only.
	ChildrenOnly ChildrenKind = "only"
	// ChildrenOpen allows any component except those in Exclude.
	ChildrenOpen ChildrenKind = "open"
)

// ChildrenRule constrains which components may nest inside a component.
type ChildrenRule struct {
	Kind ChildrenKind
	// Only is the exhaustive allowlist (Kind == ChildrenOnly).
	Only []string
	// Exclude lists forbidden components (Kind == ChildrenOpen).
	Exclude []string
}

// Allows reports whether a child component may nest inside.
func (r ChildrenRule) Allows(name string) bool {
	switch r.Kind {
	case ChildrenOnly:
		return slices.Contains(r.Only, name)
	case ChildrenOpen:
		return !slices.Contains(r.Exclude, name)
	default: // ChildrenNone and zero value: closed
		return false
	}
}

// EventDefinition names an interaction slot and, optionally, the
// property whose action value fills it. A component like button
// declares {click, action}: its `action` attribute normalizes into the
// click event at compile time (§10). Interactive-only slots (input
// change) leave From empty: the frontend dispatches them, the
// application handles them, and no attribute feeds them.
type EventDefinition struct {
	Name string
	From string
}

// ComponentDefinition describes one component: its properties, nesting,
// and events. Definitions are data; the validator interprets them.
type ComponentDefinition struct {
	Name string
	// Category is one of container, content, form, data, action (§6).
	Category   string
	Properties []PropertyDefinition
	Children   ChildrenRule
	// Events lists interaction slots; see EventDefinition.
	Events []EventDefinition
}

// Resolve returns the declaration for an attribute name. Exact matches
// win; otherwise a "-key" suffix falls back to a translatable base
// (title-key resolves through title), so custom components declare only
// the base form and both spellings work. Anything else is undeclared.
// Parser, validator, and compiler all resolve through here: one rule,
// one place.
func (d ComponentDefinition) Resolve(name string) (PropertyDefinition, bool) {
	for _, p := range d.Properties {
		if p.Name == name {
			return p, true
		}
	}
	if strings.HasSuffix(name, "-key") {
		if base, ok := d.resolveExact(name[:len(name)-4]); ok && base.Kind == definition.KindTranslatable {
			return base, true
		}
	}
	return PropertyDefinition{}, false
}

func (d ComponentDefinition) resolveExact(name string) (PropertyDefinition, bool) {
	for _, p := range d.Properties {
		if p.Name == name {
			return p, true
		}
	}
	return PropertyDefinition{}, false
}
