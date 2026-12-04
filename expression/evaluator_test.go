package expression

import (
	"reflect"
	"testing"
)

// mapEnv builds a Lookup from nested maps. "length" needs no
// special-casing: per spec it is an ordinary path segment, so the test
// data just nests it like any other field.
func mapEnv(m map[string]any) Lookup {
	var get func(cur any, path []string) (Value, bool)
	get = func(cur any, path []string) (Value, bool) {
		if len(path) == 0 {
			return fromAny(cur)
		}
		mm, ok := cur.(map[string]any)
		if !ok {
			return Value{}, false
		}
		next, ok := mm[path[0]]
		if !ok {
			return Value{}, false
		}
		return get(next, path[1:])
	}
	return func(path []string) (Value, bool) { return get(m, path) }
}

func fromAny(v any) (Value, bool) {
	switch v := v.(type) {
	case nil:
		return Value{Kind: ValueNull}, true
	case bool:
		return Value{Kind: ValueBool, Bool: v}, true
	case string:
		return Value{Kind: ValueString, Str: v}, true
	case int:
		return Value{Kind: ValueNumber, Num: float64(v)}, true
	case float64:
		return Value{Kind: ValueNumber, Num: v}, true
	default:
		return Value{}, false
	}
}

var emptyEnv = mapEnv(map[string]any{})

func evalSrc(t *testing.T, src string, env Lookup) Value {
	t.Helper()
	e, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return Eval(e, env)
}

func expectBool(t *testing.T, src string, env Lookup, want bool) {
	t.Helper()
	got := evalSrc(t, src, env)
	if got.Kind != ValueBool || got.Bool != want {
		t.Errorf("Eval(%q) = %+v, want bool %v", src, got, want)
	}
}

// TestEvalConformance is the §8.3 truthiness table, verbatim: every
// adapter must reproduce exactly these results.
func TestEvalConformance(t *testing.T) {
	tests := []struct {
		src  string
		want bool
	}{
		{"!true", false},
		{"!false", true},
		{"!null", true},
		{"!0", true},
		{"!1", false},
		{`!""`, true},
		{`!"x"`, false},
		{"!0 && !\"\"", true},
	}
	for _, tc := range tests {
		if got := evalSrc(t, tc.src, emptyEnv); got.Kind != ValueBool || got.Bool != tc.want {
			t.Errorf("Eval(%q) = %+v, want bool %v", tc.src, got, tc.want)
		}
	}
	env := mapEnv(map[string]any{
		"state":       map[string]any{"saving": false},
		"permissions": map[string]any{"contacts": map[string]any{"edit": true}},
	})
	expectBool(t, "state.saving || !permissions.contacts.edit", env, false)
}

func TestEvalStrictEquality(t *testing.T) {
	expectBool(t, `1 == 1`, emptyEnv, true)
	expectBool(t, `1 == "1"`, emptyEnv, false) // no coercion, ever
	expectBool(t, `null == null`, emptyEnv, true)
	expectBool(t, `"a" != "b"`, emptyEnv, true)
	expectBool(t, `true == true`, emptyEnv, true)
	expectBool(t, `true == 1`, emptyEnv, false)
}

func TestEvalRelational(t *testing.T) {
	expectBool(t, `2 > 1`, emptyEnv, true)
	expectBool(t, `1 >= 1`, emptyEnv, true)
	expectBool(t, `2 <= 1`, emptyEnv, false)
	expectBool(t, `"b" > "a"`, emptyEnv, true) // byte-wise lexicographic
	expectBool(t, `1 > "a"`, emptyEnv, false)  // mixed: false, not an error
	expectBool(t, `null > 1`, emptyEnv, false)
	expectBool(t, `1 >= "a"`, emptyEnv, false) // partial order: NOT !less
	expectBool(t, `"a" <= 1`, emptyEnv, false)
	expectBool(t, `null <= null`, emptyEnv, false)
}

func TestEvalMissingIsNull(t *testing.T) {
	env := mapEnv(map[string]any{"data": map[string]any{}})
	expectBool(t, `data.nope == null`, env, true)
	expectBool(t, `!data.nope`, env, true)
	// Totality under logic operators: no crash on absent paths.
	expectBool(t, `false && data.missing.deep`, env, false)
	expectBool(t, `true || data.missing.deep`, env, true)
}

func TestEvalReferences(t *testing.T) {
	env := mapEnv(map[string]any{
		"data": map[string]any{
			"contact":  map[string]any{"name": "Ann"},
			"contacts": map[string]any{"length": 3},
		},
	})
	expectBool(t, `data.contact.name == "Ann"`, env, true)
	expectBool(t, `data.contacts.length > 0`, env, true)
	got := evalSrc(t, `data.contact.name`, env)
	if got.Kind != ValueString || got.Str != "Ann" {
		t.Errorf("ref value = %+v", got)
	}
}

func TestEvalLogicYieldsBool(t *testing.T) {
	// && and || always produce ValueBool, even for non-boolean operands.
	for _, src := range []string{`1 && "x"`, `0 || ""`, `1 || 0`} {
		got := evalSrc(t, src, emptyEnv)
		if got.Kind != ValueBool {
			t.Errorf("Eval(%q).Kind = %q, want bool", src, got.Kind)
		}
	}
	expectBool(t, `1 && "x"`, emptyEnv, true)
	expectBool(t, `0 || ""`, emptyEnv, false)
	expectBool(t, `1 || 0`, emptyEnv, true)
}

func TestEvalNil(t *testing.T) {
	if got := Eval(nil, emptyEnv); got.Kind != ValueNull {
		t.Errorf("Eval(nil) = %+v, want null", got)
	}
	if got := Eval(nil, nil); got.Kind != ValueNull {
		t.Errorf("Eval(nil, nil) = %+v, want null", got)
	}
}

func TestEvalUnknownNodeKind(t *testing.T) {
	// Hand-built futures read as null rather than panicking.
	got := Eval(&Expr{Kind: "someday"}, emptyEnv)
	if got.Kind != ValueNull {
		t.Errorf("unknown kind = %+v, want null", got)
	}
}

func TestEvalResultShape(t *testing.T) {
	// DeepEqual on a full result pins the Value contract structurally.
	e, err := Parse(`data.a == 1`)
	if err != nil {
		t.Fatal(err)
	}
	env := mapEnv(map[string]any{"data": map[string]any{"a": 1}})
	want := Value{Kind: ValueBool, Bool: true}
	if got := Eval(e, env); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
