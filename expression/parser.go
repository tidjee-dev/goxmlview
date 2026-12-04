package expression

import (
	"fmt"
	"strconv"

	"github.com/tidjee-dev/goxmlview/core"
)

// Parse lexes src and parses one complete expression (§8.2). Trailing
// tokens are an error: the whole source must be exactly one Expr.
func Parse(src string) (*Expr, error) {
	toks, err := Lex(src)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, &core.Error{Column: 1, Msg: "empty expression"}
	}
	p := &parser{toks: toks, end: len([]rune(src))}
	e, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		t := p.toks[p.pos]
		if isComparisonKind(t.Kind) {
			return nil, p.errorAt(t.Offset, "at most one comparison per chain; combine with && and parentheses")
		}
		return nil, p.errorAt(t.Offset, "unexpected %s", describe(t))
	}
	return e, nil
}

func isComparisonKind(k TokenKind) bool {
	switch k {
	case TokEq, TokNotEq, TokGt, TokGtEq, TokLt, TokLtEq:
		return true
	}
	return false
}

type parser struct {
	toks []Token
	pos  int
	end  int // rune length of the source, for end-of-input positions
}

func (p *parser) errorAt(off int, format string, args ...any) error {
	return &core.Error{Column: off + 1, Msg: fmt.Sprintf(format, args...)}
}

func (p *parser) peek() (Token, bool) {
	if p.pos < len(p.toks) {
		return p.toks[p.pos], true
	}
	return Token{}, false
}

func (p *parser) next() Token {
	t := p.toks[p.pos]
	p.pos++
	return t
}

// expect consumes the next token if it has the wanted kind.
func (p *parser) expect(kind TokenKind) (Token, bool) {
	if t, ok := p.peek(); ok && t.Kind == kind {
		p.pos++
		return t, true
	}
	return Token{}, false
}

func (p *parser) eofError(what string) error {
	return &core.Error{Column: p.end + 1, Msg: "unexpected end of expression: " + what}
}

func describe(t Token) string {
	switch t.Kind {
	case TokIdent:
		return fmt.Sprintf("%q", t.Text)
	case TokString:
		return fmt.Sprintf("string %q", t.Text)
	case TokNumber:
		return fmt.Sprintf("number %q", t.Text)
	default:
		return string(t.Kind)
	}
}

// parseOr implements OrExpr ::= AndExpr ( "||" AndExpr )* — left-associative.
func (p *parser) parseOr() (*Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.Kind != TokOr {
			return left, nil
		}
		p.pos++
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &Expr{Kind: ExprOr, Left: left, Right: right, Offset: t.Offset}
	}
}

// parseAnd implements AndExpr ::= EqualityExpr ( "&&" EqualityExpr )* — left-associative.
func (p *parser) parseAnd() (*Expr, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.Kind != TokAnd {
			return left, nil
		}
		p.pos++
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		left = &Expr{Kind: ExprAnd, Left: left, Right: right, Offset: t.Offset}
	}
}

// comparison implements the non-associative tier shared by ==/!= and
// >/>=/</<=: at most one operator per chain. A second one survives to
// the top-level check, which reports the chain rule instead of a
// generic syntax error.
func (p *parser) comparison(next func() (*Expr, error), kinds map[TokenKind]ExprKind) (*Expr, error) {
	left, err := next()
	if err != nil {
		return nil, err
	}
	t, ok := p.peek()
	if !ok {
		return left, nil
	}
	kind, ok := kinds[t.Kind]
	if !ok {
		return left, nil
	}
	p.pos++
	right, err := next()
	if err != nil {
		return nil, err
	}
	return &Expr{Kind: kind, Left: left, Right: right, Offset: t.Offset}, nil
}

// parseEquality implements EqualityExpr with a single optional == / !=.
func (p *parser) parseEquality() (*Expr, error) {
	return p.comparison(p.parseRelational, map[TokenKind]ExprKind{
		TokEq: ExprEqual, TokNotEq: ExprNotEqual,
	})
}

// parseRelational implements RelationalExpr with a single optional
// comparison operator.
func (p *parser) parseRelational() (*Expr, error) {
	return p.comparison(p.parseUnary, map[TokenKind]ExprKind{
		TokGt: ExprGreater, TokGtEq: ExprGreaterEq, TokLt: ExprLess, TokLtEq: ExprLessEq,
	})
}

// parseUnary implements UnaryExpr ::= "!" UnaryExpr | Primary —
// right-associative, so "!!x" parses as Not(Not(x)).
func (p *parser) parseUnary() (*Expr, error) {
	if t, ok := p.peek(); ok && t.Kind == TokNot {
		p.pos++
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &Expr{Kind: ExprNot, Left: operand, Offset: t.Offset}, nil
	}
	return p.parsePrimary()
}

// parsePrimary handles literals, references, and parenthesized
// expressions. An identifier must open a dotted reference; a bare word
// or a call-shaped word is rejected with a message naming the actual
// problem instead of a generic syntax error.
func (p *parser) parsePrimary() (*Expr, error) {
	t, ok := p.peek()
	if !ok {
		return nil, p.eofError("expected a value or reference")
	}
	switch t.Kind {
	case TokLParen:
		p.pos++
		e, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if _, ok := p.expect(TokRParen); !ok {
			return nil, p.eofError("missing closing parenthesis")
		}
		return e, nil
	case TokTrue:
		p.pos++
		return &Expr{Kind: ExprLiteral, Value: Value{Kind: ValueBool, Bool: true}, Offset: t.Offset}, nil
	case TokFalse:
		p.pos++
		return &Expr{Kind: ExprLiteral, Value: Value{Kind: ValueBool}, Offset: t.Offset}, nil
	case TokNull:
		p.pos++
		return &Expr{Kind: ExprLiteral, Value: Value{Kind: ValueNull}, Offset: t.Offset}, nil
	case TokString:
		p.pos++
		return &Expr{Kind: ExprLiteral, Value: Value{Kind: ValueString, Str: t.Text}, Offset: t.Offset}, nil
	case TokNumber:
		p.pos++
		num, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			return nil, p.errorAt(t.Offset, "number %q out of range", t.Text)
		}
		return &Expr{Kind: ExprLiteral, Value: Value{Kind: ValueNumber, Num: num}, Offset: t.Offset}, nil
	case TokIdent:
		return p.parseReference()
	default:
		return nil, p.errorAt(t.Offset, "unexpected %s", describe(t))
	}
}

// parseReference implements Reference ::= Namespace "." Ident ("." Ident)*.
// The leading identifier is consumed here so the namespace check and the
// call-shape check report at the right position.
func (p *parser) parseReference() (*Expr, error) {
	head := p.next() // TokIdent, checked by the caller
	if t, ok := p.peek(); ok && t.Kind == TokLParen {
		return nil, p.errorAt(head.Offset, "function calls are not supported")
	}
	if !Namespaces[head.Text] {
		return nil, p.errorAt(head.Offset, "unknown namespace %q", head.Text)
	}
	if _, ok := p.expect(TokDot); !ok {
		return nil, p.errorAt(head.Offset, "expected reference like %q, got bare %q", head.Text+".field", head.Text)
	}
	path := []string{head.Text}
	for {
		t, ok := p.expect(TokIdent)
		if !ok {
			return nil, p.eofError("expected field name after \".\"")
		}
		path = append(path, t.Text)
		if _, ok := p.expect(TokDot); !ok {
			break
		}
	}
	return &Expr{Kind: ExprRef, Path: path, Offset: head.Offset}, nil
}
