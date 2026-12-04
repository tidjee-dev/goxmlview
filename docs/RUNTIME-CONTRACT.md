# GXV Runtime Contract — notes for frontend adapter authors

Normative reference: [GXV-SPEC.md](./GXV-SPEC.md) (§8 expressions, §10
events, §11 runtime, §13 localization, §15 versioning). This file is a
reading guide, not a second source of truth. Where they disagree, the
spec wins.

Conformance fixtures: [`../testdata/compiled/`](../testdata/compiled/)
— compiled `list`, `form`, and `detail` views. An adapter that renders
these three correctly handles every v1 shape.

## Envelope

```json
{
  "schemaVersion": "1",
  "id": "contacts.list",
  "type": "list",
  "root": { "...node..." }
}
```

Reject anything with `schemaVersion != "1"`. `id` and `type` are opaque;
`type` (`generic|list|form|detail|kanban`) may switch page templates but
imposes no structural differences.

## Node

`{type, properties, bindings, events, children}` — all four containers
always present (`{}` / `[]`, never null). Sibling order is significant;
render in order. Property map keys sort alphabetically on the wire;
do not depend on key order for layout.

## Properties

Every value is `{kind, ...}` — switch on `kind`, never on shape:

| `kind` | Shape | Meaning |
|---|---|---|
| `string` | `{"kind":"string","value"}` | literal text |
| `integer` | `{"kind":"integer","value"}` | JSON number, no fraction |
| `boolean` | `{"kind":"boolean","value"}` | literal |
| `enum` | `{"kind":"enum","value"}` | one of the registry's literals |
| `translation` | `{"kind":"translation","key"}` | resolve via the app's dictionary (§13) |
| `expression` | `{"kind":"expression","source"}` | evaluate (§8) |
| `dataset` | `{"kind":"dataset","name"}` | collection name; the app provides rows |
| `field` | `{"kind":"field","path"}` | field within the row/dataset scope |
| `action` | `{"kind":"action","name"}` | registered action (`events` carry the rest) |

Unknown `kind` values: warn and ignore the property (forward-compat
rule, §15). Never crash on them.

Defaults are already materialized by the compiler (§11.2) — adapters
apply **no** defaults of their own. If `gap` is absent, that is a
producer bug, not a default to fill.

## Bindings and events

```json
"bindings": { "value": { "ref": "ui.search", "mode": "twoWay" } },
"events": { "click": { "action": "contacts.create" } }
```

- `oneWay`: display the referenced value.
- `twoWay`: display it *and* write user edits back to `ui.*`/`state.*`
  only. Never write to `data.*` — mutations go through actions.
- `events.click` / `events.change`: dispatch `{action}` to the
  application. v1 carries no params. Transport (HTTP, IPC, in-process)
  is the application's choice, not the contract's.

## Expressions (frontend-owned evaluation)

Namespaces and ownership (§8.1): `data` (business, read-only),
`ui`/`state` (frontend, read-write), `user`/`permissions`/`env`
(snapshots, read-only). `permissions.*` is a display hint — the
application re-checks authorization server-side; never trust it.

Semantics to reproduce exactly (conformance table in §8.3):

- Operators: `!` `>` `>=` `<` `<=` `==` `!=` `&&` `||`, parens.
  Precedence: `!` → comparisons → `==`/`!=` → `&&` → `||`.
- Comparisons are non-associative: at most one per chain.
- `==`/`!=` are strict (no coercion; `null == null`).
- `>`/`<` work on numbers and strings (byte-wise); mixed types and
  null compare `false` — never throw.
- Falsy: `false`, `null`, `0`, `""`. Everything else is truthy.
  Missing references read as `null` (falsy), never an error.
- `!`, `&&`, `||` always yield booleans; `&&`/`||` short-circuit.

## Localization

Resolve `translation` keys at render time through the application's
dictionary. Switching languages must not require recompilation or
re-fetching the definition. v1 has no pluralization, interpolation, or
formatting rules — keys are opaque strings.

## Open questions for adapter authors

- Row-level identity for future table interactions (sorting,
  selection, row actions) is deliberately absent in v1 — datasets are
  opaque names (§10, §16). Do not invent a params protocol; the v1
  answer is "not yet", and adapters that guess will fork the contract.
