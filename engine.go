package goxmlview

import (
	"io"

	"github.com/tidjee-dev/goxmlview/compiler"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/parser"
	"github.com/tidjee-dev/goxmlview/registry"
	"github.com/tidjee-dev/goxmlview/runtime"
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

// Compile converts a validated document into its runtime definition,
// ready for json.Marshal. Unvalidated documents may fail here instead;
// run Validate first for located diagnostics.
func (e *Engine) Compile(doc definition.Document) (runtime.View, error) {
	return compiler.Compile(doc, e.reg)
}
