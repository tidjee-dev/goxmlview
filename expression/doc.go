// Package expression implements the GXV expression language (spec §8):
// a small, side-effect-free language over six namespaces with
// comparison, equality, and boolean operators.
//
// The pipeline is Lex (this file) → parse (parser.go, Phase 2.2) →
// evaluate (evaluator.go, Phase 2.3). Token offsets are 0-based rune
// counts into the source; diagnostics report them 1-based via
// core.Error.Column, matching the line/column convention of document
// errors for single-line expression sources.
package expression
