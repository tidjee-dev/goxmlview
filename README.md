# goxmlview

Go library `github.com/tidjee-dev/goxmlview`: declarative XML UI definitions, parsed, validated, and compiled to frontend-independent JSON.

- Spec (normative): [docs/GXV-SPEC.md](docs/GXV-SPEC.md)
- Site index (GitHub Pages): [docs/index.md](docs/index.md)
- Fixtures: [testdata/valid](testdata/valid), [testdata/invalid](testdata/invalid)

Status: Phase 1 — foundations (parse, validate, registry). `Compile` arrives in Phase 3; schemas (XSD / JSON Schema) with it.

## Usage

```go
engine, err := goxmlview.New(goxmlview.DefaultConfig(), nil)
if err != nil {
    panic(err)
}

doc, err := engine.ParseString(`<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="contacts.list" type="list">...</view>`)
if err != nil {
    panic(err)
}

if errs := engine.Validate(doc); len(errs) != 0 {
    panic(errs[0])
}

// engine.Compile(doc) arrives in Phase 3.
```

Mirrors `TestEngineEndToEnd`: if this snippet rots, that test fails first.
