package validator

import (
	"strconv"
	"strings"

	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

// This file holds the §12 rule implementations: property values,
// translatable pairs, bindings, grid span, identifier patterns, and the
// Phase 1 expression syntax stub (the full grammar arrives in Phase 2).

var namespaces = map[string]bool{
	"data": true, "ui": true, "user": true,
	"permissions": true, "state": true, "env": true,
}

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

	// Value pass over actuals.
	for i := range n.Properties {
		p := &n.Properties[i]
		pd, ok := lookupProp(def, p.Name)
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
		pd, ok := lookupProp(def, b.Property)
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
// the only legal two-way binding target (§9).
func validWritableRef(ref string) bool {
	var rest string
	switch {
	case strings.HasPrefix(ref, "ui."):
		rest = ref[len("ui."):]
	case strings.HasPrefix(ref, "state."):
		rest = ref[len("state."):]
	default:
		return false
	}
	if rest == "" {
		return false
	}
	for _, part := range strings.Split(rest, ".") {
		if !isIdent(part) {
			return false
		}
	}
	return true
}

// isIdent reports [A-Za-z_][A-Za-z0-9_]*: expression path segments (§8.2).
func isIdent(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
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

// --- Expression syntax stub (§8.4, Phase 1) ---
//
// The full grammar arrives in Phase 2. This stub enforces what a cheap
// scan can prove: length cap, string-literal integrity, no indexing or
// interpolation, balanced parens, no calls, no assignments, no
// arithmetic, known namespaces, and non-associative comparisons. Every
// §8.4 invalid example fails here; valid §8.4 examples pass.
func (v *validator) checkExpression(src string, line, col int, element string) {
	at := func(format string, args ...any) {
		v.at(line, col, element, format, args...)
	}
	if len(src) > v.cfg.MaxExpressionLength {
		at("expression exceeds %d characters", v.cfg.MaxExpressionLength)
		return
	}
	cleaned, ok := stripStrings(src)
	if !ok {
		at("unterminated string in expression")
		return
	}
	for _, c := range cleaned {
		if c == '[' || c == ']' || c == '`' || c == '$' {
			at("unsupported expression syntax")
			return
		}
		// '+' '*' '/' '%' have no meaning in v1 (no arithmetic).
		// '-' is allowed: it can open a negative NumberLit ("-5").
		if c == '+' || c == '*' || c == '/' || c == '%' {
			at("unsupported operator in expression")
			return
		}
	}
	depth := 0
	for _, c := range cleaned {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				at("unbalanced parentheses in expression")
				return
			}
		}
	}
	if depth != 0 {
		at("unbalanced parentheses in expression")
		return
	}
	if hasCall(cleaned) {
		at("function calls are not supported in expressions")
		return
	}
	if hasLoneEquals(cleaned) {
		at("assignments are not supported in expressions")
		return
	}
	for _, seg := range splitLogic(cleaned) {
		if n := countComparisons(seg); n > 1 {
			at("at most one comparison per chain; combine with &&")
			return
		}
	}
	for _, tok := range splitTokens(cleaned) {
		dot := strings.IndexByte(tok, '.')
		if dot < 0 {
			continue
		}
		head := tok[:dot]
		if head == "" {
			at("malformed expression")
			return
		}
		if head[0] >= '0' && head[0] <= '9' {
			continue // numeric literal like 3.5
		}
		if isIdent(head) && !namespaces[head] {
			at("unknown namespace %q in expression", head)
			return
		}
		// Non-identifier heads belong to the full grammar in Phase 2.
	}
}

// stripStrings blanks string literal contents (escapes honored),
// returning the skeleton. False means unterminated.
func stripStrings(src string) (string, bool) {
	var b strings.Builder
	i := 0
	for i < len(src) {
		c := src[i]
		if c != '"' && c != '\'' {
			b.WriteByte(c)
			i++
			continue
		}
		quote := c
		i++
		for i < len(src) && src[i] != quote {
			if src[i] == '\\' {
				i++
			}
			i++
		}
		if i >= len(src) {
			return "", false
		}
		i++ // closing quote
		b.WriteString(`""`)
	}
	return b.String(), true
}

// hasCall reports identifier-immediately-before-'(', allowing space:
// f( and f ( both call.
func hasCall(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '(' {
			continue
		}
		j := i - 1
		for j >= 0 && (s[j] == ' ' || s[j] == '\t') {
			j--
		}
		if j >= 0 && isIdentChar(s[j]) {
			return true
		}
	}
	return false
}

func isIdentChar(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// hasLoneEquals reports '=' outside ==, !=, <=, >=.
func hasLoneEquals(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '=' {
			continue
		}
		prev, next := byte(0), byte(0)
		if i > 0 {
			prev = s[i-1]
		}
		if i+1 < len(s) {
			next = s[i+1]
		}
		if next == '=' || prev == '=' || prev == '!' || prev == '<' || prev == '>' {
			continue
		}
		return true
	}
	return false
}

// splitLogic cuts on && and || at depth 0. Chained comparisons are
// per-segment; boolean glue may join segments freely.
func splitLogic(s string) []string {
	var segs []string
	depth, start := 0, 0
	flush := func(end int) { segs = append(segs, s[start:end]) }
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case '&', '|':
			if depth == 0 && i+1 < len(s) && s[i+1] == s[i] {
				flush(i)
				i++
				start = i + 1
			}
		}
	}
	flush(len(s))
	return segs
}

// countComparisons counts ==, !=, <=, >=, <, > left to right.
func countComparisons(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		two := ""
		if i+1 < len(s) {
			two = s[i : i+2]
		}
		switch two {
		case "==", "!=", "<=", ">=":
			n++
			i++
		default:
			if s[i] == '<' || s[i] == '>' {
				n++
			}
		}
	}
	return n
}

// splitTokens cuts on expression punctuation for namespace sniffing.
func splitTokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '(', ')', '!', '&', '|', '=', '<', '>', '-', '+', '*', '/', ',', ';':
			return true
		}
		return false
	})
}
