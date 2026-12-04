package goxmlview

import (
	"io"

	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/parser"
	"github.com/tidjee-dev/goxmlview/registry"
	"github.com/tidjee-dev/goxmlview/validator"
)

// Engine is the library façade: one Config, one Registry, and the
// Parse → Validate → Compile pipeline. The zero value is not usable;
// use New. An Engine is safe for concurrent parsing and validation;
// RegisterComponent must happen-before the parses that need it.
type Engine struct {
	cfg Config
	reg *registry.Registry
}

// New validates cfg and wires the engine. A nil reg means the built-in
// catalog. Configuration mistakes fail here, at construction, not deep
// inside the first parse.
func New(cfg Config, reg *registry.Registry) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if reg == nil {
		reg = registry.Default()
	}
	return &Engine{cfg: cfg, reg: reg}, nil
}

// Parse decodes a document from r under the engine's limits.
func (e *Engine) Parse(r io.Reader) (definition.Document, error) {
	return parser.Parse(r, e.cfg, e.reg)
}

// ParseBytes decodes a document from memory.
func (e *Engine) ParseBytes(data []byte) (definition.Document, error) {
	return parser.ParseBytes(data, e.cfg, e.reg)
}

// ParseString decodes a document from a string.
func (e *Engine) ParseString(s string) (definition.Document, error) {
	return parser.ParseString(s, e.cfg, e.reg)
}

// ParseFile decodes path, stamping the file name onto diagnostics.
func (e *Engine) ParseFile(path string) (definition.Document, error) {
	return parser.ParseFile(path, e.cfg, e.reg)
}

// Validate runs the registry rules over doc and returns every problem
// found. A nil result means valid.
func (e *Engine) Validate(doc definition.Document) []*Error {
	return validator.Validate(doc, e.cfg, e.reg)
}

// RegisterComponent adds an application or optional-library component.
// Duplicate names are rejected; see registry.Register.
func (e *Engine) RegisterComponent(d registry.ComponentDefinition) error {
	return e.reg.Register(d)
}

// RuntimeView is a placeholder for the Phase 3 compiled representation.
// It exists so the Compile method shape is stable before the runtime
// package lands; do not build on it.
type RuntimeView struct{}

// Compile reserves the Phase 3 step. It always fails until the compiler
// lands — calling it now is a programming error, not a runtime condition.
func (e *Engine) Compile(definition.Document) (RuntimeView, error) {
	return RuntimeView{}, &Error{Msg: "compile: not implemented (arrives in Phase 3)"}
}
