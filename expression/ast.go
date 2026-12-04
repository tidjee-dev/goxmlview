package expression

// ExprKind names the shape of an Expr node. The names follow the grammar
// nonterminals (§8.2) so rules trace to code without a decoder ring.
type ExprKind string

const (
	ExprOr        ExprKind = "or"
	ExprAnd       ExprKind = "and"
	ExprEqual     ExprKind = "equal"
	ExprNotEqual  ExprKind = "notEqual"
	ExprGreater   ExprKind = "greater"
	ExprGreaterEq ExprKind = "greaterEqual"
	ExprLess      ExprKind = "less"
	ExprLessEq    ExprKind = "lessEqual"
	ExprNot       ExprKind = "not"
	ExprLiteral   ExprKind = "literal"
	ExprRef       ExprKind = "ref"
)

// ValueKind names the literal payload of a KindLiteral Expr.
type ValueKind string

const (
	ValueString ValueKind = "string"
	ValueNumber ValueKind = "number"
	ValueBool   ValueKind = "bool"
	ValueNull   ValueKind = "null"
)

// Value is a literal. Only the field matching Kind is meaningful;
// Num holds the float64 the evaluator compares with (adapters use JSON
// doubles, so float64 is the shared numeric domain — not a shortcut).
type Value struct {
	Kind ValueKind
	Str  string  // ValueString: decoded text
	Num  float64 // ValueNumber
	Bool bool    // ValueBool
}

// Expr is one node of a parsed expression. Binary operators use Left
// and Right; Not uses Left as its operand; ExprLiteral carries Value;
// ExprRef carries Path (always starting with a namespace). Offset is the
// 0-based rune offset of the node's leading token.
type Expr struct {
	Kind   ExprKind
	Left   *Expr
	Right  *Expr
	Value  Value
	Path   []string
	Offset int
}
