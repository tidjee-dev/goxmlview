// Package parser decodes GXV documents into the definition AST.
//
// It enforces structure only: namespace, single root, no mixed text,
// no DOCTYPE/entities/PIs, size and depth limits. Names, properties,
// and values are passed through verbatim; the validator interprets
// them. See docs/GXV-SPEC.md §§3, 5.
package parser

import (
	"errors"
	"fmt"
	"io"
	"os"

	goxmlview "github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
)

// namespace is the GXV XML namespace URI. Comparison is always against
// Name.Space (the resolved URI); prefixes are irrelevant.
const namespace = "https://github.com/tidjee-dev/goxmlview"

// Parse decodes a document from r under cfg's limits.
func Parse(r io.Reader, cfg goxmlview.Config) (definition.Document, error) {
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
	return parseDocument(data, cfg)
}

// ParseBytes decodes a document from memory.
func ParseBytes(data []byte, cfg goxmlview.Config) (definition.Document, error) {
	if err := cfg.Validate(); err != nil {
		return definition.Document{}, err
	}
	if len(data) > cfg.MaxDocumentSize {
		return definition.Document{}, &goxmlview.Error{
			Msg: fmt.Sprintf("document exceeds %d bytes", cfg.MaxDocumentSize),
		}
	}
	return parseDocument(data, cfg)
}

// ParseString decodes a document from a string.
func ParseString(s string, cfg goxmlview.Config) (definition.Document, error) {
	return ParseBytes([]byte(s), cfg)
}

// ParseFile decodes path. Open errors carry File; after a successful
// open, File is stamped onto any diagnostic that lacks one, so every
// error names the file without callers threading paths through.
func ParseFile(path string, cfg goxmlview.Config) (definition.Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return definition.Document{}, &goxmlview.Error{File: path, Msg: "open view", Err: err}
	}
	defer f.Close()
	doc, err := Parse(f, cfg)
	if err == nil {
		return doc, nil
	}
	var perr *goxmlview.Error
	if errors.As(err, &perr) && perr.File == "" {
		perr.File = path
	}
	return doc, err
}
