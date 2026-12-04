// Package registry holds component definitions and guards them with a
// duplicate-rejecting, concurrency-safe Registry. The built-in catalog
// (§6) is data in catalog.go; applications add libraries at runtime via
// Register. Validation of documents against definitions lives in the
// validator package, not here.
//
// Import direction, stated once: registry imports the root goxmlview
// package (for Error) and definition (for PropertyKind). The root
// package must never import registry — engine.go will take a
// *Registry parameter instead. Dependencies point inward.
package registry

import (
	"sort"
	"sync"

	goxmlview "github.com/tidjee-dev/goxmlview"
)

// Registry maps component names to definitions. Each instance is
// independent: no package-level map, so parallel parses and tests
// never share state.
type Registry struct {
	mu         sync.RWMutex
	components map[string]ComponentDefinition
}

// New returns an empty Registry.
func New() *Registry {
	return &Registry{components: map[string]ComponentDefinition{}}
}

// Register adds a definition. A duplicate name is an error — silent
// replacement would let import order change build output. An empty name
// is rejected for the same reason misspelled lookups must stay loud.
func (r *Registry) Register(d ComponentDefinition) error {
	if d.Name == "" {
		return &goxmlview.Error{Msg: "component name must not be empty"}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.components[d.Name]; exists {
		return &goxmlview.Error{Element: d.Name, Msg: "component already registered"}
	}
	r.components[d.Name] = copyDefinition(d)
	return nil
}

// Lookup returns a definition copy. The copy keeps readers from aliasing
// registry memory; validation only reads, so the cost is negligible next
// to XML parsing. Correctness first — optimize with profiling evidence.
func (r *Registry) Lookup(name string) (ComponentDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.components[name]
	if !ok {
		return ComponentDefinition{}, false
	}
	return copyDefinition(d), true
}

// Names returns the registered component names, sorted. Useful for
// catalog tests and documentation generation.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.components))
	for n := range r.components {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// copyDefinition deep-copies slices so neither caller mutations (on the
// way in) nor reader aliasing (on the way out) can corrupt the registry.
func copyDefinition(d ComponentDefinition) ComponentDefinition {
	out := d
	out.Properties = append([]PropertyDefinition(nil), d.Properties...)
	for i := range out.Properties {
		out.Properties[i].Values = append([]string(nil), d.Properties[i].Values...)
	}
	out.Children.Only = append([]string(nil), d.Children.Only...)
	out.Children.Exclude = append([]string(nil), d.Children.Exclude...)
	out.Events = append([]string(nil), d.Events...)
	return out
}
