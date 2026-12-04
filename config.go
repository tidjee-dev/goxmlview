package goxmlview

import "github.com/tidjee-dev/goxmlview/core"

// Config is the engine's resource limits (spec §5.3). Alias of
// core.Config: the public name lives here, the single definition lives
// in core so subpackages can share it without importing root
// (which would cycle once the engine wires them together).
type Config = core.Config

// DefaultConfig returns the Config matching the spec §5.3 defaults.
func DefaultConfig() Config { return core.DefaultConfig() }
