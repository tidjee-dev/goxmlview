package goxmlview

import (
	"strconv"
	"strings"
)

// Error is the structured diagnostic for everything the library reports
// about a document: parse, validation, and compile failures. File, Line,
// Column, Element, and Attribute locate the problem; Msg describes it;
// Err optionally wraps the underlying cause. Zero values are meaningful:
// absent location parts are omitted from formatting rather than printed.
type Error struct {
	File, Element, Attribute string
	Line, Column             int
	Msg                      string
	Err                      error
}

// Error formats the diagnostic as "file:line:col: element[@attr]: msg",
// omitting every part that is empty (a column without a line is dropped)
// and appending the wrapped cause, if any. It never panics, even on a nil
// receiver, so logging a bad error value can't crash its reporter.
func (e *Error) Error() string {
	if e == nil {
		return "goxmlview: <nil error>"
	}
	parts := make([]string, 0, 4)
	if e.File != "" {
		loc := e.File
		if e.Line > 0 {
			loc += ":" + strconv.Itoa(e.Line)
			if e.Column > 0 {
				loc += ":" + strconv.Itoa(e.Column)
			}
		}
		parts = append(parts, loc)
	}
	target := e.Element
	if e.Attribute != "" {
		target += "[@" + e.Attribute + "]"
	}
	if target != "" {
		parts = append(parts, target)
	}
	if e.Msg != "" {
		parts = append(parts, e.Msg)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	return strings.Join(parts, ": ")
}

// Unwrap returns the wrapped cause, letting errors.Is and errors.As
// traverse *Error. It is nil-safe.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
