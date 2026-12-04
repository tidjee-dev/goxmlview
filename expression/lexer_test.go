package expression

import (
	"errors"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
)

func lexKinds(t *testing.T, src string) []Token {
	t.Helper()
	toks, err := Lex(src)
	if err != nil {
		t.Fatalf("Lex(%q): %v", src, err)
	}
	return toks
}

func assertKinds(t *testing.T, src string, want ...TokenKind) {
	t.Helper()
	toks := lexKinds(t, src)
	if len(toks) != len(want) {
		t.Fatalf("Lex(%q) = %d tokens, want %d: %+v", src, len(toks), len(want), toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf("token %d = %q, want %q (in %q)", i, toks[i].Kind, k, src)
		}
	}
}

func lexErr(t *testing.T, src string) *core.Error {
	t.Helper()
	_, err := Lex(src)
	if err == nil {
		t.Fatalf("Lex(%q): expected error, got nil", src)
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("Lex(%q): error is %T, want *core.Error", src, err)
	}
	return target
}

func TestLexEmpty(t *testing.T) {
	if toks := lexKinds(t, ""); len(toks) != 0 {
		t.Errorf("got %+v", toks)
	}
	if toks := lexKinds(t, "   \t\n"); len(toks) != 0 {
		t.Errorf("whitespace-only should lex empty, got %+v", toks)
	}
}

func TestLexReference(t *testing.T) {
	toks := lexKinds(t, "state.saving")
	assertKinds(t, "state.saving", KindIdent, KindDot, KindIdent)
	if toks[0].Text != "state" || toks[0].Offset != 0 {
		t.Errorf("got %+v", toks[0])
	}
	if toks[1].Offset != 5 || toks[2].Offset != 6 {
		t.Errorf("offsets: %+v", toks)
	}
}

func TestLexFullExpression(t *testing.T) {
	toks := lexKinds(t, `state.saving || !permissions.contacts.edit`)
	assertKinds(t, `state.saving || !permissions.contacts.edit`,
		KindIdent, KindDot, KindIdent,
		KindOr,
		KindNot, KindIdent, KindDot, KindIdent, KindDot, KindIdent)
	if toks[3].Offset != 13 || toks[4].Offset != 16 {
		t.Errorf("offsets: %+v", toks)
	}
}

func TestLexOperators(t *testing.T) {
	assertKinds(t, "a==b", KindIdent, KindEq, KindIdent)
	assertKinds(t, "a != b", KindIdent, KindNotEq, KindIdent)
	assertKinds(t, "a>=b", KindIdent, KindGtEq, KindIdent)
	assertKinds(t, "a<=b", KindIdent, KindLtEq, KindIdent)
	assertKinds(t, "a>b", KindIdent, KindGt, KindIdent)
	assertKinds(t, "a<b", KindIdent, KindLt, KindIdent)
	assertKinds(t, "!a", KindNot, KindIdent)
	assertKinds(t, "(a)", KindLParen, KindIdent, KindRParen)
	assertKinds(t, "a&&b", KindIdent, KindAnd, KindIdent)
}

func TestLexLiterals(t *testing.T) {
	assertKinds(t, "true", KindTrue)
	assertKinds(t, "false", KindFalse)
	assertKinds(t, "null", KindNull)
	assertKinds(t, "42", KindNumber)
	assertKinds(t, "3.5", KindNumber)
	assertKinds(t, "-5", KindNumber)

	toks := lexKinds(t, `"a\"b"`)
	if len(toks) != 1 || toks[0].Kind != KindString || toks[0].Text != `a"b` {
		t.Errorf("escaped string: %+v", toks)
	}
	toks = lexKinds(t, `'it\'s'`)
	if len(toks) != 1 || toks[0].Text != `it's` {
		t.Errorf("single-quoted: %+v", toks)
	}
}

func TestLexNumberDotNumber(t *testing.T) {
	// "1.2.3" is lexically three tokens; the parser rejects the shape.
	// The lexer judges characters, the parser judges grammar.
	toks := lexKinds(t, "1.2.3")
	assertKinds(t, "1.2.3", KindNumber, KindDot, KindNumber)
	if toks[0].Text != "1.2" || toks[2].Text != "3" {
		t.Errorf("texts: %+v", toks)
	}
}

func TestLexAdjacentIdentNumber(t *testing.T) {
	// "123abc" splits; juxtaposition dies in the parser, not here.
	assertKinds(t, "123abc", KindNumber, KindIdent)
}

func TestLexErrors(t *testing.T) {
	if e := lexErr(t, "a = b"); e.Column != 3 {
		t.Errorf("assign column = %d, want 3", e.Column)
	}
	if e := lexErr(t, "a & b"); e.Column != 3 || e.Msg == "" {
		t.Errorf("amp: %+v", e)
	}
	if e := lexErr(t, "a | b"); e.Column != 3 {
		t.Errorf("pipe column = %d, want 3", e.Column)
	}
	if e := lexErr(t, "@x"); e.Column != 1 {
		t.Errorf("at column = %d, want 1", e.Column)
	}
	if e := lexErr(t, `"abc`); e.Column != 1 {
		t.Errorf("unterminated column = %d, want 1", e.Column)
	}
	lexErr(t, "\"a\nb\"")
	lexErr(t, `"a\qb"`)
	lexErr(t, "a-b")
	if e := lexErr(t, "a===b"); e.Column != 4 {
		t.Errorf("triple-eq column = %d, want 4", e.Column)
	}
}
