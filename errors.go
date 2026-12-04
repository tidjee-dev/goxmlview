package goxmlview

import "github.com/tidjee-dev/goxmlview/core"

// Error is the structured diagnostic for everything the library reports.
// Alias of core.Error: identical type, usable with errors.As across the
// package boundary. See core for the formatting contract.
type Error = core.Error
