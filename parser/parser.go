// Package parser decodes GXV documents into the definition AST.
//
// It enforces structure and sorts attributes into AST slots using the
// registry: known properties land in Node.Properties (literals, keys,
// expressions, dataset/field/action refs), bindable ones in Node.Bindings,
// span on Node itself. Names, patterns, and values are NOT judged here;
// the validator interprets them. See docs/GXV-SPEC.md §§3, 5.
package parser

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

// namespace is the GXV XML namespace URI. Comparison is always against
// Name.Space (the resolved URI); prefixes are irrelevant.
const namespace = "https://github.com/tidjee-dev/goxmlview"

// bindNamespace is the namespace URI for two-way binding attributes when
// authors declare xmlns:bind. Undeclared bind:value arrives with Space
// "bind" instead; both forms decode to the same Binding (§5.2).
const bindNamespace = "https://github.com/tidjee-dev/goxmlview/bind"

// resolveRegistry returns reg, or the built-ins when reg is nil. The nil
// default keeps structural tests and quick scripts terse; the engine
// always passes an explicit registry.
func resolveRegistry(reg *registry.Registry) *registry.Registry {
	if reg == nil {
		return registry.Default()
	}
	return reg
}

// Parse decodes a document from r under cfg's limits.
func Parse(r io.Reader, cfg goxmlview.Config, reg *registry.Registry) (definition.Document, error) {
	if err := cfg.Validate(); err != nil {
		return definition.Document{}, err
	}
	// Cap before buffering: max+1 so overshoot is detectable without
	// reading an unbounded stream.
	data, err := io.ReadAll(io.LimitReader(r, int64(cfg.MaxDocumentSize)+1))
	if err != nil {
		return definition.Document{}, &goxmlview.Error{Msg: "read view", Err: err}
	}
	if len(data) > cfg.MaxDocumentSize {
		return definition.Document{}, &goxmlview.Error{
			Msg: fmt.Sprintf("document exceeds %d bytes", cfg.MaxDocumentSize),
		}
	}
	return parseDocument(data, cfg, resolveRegistry(reg))
}

// ParseBytes decodes a document from memory.
func ParseBytes(data []byte, cfg goxmlview.Config, reg *registry.Registry) (definition.Document, error) {
	if err := cfg.Validate(); err != nil {
		return definition.Document{}, err
	}
	if len(data) > cfg.MaxDocumentSize {
		return definition.Document{}, &goxmlview.Error{
			Msg: fmt.Sprintf("document exceeds %d bytes", cfg.MaxDocumentSize),
		}
	}
	return parseDocument(data, cfg, resolveRegistry(reg))
}

// ParseString decodes a document from a string.
func ParseString(s string, cfg goxmlview.Config, reg *registry.Registry) (definition.Document, error) {
	return ParseBytes([]byte(s), cfg, reg)
}

// ParseFile decodes path. Open errors carry File; after a successful
// open, File is stamped onto any diagnostic that lacks one, so every
// error names the file without callers threading paths through.
func ParseFile(path string, cfg goxmlview.Config, reg *registry.Registry) (definition.Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return definition.Document{}, &goxmlview.Error{File: path, Msg: "open view", Err: err}
	}
	defer f.Close()
	doc, err := Parse(f, cfg, reg)
	if err == nil {
		return doc, nil
	}
	var perr *goxmlview.Error
	if errors.As(err, &perr) && perr.File == "" {
		perr.File = path
	}
	return doc, err
}
