package goxmlview

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorFormatting(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{"full", &Error{File: "a.xml", Line: 10, Column: 2, Element: "button", Attribute: "action", Msg: "unknown component"}, `a.xml:10:2: button[@action]: unknown component`},
		{"no location", &Error{Element: "input", Msg: `required property "value" missing`}, `input: required property "value" missing`},
		{"line no column", &Error{File: "v.xml", Line: 3, Element: "text", Msg: "mixed text content"}, `v.xml:3: text: mixed text content`},
		{"column without line dropped", &Error{File: "v.xml", Column: 5, Element: "text", Msg: "mixed text content"}, `v.xml: text: mixed text content`},
		{"wrapped", &Error{File: "a.xml", Msg: "outer", Err: boom}, `a.xml: outer: boom`},
		{"nil receiver", nil, `goxmlview: <nil error>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrorUnwrapAs(t *testing.T) {
	inner := &Error{Element: "input", Msg: "bad"}
	wrapped := fmt.Errorf("parse: %w", inner)
	var target *Error
	if !errors.As(wrapped, &target) {
		t.Fatal("errors.As did not recover *Error")
	}
	if target != inner {
		t.Errorf("got %p, want %p", target, inner)
	}
}
