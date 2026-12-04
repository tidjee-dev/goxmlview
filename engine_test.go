package goxmlview

import (
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/registry"
)

const engineTestDoc = `<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="contacts.list" type="list">` +
	`<flex direction="vertical" gap="4">` +
	`<input placeholder-key="contacts.search" bind:value="ui.search"/>` +
	`<table data="contacts"><column field="name" label-key="contacts.name"/></table>` +
	`</flex></view>`

func TestEngineEndToEnd(t *testing.T) {
	e, err := New(DefaultConfig(), nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	doc, err := e.ParseString(engineTestDoc)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	if errs := e.Validate(doc); len(errs) != 0 {
		t.Fatalf("expected valid, got %v", errs)
	}
}

func TestEngineBadConfig(t *testing.T) {
	if _, err := New(Config{}, nil); err == nil {
		t.Error("expected config error, got nil")
	}
}

func TestEngineCustomRegistry(t *testing.T) {
	r := registry.New()
	if err := r.Register(registry.ComponentDefinition{Name: "chart"}); err != nil {
		t.Fatal(err)
	}
	e, err := New(DefaultConfig(), r)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := e.ParseString(`<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="a.b" type="generic"><chart/></view>`)
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	if errs := e.Validate(doc); len(errs) != 0 {
		t.Errorf("custom component should validate, got %v", errs)
	}
}

func TestEngineRegisterDuplicate(t *testing.T) {
	e, err := New(DefaultConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	d := registry.ComponentDefinition{Name: "chart"}
	if err := e.RegisterComponent(d); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if err := e.RegisterComponent(d); err == nil {
		t.Error("expected duplicate error, got nil")
	} else if !strings.Contains(err.Error(), "chart") {
		t.Errorf("error should name the component, got %v", err)
	}
}

func TestEngineCompileEndToEnd(t *testing.T) {
	e, err := New(DefaultConfig(), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := e.ParseString(engineTestDoc)
	if err != nil {
		t.Fatal(err)
	}
	if errs := e.Validate(doc); len(errs) != 0 {
		t.Fatalf("expected valid, got %v", errs)
	}
	view, err := e.Compile(doc)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if view.SchemaVersion != "1" || view.ID != "contacts.list" || view.Type != "list" {
		t.Errorf("envelope = %+v", view)
	}
	in := view.Root.Children[0]
	got, ok := in.Properties["input-type"]
	if !ok || got.Kind != "enum" || got.Value != "text" {
		t.Errorf("input-type default missing: %+v", in.Properties)
	}
	bind, ok := in.Bindings["value"]
	if !ok || bind.Mode != "twoWay" || bind.Ref != "ui.search" {
		t.Errorf("bindings = %+v", in.Bindings)
	}
}
