# GXV schema artifacts

Canonical namespace (stable identifier, never a download):

```
https://github.com/tidjee-dev/goxmlview
```

Versioned files in this folder:

| File | Purpose | Pages URL (after enabling Pages) |
|---|---|---|
| `v1/gxv.xsd` | XSD for editors + `xmllint --schema` (informative) | `https://tidjee-dev.github.io/goxmlview/schema/v1/gxv.xsd` |
| `v1/gxv-bind.xsd` | `bind:value` / `bind:checked` attribute definitions (imported by `gxv.xsd`) | `.../schema/v1/gxv-bind.xsd` |
| `v1/runtime.schema.json` | JSON Schema for compiled output (§11) | `.../schema/v1/runtime.schema.json` |

Normative document is `docs/GXV-SPEC.md`. The Go structs + validator are authoritative at runtime. These files are for tooling/CI.

## The `bind:` quirk you must know

Instance docs write `bind:value="ui.search"` with NO `xmlns:bind` declaration (as in all spec examples). Go's `encoding/xml` accepts this — it splits on `:` into `Space="bind"` / `Local="value"` without requiring the prefix to be bound (verified by decode test).

XSD cannot do that: a prefixed attribute MUST belong to a namespace. So:

- Go parser: accepts with or without `xmlns:bind="https://github.com/tidjee-dev/goxmlview/bind"`.
- Strict XSD validation (`xmllint`, IDEs): REQUIRES that declaration.

For XSD-validated files, add both namespaces:

```xml
<view xmlns="https://github.com/tidjee-dev/goxmlview"
      xmlns:bind="https://github.com/tidjee-dev/goxmlview/bind"
      version="1" id="contacts.list" type="list">
  <layout direction="vertical" gap="4">
    <input bind:value="ui.search" placeholder-key="contacts.search"/>
  </layout>
</view>
```

Validate locally:

```bash
xmllint --noout --schema schema/v1/gxv.xsd your-view.xml
```

Keep both files side by side when hosting — `gxv.xsd` imports `gxv-bind.xsd` via relative `schemaLocation="gxv-bind.xsd"`.

## What XSD does NOT enforce (Go does)

- `label` XOR `label-key` (and `text`, `placeholder`, `title` pairs).
- `value` XOR `bind:value` / `checked` XOR `bind:checked`.
- `bind:` targets must be bare `ui.*` / `state.*` references.
- `column` parent rule (`table` = data column, elsewhere = layout column).
- Expression grammar, identifier patterns, version check, limits, no-mixed-text.

The XSD is deliberately permissive there; the validator rejects what XSD waves through.

## Hosting (no custom domain)

Namespace (permanent identifier, no purchase needed):

```
https://github.com/tidjee-dev/goxmlview
```

It resolves to this repo's front page. That is the point — a namespace
URI is an identifier first, documentation link second. (The earlier
`/schema`-suffixed URI 404d in a browser because that is not a browsable
GitHub route.) Do NOT change it on repo renames; it names the language.

Actual file downloads (free, no domain):

1. Commit this folder as-is (canonical, versioned paths — never move `v1/` once published).
2. Enable GitHub Pages on this repo (Settings → Pages → Deploy from branch → `main` → root or `/docs` — see `docs/_config.yml` and `docs/index.md`). Keep the published URLs stable, e.g. `https://tidjee-dev.github.io/goxmlview/schema/v1/gxv.xsd` for now.
3. This repo IS `github.com/tidjee-dev/goxmlview`, so nothing moves. Keep publishing `https://tidjee-dev.github.io/goxmlview/schema/v1/...` once Pages is on. The namespace URI above stays unchanged.
4. Link the namespace to the docs: in the README/Pages index, state "Namespace: https://github.com/tidjee-dev/goxmlview — spec + XSD under /schema/v1/". No redirect or domain purchase required.

Never point the namespace itself at `raw.githubusercontent.com` — branch-dependent, wrong content-type, not persistent.
