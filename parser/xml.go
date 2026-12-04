package parser

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"unicode/utf8"

	goxmlview "github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
)

// position converts a pre-Token InputOffset (the exact '<' byte offset —
// verified by probe during design) into 1-based line/column.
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

// parseDocument runs the structural token loop. It builds the View shell
// (ID, type, root component name + locations) and consumes the whole
// document to prove single-root, no-text, and well-formedness — but it
// does not build the subtree or interpret properties. That is 1.4b.
func parseDocument(data []byte, cfg goxmlview.Config) (definition.Document, error) {
	var doc definition.Document
	dec := xml.NewDecoder(bytes.NewReader(data))
	// Strict is the default and stays on: mismatched tags and undefined
	// entities fail here. Entities from the default map (predefined + HTML)
	// may expand in attribute text; external entities are never fetched —
	// and DOCTYPEs never reach expansion because Directive is rejected.
	var stack []string // open element names; len doubles as depth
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
				// Namespace on every element, not just <view>: a
				// foreign-namespace element is not GXV at all (structural);
				// an unknown GXV name is the validator's problem.
				if t.Name.Space != namespace {
					return doc, errAt(data, off, t.Name.Local, "element is outside the GXV namespace")
				}
				if len(stack) == 1 {
					if rootClosed {
						return doc, errAt(data, off, t.Name.Local, "view must contain exactly one root component")
					}
					if !rootSeen {
						rootSeen = true
						line, col := position(data, off)
						doc.View.Root = definition.Node{Component: t.Name.Local, Line: line, Column: col}
					}
				}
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
