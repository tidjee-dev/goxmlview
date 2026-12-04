package expression

import (
	"reflect"
	"testing"
)

// Fuzzing here proves three properties no example test can:
// the lexer never panics, parsing is deterministic, and evaluation is
// total (every parseable input evaluates to a well-kinded Value).
// Interesting inputs the fuzzer finds persist under
// testdata/fuzz/ — the corpus grows itself.

// FuzzLex: arbitrary bytes must lex or cleanly error. Never panic,
// never emit unordered or out-of-range offsets.
func FuzzLex(f *testing.F) {
	for _, seed := range []string{
		"state.saving",
		`state.saving || !permissions.contacts.edit`,
		"data.contacts.length > 0",
		`"a\"b"`,
		`'it\'s'`,
		"3.5",
		"-5",
		"true",
		"false",
		"null",
		"a===b",
		"",
		"(",
		"!",
		`"unterminated`,
		"foo.bar",
		"!((ui.a || state.b) && data.c)",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 512 {
			t.Skip("oversized input")
		}
		toks, err := Lex(src)
		if err != nil {
			return // rejections are legal outcomes
		}
		n := len([]rune(src))
		prev := -1
		for _, tok := range toks {
			if tok.Offset <= prev {
				t.Fatalf("offsets not strictly increasing: %+v", toks)
			}
			if tok.Offset < 0 || tok.Offset >= n {
				t.Fatalf("offset %d out of range for %q", tok.Offset, src)
			}
			prev = tok.Offset
		}
	})
}

// FuzzParse: arbitrary bytes must parse, deterministically, into an
// AST that evaluates without panic to a well-kinded Value. Parse errors
// are legal; panics, flapping parses, and ill-kinded values are not.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"state.saving",
		`data.a == 1`,
		`!(data.a && data.b)`,
		`"x"`,
		"3",
		"null",
		`(ui.a || state.b) && !data.c`,
		"",
		"==",
		"data.",
		"(data.a",
		`data.a < data.b < data.c`,
		"save()",
		"1.2.3",
		"data.items[0]",
		"a = b",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 512 {
			t.Skip("oversized input")
		}
		e1, err := Parse(src)
		if err != nil {
			return // rejections are legal outcomes
		}
		e2, err := Parse(src)
		if err != nil {
			t.Fatalf("flapping parse of %q: %v", src, err)
		}
		if !reflect.DeepEqual(e1, e2) {
			t.Fatalf("nondeterministic parse of %q:\n%+v\n%+v", src, e1, e2)
		}
		v := Eval(e1, emptyEnv)
		switch v.Kind {
		case ValueString, ValueNumber, ValueBool, ValueNull:
		default:
			t.Fatalf("ill-kinded value %+v for %q", v, src)
		}
	})
}
