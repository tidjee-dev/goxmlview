package registry

import "github.com/tidjee-dev/goxmlview/definition"

// PropertyDefinition declares one attribute. Kind reuses
// definition.PropertyKind — a second enum would drift out of sync.
//
// Translatable attributes come in pairs (label/label-key); both entries
// carry KindTranslatable. Required marks the pair, not the entry: if
// either entry of a "-key"-suffixed pair is Required, the validator
// demands exactly one of the two present; otherwise at most one.
type PropertyDefinition struct {
	Name     string
	Kind     definition.PropertyKind
	Required bool
	// Values, when non-empty, restricts a KindString property to the
	// listed literals (direction, variant, input-type). Empty is open.
	Values []string
}
