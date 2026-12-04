package registry

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/tidjee-dev/goxmlview/core"
	"github.com/tidjee-dev/goxmlview/definition"
)

func mustRegister(t *testing.T, r *Registry, d ComponentDefinition) {
	t.Helper()
	if err := r.Register(d); err != nil {
		t.Fatalf("Register(%q): %v", d.Name, err)
	}
}

func TestRegisterDuplicate(t *testing.T) {
	r := New()
	mustRegister(t, r, ComponentDefinition{Name: "demo"})
	err := r.Register(ComponentDefinition{Name: "demo"})
	if err == nil {
		t.Fatal("expected duplicate error, got nil")
	}
	var target *core.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T, want *core.Error", err)
	}
	if target.Element != "demo" {
		t.Errorf("Element = %q, want %q", target.Element, "demo")
	}
}

func TestRegisterEmptyName(t *testing.T) {
	if err := New().Register(ComponentDefinition{}); err == nil {
		t.Error("expected error for empty name, got nil")
	}
}

func TestLookupMiss(t *testing.T) {
	if _, ok := New().Lookup("nope"); ok {
		t.Error("expected miss, got hit")
	}
}

func TestLookupCopyIsolation(t *testing.T) {
	r := New()
	mustRegister(t, r, ComponentDefinition{Name: "demo", Events: []EventDefinition{{Name: "click"}}})
	got, ok := r.Lookup("demo")
	if !ok {
		t.Fatal("expected hit")
	}
	got.Events[0].Name = "mutated"
	again, _ := r.Lookup("demo")
	if again.Events[0].Name != "click" {
		t.Errorf("registry corrupted through Lookup result: %+v", again.Events)
	}
}

func TestDefaultCatalogCount(t *testing.T) {
	if n := len(Default().Names()); n != 16 {
		t.Errorf("built-ins = %d, want 16", n)
	}
}

func TestDefaultCatalogSpotChecks(t *testing.T) {
	r := Default()
	flex, ok := r.Lookup("flex")
	if !ok {
		t.Fatal("flex missing")
	}
	found := false
	for _, p := range flex.Properties {
		if p.Name == "direction" && len(p.Values) == 2 {
			found = true
		}
	}
	if !found {
		t.Errorf("flex lacks direction enum: %+v", flex.Properties)
	}
	table, _ := r.Lookup("table")
	if !table.Children.Allows("column") || table.Children.Allows("button") {
		t.Error("table children rule wrong")
	}
	button, _ := r.Lookup("button")
	if len(button.Events) != 1 || button.Events[0].Name != "click" || button.Events[0].From != "action" {
		t.Errorf("button events = %+v", button.Events)
	}
	grid, _ := r.Lookup("grid")
	for _, p := range grid.Properties {
		if p.Name == "columns" && !p.Required {
			t.Error("grid.columns must be required")
		}
	}
}

func TestAllowsChildMatrix(t *testing.T) {
	r := Default()
	flex, _ := r.Lookup("flex")
	for _, c := range []string{"button", "table", "flex", "field"} {
		if !flex.Children.Allows(c) {
			t.Errorf("flex should allow %q", c)
		}
	}
	for _, c := range []string{"view", "column", "option"} {
		if flex.Children.Allows(c) {
			t.Errorf("flex should reject %q", c)
		}
	}
	divider, _ := r.Lookup("divider")
	if divider.Children.Allows("text") {
		t.Error("divider is a leaf")
	}
	sel, _ := r.Lookup("select")
	if !sel.Children.Allows("option") || sel.Children.Allows("input") {
		t.Error("select children rule wrong")
	}
}

func TestConcurrentUse(t *testing.T) {
	r := New()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := fmt.Sprintf("comp-%d", i)
			_ = r.Register(ComponentDefinition{Name: name})
			_, _ = r.Lookup(name)
			_ = r.Names()
		}(i)
	}
	wg.Wait()
	if n := len(r.Names()); n != 8 {
		t.Errorf("registered = %d, want 8", n)
	}
}

func TestResolve(t *testing.T) {
	r := New()
	mustRegister(t, r, ComponentDefinition{
		Name: "card",
		Properties: []PropertyDefinition{
			{Name: "title", Kind: definition.KindTranslatable},
			{Name: "gap", Kind: definition.KindInteger},
		},
	})
	def, _ := r.Lookup("card")
	if _, ok := def.Resolve("title"); !ok {
		t.Error("exact match should resolve")
	}
	if _, ok := def.Resolve("gap"); !ok {
		t.Error("exact match should resolve")
	}
	// Single-declared translatable base: the -key spelling resolves
	// through it, so custom components declare only the base form.
	if p, ok := def.Resolve("title-key"); !ok || p.Name != "title" {
		t.Errorf("title-key should resolve to title, got %+v, %v", p, ok)
	}
	// No twin, no translatable base: undeclared.
	if _, ok := def.Resolve("gap-key"); ok {
		t.Error("gap-key should not resolve: gap is not translatable")
	}
	if _, ok := def.Resolve("bogus"); ok {
		t.Error("bogus should not resolve")
	}
}
