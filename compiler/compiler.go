// Package compiler translates definition ASTs into runtime definitions
// (docs/GXV-SPEC.md §11): materializing defaults, preserving translation
// keys and binding modes, and normalizing action attributes into events.
// The AST is validated input; the compiler interprets, never re-checks
// (validation errors are the validator's job, caught one phase earlier).
package compiler

import (
	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
	"github.com/tidjee-dev/goxmlview/runtime"
)

// Compile converts doc into its runtime definition. A nil reg means the
// built-ins. It always fails until the conversion lands later in
// Phase 3; the signature is stable so the engine and tests can wire
// against it now.
func Compile(doc definition.Document, reg *registry.Registry) (runtime.View, error) {
	if reg == nil {
		reg = registry.Default()
	}
	return runtime.View{}, &core.Error{Msg: "compile: not implemented (arrives later in Phase 3)"}
}
