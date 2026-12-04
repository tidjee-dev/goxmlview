package parser

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	goxmlview "github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

// This file extends the 1.4a structural loop: elements now build Nodes,
// and attributes are sorted into AST slots using the registry.
//
// Ownership split, stated once: the parser files KNOWN attributes into
// slots (Property vs Binding, Value vs Key) and rejects malformed shapes
// (unknown attribute, bad span, bind/value clashes). It does NOT judge
// names (unknown components pass through), patterns, enums, or value
// ranges — the validator owns all of that. Node.Events stays empty: v1
// has no explicit event syntax; the compiler normalizes action
// attributes into events (Phase 3).

// position converts a pre-Token InputOffset (the exact '<' byte offset)
// into 1-based line/column.
func position(data []byte, off int64) (line, col int) {
	if off < 0 {
		off = 0
	}
	if off > int64(len(data)) {
		off = int64(len(data))
	}
	head := data[:off]
	line = bytes.Count(head, []byte{'\n'}) + 1
	if i := bytes.LastIndexByte(head, '\n'); i >= 0 {
		head = head[i+1:] // runes after the last newline, not before it
	}
	return line, utf8.RuneCount(head) + 1
}

// errAt builds a located diagnostic for a structural rejection.
func errAt(data []byte, off int64, element, format string, args ...any) *goxmlview.Error {
	line, col := position(data, off)
	return &goxmlview.Error{
		Element: element,
		Line:    line,
		Column:  col,
		Msg:     fmt.Sprintf(format, args...),
	}
}

// oneWayBind is one value="..." attribute awaiting its bind: twin check.
// A slice, not a map: Bindings output must follow document order, and map
// iteration is random — nondeterministic ASTs would poison golden tests.
type oneWayBind struct {
	name, src string
	line, col int
}

// parseDocument runs the token loop, building the View shell plus the
// full node tree. reg is never nil here (entry points resolve it).
func parseDocument(data []byte, cfg goxmlview.Config, reg *registry.Registry) (definition.Document, error) {
	var doc definition.Document
	dec := xml.NewDecoder(bytes.NewReader(data))
	// Strict is the default and stays on: mismatched tags and undefined
	// entities fail here. Entities from the default map (predefined + HTML)
	// may expand in attribute text; external entities are never fetched —
	// and DOCTYPEs never reach expansion because Directive is rejected.
	var stack []string // open element names; len doubles as depth
	var nstack []*definition.Node
	seenView := false
	rootSeen, rootClosed := false, false

	current := func() string {
		if len(stack) == 0 {
			return ""
		}
		return stack[len(stack)-1]
	}

	for {
		off := dec.InputOffset() // exact '<' of the coming token
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return doc, errAt(data, off, current(), "malformed XML: %v", err)
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			// The XML declaration arrives as Target "xml" and is the
			// only instruction allowed, only before <view>.
			if t.Target != "xml" || seenView {
				return doc, errAt(data, off, current(), "processing instructions are rejected")
			}
		case xml.Directive:
			// Probe-proven: the decoder waves DOCTYPE through without
			// complaint, so rejection must be explicit (§5.4).
			return doc, errAt(data, off, current(), "DOCTYPE and DTDs are rejected")
		case xml.Comment:
			// Allowed and ignored (§3.1).
		case xml.CharData:
			if len(bytes.TrimSpace([]byte(t))) > 0 {
				return doc, errAt(data, off, current(), "mixed text content is rejected; carry text in text/text-key attributes")
			}
		case xml.StartElement:
			if len(stack) >= cfg.MaxNestingDepth {
				return doc, errAt(data, off, t.Name.Local, "exceeds max nesting depth of %d", cfg.MaxNestingDepth)
			}
			if len(stack) == 0 {
				view, err := openView(data, off, &t)
				if err != nil {
					return doc, err
				}
				doc.View = view
				seenView = true
			} else {
				if t.Name.Space != namespace {
					return doc, errAt(data, off, t.Name.Local, "element is outside the GXV namespace")
				}
				if len(stack) == 1 {
					if rootClosed {
						return doc, errAt(data, off, t.Name.Local, "view must contain exactly one root component")
					}
					rootSeen = true
				}
				// Build the node. Heap-allocated on purpose: nodes are
				// attached to their parent by value at EndElement, so no
				// slice append can invalidate an in-progress pointer —
				// the aliasing bug a direct &parent.Children[i] would be.
				line, col := position(data, off)
				n := &definition.Node{Component: t.Name.Local, Line: line, Column: col}
				def, known := reg.Lookup(t.Name.Local)
				parent := "view"
				if len(nstack) > 0 {
					parent = nstack[len(nstack)-1].Component
				}
				if err := fillNode(data, off, line, col, def, known, &t, parent, n); err != nil {
					return doc, err
				}
				nstack = append(nstack, n)
			}
			stack = append(stack, t.Name.Local)
		case xml.EndElement:
			if len(stack) == 0 {
				// Strict decoding normally fires first; defensive.
				return doc, errAt(data, off, t.Name.Local, "unexpected closing tag")
			}
			top := stack[len(stack)-1]
			if t.Name.Local != top {
				// Strict decoding normally fires first; defensive.
				return doc, errAt(data, off, top, "mismatched closing tag")
			}
			if len(stack) >= 2 {
				// Closing a Node (the <view> close has no Node).
				done := nstack[len(nstack)-1]
				nstack = nstack[:len(nstack)-1]
				if len(nstack) > 0 {
					parent := nstack[len(nstack)-1]
					parent.Children = append(parent.Children, *done)
				} else {
					doc.View.Root = *done
				}
			}
			stack = stack[:len(stack)-1]
			if rootSeen && !rootClosed && len(stack) == 1 {
				rootClosed = true
			}
		}
	}

	if !seenView {
		return doc, &goxmlview.Error{Msg: "empty document: expected a GXV <view> root"}
	}
	if len(stack) != 0 {
		return doc, &goxmlview.Error{Element: stack[len(stack)-1], Msg: "unexpected end of document"}
	}
	if !rootSeen {
		return doc, &goxmlview.Error{Element: "view", Msg: "view must contain exactly one root component"}
	}
	return doc, nil
}

// fillNode sorts one element's attributes into the AST slots. Property
// locations inherit the element's (the decoder reports no attribute
// offsets); the attribute NAME travels in Property.Name /
// Binding.Property, which is what §12 diagnostics point at.
func fillNode(data []byte, off int64, line, col int, def registry.ComponentDefinition, known bool, t *xml.StartElement, parent string, n *definition.Node) error {
	declared := func(name string) (registry.PropertyDefinition, bool) {
		for _, p := range def.Properties {
			if p.Name == name {
				return p, true
			}
		}
		return registry.PropertyDefinition{}, false
	}

	var oneWays []oneWayBind
	// First pass: plain attributes. bind: attributes wait for the second
	// pass so mutual exclusion reads naturally.
	for _, a := range t.Attr {
		if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
			continue // namespace declarations, incl. xmlns:bind
		}
		if a.Name.Space == "bind" || a.Name.Space == bindNamespace {
			continue // second pass
		}
		if a.Name.Space != "" {
			return errAt(data, off, n.Component, "unknown attribute %q", a.Name.Local)
		}
		name := a.Name.Local
		if name == "span" {
			// span is not a component property (the catalog declares
			// none): it is a grid-item hint validated structurally.
			if parent != "grid" {
				return errAt(data, off, n.Component, "span is a grid-item hint: parent is %q, want grid", parent)
			}
			v, err := strconv.Atoi(a.Value)
			if err != nil || v < 1 {
				return errAt(data, off, n.Component, "span must be a positive integer, got %q", a.Value)
			}
			n.Span, n.HasSpan = v, true
			continue
		}
		if !known {
			// Unknown component: drop attributes opaquely. The validator
			// rejects the element before properties could matter, and
			// inventing interpretations would violate "never guess".
			continue
		}
		pd, ok := declared(name)
		if !ok {
			return errAt(data, off, n.Component, "unknown attribute %q", name)
		}
		if pd.Kind == definition.KindBinding {
			oneWays = append(oneWays, oneWayBind{name: name, src: a.Value, line: line, col: col})
			continue
		}
		prop := definition.Property{Name: name, Kind: pd.Kind, Line: line, Column: col}
		if strings.HasSuffix(name, "-key") {
			prop.Key = a.Value
		} else {
			prop.Value = a.Value
		}
		n.Properties = append(n.Properties, prop)
	}

	// Second pass: two-way bindings (both Space wire forms → one Binding).
	for _, a := range t.Attr {
		if a.Name.Space != "bind" && a.Name.Space != bindNamespace {
			continue
		}
		name := a.Name.Local
		if !known {
			continue // dropped with the rest; validator rejects the element
		}
		pd, ok := declared(name)
		if !ok {
			return errAt(data, off, n.Component, "unknown attribute %q", "bind:"+name)
		}
		if pd.Kind != definition.KindBinding {
			return errAt(data, off, n.Component, "two-way binding not allowed for %q", name)
		}
		for _, o := range oneWays {
			if o.name == name {
				return errAt(data, off, n.Component, "%q and bind:%q are mutually exclusive", name, name)
			}
		}
		n.Bindings = append(n.Bindings, definition.Binding{
			Property: name, Ref: a.Value, Mode: definition.ModeTwoWay, Line: line, Column: col,
		})
	}
	for _, o := range oneWays {
		n.Bindings = append(n.Bindings, definition.Binding{
			Property: o.name, Ref: o.src, Mode: definition.ModeOneWay, Line: o.line, Column: o.col,
		})
	}
	return nil
}

// openView validates the <view> root: GXV namespace, version, and the
// structural presence of id/type. Patterns and the type enum belong to
// the validator; the parser only proves the attributes exist. A missing
// version and a wrong version share one error: both mean "cannot parse
// this", and the distinction has no consumer.
func openView(data []byte, off int64, t *xml.StartElement) (definition.View, error) {
	var v definition.View
	if t.Name.Local != "view" || t.Name.Space != namespace {
		return v, errAt(data, off, t.Name.Local, "not a GXV view: want <view> in the GXV namespace")
	}
	line, col := position(data, off)
	v.Line, v.Column = line, col
	var version, id, typ string
	haveID, haveType := false, false
	for _, a := range t.Attr {
		if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
			continue // namespace declarations, incl. xmlns:bind
		}
		if a.Name.Space != "" {
			return v, errAt(data, off, "view", "unknown attribute %q on <view>", a.Name.Local)
		}
		switch a.Name.Local {
		case "version":
			version = a.Value
		case "id":
			id, haveID = a.Value, true
		case "type":
			typ, haveType = a.Value, true
		default:
			return v, errAt(data, off, "view", "unknown attribute %q on <view>", a.Name.Local)
		}
	}
	if version != "1" {
		return v, errAt(data, off, "view", "unsupported version %q: want \"1\"", version)
	}
	if !haveID {
		return v, errAt(data, off, "view", "missing required attribute \"id\"")
	}
	if !haveType {
		return v, errAt(data, off, "view", "missing required attribute \"type\"")
	}
	v.ID, v.Type = id, typ
	return v, nil
}
