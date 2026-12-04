// Package definition holds the typed AST: the parser's faithful,
// location-carrying image of a GXV document. No validation lives here;
// see the validator package (Phase 1.4). The compiler (Phase 3) reads
// these types and emits the runtime package's types.
package definition
