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
	assertKinds(t, "state.saving", TokIdent, TokDot, TokIdent)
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
		TokIdent, TokDot, TokIdent,
		TokOr,
		TokNot, TokIdent, TokDot, TokIdent, TokDot, TokIdent)
	if toks[3].Offset != 13 || toks[4].Offset != 16 {
		t.Errorf("offsets: %+v", toks)
	}
}

func TestLexOperators(t *testing.T) {
	assertKinds(t, "a==b", TokIdent, TokEq, TokIdent)
	assertKinds(t, "a != b", TokIdent, TokNotEq, TokIdent)
	assertKinds(t, "a>=b", TokIdent, TokGtEq, TokIdent)
	assertKinds(t, "a<=b", TokIdent, TokLtEq, TokIdent)
	assertKinds(t, "a>b", TokIdent, TokGt, TokIdent)
	assertKinds(t, "a<b", TokIdent, TokLt, TokIdent)
	assertKinds(t, "!a", TokNot, TokIdent)
	assertKinds(t, "(a)", TokLParen, TokIdent, TokRParen)
	assertKinds(t, "a&&b", TokIdent, TokAnd, TokIdent)
}

func TestLexLiterals(t *testing.T) {
	assertKinds(t, "true", TokTrue)
	assertKinds(t, "false", TokFalse)
	assertKinds(t, "null", TokNull)
	assertKinds(t, "42", TokNumber)
	assertKinds(t, "3.5", TokNumber)
	assertKinds(t, "-5", TokNumber)

	toks := lexKinds(t, `"a\"b"`)
	if len(toks) != 1 || toks[0].Kind != TokString || toks[0].Text != `a"b` {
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
	assertKinds(t, "1.2.3", TokNumber, TokDot, TokNumber)
	if toks[0].Text != "1.2" || toks[2].Text != "3" {
		t.Errorf("texts: %+v", toks)
	}
}

func TestLexAdjacentIdentNumber(t *testing.T) {
	// "123abc" splits; juxtaposition dies in the parser, not here.
	assertKinds(t, "123abc", TokNumber, TokIdent)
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
