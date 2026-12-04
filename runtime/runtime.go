package runtime

import (
	"encoding/json"
	"fmt"
)

// View is the compiled definition of one GXV document (§11.1).
type View struct {
	SchemaVersion string `json:"schemaVersion"`
	ID            string `json:"id"`
	Type          string `json:"type"`
	Root          Node   `json:"root"`
}

// Node is one compiled component (§11.2). Properties, Bindings, and
// Events must be non-nil (empty, never null, on the wire); Children
// must be non-nil (empty array, never null).
type Node struct {
	Type       string                   `json:"type"`
	Properties map[string]PropertyValue `json:"properties"`
	Bindings   map[string]Binding       `json:"bindings"`
	Events     map[string]Event         `json:"events"`
	Children   []Node                   `json:"children"`
}

// PropertyKind discriminates PropertyValue (§11.3).
type PropertyKind string

const (
	KindString      PropertyKind = "string"
	KindInteger     PropertyKind = "integer"
	KindNumber      PropertyKind = "number"
	KindBoolean     PropertyKind = "boolean"
	KindEnum        PropertyKind = "enum"
	KindTranslation PropertyKind = "translation"
	KindExpression  PropertyKind = "expression"
	KindDataset     PropertyKind = "dataset"
	KindField       PropertyKind = "field"
	KindAction      PropertyKind = "action"
)

// PropertyValue is one compiled property. Only the field matching Kind
// is meaningful; the rest must be zero. Value carries the JSON scalar
// for the literal kinds (string→string, integer→int, number→float64,
// boolean→bool, enum→string). Which Go type each Kind carries is part of
// the contract — see the table in the MarshalJSON cases, not just docs.
type PropertyValue struct {
	Kind   PropertyKind
	Value  any
	Key    string // translation
	Source string // expression
	Name   string // dataset, action
	Path   string // field
}

// Binding preserves the source ref and its mode (§11.4).
type Binding struct {
	Ref  string `json:"ref"`
	Mode string `json:"mode"` // "oneWay" | "twoWay"
}

// Event maps an interaction slot to a registered action name (§11.4).
// v1 carries no params.
type Event struct {
	Action string `json:"action"`
}

// MarshalJSON emits exactly the per-kind shapes of §11.3 — kind plus
// one payload field, never an envelope with nulls. Encoding through a
// generic map would silently emit the wrong shape (notably dropping
// false/0/"" under omitempty), so the shapes are enumerated here where
// review and golden tests can see them.
func (p PropertyValue) MarshalJSON() ([]byte, error) {
	type envelope struct {
		Kind   PropertyKind `json:"kind"`
		Key    string       `json:"key,omitempty"`
		Source string       `json:"source,omitempty"`
		Name   string       `json:"name,omitempty"`
		Path   string       `json:"path,omitempty"`
	}
	// The envelope carries only key/source/name/path kinds. Literals
	// marshal explicitly below: their Value may be false, 0, or "", all
	// of which omitempty would silently drop.
	switch p.Kind {
	case KindString, KindInteger, KindNumber, KindBoolean, KindEnum:
		return json.Marshal(struct {
			Kind  PropertyKind `json:"kind"`
			Value any          `json:"value"`
		}{Kind: p.Kind, Value: p.Value})
	case KindTranslation:
		return json.Marshal(envelope{Kind: p.Kind, Key: p.Key})
	case KindExpression:
		return json.Marshal(envelope{Kind: p.Kind, Source: p.Source})
	case KindDataset, KindAction:
		return json.Marshal(envelope{Kind: p.Kind, Name: p.Name})
	case KindField:
		return json.Marshal(envelope{Kind: p.Kind, Path: p.Path})
	default:
		return nil, fmt.Errorf("goxmlview: unknown property kind %q", string(p.Kind))
	}
}
