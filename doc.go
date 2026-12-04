// Package goxmlview is a declarative XML UI definition engine: parse,
// validate, and compile GXV documents into frontend-independent runtime
// definitions.
//
// Start with New, then Parse → Validate → Compile (Compile arrives in
// Phase 3; its stub reserves the shape). Configuration lives in Config,
// diagnostics in Error — both aliases of the core package, which holds
// the single definitions subpackages share.
package goxmlview
