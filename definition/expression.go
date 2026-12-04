package definition

// Expression is the parsed form of an expression property. In Phase 1 it
// carries the source text and its location only; the lexer/parser AST
// of Phase 2 will replace the stringly-typed Source. Property.Value
// holds the source until then.
type Expression struct {
	Source       string
	Line, Column int
}
