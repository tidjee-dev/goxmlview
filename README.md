# goxmlview

Go library `github.com/tidjee-dev/goxmlview`: declarative XML UI definitions, parsed, validated, and compiled to frontend-independent JSON.

- Spec (normative): [docs/GXV-SPEC.md](docs/GXV-SPEC.md)
- Site index (GitHub Pages): [docs/index.md](docs/index.md)
- Fixtures: [testdata/valid](testdata/valid), [testdata/invalid](testdata/invalid)

Status: Phases 1–2 done (foundations + expressions). Phase 3 in progress (compiler); runtime contract lives in `runtime/`.

## Usage

```go
package main

import (
    "encoding/json"

    "github.com/tidjee-dev/goxmlview"
)

func main() {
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

    view, err := engine.Compile(doc)
    if err != nil {
        panic(err)
    }

    out, err := json.Marshal(view)
    if err != nil {
        panic(err)
    }
    _ = out // ship to a frontend adapter
}
```

Mirrors `TestEngineEndToEnd`: if this snippet rots, that test fails first.
