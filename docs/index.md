# goxmlview — GXV v1

XML-based UI definition engine in Go. This site hosts the specification and the versioned schemas.

- **Spec (normative):** [GXV-SPEC.md](./GXV-SPEC.md)
- **XML namespace:** `https://github.com/tidjee-dev/goxmlview/schema`
- **XSD (v1, informative):** [schema/v1/gxv.xsd](../schema/v1/gxv.xsd) · [bind attrs](../schema/v1/gxv-bind.xsd)
- **Runtime JSON Schema (v1, informative):** [runtime.schema.json](../schema/v1/runtime.schema.json)

## Validate a view with xmllint

```bash
xmllint --noout --schema schema/v1/gxv.xsd your-view.xml
```

Note: strict XSD validation requires `xmlns:bind="https://github.com/tidjee-dev/goxmlview/bind"` alongside the default GXV namespace when the file uses `bind:value` / `bind:checked`. The Go parser accepts documents with or without that declaration. See [schema/README.md](../schema/README.md) for details.

## Versioning

- `schema/v1/` paths are frozen once published. New versions get `schema/v2/`.
- The namespace URI stays stable; the `version="1"` attribute and `schemaVersion` select the version.
