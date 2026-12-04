package expression

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
)

func mustParse(t *testing.T, src string) *Expr {
	t.Helper()
	e, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return e
}

func mustFail(t *testing.T, src, substr string) *core.Error {
	t.Helper()
	_, err := Parse(src)
	if err == nil {
		t.Fatalf("Parse(%q): expected error containing %q, got nil", src, substr)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Fatalf("Parse(%q) error %q does not contain %q", src, err.Error(), substr)
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("Parse(%q): error is %T, want *core.Error", src, err)
	}
	return target
}

func ref(path ...string) *Expr {
	return &Expr{Kind: ExprRef, Path: path}
}

func TestParseReference(t *testing.T) {
	e := mustParse(t, "data.contact.name")
	want := ref("data", "contact", "name")
	want.Offset = 0
	if !reflect.DeepEqual(e, want) {
		t.Errorf("got %+v, want %+v", e, want)
	}
}

func TestParseLiterals(t *testing.T) {
	str := mustParse(t, `"hi"`)
	if str.Kind != ExprLiteral || str.Value.Kind != ValueString || str.Value.Str != "hi" {
		t.Errorf("string: %+v", str)
	}
	num := mustParse(t, "3.5")
	if num.Value.Kind != ValueNumber || num.Value.Num != 3.5 {
		t.Errorf("number: %+v", num)
	}
	neg := mustParse(t, "-5")
	if neg.Value.Kind != ValueNumber || neg.Value.Num != -5 {
		t.Errorf("negative: %+v", neg)
	}
	boolean := mustParse(t, "true")
	if boolean.Value.Kind != ValueBool || !boolean.Value.Bool {
		t.Errorf("bool: %+v", boolean)
	}
	nilLit := mustParse(t, "null")
	if nilLit.Value.Kind != ValueNull {
		t.Errorf("null: %+v", nilLit)
	}
	if e := mustParse(t, "0"); e.Value.Num != 0 {
		t.Errorf("zero: %+v", e)
	}
}

func TestParsePrecedence(t *testing.T) {
	// || binds loosest: a || (b && c).
	e := mustParse(t, "ui.a || ui.b && state.c")
	if e.Kind != ExprOr {
		t.Fatalf("root = %q, want or", e.Kind)
	}
	if e.Left.Kind != ExprRef || e.Right.Kind != ExprAnd {
		t.Fatalf("shape wrong: %+v", e)
	}
	if e.Right.Left.Path[1] != "b" || e.Right.Right.Path[1] != "c" {
		t.Errorf("and operands wrong: %+v", e.Right)
	}
}

func TestParseNotNot(t *testing.T) {
	e := mustParse(t, "!!state.saving")
	if e.Kind != ExprNot || e.Left.Kind != ExprNot || e.Left.Left.Kind != ExprRef {
		t.Errorf("shape wrong: %+v", e)
	}
}

func TestParseParensResetChains(t *testing.T) {
	e := mustParse(t, "(data.a < data.b) && (data.b < data.c)")
	if e.Kind != ExprAnd || e.Left.Kind != ExprLess || e.Right.Kind != ExprLess {
		t.Errorf("shape wrong: %+v", e)
	}
}

func TestParseNonAssociative(t *testing.T) {
	mustFail(t, "data.a < data.b < data.c", "at most one comparison")
	mustFail(t, "data.a == data.b != data.c", "at most one comparison")
}

func TestParseSpecInvalid(t *testing.T) {
	mustFail(t, "foo.bar", "unknown namespace")
	mustFail(t, "save()", "function calls")
	mustFail(t, "data.contact.name = \"x\"", "assignments are not supported")
	mustFail(t, "data.items[0]", "unexpected character")
	mustFail(t, "`template ${x}`", "unexpected")
}

func TestParseBareAndDottedEdge(t *testing.T) {
	mustFail(t, "data", "expected reference")
	mustFail(t, "data.", "field name")
	mustFail(t, "(data.a", "parenthesis")
	mustFail(t, "data.a)", "unexpected")
	mustFail(t, "", "empty")
	mustFail(t, "data()", "function calls")
	mustFail(t, "3.5.2", "unexpected")
}

func TestParseNumberOutOfRange(t *testing.T) {
	mustFail(t, strings.Repeat("9", 400), "out of range")
}

func TestParseErrorColumn(t *testing.T) {
	if e := mustFail(t, "data.a && foo.bar", "unknown namespace"); e.Column != 11 {
		t.Errorf("column = %d, want 11", e.Column)
	}
}
