package expression

import (
	"fmt"
	"strings"

	"github.com/tidjee-dev/goxmlview/core"
)

// TokenKind names the lexical category of a Token. String-typed, like
// definition.PropertyKind: golden tests print "lparen", not 14.
type TokenKind string

const (
	KindIdent  TokenKind = "ident"
	KindDot    TokenKind = "dot"
	KindString TokenKind = "string"
	KindNumber TokenKind = "number"
	KindTrue   TokenKind = "true"
	KindFalse  TokenKind = "false"
	KindNull   TokenKind = "null"
	KindEq     TokenKind = "eq"  // ==
	KindNotEq  TokenKind = "neq" // !=
	KindGt     TokenKind = "gt"  // >
	KindGtEq   TokenKind = "gte" // >=
	KindLt     TokenKind = "lt"  // <
	KindLtEq   TokenKind = "lte" // <=
	KindAnd    TokenKind = "and" // &&
	KindOr     TokenKind = "or"  // ||
	KindNot    TokenKind = "not" // !
	KindLParen TokenKind = "lparen"
	KindRParen TokenKind = "rparen"
)

// Token is one lexical unit. Offset is the 0-based rune offset of the
// token's first rune in the source. For strings, Text holds the decoded
// value (escapes resolved, quotes stripped), not the raw slice.
type Token struct {
	Kind   TokenKind
	Text   string
	Offset int
}

// Lex tokenizes src into a complete token slice. Sources are capped at
// 1024 characters by config, so buffering everything is cheaper than an
// iterator protocol. The returned error is always *core.Error with
// Column set to the 1-based rune offset of the offense.
func Lex(src string) ([]Token, error) {
	l := &lexer{src: []rune(src)}
	for l.pos < len(l.src) {
		if err := l.step(); err != nil {
			return nil, err
		}
	}
	return l.toks, nil
}

type lexer struct {
	src  []rune
	pos  int
	toks []Token
}

func (l *lexer) errf(off int, format string, args ...any) error {
	return &core.Error{Column: off + 1, Msg: fmt.Sprintf(format, args...)}
}

func (l *lexer) emit(kind TokenKind, n int) {
	l.toks = append(l.toks, Token{Kind: kind, Text: string(l.src[l.pos : l.pos+n]), Offset: l.pos})
	l.pos += n
}

func (l *lexer) step() error {
	c := l.src[l.pos]
	if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
		l.pos++
		return nil
	}
	// Two-character operators first: maximal munch.
	if l.pos+1 < len(l.src) {
		switch string(l.src[l.pos : l.pos+2]) {
		case "==":
			l.emit(KindEq, 2)
			return nil
		case "!=":
			l.emit(KindNotEq, 2)
			return nil
		case ">=":
			l.emit(KindGtEq, 2)
			return nil
		case "<=":
			l.emit(KindLtEq, 2)
			return nil
		case "&&":
			l.emit(KindAnd, 2)
			return nil
		case "||":
			l.emit(KindOr, 2)
			return nil
		}
	}
	switch {
	case c == '(':
		l.emit(KindLParen, 1)
	case c == ')':
		l.emit(KindRParen, 1)
	case c == '.':
		// Dots are always separate tokens; the parser assembles
		// references. A dot consumed into a number happens in
		// lexNumber exactly once — "1.2.3" lexes as Number Dot
		// Number and dies in the parser, where it belongs.
		l.emit(KindDot, 1)
	case c == '>':
		l.emit(KindGt, 1)
	case c == '<':
		l.emit(KindLt, 1)
	case c == '!':
		l.emit(KindNot, 1)
	case c == '"' || c == '\'':
		return l.lexString()
	case c == '-' && l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1]):
		// Leading minus is part of the literal (NumberLit allows it);
		// there is no unary minus in the grammar, so a '-' anywhere
		// else is attempted arithmetic.
		return l.lexNumber()
	case c == '-':
		return l.errf(l.pos, "unexpected '-': arithmetic is not supported")
	case isDigit(c):
		return l.lexNumber()
	case isIdentStart(c):
		return l.lexIdentOrKeyword()
	case c == '=':
		return l.errf(l.pos, "unexpected '=': assignments are not supported")
	case c == '&':
		return l.errf(l.pos, "unexpected '&': did you mean '&&'?")
	case c == '|':
		return l.errf(l.pos, "unexpected '|': did you mean '||'?")
	default:
		return l.errf(l.pos, "unexpected character %q", string(c))
	}
	return nil
}

// lexNumber consumes an integer with at most one fractional group.
// Shape errors beyond that ("1.2.3") split into multiple tokens and
// fail in the parser, which owns grammar judgments.
func (l *lexer) lexNumber() error {
	start := l.pos
	if l.src[l.pos] == '-' {
		l.pos++
	}
	for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
		l.pos++
	}
	if l.pos+1 < len(l.src) && l.src[l.pos] == '.' && isDigit(l.src[l.pos+1]) {
		l.pos++
		for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
			l.pos++
		}
	}
	l.toks = append(l.toks, Token{Kind: KindNumber, Text: string(l.src[start:l.pos]), Offset: start})
	return nil
}

func (l *lexer) lexIdentOrKeyword() error {
	start := l.pos
	for l.pos < len(l.src) && isIdentChar(l.src[l.pos]) {
		l.pos++
	}
	word := string(l.src[start:l.pos])
	kind := KindIdent
	switch word {
	case "true":
		kind = KindTrue
	case "false":
		kind = KindFalse
	case "null":
		kind = KindNull
	}
	l.toks = append(l.toks, Token{Kind: kind, Text: word, Offset: start})
	return nil
}

// lexString consumes a quoted literal, resolving escapes into Text.
// Only the JSON set plus \' exists in v1; anything else is a typo
// worth failing loudly. A raw newline ends the literal as unterminated:
// XML attribute normalization makes multi-line strings unrepresentable
// through documents anyway.
func (l *lexer) lexString() error {
	start := l.pos
	quote := l.src[l.pos]
	l.pos++
	var b strings.Builder
	for {
		if l.pos >= len(l.src) {
			return l.errf(start, "unterminated string literal")
		}
		c := l.src[l.pos]
		if c == '\n' {
			return l.errf(start, "unterminated string literal")
		}
		if c == quote {
			l.pos++
			l.toks = append(l.toks, Token{Kind: KindString, Text: b.String(), Offset: start})
			return nil
		}
		if c == '\\' {
			l.pos++
			if l.pos >= len(l.src) {
				return l.errf(start, "unterminated string literal")
			}
			e := l.src[l.pos]
			switch e {
			case '\\', '"', '\'':
				b.WriteRune(e)
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			case 'r':
				b.WriteRune('\r')
			default:
				return l.errf(l.pos, "unknown escape '\\%c'", e)
			}
			l.pos++
			continue
		}
		b.WriteRune(c)
		l.pos++
	}
}

func isDigit(c rune) bool { return c >= '0' && c <= '9' }

func isIdentStart(c rune) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentChar(c rune) bool { return isIdentStart(c) || isDigit(c) }
