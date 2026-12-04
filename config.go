package goxmlview

import "fmt"

// Config carries the engine's resource limits (spec §5.3).
// The zero value is not usable; start from DefaultConfig and pass the
// result to New. A Config travels with its Engine, so parsing stays
// free of global mutable state.
type Config struct {
	MaxDocumentSize         int // bytes, default 1<<20
	MaxNestingDepth         int // default 32
	MaxAttributesPerElement int // default 32
	MaxExpressionLength     int // chars, default 1024
}

// DefaultConfig returns the Config matching the spec §5.3 defaults.
func DefaultConfig() Config {
	return Config{
		MaxDocumentSize:         1 << 20,
		MaxNestingDepth:         32,
		MaxAttributesPerElement: 32,
		MaxExpressionLength:     1024,
	}
}

// Validate reports whether the limits are sane. It rejects non-positive
// values (a zero limit would reject every document) and an absurdly large
// MaxDocumentSize, both of which always signal a caller bug. It returns a
// plain error: config validation happens before any document exists, so
// there is no file/line to attach a structured *Error to.
//
// Validate is exported because consumers of Config (notably the parser)
// must be able to check validity; Engine construction calls it once,
// and Parse* re-checks defensively since Config is a plain struct.
func (c Config) Validate() error {
	if c.MaxDocumentSize <= 0 {
		return fmt.Errorf("goxmlview: MaxDocumentSize must be positive, got %d", c.MaxDocumentSize)
	}
	if c.MaxDocumentSize > 64<<20 {
		return fmt.Errorf("goxmlview: MaxDocumentSize %d exceeds 64MiB cap", c.MaxDocumentSize)
	}
	if c.MaxNestingDepth <= 0 {
		return fmt.Errorf("goxmlview: MaxNestingDepth must be positive, got %d", c.MaxNestingDepth)
	}
	if c.MaxAttributesPerElement <= 0 {
		return fmt.Errorf("goxmlview: MaxAttributesPerElement must be positive, got %d", c.MaxAttributesPerElement)
	}
	if c.MaxExpressionLength <= 0 {
		return fmt.Errorf("goxmlview: MaxExpressionLength must be positive, got %d", c.MaxExpressionLength)
	}
	return nil
}
