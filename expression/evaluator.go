package expression

// Lookup resolves a reference path (always starting with a namespace)
// to a value. The second result reports presence; absent paths read as
// null. Test fakes use nested maps; applications wire business data;
// adapters wire frontend state — all behind this one function shape.
type Lookup func(path []string) (Value, bool)

// Eval computes the value of e. It is total: missing references read
// as null, mismatched comparisons are false, and no input panics — not
// even a nil Expr. Boolean operators and comparisons always produce
// ValueBool, exactly as §8.3 requires every adapter to reproduce.
// Short-circuiting is preserved (&& skips its right side once the left
// is falsy, || once truthy) so frontend evaluation matches Go exactly.
func Eval(e *Expr, lookup Lookup) Value {
	if e == nil {
		return Value{Kind: ValueNull}
	}
	switch e.Kind {
	case ExprLiteral:
		return e.Value
	case ExprRef:
		if v, ok := lookup(e.Path); ok {
			return v
		}
		return Value{Kind: ValueNull}
	case ExprNot:
		return boolean(!truthy(Eval(e.Left, lookup)))
	case ExprOr:
		if truthy(Eval(e.Left, lookup)) {
			return boolean(true)
		}
		return boolean(truthy(Eval(e.Right, lookup)))
	case ExprAnd:
		if !truthy(Eval(e.Left, lookup)) {
			return boolean(false)
		}
		return boolean(truthy(Eval(e.Right, lookup)))
	case ExprEqual:
		return boolean(equal(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	case ExprNotEqual:
		return boolean(!equal(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	case ExprGreater:
		return boolean(greater(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	case ExprGreaterEq:
		return boolean(greaterEqual(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	case ExprLess:
		return boolean(less(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	case ExprLessEq:
		return boolean(lessEqual(Eval(e.Left, lookup), Eval(e.Right, lookup)))
	default:
		// Unknown node kinds (hand-built ASTs, future extensions) read
		// as null rather than panicking: totality over strictness.
		return Value{Kind: ValueNull}
	}
}

func boolean(b bool) Value { return Value{Kind: ValueBool, Bool: b} }

// truthy implements the §8.3 table: false, null, 0, and "" are falsy,
// everything else is truthy. A zero Value reads as falsy.
func truthy(v Value) bool {
	switch v.Kind {
	case ValueNull:
		return false
	case ValueBool:
		return v.Bool
	case ValueNumber:
		return v.Num != 0
	case ValueString:
		return v.Str != ""
	default:
		return false
	}
}

// equal implements strict equality: different kinds are unequal, no
// coercion. Null equals null — which is also how a missing field
// compares equal to an explicit null.
func equal(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case ValueNull:
		return true
	case ValueBool:
		return a.Bool == b.Bool
	case ValueNumber:
		return a.Num == b.Num
	case ValueString:
		return a.Str == b.Str
	default:
		return false
	}
}

// greater and less are defined for numbers (numeric) and strings
// (byte-wise lexicographic, which is what Go's < implements). Mixed
// kinds and nulls are false — never an exception.
func greater(a, b Value) bool {
	if a.Kind == ValueNumber && b.Kind == ValueNumber {
		return a.Num > b.Num
	}
	if a.Kind == ValueString && b.Kind == ValueString {
		return a.Str > b.Str
	}
	return false
}

func less(a, b Value) bool {
	if a.Kind == ValueNumber && b.Kind == ValueNumber {
		return a.Num < b.Num
	}
	if a.Kind == ValueString && b.Kind == ValueString {
		return a.Str < b.Str
	}
	return false
}

// greaterEqual and lessEqual duplicate the kind guards instead of
// negating greater/less: on a partial order (!mixed is false, not
// true) De Morgan would lie. Mixed kinds stay false here too.
func greaterEqual(a, b Value) bool {
	if a.Kind == ValueNumber && b.Kind == ValueNumber {
		return a.Num >= b.Num
	}
	if a.Kind == ValueString && b.Kind == ValueString {
		return a.Str >= b.Str
	}
	return false
}

func lessEqual(a, b Value) bool {
	if a.Kind == ValueNumber && b.Kind == ValueNumber {
		return a.Num <= b.Num
	}
	if a.Kind == ValueString && b.Kind == ValueString {
		return a.Str <= b.Str
	}
	return false
}
