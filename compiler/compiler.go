// Package compiler translates definition ASTs into runtime definitions
// (docs/GXV-SPEC.md §11): materializing defaults, preserving translation
// keys and binding modes, and normalizing action attributes into events.
// The AST is validated input; the compiler interprets, never re-checks
// validity — but it does enforce its own preconditions (defined
// components, present inputs, convertible values), because silently
// emitting a corrupt runtime would be worse than refusing. Hand-built or
// unvalidated ASTs therefore fail loudly instead of compiling quietly.
package compiler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
	"github.com/tidjee-dev/goxmlview/runtime"
)

// Compile converts doc into its runtime definition (§11). A nil reg
// means the built-ins. Defaults materialize (§11.2), action attributes
// normalize into events (§10), and source strings carry over verbatim
// (expressions, refs) so adapters evaluate exactly what authors wrote.
func Compile(doc definition.Document, reg *registry.Registry) (runtime.View, error) {
	if reg == nil {
		reg = registry.Default()
	}
	c := &compiler{reg: reg}
	root, err := c.node(&doc.View.Root)
	if err != nil {
		return runtime.View{}, err
	}
	return runtime.View{
		SchemaVersion: "1",
		ID:            doc.View.ID,
		Type:          doc.View.Type,
		Root:          root,
	}, nil
}

type compiler struct {
	reg *registry.Registry
}

// node converts one AST node. The envelope maps are always initialized:
// nil maps marshal as null, but the contract demands {} (§11.2).
func (c *compiler) node(n *definition.Node) (runtime.Node, error) {
	def, ok := c.reg.Lookup(n.Component)
	if !ok {
		return runtime.Node{}, &core.Error{
			Line: n.Line, Column: n.Column, Element: n.Component,
			Msg: fmt.Sprintf("unknown component %q", n.Component),
		}
	}
	out := runtime.Node{
		Type:       n.Component,
		Properties: map[string]runtime.PropertyValue{},
		Bindings:   map[string]runtime.Binding{},
		Events:     map[string]runtime.Event{},
		Children:   []runtime.Node{},
	}
	present := map[string]bool{}
	actions := map[string]string{}
	for i := range n.Properties {
		p := &n.Properties[i]
		pd, ok := lookupProp(&def, p.Name)
		if !ok {
			return runtime.Node{}, at(n, "unknown property %q", p.Name)
		}
		if pd.Kind != p.Kind {
			return runtime.Node{}, at(n, "property %q has wrong kind", p.Name)
		}
		present[p.Name] = true
		if p.Kind == definition.KindBinding {
			return runtime.Node{}, at(n, "property %q must use a binding, not a plain value", p.Name)
		}
		val, isEvent, err := c.propertyValue(n, p, &pd, &def, actions)
		if err != nil {
			return runtime.Node{}, err
		}
		if !isEvent {
			out.Properties[runtimeName(p.Name, pd.Kind)] = val
		}
	}
	for i := range n.Bindings {
		b := &n.Bindings[i]
		pd, ok := lookupProp(&def, b.Property)
		if !ok || pd.Kind != definition.KindBinding {
			return runtime.Node{}, at(n, "unknown binding %q", b.Property)
		}
		if b.Mode != definition.ModeOneWay && b.Mode != definition.ModeTwoWay {
			return runtime.Node{}, at(n, "unknown binding mode %q", string(b.Mode))
		}
		out.Bindings[b.Property] = runtime.Binding{Ref: b.Ref, Mode: string(b.Mode)}
	}
	// Defaults for declared-but-absent properties with spec defaults.
	for _, pd := range def.Properties {
		if !pd.HasDefault || present[pd.Name] {
			continue
		}
		val, isEvent, err := c.defaultValue(n, &pd, &def, actions)
		if err != nil {
			return runtime.Node{}, err
		}
		if !isEvent {
			out.Properties[runtimeName(pd.Name, pd.Kind)] = val
		}
	}
	if err := c.emitEvents(n, &def, actions, &out); err != nil {
		return runtime.Node{}, err
	}
	// Required presence, unvalidated-input guard: the validator owns
	// validity, but the compiler must not silently emit incomplete
	// nodes. Translatable pairs count as a group (either side
	// satisfies), mirroring the validator's rule.
	handledPair := map[string]bool{}
	for _, pd := range def.Properties {
		base := pd.Name
		if strings.HasSuffix(base, "-key") {
			base = base[:len(base)-4]
		} else if !isPairMember(&def, base) {
			if pd.Required && !present[base] {
				return runtime.Node{}, at(n, "missing required property %q", base)
			}
			continue
		}
		if handledPair[base] {
			continue
		}
		handledPair[base] = true
		bReq, _ := lookupProp(&def, base)
		kReq, _ := lookupProp(&def, base+"-key")
		if (bReq.Required || kReq.Required) && !present[base] && !present[base+"-key"] {
			return runtime.Node{}, at(n, "requires %q or %q", base, base+"-key")
		}
	}
	if n.HasSpan {
		out.Properties["span"] = runtime.PropertyValue{Kind: runtime.KindInteger, Value: n.Span}
	}
	for i := range n.Children {
		child, err := c.node(&n.Children[i])
		if err != nil {
			return runtime.Node{}, err
		}
		out.Children = append(out.Children, child)
	}
	return out, nil
}

func (c *compiler) propertyValue(n *definition.Node, p *definition.Property, pd *registry.PropertyDefinition, def *registry.ComponentDefinition, actions map[string]string) (runtime.PropertyValue, bool, error) {
	loc := &core.Error{Line: p.Line, Column: p.Column, Element: n.Component}
	fail := func(format string, args ...any) (runtime.PropertyValue, bool, error) {
		loc.Msg = fmt.Sprintf(format, args...)
		return runtime.PropertyValue{}, false, loc
	}
	switch pd.Kind {
	case definition.KindString:
		if len(pd.Values) > 0 {
			return runtime.PropertyValue{Kind: runtime.KindEnum, Value: p.Value}, false, nil
		}
		return runtime.PropertyValue{Kind: runtime.KindString, Value: p.Value}, false, nil
	case definition.KindInteger:
		v, err := strconv.Atoi(p.Value)
		if err != nil {
			return fail("property %q must be an integer, got %q", p.Name, p.Value)
		}
		return runtime.PropertyValue{Kind: runtime.KindInteger, Value: v}, false, nil
	case definition.KindBoolean:
		if p.Value != "true" && p.Value != "false" {
			return fail("property %q must be true or false, got %q", p.Name, p.Value)
		}
		return runtime.PropertyValue{Kind: runtime.KindBoolean, Value: p.Value == "true"}, false, nil
	case definition.KindTranslatable:
		if p.Value != "" {
			return runtime.PropertyValue{Kind: runtime.KindString, Value: p.Value}, false, nil
		}
		if p.Key != "" {
			return runtime.PropertyValue{Kind: runtime.KindTranslation, Key: p.Key}, false, nil
		}
		return fail("property %q has neither value nor key", p.Name)
	case definition.KindExpression:
		return runtime.PropertyValue{Kind: runtime.KindExpression, Source: p.Value}, false, nil
	case definition.KindDataset:
		return runtime.PropertyValue{Kind: runtime.KindDataset, Name: p.Value}, false, nil
	case definition.KindField:
		return runtime.PropertyValue{Kind: runtime.KindField, Path: p.Value}, false, nil
	case definition.KindAction:
		// Action attributes feed declared events (button action →
		// click); emitEvents consumes the recording below. An action
		// no event claims stays a plain property (§11.3).
		actions[p.Name] = p.Value
		for _, ev := range def.Events {
			if ev.From == p.Name {
				return runtime.PropertyValue{}, true, nil
			}
		}
		return runtime.PropertyValue{Kind: runtime.KindAction, Name: p.Value}, false, nil
	case definition.KindBinding:
		return fail("property %q must use a binding, not a plain value", p.Name)
	default:
		return fail("unsupported property kind %q", string(pd.Kind))
	}
}

// emitEvents turns collected action values into event bindings per the
// component's declared From mapping. Interactive-only slots (empty From)
// are frontend-dispatched and need nothing here.
func (c *compiler) emitEvents(n *definition.Node, def *registry.ComponentDefinition, actions map[string]string, out *runtime.Node) error {
	for _, ev := range def.Events {
		if ev.From == "" {
			continue
		}
		v, ok := actions[ev.From]
		if !ok {
			return &core.Error{
				Line: n.Line, Column: n.Column, Element: n.Component,
				Msg: fmt.Sprintf("missing required property %q", ev.From),
			}
		}
		out.Events[ev.Name] = runtime.Event{Action: v}
	}
	return nil
}

func (c *compiler) defaultValue(n *definition.Node, pd *registry.PropertyDefinition, def *registry.ComponentDefinition, actions map[string]string) (runtime.PropertyValue, bool, error) {
	// Defaults ride the source-value syntax, so they convert through
	// the identical code path as authored values.
	p := &definition.Property{Name: pd.Name, Kind: pd.Kind, Value: pd.Default, Line: n.Line, Column: n.Column}
	return c.propertyValue(n, p, pd, def, actions)
}

// runtimeName maps an AST attribute name to its runtime property key.
// Translatable pairs collapse to the base name (text-key → text): the
// kind discriminator already records which form the author used, so the
// runtime keeps one stable key per logical property (§11.3).
func runtimeName(attr string, kind definition.PropertyKind) string {
	if kind == definition.KindTranslatable {
		return strings.TrimSuffix(attr, "-key")
	}
	return attr
}

func at(n *definition.Node, format string, args ...any) *core.Error {
	return &core.Error{
		Line: n.Line, Column: n.Column, Element: n.Component,
		Msg: fmt.Sprintf(format, args...),
	}
}

func lookupProp(def *registry.ComponentDefinition, name string) (registry.PropertyDefinition, bool) {
	for _, p := range def.Properties {
		if p.Name == name {
			return p, true
		}
	}
	return registry.PropertyDefinition{}, false
}

func isPairMember(def *registry.ComponentDefinition, name string) bool {
	base := name
	if len(name) > 4 && name[len(name)-4:] == "-key" {
		base = name[:len(name)-4]
		if _, ok := lookupProp(def, base); ok {
			return true
		}
		return false
	}
	_, ok := lookupProp(def, name+"-key")
	return ok
}
