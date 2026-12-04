// Package expression implements the GXV expression language (spec §8):
// a small, side-effect-free language over six namespaces with
// comparison, equality, and boolean operators.
//
// The pipeline is Lex (lexer.go) → parse (parser.go) → evaluate
// (evaluator.go, Phase 2.3). Token offsets are 0-based rune counts
// into the source; diagnostics report them 1-based via
// core.Error.Column, matching the line/column convention of document
// errors for single-line expression sources.
//
// Namespaces lists the permitted expression roots (§8.1). The validator
// shares this table instead of keeping its own.
package expression

// Namespaces are the permitted roots of expression references.
var Namespaces = map[string]bool{
	"data": true, "ui": true, "user": true,
	"permissions": true, "state": true, "env": true,
}
