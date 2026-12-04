package validator

import (
	"errors"
	"strconv"
	"strings"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/expression"
	"github.com/tidjee-dev/goxmlview/registry"
)

// This file holds the §12 rule implementations: property values,
// translatable pairs, bindings, grid span, and identifier patterns.
// Expression judgments (§8) go through the real expression parser — one
// grammar, one definition — with validator-owned limits (length caps)
// checked before parsing.

// properties checks every attribute on n: presence (required and pair
// rules), kind match, and value shape per kind.
func (v *validator) properties(n *definition.Node, def *registry.ComponentDefinition) {
	present := map[string]bool{}
	for _, p := range n.Properties {
		present[p.Name] = true
	}

	// Required pass over declarations. Pairs are handled once per base;
	// the handled set keeps the twin entry from double-reporting.
	handledPair := map[string]bool{}
	for _, d := range def.Properties {
		base := d.Name
		isKey := strings.HasSuffix(base, "-key")
		if isKey {
			base = base[:len(base)-4]
		} else if !isPairMember(def, base) {
			if d.Required && !present[base] {
				v.at(n.Line, n.Column, n.Component, "missing required property %q", base)
			}
			continue
		}
		if handledPair[base] {
			continue
		}
		handledPair[base] = true
		bd, _ := lookupProp(def, base)
		kd, _ := lookupProp(def, base+"-key")
		required := bd.Required || kd.Required
		bPresent, kPresent := present[base], present[base+"-key"]
		switch {
		case bPresent && kPresent:
			v.at(n.Line, n.Column, n.Component, "%q and %q are mutually exclusive", base, base+"-key")
		case required && !bPresent && !kPresent:
			v.at(n.Line, n.Column, n.Component, "requires %q or %q", base, base+"-key")
		}
	}

	// Value pass over actuals. Resolve (not exact lookup): a "-key"
	// spelling on a single-declared translatable base is the same
	// property, not an unknown attribute.
	for i := range n.Properties {
		p := &n.Properties[i]
		pd, ok := def.Resolve(p.Name)
		if !ok {
			// Unreachable via the parser (it rejects these); reachable
			// via hand-built ASTs, which the validator must survive.
			v.at(p.Line, p.Column, n.Component, "unknown property %q", p.Name)
			continue
		}
		if p.Kind != pd.Kind {
			v.at(p.Line, p.Column, n.Component, "property %q has wrong kind", p.Name)
			continue
		}
		v.propertyValue(n, p, &pd)
	}
}

// propertyValue checks one attribute's value against its declared kind.
// Length caps come from §4.2/§4.3; patterns from §4.2; ranges from the
// registry (which transcribes the §6 tables).
func (v *validator) propertyValue(n *definition.Node, p *definition.Property, pd *registry.PropertyDefinition) {
	at := func(format string, args ...any) {
		v.at(p.Line, p.Column, n.Component, format, args...)
	}
	switch pd.Kind {
	case definition.KindString:
		if len(pd.Values) > 0 && !contains(pd.Values, p.Value) {
			at("property %q must be one of %s, got %q", p.Name, strings.Join(pd.Values, ", "), p.Value)
		}
	case definition.KindInteger:
		num, err := strconv.Atoi(p.Value)
		if err != nil {
			at("property %q must be an integer, got %q", p.Name, p.Value)
			return
		}
		if pd.HasRange && (num < pd.Min || num > pd.Max) {
			at("property %q must be between %d and %d, got %d", p.Name, pd.Min, pd.Max, num)
		}
	case definition.KindBoolean:
		if p.Value != "true" && p.Value != "false" {
			at("property %q must be true or false, got %q", p.Name, p.Value)
		}
	case definition.KindTranslatable:
		if p.Value != "" && len(p.Value) > 500 {
			at("property %q exceeds 500 characters", p.Name)
		}
		if p.Key != "" && !validTranslationKey(p.Key) {
			at("invalid translation key %q", p.Key)
		}
	case definition.KindExpression:
		v.checkExpression(p.Value, p.Line, p.Column, n.Component)
	case definition.KindDataset:
		if !validDataset(p.Value) {
			at("invalid dataset name %q", p.Value)
		}
	case definition.KindField:
		if !validFieldPath(p.Value) {
			at("invalid field path %q", p.Value)
		}
	case definition.KindAction:
		if !validActionName(p.Value) {
			at("invalid action name %q", p.Value)
		}
	case definition.KindBinding:
		// Bindings live in Node.Bindings, never in Properties; reaching
		// here means a hand-built AST bypassed the parser's slotting.
		at("property %q must use a binding, not a plain value", p.Name)
	}
}

// bindings checks Node.Bindings: declared, bindable, well-shaped refs.
// Mutual exclusion with plain values was enforced by the parser; the
// validator does not re-prove pipeline invariants, only meaning.
func (v *validator) bindings(n *definition.Node, def *registry.ComponentDefinition) {
	for i := range n.Bindings {
		b := &n.Bindings[i]
		pd, ok := def.Resolve(b.Property)
		if !ok {
			v.at(b.Line, b.Column, n.Component, "unknown property %q", b.Property)
			continue
		}
		if pd.Kind != definition.KindBinding {
			v.at(b.Line, b.Column, n.Component, "two-way binding not allowed for %q", b.Property)
			continue
		}
		if len(b.Ref) > v.cfg.MaxExpressionLength {
			v.at(b.Line, b.Column, n.Component, "binding exceeds %d characters", v.cfg.MaxExpressionLength)
			continue
		}
		switch b.Mode {
		case definition.ModeTwoWay:
			if !validWritableRef(b.Ref) {
				v.at(b.Line, b.Column, n.Component, "two-way bindings must target bare ui.* or state.* references, got %q", b.Ref)
			}
		case definition.ModeOneWay:
			v.checkExpression(b.Ref, b.Line, b.Column, n.Component)
		default:
			v.at(b.Line, b.Column, n.Component, "unknown binding mode %q", string(b.Mode))
		}
	}
}

// span checks the grid-item hint. Presence under a grid and integer shape
// were proven by the parser; the range needs the parent's columns value,
// which is cross-node context — the validator's half of the split.
func (v *validator) span(n *definition.Node, parent *definition.Node) {
	if !n.HasSpan {
		return
	}
	if parent == nil || parent.Component != "grid" {
		v.at(n.Line, n.Column, n.Component, "span is a grid-item hint: parent is not a grid")
		return
	}
	if n.Span < 1 {
		v.at(n.Line, n.Column, n.Component, "span must be a positive integer, got %d", n.Span)
		return
	}
	for _, p := range parent.Properties {
		if p.Name == "columns" {
			cols, err := strconv.Atoi(p.Value)
			if err != nil {
				return // parent's own error covers it; no cascade
			}
			if n.Span > cols {
				v.at(n.Line, n.Column, n.Component, "span %d exceeds parent columns %d", n.Span, cols)
			}
			return
		}
	}
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// --- Identifier patterns (§4.2) ---

// isNameSegment reports [a-z][A-Za-z0-9_]*: lowercase first letter keeps
// miscapitalized prefixes failing loudly; camelCase follows the i18n
// systems the keys interoperate with.
func isNameSegment(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func validDotted(value string, minDots int, maxLen int) bool {
	if len(value) == 0 || len(value) > maxLen {
		return false
	}
	parts := strings.Split(value, ".")
	if len(parts)-1 < minDots {
		return false
	}
	for _, p := range parts {
		if !isNameSegment(p) {
			return false
		}
	}
	return true
}

func validActionName(s string) bool     { return validDotted(s, 1, 128) }
func validTranslationKey(s string) bool { return validDotted(s, 1, 256) }
func validFieldPath(s string) bool      { return validDotted(s, 0, 128) }
func validDataset(s string) bool {
	// Single lowercase-led segment; isNameSegment already excludes dots.
	return len(s) > 0 && len(s) <= 64 && isNameSegment(s)
}

func validViewID(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '.' && c != '-' && c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// validWritableRef reports whether ref is a bare ui.* / state.* reference:
// the only legal two-way binding target (§9). Judged by the real parser,
// not a parallel regex, so the grammar has exactly one definition.
func validWritableRef(ref string) bool {
	e, err := expression.Parse(ref)
	if err != nil {
		return false
	}
	return e.Kind == expression.ExprRef && len(e.Path) > 0 &&
		(e.Path[0] == "ui" || e.Path[0] == "state")
}

// checkExpression validates an expression property or one-way binding
// with the real expression parser (Phase 2). The length cap stays here:
// it is a validator-owned limit, not grammar. Parse errors surface with
// the expression-offset appended, since attribute offsets are not tracked
// (properties inherit their element's location, §1.4b).
func (v *validator) checkExpression(src string, line, col int, element string) {
	if len(src) > v.cfg.MaxExpressionLength {
		v.at(line, col, element, "expression exceeds %d characters", v.cfg.MaxExpressionLength)
		return
	}
	_, err := expression.Parse(src)
	if err == nil {
		return
	}
	var perr *core.Error
	if errors.As(err, &perr) && perr.Column > 0 {
		v.at(line, col, element, "invalid expression: %s (at column %d)", perr.Msg, perr.Column)
	} else {
		v.at(line, col, element, "invalid expression: %v", err)
	}
}
