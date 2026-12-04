package goxmlview_test

import (
	"encoding/json"
	"fmt"

	"github.com/tidjee-dev/goxmlview"
	"github.com/tidjee-dev/goxmlview/definition"
	"github.com/tidjee-dev/goxmlview/registry"
)

// ExampleEngine_customComponent registers an application-specific
// component (§10) and runs it through the full pipeline. Custom
// components are ordinary registry entries: the parser files their
// attributes, the validator checks them, the compiler emits them.
func ExampleEngine_customComponent() {
	engine, err := goxmlview.New(goxmlview.DefaultConfig(), nil)
	if err != nil {
		panic(err)
	}
	err = engine.RegisterComponent(registry.ComponentDefinition{
		Name:     "chart",
		Category: "data",
		Properties: []registry.PropertyDefinition{
			{Name: "type", Kind: definition.KindString, Required: true, Values: []string{"bar", "line"}},
			{Name: "title", Kind: definition.KindTranslatable},
		},
	})
	if err != nil {
		panic(err)
	}
	doc, err := engine.ParseString(`<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="sales.dashboard" type="generic"><chart type="bar" title-key="sales.title"/></view>`)
	if err != nil {
		panic(err)
	}
	if errs := engine.Validate(doc); len(errs) != 0 {
		panic(errs[0])
	}
	view, err := engine.Compile(doc)
	if err != nil {
		panic(err)
	}
	out, err := json.Marshal(view.Root)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
	// Output: {"type":"chart","properties":{"title":{"kind":"translation","key":"sales.title"},"type":{"kind":"enum","value":"bar"}},"bindings":{},"events":{},"children":[]}
}
