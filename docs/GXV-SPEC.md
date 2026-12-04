# GXV v1 Specification — goxmlview

- Status: **Draft for review (Phase 0)**
- XML schema namespace: `https://github.com/tidjee-dev/goxmlview`
- XML schema version: `1`
- Runtime schema version: `1`
- Owning library: `github.com/tidjee-dev/goxmlview`
- Author: senior-engineer draft, awaiting review. No implementation code is implied by this document.

This document is the normative definition of GXV v1. If the implementation disagrees with this document, the document wins until it is explicitly amended.

---

## 1. Goals and non-goals

### 1.1 Goals

1. Let developers define application interfaces declaratively in XML.
2. Parse, validate, and compile those definitions into a frontend-independent JSON runtime representation.
3. Support two use cases with one language:
   - Generic UI: layouts, forms, buttons, inputs, tables, dashboards.
   - Business application views: `list`, `form`, `detail`, `kanban` views, data fields, business actions.
4. Keep the core library independent of any application, frontend framework, HTTP framework, or database.
5. Make translation keys, expressions, bindings, and actions explicit and statically analyzable — no heuristics, no arbitrary code execution.
6. Produce deterministic compilation output suitable for golden tests and independently implemented frontend adapters.

### 1.2 Non-goals for v1

1. No application framework: no HTTP server, routing, auth, DB access, or business validation in the library.
2. No frontend framework in the core library. The first adapter (Svelte 5 + TypeScript) is designed only after the Go runtime contract is stable.
3. No view inheritance, `<include>`, mixins, or templating directives in v1.
4. No pagination, sorting, or filtering protocol in v1 (datasets are opaque named references).
5. No event payload/params language in v1 beyond `{action}` (see §10 and open questions).
6. No form-validation rule language, number/date formatting, pluralization, or ICU-style message params in v1.
7. No dedicated `kanban`, `list`, or `dashboard` container components in v1 — those view _types_ are metadata; composition uses core components (see §7.1).

### 1.3 Terms

| Term               | Meaning                                                                                                                   |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| GXV                | The XML language + runtime contract defined here (`GoXmlView`).                                                           |
| Document           | One XML file whose root is `<view>`.                                                                                      |
| AST                | Typed Go representation of the parsed document. Preserves source locations.                                               |
| Runtime definition | Typed, frontend-independent compiled form of a document. Serialized as JSON.                                              |
| Adapter            | Frontend code that renders a runtime definition (owns rendering, UI state, frontend expression evaluation).               |
| Application        | Consuming Go program (owns business data, actions, auth, DB).                                                             |
| Component          | Named UI primitive with a definition (properties, children rules, events).                                                |
| Property           | Named attribute on an element, with a declared interpretation (literal, translation, expression, dataset, field, action). |
| Binding            | Data connection: one-way (`value="expr"`) or two-way (`bind:value="ui.x"`).                                               |
| Event              | Named interaction slot (e.g. `click`) mapped to a registered action name.                                                 |
| Translation key    | Opaque dotted identifier resolved by the frontend via a translation provider.                                             |

---

## 2. Architecture (normative pipeline)

```
XML document
  ↓  Parser (encoding/xml only, limits enforced, namespace checked)
Typed AST (source locations preserved)
  ↓  Validator (components, properties, children, expressions, bindings)
Compiler (AST → runtime, keys/expressions/bindings/events preserved)
  ↓
Runtime View Definition (typed Go structs)
  ↓  JSON serialization (encoding/json only)
Frontend adapter (rendering, state, interaction, event dispatch)
```

Ownership:

| Layer            | Owns                                                                                                                                                    |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go library       | XML language, parsing, component registry, validation, expression parsing, runtime representation, compilation, JSON contracts, localization interfaces |
| Frontend adapter | Rendering, reactive UI state, frontend expression evaluation, conditional rendering, interaction, event dispatch                                        |
| Go application   | Business actions, business data, DB, auth/authz, business validation                                                                                    |

The library must not become an application framework. It must have no dependency on Gin, Echo, any DB driver, or any frontend framework, and must not execute arbitrary JS or Go from XML.

Established decisions (not revisited without a concrete technical problem):

| Concern                 | Decision                                                                         |
| ----------------------- | -------------------------------------------------------------------------------- |
| Scope                   | Generic UI + business application views                                          |
| Binding                 | Expression-based                                                                 |
| Runtime                 | Hybrid (Go compiles; frontend holds UI state and evaluates frontend expressions) |
| Components              | Built-in core + optional libraries                                               |
| XML parser              | `encoding/xml`                                                                   |
| Internal representation | Typed AST (no `map[string]any` as primary representation)                        |
| Compilation output      | Typed runtime representation                                                     |
| Serialization           | JSON via `encoding/json`                                                         |
| Frontend                | Independent adapters                                                             |
| Actions                 | Registered externally by applications                                            |
| UI state                | Frontend-managed                                                                 |
| Business logic          | Go application-managed                                                           |
| Localization            | Translation provider contract; keys preserved to frontend                        |
| Expressions             | Dedicated safe expression language                                               |
| XML namespace           | `https://github.com/tidjee-dev/goxmlview`                                        |
| XML schema version      | `1`                                                                              |
| Runtime schema version  | `1`                                                                              |

Mentor note (why this shape): the pipeline separates _what the developer wrote_ (AST, with locations for good errors) from _what the frontend needs_ (runtime, without XML concerns). Keeping them as distinct typed structures prevents the common junior pitfall of passing `map[string]any` through every stage, which destroys compiler checks and makes golden tests meaningless.

---

## 3. XML document structure

### 3.1 Root element

```xml
<?xml version="1.0" encoding="UTF-8"?>
<view xmlns="https://github.com/tidjee-dev/goxmlview"
      version="1"
      id="contacts.list"
      type="list">
  <!-- exactly one root component element -->
  <flex direction="vertical" gap="4">
    ...
  </flex>
</view>
```

Rules:

1. The root element MUST be `<view>`.
2. Its namespace URI MUST be exactly `https://github.com/tidjee-dev/goxmlview`. The prefix is irrelevant (default namespace or any prefix); the parser resolves by URI + local name, never by prefix string.
3. `version` (required): MUST be exactly `"1"` in v1. Parsers MUST reject any other value with a structured error.
4. `id` (required): view identifier, `1–128` chars, pattern `^[A-Za-z0-9_.-]+$`. SHOULD be dotted (`contacts.list`) but this is a convention, not enforced beyond the pattern. Uniqueness across views is the application's responsibility.
5. `type` (required): one of `generic | list | form | detail | kanban` (see §3.2).
6. `<view>` MUST contain exactly one child element (the root component). It MUST NOT contain character data other than whitespace. XML comments are allowed and ignored. Processing instructions are rejected (see §5.4).
7. Unknown attributes on `<view>` MUST be rejected.

### 3.2 View types

`type` is descriptive metadata for the application and frontend (e.g. to pick a page template, breadcrumb, or default action set). In v1 it imposes **no additional structural constraints** beyond §3.1 and component validation. Rationale: enforcing different grammars per view type would multiply the validator and test matrix for little v1 value; conventions are documented in examples instead.

| Type      | Intended use                                                                                         |
| --------- | ---------------------------------------------------------------------------------------------------- |
| `generic` | Free-form layouts, forms, dashboards                                                                 |
| `list`    | Tabular/collection overview (typically contains a `table`)                                           |
| `form`    | Create/edit form (typically inputs + save action)                                                    |
| `detail`  | Read-focused single-record view (typically `field` components)                                       |
| `kanban`  | Card-board view; in v1 composed from `flex`/`grid`/`card` (no dedicated kanban component) |

Future versions MAY add per-type structural rules, but that would be a minor-version addition with explicit migration notes, never a silent change.

### 3.3 Elements and attributes

- Element names are component names: lowercase, e.g. `layout`, `row`, `heading`, `button`, `input`, `table`, `column`. Matching is case-sensitive.
- Attribute names are property names (`direction`, `label`, `visible`), translation-key aliases (`label-key`, `text-key`, `placeholder-key`), or two-way binding forms (`bind:value`). No other `:`-namespaced attributes are allowed in v1.
- Character data (text content) inside any element MUST be whitespace-only. All user-visible strings are carried by attributes (`text`/`text-key`, `label`/`label-key`, etc.). This deliberately avoids mixed-content parsing and keeps the AST uniform.
- Sibling order is significant and MUST be preserved by the compiler (layout order is part of the UI).

---

## 4. Component property types and value interpretations

Core rule (normative): **the property definition determines the interpretation; the parser never guesses.** A bare string is never heuristically classified as a translation or an expression.

### 4.1 Interpretation kinds

| Kind           | Syntax                                                | Example                                                | Description                                                                             |
| -------------- | ----------------------------------------------------- | ------------------------------------------------------ | --------------------------------------------------------------------------------------- |
| `string`       | `attr="..."`                                          | `direction="vertical"`                                 | Literal string; for enums restricted to allowed values                                  |
| `integer`      | `attr="..."`                                          | `level="1"`, `gap="4"`                                 | Decimal integer literal, range-checked per property                                     |
| `boolean`      | `attr="..."`                                          | `required="true"`                                      | Literal `true`/`false` only                                                             |
| `translatable` | `attr="..."` XOR `attr-key="..."`                     | `label="Save"` XOR `label-key="common.save"`           | Literal XOR translation-key reference; never both, at least one if required             |
| `expression`   | `attr="..."`                                          | `visible="..."`, `disabled="..."`                      | Source text in the expression language (§8); parsed and validated                       |
| `binding`      | `attr="..."` (one-way) or `bind:attr="..."` (two-way) | `value="data.contact.name"` / `bind:value="ui.search"` | One-way accepts any readable expression; two-way accepts only a writable reference (§9) |
| `dataset`      | `attr="..."`                                          | `<table data="contacts">`                              | Opaque dataset name (identifier, not an expression)                                     |
| `field`        | `attr="..."`                                          | `<column field="email">`                               | Field identifier relative to the enclosing row/dataset                                  |
| `action`       | `attr="..."` or event mapping                         | `action="contacts.save"`                               | Registered action name; implementation provided by the application                      |

### 4.2 Identifier patterns (normative)

| Identifier              | Pattern                                                | Example                                   |
| ----------------------- | ------------------------------------------------------ | ----------------------------------------- |
| View `id`               | `^[A-Za-z0-9_.-]{1,128}$`                              | `contacts.list`                           |
| Action name             | `^[a-z][A-Za-z0-9_]*(\.[a-z][A-Za-z0-9_]*)+$`, max 128 | `contacts.save`, `contacts.searchChanged` |
| Translation key         | `^[a-z][A-Za-z0-9_]*(\.[a-z][A-Za-z0-9_]*)+$`, max 256 | `common.save`, `contacts.editTitle`       |
| Dataset name            | `^[a-z][A-Za-z0-9_]*$`, max 64                         | `contacts`                                |
| Field path              | `^[a-z][A-Za-z0-9_]*(\.[a-z][A-Za-z0-9_]*)*$`, max 128 | `email`, `address.city`, `firstName`      |
| Expression path segment | `^[A-Za-z_][A-Za-z0-9_]*$`                             | `contact`, `name`                         |

`action`, translation-key, dataset, and field segments start with a lowercase letter and continue with letters (either case), digits, or `_`. This permits the camelCase used by existing translation systems (`contacts.searchChanged`, `contacts.editTitle`) while a leading uppercase (`Contacts.save`) stays rejected, so miscapitalized prefixes fail loudly instead of silently forking an action namespace.

`action` and translation keys REQUIRE at least one dot (namespace-style). This is intentional: it prevents collisions between generic words (`save`) and app actions (`contacts.save`) and makes missing-prefix bugs visible at validation time.

### 4.3 Translatable pairs

For each translatable property `xxx`:

- `xxx` carries a literal string (max 500 chars in v1).
- `xxx-key` carries a translation key (§4.2).
- Specifying both is a validation error.
- If the property is required, specifying neither is a validation error.
- The compiler preserves which form was used (see §11): literals compile to `{"kind":"string",...}`, keys to `{"kind":"translation",...}`. The frontend resolves keys at render time and can switch languages without recompilation.

Translatable properties in v1: `label`/`label-key`, `text`/`text-key`, `placeholder`/`placeholder-key`, `title`/`title-key`.

---

## 5. XML grammar and parsing rules

### 5.1 Grammar (informative EBNF)

```ebnf
Document   ::= Prolog? View ;
Prolog     ::= '<?xml' ... '?>' ;            (* handled by encoding/xml *)
View       ::= '<view' ViewAttrs '>' Ws Root Ws '</view>' ;
ViewAttrs  ::= NamespaceDecl VersionAttr IdAttr TypeAttr ;
Root       ::= Element ;                      (* exactly one *)
Element    ::= '<' Name Attrs ( '/>' | '>' Ws (Element Ws)* '</' Name '>' ) ;
Attrs      ::= ( PlainAttr | BindAttr )* ;
PlainAttr  ::= Name '="' CharData '"' ;       (* no entity refs beyond XML predefined *)
BindAttr   ::= 'bind:' Name '="' CharData '"' ;
Ws         ::= (#x20 | #x9 | #xD | #xA)* ;    (* whitespace only; no mixed text *)
Name       ::= [a-z]+ [a-z0-9-]* ;            (* component/property names; case-sensitive *)
```

Character data that is not whitespace inside any element is a validation error, not silently trimmed.

### 5.2 `bind:` attributes

- Only the exact prefix `bind:` is recognized. Any other prefix (`foo:value`, `on:click`) is rejected as an unknown attribute.
- `bind:` is allowed ONLY on properties whose definition declares `binding` interpretation (§9). Using it elsewhere is a validation error.
- `bind:value="..."` and `value="..."` on the same element are mutually exclusive.
- Wire-form duality: without an `xmlns:bind` declaration Go's `encoding/xml` reports `Attr.Name.Space == "bind"`; with `xmlns:bind="https://github.com/tidjee-dev/goxmlview/bind"` declared it reports the resolved URI. The parser MUST accept both and decode them to the same AST binding (Phase 1 test, §18 item 4).

### 5.3 Size and depth limits (normative)

| Limit                        | Default     | Rationale                                           |
| ---------------------------- | ----------- | --------------------------------------------------- |
| Max document size            | 1 MiB       | Prevents memory exhaustion; configurable per engine |
| Max nesting depth            | 32 elements | Prevents stack-depth abuse; covers realistic UIs    |
| Max attributes per element   | 32          | Catches generated/accidental blowups                |
| Max expression source length | 1024 chars  | Keeps expressions reviewable                        |

Exceeding a limit MUST produce a structured error with location, not truncation.

### 5.4 Rejected XML constructs (normative)

The parser MUST reject:

1. `DOCTYPE` / DTD / internal subsets — rejected (no external entity resolution, no parameter entities).
2. External entities (file, http) — never resolved; their declaration is an error.
3. Unbound prefixes or a `<view>` whose namespace URI is not exactly the GXV namespace.
4. Processing instructions (`<?...?>` other than the XML declaration).
5. Mixed text content (non-whitespace character data).
6. Duplicate attributes (handled by `encoding/xml`, surfaced as errors).
7. Documents with zero or more than one root component element.

Comments (`<!-- -->`) are allowed and ignored. CDATA sections containing only whitespace are treated as whitespace; CDATA with non-whitespace text is rejected like any other text content (keeps the attribute-only text model airtight).

Security note: `encoding/xml` does not resolve external entities by default, but the spec requires explicit rejection of `DOCTYPE` so a future stdlib behavior change cannot silently widen the attack surface. The parser must also cap input size _before_ full decode (limit reader) and track depth during decode.

---

## 6. Built-in component catalog (v1 core)

All components below are built in. Applications MAY register additional components or libraries (§7.2), but the names below are reserved.

Categories: `container` (structure), `content` (read-only display), `form` (input), `data` (record display), `action` (interaction).

Notation: `Req` = required. `T` = translatable pair (literal XOR `-key`).

### 6.1 Containers

#### `flex` (category: container; allowed children: any except `view`, `column`, `option`)

Linear container. Web adapters map it to a flex row/column, but the spec describes it axis-neutrally: `direction` selects the main axis, `align` positions children on the cross axis, `justify` distributes them on the main axis.

| Prop        | Type                                       | Req | Default    | Notes                  |
| ----------- | ------------------------------------------ | --- | ---------- | ---------------------- |
| `direction` | enum `vertical\|horizontal`                | no  | `vertical` | Main axis              |
| `align`     | enum `start\|center\|end\|stretch`         | no  | `start`    | Cross-axis alignment   |
| `justify`   | enum `start\|center\|end\|between\|around` | no  | `start`    | Main-axis distribution |
| `gap`       | integer 0–12                               | no  | `4`        | Spacing scale step     |
| `visible`   | expression                                 | no  | —          | Conditional rendering  |

#### `grid` (category: container; allowed children: any except `view`, `column`, `option`)

Two-dimensional container: N equal tracks with children auto-placed in document order. Covers dashboards, multi-column forms, and card boards without nested-container hacks. Web adapters map it to `display:grid` with `repeat(columns, 1fr)`; the spec stays in track/span terms so the contract is not CSS-specific.

| Prop      | Type         | Req | Default | Notes                  |
| --------- | ------------ | --- | ------- | ---------------------- |
| `columns` | integer 1–12 | yes | —       | Number of equal tracks |
| `gap`     | integer 0–12 | no  | `4`     | Spacing scale step     |
| `visible` | expression   | no  | —       | Conditional rendering  |

Grid-item hint: any element whose parent is `grid` MAY carry `span` (integer literal). It compiles to `properties.span = {"kind":"integer","value":N}` only when specified; absent means single-track (no materialized default). `span` on an element whose parent is not `grid`, or `span` greater than the parent's `columns`, is a validation error (§12 rule 7).

Example (dashboard; `span="2"` cards cover two tracks):

```xml
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="sales.dashboard" type="generic">
  <flex direction="vertical" gap="4">
    <heading level="1" text-key="sales.title"/>
    <grid columns="3" gap="4">
      <card title-key="sales.revenue"/>
      <card title-key="sales.orders" span="2"/>
      <card title-key="sales.top"/>
      <card title-key="sales.map" span="2"/>
    </grid>
  </flex>
</view>
```

#### `card` (category: container; allowed children: any except `view`, `column`, `option`)

| Prop                  | Type         | Req | Default | Notes                                |
| --------------------- | ------------ | --- | ------- | ------------------------------------ |
| `title` / `title-key` | T            | no  | —       | At most one; neither = untitled card |
| `gap`                 | integer 0–12 | no  | `4`     |                                      |
| `visible`             | expression   | no  | —       |                                      |

#### `section` (category: container; allowed children: any except `view`, `column`, `option`)

Same shape as `card` (semantic grouping; visual treatment is the adapter's choice).

#### `divider` (category: container; leaf)

| Prop      | Type       | Req | Default | Notes                 |
| --------- | ---------- | --- | ------- | --------------------- |
| `visible` | expression | no  | —       | Conditional rendering |

Visual separator; no other properties.

### 6.2 Content

#### `heading` (content; leaf)

| Prop                | Type        | Req       | Default | Notes                                 |
| ------------------- | ----------- | --------- | ------- | ------------------------------------- |
| `level`             | integer 1–6 | yes       | —       | Semantic level; adapter maps to h1–h6 |
| `text` / `text-key` | T           | yes (one) | —       | Exactly one required                  |
| `visible`           | expression  | no        | —       |                                       |

#### `text` (content; leaf)

| Prop                | Type       | Req       | Default | Notes                |
| ------------------- | ---------- | --------- | ------- | -------------------- |
| `text` / `text-key` | T          | yes (one) | —       | Exactly one required |
| `visible`           | expression | no        | —       |                      |

### 6.3 Form + action

#### `button` (action; leaf)

| Prop                  | Type                                     | Req       | Default     | Notes                                   |
| --------------------- | ---------------------------------------- | --------- | ----------- | --------------------------------------- |
| `label` / `label-key` | T                                        | yes (one) | —           | Exactly one required                    |
| `variant`             | enum `primary\|secondary\|danger\|ghost` | no        | `secondary` |                                         |
| `action`              | action                                   | yes       | —           | Registered action name                  |
| `disabled`            | expression                               | no        | —           | When true, adapter disables interaction |
| `visible`             | expression                               | no        | —           |                                         |

Events: `click` → implied by `action` attribute (see §10). No separate `<on>` child elements in v1.

#### `input` (form; leaf)

| Prop                              | Type                                       | Req | Default | Notes                                         |
| --------------------------------- | ------------------------------------------ | --- | ------- | --------------------------------------------- |
| `value` / `bind:value`            | binding                                    | no  | —       | One-way XOR two-way; at most one              |
| `placeholder` / `placeholder-key` | T                                          | no  | —       | At most one                                   |
| `input-type`                      | enum `text\|number\|email\|password\|date` | no  | `text`  | Hint for adapter; no format enforcement in v1 |
| `required`                        | boolean                                    | no  | `false` | Literal only                                  |
| `disabled`                        | expression                                 | no  | —       |                                               |
| `visible`                         | expression                                 | no  | —       |                                               |

Events: `change`.

#### `textarea` (form; leaf)

Same as `input` minus `input-type`.

Events: `change`.

#### `select` (form; may contain only `option` children)

Same value/binding/required/disabled/visible properties as `input` (no `placeholder`, no `input-type`).

Events: `change`.

#### `option` (form; leaf; allowed parent: `select` only)

| Prop                  | Type   | Req       | Notes                  |
| --------------------- | ------ | --------- | ---------------------- |
| `value`               | string | yes       | Submitted/ bound value |
| `label` / `label-key` | T      | yes (one) | Display text           |

#### `checkbox` (form; leaf)

| Prop                       | Type                      | Req | Default | Notes       |
| -------------------------- | ------------------------- | --- | ------- | ----------- |
| `checked` / `bind:checked` | binding (boolean context) | no  | —       | At most one |
| `label` / `label-key`      | T                         | no  | —       | At most one |
| `disabled`                 | expression                | no  | —       |             |
| `visible`                  | expression                | no  | —       |             |

Events: `change`.

### 6.4 Data

#### `table` (data; allowed children: `column`+ only, at least one)

| Prop      | Type       | Req | Notes                                                                  |
| --------- | ---------- | --- | ---------------------------------------------------------------------- |
| `data`    | dataset    | yes | Dataset name, e.g. `contacts` (NOT an expression; see rationale below) |
| `visible` | expression | no  |                                                                        |

Events: none in v1 (row-click deferred to open questions).

Rationale (mentor note): `<table data="contacts">` looks like it breaks the "full path" convention (`data.contacts`), but it is deliberate. `data` here is declared as a _dataset_ interpretation — a bare collection name the application provides — not an expression. The alternative (requiring `data.contacts` as an expression) would conflate "which collection" with "an arbitrary computed value", making static analysis (which datasets does this view need?) impossible. Explicit kinds beat clever uniformity.

#### `column` (data; leaf; allowed parent: `table` only)

| Prop                  | Type  | Req | Notes                                                        |
| --------------------- | ----- | --- | ------------------------------------------------------------ |
| `field`               | field | yes | Field name relative to a row, e.g. `email` or `address.city` |
| `label` / `label-key` | T     | no  | Header; neither = adapter falls back to field name           |

#### `field` (data; leaf — single-record display for `form`/`detail` views)

| Prop                  | Type       | Req | Notes                                                  |
| --------------------- | ---------- | --- | ------------------------------------------------------ |
| `field`               | field      | yes | e.g. `name`                                            |
| `label` / `label-key` | T          | no  | At most one                                            |
| `value`               | expression | no  | Override display value; defaults to the record's field |
| `visible`             | expression | no  |                                                        |

### 6.5 Children rules summary

There is exactly one `column` component (the data column in §6.4). It is valid only as a direct child of `table`. There is no layout `column`: vertical stacking is `flex direction="vertical"`.

| Component                          | Allowed children                                                                                     |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `view`                             | Exactly one root component                                                                           |
| `flex`, `grid`, `card`, `section`  | Any component except `view`, `column`, `option`                                                      |
| `select`                           | `option` only (zero or more)                                                                         |
| `table`                            | `column` only (one or more)                                                                          |
| Leaf (no children)                 | `divider`, `heading`, `text`, `button`, `input`, `textarea`, `option`, `checkbox`, `column`, `field` |

Violations (e.g. `<column>` outside `<table>`, `<option>` outside `<select>`, children under `button` or any other leaf) are validation errors.

---

## 7. Component system and registration

### 7.1 Philosophy

- Small core (above), extensible by libraries (e.g. future `chart`, `kanban-board`) and application-specific components.
- Registration is explicit and fails loudly on duplicates — silent replacement would make two builds of the same XML compile differently depending on import order, a classic source of "works on my machine" bugs.

### 7.2 Registration contract (informative; Go API finalized in Phase 1)

Intended usage (from project brief, preserved):

```go
engine.RegisterComponent(goxmlview.ComponentDefinition{
    Name:     "chart",
    Category: "data",
    Properties: []goxmlview.PropertyDefinition{
        {Name: "type", Type: goxmlview.PropertyString, Required: true},
        {Name: "title", Type: goxmlview.PropertyString},
    },
})
```

Normative rules for the future implementation:

1. `Name` MUST match component naming (`^[a-z][a-z0-9-]*$`), MUST NOT collide with built-ins unless an explicit replace/override option is provided (no such option in v1 — duplicates are errors).
2. Each `PropertyDefinition` declares: name, value type, required flag, interpretation kind (§4.1), allowed children/event names where relevant.
3. Duplicate registration (same name, different definition) MUST return a clear error. Re-registering an identical definition MAY be explicitly allowed as idempotent (decision deferred to Phase 1; default: error to surface double-import bugs).
4. Registration MUST be safe for concurrent use (parsers/compilers run concurrently; registry uses internal synchronization, no mutable globals).
5. Component libraries are plain groups of definitions registered together (e.g. `components/core`, future `components/charts`).

---

## 8. Expression language

A dedicated, side-effect-free language. No function calls, no assignments, no loops, no JS/Go evaluation, no reflection-based access.

### 8.1 Namespaces (normative)

| Namespace     | Owner                                                             | Readable in expressions | Writable via `bind:` |
| ------------- | ----------------------------------------------------------------- | ----------------------- | -------------------- |
| `data`        | Application (business records)                                    | yes                     | NO                   |
| `ui`          | Frontend (ephemeral view state: search text, tab, selection)      | yes                     | YES                  |
| `state`       | Frontend (view lifecycle state: saving, dirty, expanded)          | yes                     | YES                  |
| `user`        | Application (session user)                                        | yes                     | NO                   |
| `permissions` | Application (authorization snapshot for display only)             | yes                     | NO                   |
| `env`         | Application/frontend (environment flags, locale, feature toggles) | yes                     | NO                   |

Security rule: `permissions.*` and any server-provided snapshot MUST be treated as display hints only. The consuming application MUST re-check authorization server-side; the frontend MUST NOT be trusted. (See §14.)

### 8.2 Grammar (normative EBNF)

```ebnf
Expr       ::= OrExpr ;
OrExpr     ::= AndExpr ( "||" AndExpr )* ;
AndExpr    ::= EqualityExpr ( "&&" EqualityExpr )* ;
EqualityExpr ::= RelationalExpr ( ("==" | "!=") RelationalExpr )? ;
RelationalExpr ::= UnaryExpr ( (">" | ">=" | "<" | "<=") UnaryExpr )? ;
UnaryExpr  ::= "!" UnaryExpr | Primary ;
Primary    ::= Literal | Reference | "(" Expr ")" ;
Literal    ::= StringLit | NumberLit | BooleanLit | NullLit ;
StringLit  ::= '"' (Escape | [^"\\])* '"' | "'" (Escape | [^'\\])* "'" ;
NumberLit  ::= "-"? Digits ("." Digits)? ;     (* JSON-style; no hex/octal/exponent in v1 *)
BooleanLit ::= "true" | "false" ;
NullLit    ::= "null" ;
Reference  ::= Namespace "." Ident ("." Ident)* ;
Namespace  ::= "data" | "ui" | "user" | "permissions" | "state" | "env" ;
Ident      ::= [A-Za-z_] [A-Za-z0-9_]* ;
```

Notes:

- Whitespace is insignificant between tokens.
- Comparison operators are non-associative: at most one comparison per chain, so `a < b < c` and `a == b == c` are parse errors (chained comparisons almost always signal a bug). Combine comparisons explicitly, e.g. `(a < b) && (b < c)`. `&&` / `||` remain associative chains.
- `length` (e.g. `data.contacts.length`) is syntactically an ordinary path segment, not a builtin. Whether it is meaningful is decided by the data the application provides, not by the language. No other "magic" members exist.
- Property access is restricted to the six namespaces; anything else (`foo.bar`, bare `bar`) is a parse/validation error.

### 8.3 Operators and precedence

Highest to lowest: `!` (unary) → `>` `>=` `<` `<=` → `==` `!=` → `&&` → `||`. `&&` and `||` are left-associative; `!` is right-associative. Parentheses override.

Comparison semantics (for evaluator + adapter implementers):

- `==` / `!=`: strict value equality across string/number/boolean/null. Different types are unequal (no coercion). `null == null` is true.
- `>` `>=` `<` `<=`: defined for numbers and for strings (lexicographic, byte-wise). Mixed types and null comparisons evaluate to `false` (never an exception — expressions must be total so a missing field cannot crash rendering).
- `!`: boolean negation of truthiness (below). Always produces a boolean. Go-side validation MUST NOT reject type-ambiguous expressions that are syntactically valid.
- `&&` / `||`: left-associative, short-circuiting. Operands are judged by truthiness; the result is always a boolean.

Truthiness (normative, implemented identically by the Go evaluator and every adapter):

- Falsy: `false`, `null`, `0` (including `0.0`), `""`. A reference that resolves to a missing field yields `null`, hence falsy — never an error.
- Truthy: everything else (`true`, non-zero numbers, non-empty strings).

Conformance fixtures (adapters MUST reproduce exactly):

| Expression                                                                      | Result  |
| ------------------------------------------------------------------------------- | ------- |
| `!true`                                                                         | `false` |
| `!false`                                                                        | `true`  |
| `!null`                                                                         | `true`  |
| `!0`                                                                            | `true`  |
| `!1`                                                                            | `false` |
| `!""`                                                                           | `true`  |
| `!"x"`                                                                          | `false` |
| `!0 && !""`                                                                     | `true`  |
| `state.saving \|\| !permissions.contacts.edit` with `saving=false`, `edit=true` | `false` |

Deliberately absent: arithmetic (`+ - * /`), function calls, indexing (`[]`), assignment, ternary, string interpolation. Any of these in source is a parse error.

### 8.4 Examples

```text
state.saving
permissions.contacts.edit
data.contact.name
data.contacts.length > 0
state.saving || !permissions.contacts.edit
(data.role == "admin" || data.role == "manager") && !state.saving
ui.search != "" && data.contacts.length >= 10
```

Invalid (MUST be rejected):

```text
foo.bar               # unknown namespace
save()                # function calls forbidden
data.contact.name = "x"  # assignment forbidden
data.items[0]         # indexing forbidden (v1)
a < b < c             # chained comparisons forbidden (non-associative)
`template ${x}`       # interpolation forbidden
__proto__.x           # lexically invalid (also semantically out of scope)
```

### 8.5 Testability

Lexer, parser, AST, and evaluator MUST be independently testable packages with no dependency on the XML parser or registry. Fuzz tests for the lexer/parser are required (Phase 2).

---

## 9. Bindings

| Form               | Mode                        | Allowed target                                                                                                | Example                              |
| ------------------ | --------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| `value="EXPR"`     | One-way (read)              | Any readable expression (`data.*`, `ui.*`, `state.*`, `user.*`, `permissions.*`, `env.*`)                     | `<input value="data.contact.name"/>` |
| `bind:value="REF"` | Two-way (read + write-back) | ONLY a bare writable reference: `ui.<path>` or `state.<path>` (no operators, no literals, no other namespace) | `<input bind:value="ui.search"/>`    |

Normative rules:

1. One-way and two-way forms of the same property are mutually exclusive.
2. Two-way targets MUST be syntactically a single `Reference` whose namespace is `ui` or `state`. `bind:value="data.contact.name"`, `bind:value="ui.a || ui.b"`, `bind:value='"lit"'` are all validation errors.
3. Two-way bindings MUST only modify frontend-owned state. They MUST NOT directly mutate business data. Mutating `data.*` requires an action (button/event → application code).
4. The compiler MUST preserve the mode (`oneWay` vs `twoWay`) and the source/ref string verbatim in the runtime (see §11) so adapters cannot confuse them.
5. Binding validation happens in the validator (static), not at render time.

---

## 10. Events and actions

XML references actions by name; applications implement them.

```xml
<button label-key="common.save" action="contacts.save"/>
```

- `action` properties and event slots carry action names matching §4.2.
- In v1, the `action` attribute on actionable components (notably `button`) IS the `click` event binding. The compiler normalizes it into the runtime `events` map (see §11) so adapters only ever read `events`.
- Other components' events: `input`/`textarea`/`select`/`checkbox` expose `change`. No other events in v1.
- v1 events carry NO params/payload (`{"action": "name"}`). Params are a deferred design item (open questions).
- Action existence is NOT validated by the library (actions are registered externally at runtime by the application). The library validates only the name _shape_. Whether to offer an optional "known actions" allowlist for early error detection is deferred to Phase 1.
- The library MUST NOT impose an HTTP server or transport. The typed action contract (context propagation, structured input/result) is designed with the application, using plain Go types; networking choices belong to the app.

Informative Go sketch (non-normative, to fix terminology; final API in Phase 1):

```go
// Illustrative only.
type ActionContext struct { /* user, permissions snapshot, view id, locale, ... */ }
type ActionInput struct { /* decoded fields, dataset refs */ }
type ActionResult struct { /* data and/or UI directives */ }
```

---

## 11. Runtime representation and JSON contract

The compiler produces a TYPED runtime representation (Go structs), serialized with `encoding/json`. AST and runtime types MUST be distinct Go types in distinct packages.

### 11.1 Envelope

```json
{
  "schemaVersion": "1",
  "id": "contacts.list",
  "type": "list",
  "root": { "...node..." }
}
```

| Field           | Type        | Required | Notes                     |
| --------------- | ----------- | -------- | ------------------------- |
| `schemaVersion` | string      | yes      | MUST be `"1"` in v1       |
| `id`            | string      | yes      | Copied from `<view id>`   |
| `type`          | string      | yes      | Copied from `<view type>` |
| `root`          | RuntimeNode | yes      | Compiled root component   |

### 11.2 Node

```json
{
  "type": "button",
  "properties": { "label": { "kind": "translation", "key": "common.create" } },
  "bindings": {},
  "events": { "click": { "action": "contacts.create" } },
  "children": []
}
```

| Field        | Type   | Required | Notes                                                         |
| ------------ | ------ | -------- | ------------------------------------------------------------- |
| `type`       | string | yes      | Component name                                                |
| `properties` | object | yes      | Map name → PropertyValue; omitted-vs-empty normalized to `{}` |
| `bindings`   | object | yes      | Map name → Binding; `{}` if none                              |
| `events`     | object | yes      | Map event name → Event; `{}` if none                          |
| `children`   | array  | yes      | Ordered child nodes; `[]` for leaves                          |

Determinism: sibling order preserved; map key order in JSON output follows `encoding/json` (sorted keys) — byte-identical output for identical input. No timestamps, no random IDs.

Defaults are materialized: the compiler MUST emit every property that has a spec default (§6) even when the source omits it, so adapters never apply defaults themselves and golden tests compare fully populated nodes. Materialized defaults in v1: `flex.direction=vertical`, `flex.align=start`, `flex.justify=start`, `flex.gap=4`, `grid.gap=4`, `card.gap=4`, `section.gap=4`, `button.variant=secondary`, `input`/`textarea`/`select` `required=false`, `input`/`textarea` `input-type=text`. (`grid.columns` is required; `span` is an opt-in hint with no default.) See the populated `input` node in §11.5.

### 11.3 Property values (discriminated by `kind`)

| `kind`        | Shape                                           | Produced from                                                                             |
| ------------- | ----------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `string`      | `{"kind":"string","value":"..."}`               | Literal `xxx="..."`                                                                       |
| `integer`     | `{"kind":"integer","value":4}`                  | Integer props (`gap`, `level`)                                                            |
| `boolean`     | `{"kind":"boolean","value":true}`               | Boolean props (`required`)                                                                |
| `enum`        | `{"kind":"enum","value":"vertical"}`            | Enum props (kept distinct from free strings so adapters can validate exhaustively)        |
| `translation` | `{"kind":"translation","key":"common.save"}`    | `xxx-key="..."`                                                                           |
| `expression`  | `{"kind":"expression","source":"state.saving"}` | `disabled="..."`, `visible="..."` (source preserved verbatim; adapters parse/evaluate)    |
| `dataset`     | `{"kind":"dataset","name":"contacts"}`          | `<table data="contacts">`                                                                 |
| `field`       | `{"kind":"field","path":"email"}`               | `<column field="email">`, `<field field="...">`                                           |
| `action`      | `{"kind":"action","name":"contacts.save"}`      | Raw action refs if ever carried as properties (normalized to `events` for `button` in v1) |

Literals are NOT inlined as bare JSON scalars — every property value is an object with `kind`. This costs a few bytes but gives adapters a stable discriminator and reserves room for future kinds without breaking parsers. (`map[string]any` may be used internally for JSON plumbing/extension payloads only, never as the primary representation.)

### 11.4 Bindings and events

```json
"bindings": {
  "value":   { "ref": "ui.search", "mode": "twoWay" },
  "checked": { "ref": "state.agreed", "mode": "twoWay" }
},
"events": {
  "click":  { "action": "contacts.create" },
  "change": { "action": "contacts.searchChanged" }
}
```

- `Binding.mode`: `"oneWay"` | `"twoWay"`. `ref` is the verbatim source string.
- `Event`: `{"action": "dotted.name"}` only in v1.

### 11.5 Full example (normative shape)

XML:

```xml
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="contacts.list" type="list">
  <flex direction="vertical" gap="4">
    <flex direction="horizontal" align="center" justify="between">
      <heading level="1" text-key="contacts.title"/>
      <button label-key="common.create" variant="primary" action="contacts.create"/>
    </flex>
    <input placeholder-key="contacts.search" bind:value="ui.search"/>
    <table data="contacts">
      <column field="name" label-key="contacts.name"/>
      <column field="email" label-key="contacts.email"/>
    </table>
  </flex>
</view>
```

Compiles to (whitespace-insignificant; key order sorted by encoder):

```json
{
  "schemaVersion": "1",
  "id": "contacts.list",
  "type": "list",
  "root": {
    "type": "flex",
    "properties": {
      "direction": { "kind": "enum", "value": "vertical" },
      "gap": { "kind": "integer", "value": 4 }
    },
    "bindings": {},
    "events": {},
    "children": [
      {
        "type": "flex",
        "properties": {
          "align": { "kind": "enum", "value": "center" },
          "direction": { "kind": "enum", "value": "horizontal" },
          "gap": { "kind": "integer", "value": 4 },
          "justify": { "kind": "enum", "value": "between" }
        },
        "bindings": {},
        "events": {},
        "children": [
          {
            "type": "heading",
            "properties": {
              "level": { "kind": "integer", "value": 1 },
              "text": { "kind": "translation", "key": "contacts.title" }
            },
            "bindings": {},
            "events": {},
            "children": []
          },
          {
            "type": "button",
            "properties": {
              "label": { "kind": "translation", "key": "common.create" },
              "variant": { "kind": "enum", "value": "primary" }
            },
            "bindings": {},
            "events": { "click": { "action": "contacts.create" } },
            "children": []
          }
        ]
      },
      {
        "type": "input",
        "properties": {
          "input-type": { "kind": "enum", "value": "text" },
          "placeholder": { "kind": "translation", "key": "contacts.search" },
          "required": { "kind": "boolean", "value": false }
        },
        "bindings": {
          "value": { "ref": "ui.search", "mode": "twoWay" }
        },
        "events": {},
        "children": []
      },
      {
        "type": "table",
        "properties": {
          "data": { "kind": "dataset", "name": "contacts" }
        },
        "bindings": {},
        "events": {},
        "children": [
          {
            "type": "column",
            "properties": {
              "field": { "kind": "field", "path": "name" },
              "label": { "kind": "translation", "key": "contacts.name" }
            },
            "bindings": {},
            "events": {},
            "children": []
          },
          {
            "type": "column",
            "properties": {
              "field": { "kind": "field", "path": "email" },
              "label": { "kind": "translation", "key": "contacts.email" }
            },
            "bindings": {},
            "events": {},
            "children": []
          }
        ]
      }
    ]
  }
}
```

Note the brief's conceptual example nests `label`/`events` directly under root for illustration; the normative v1 shape above uses the `properties`/`bindings`/`events`/`children` envelope uniformly (the brief's §13 snippet is acknowledged as conceptual, not literal).

---

## 12. Validation rules (normative checklist)

The validator MUST reject documents with:

1. Unknown component (not built-in and not registered).
2. Unknown property for a known component (including misplaced `bind:`).
3. Missing required property (e.g. `heading.level`, `button` label pair, `table.data`).
4. Type mismatch (non-integer `gap`, non-boolean `required`, invalid enum value).
5. Translatable conflicts (both `label` and `label-key`; neither when required).
6. Binding conflicts (both `value` and `bind:value`; two-way target not a bare `ui.*`/`state.*` reference).
7. Illegal children or placement (text content, wrong child type, `column` outside `table`, `option` outside `select`, `span` outside `grid`, `span` exceeding the parent's `columns`, children under leaves, zero/multiple roots, empty `table`).
8. Malformed expressions (lexer/parser errors) in `expression`/`binding` properties.
9. Malformed identifiers (bad action/translation/dataset/field/view-id shape).
10. Version/namespace mismatch, oversized or over-deep documents, forbidden XML constructs (§5.3–5.4).

All errors MUST be structured with source location (file, line, column, element/attribute path) once the Go API is implemented. Validation MUST be deterministic and free of global mutable state.

---

## 13. Localization

- A `TranslationProvider` interface (Go side) will exist for server-side needs (validation, previews), but the primary mechanism is key preservation: compiled output carries `translation` values with keys; the FRONTEND resolves them at render time.
- The library MUST NOT require any particular storage (files, DB, service).
- Switching languages MUST NOT require recompilation.
- Literal `xxx` forms are for prototyping/single-language views; production multi-language views SHOULD use `xxx-key`.
- Pluralization, interpolation params, and formatting are explicitly out of scope for v1 (keys are opaque strings).

---

## 14. Security and reliability (normative)

1. Limit document size (default 1 MiB, configurable) — enforced on the reader before full decode.
2. Limit nesting depth (default 32) and attributes per element (default 32).
3. Reject `DOCTYPE`/DTD/external entities; never resolve external resources.
4. Never evaluate arbitrary code; expression language has no calls, assignments, loops, indexing, or host interop.
5. Restrict expression roots to the six namespaces; two-way writes restricted to `ui.*`/`state.*`.
6. Validate component properties AND child relationships.
7. Frontend permission snapshots are display hints only — applications MUST enforce auth/authz server-side and validate all action input; never trust `permissions.*` from the client.
8. Concurrency: parsing, validation, and compilation MUST be safe for concurrent use; no mutable global state (registry synchronized internally; engine instances independent).
9. Determinism: identical input + identical registry MUST yield byte-identical JSON.
10. Errors MUST NOT leak file system details beyond the requested path/line info needed for diagnostics; I/O errors are wrapped with context, not raw internals.

---

## 15. Versioning and compatibility

- XML `version` and runtime `schemaVersion` are opaque strings in v1, always `"1"`.
- Parsers MUST reject documents whose `version != "1"`; frontends MUST reject runtime definitions whose `schemaVersion != "1"`. No silent fallback.
- Compatibility policy:
  - Additive changes (new components, new optional properties, new view types, new expression namespaces) REQUIRE a minor-version specification update and MUST be documented as such; v1 validators reject unknown items strictly, so "additive" still means old validators reject new documents — forward compatibility is provided at the FRONTEND layer, which MUST ignore unknown property `kind`s with a warning (lenient rendering) rather than crash.
  - Breaking changes (removing/renaming components or properties, changing JSON shapes, changing expression semantics) REQUIRE a major version bump (`2`) and migration notes.
- Custom application components live outside GXV versioning (registered at runtime); collisions with future built-in names are the application's migration responsibility — hence the reservation of built-in names (§6).

---

## 16. Valid and invalid examples

### 16.1 Valid: business form view

```xml
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="contacts.form" type="form">
  <flex direction="vertical" gap="4">
    <heading level="1" text-key="contacts.editTitle"/>
    <input bind:value="ui.name" placeholder-key="contacts.name" required="true"/>
    <input bind:value="ui.email" placeholder-key="contacts.email" input-type="email"/>
    <flex direction="horizontal" align="center" justify="end" gap="4">
      <button label-key="common.cancel" action="contacts.cancel"/>
      <button label-key="common.save" variant="primary" action="contacts.save" disabled="state.saving"/>
    </flex>
  </flex>
</view>
```

Exercises: translatable pairs, two-way `ui.*` bindings, enum/boolean literals, expression `disabled`, action events, sibling order.

### 16.2 Valid: conditional detail view

```xml
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="contacts.detail" type="detail">
  <flex direction="vertical" gap="4">
    <heading level="1" text-key="contacts.detailTitle"/>
    <text text="Fallback literal (prototype only)"/>
    <field field="name" label-key="contacts.name"/>
    <field field="email" label-key="contacts.email" visible="permissions.contacts.viewEmail"/>
    <button label-key="common.edit" action="contacts.edit" visible="permissions.contacts.edit"/>
  </flex>
</view>
```

Exercises: `visible` expressions over `permissions.*`, `field` display, literal-vs-key distinction.

### 16.3 Invalid examples (each MUST fail validation)

```xml
<!-- INVALID: wrong namespace -->
<view xmlns="http://example.com/other" version="1" id="x.y" type="generic">
  <text text="hi"/>
</view>
```

```xml
<!-- INVALID: text content instead of attributes -->
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <text>Hello</text>
</view>
```

```xml
<!-- INVALID: both literal and key -->
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <button label="Save" label-key="common.save" action="contacts.save"/>
</view>
```

```xml
<!-- INVALID: column outside table -->
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <flex direction="vertical" gap="4">
    <column field="name"/>
  </flex>
</view>
```

```xml
<!-- INVALID: two-way binding to business data -->
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <flex direction="vertical" gap="4">
    <input bind:value="data.contact.name"/>
  </flex>
</view>
```

```xml
<!-- INVALID: expression with call -->
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <flex direction="vertical" gap="4">
    <button label-key="common.save" action="contacts.save" disabled="isSaving()"/>
  </flex>
</view>
```

```xml
<!-- INVALID: DOCTYPE must be rejected -->
<?xml version="1.0"?>
<!DOCTYPE view [ <!ENTITY xxe SYSTEM "file:///etc/passwd"> ]>
<view xmlns="https://github.com/tidjee-dev/goxmlview" version="1" id="x.y" type="generic">
  <text text="hi"/>
</view>
```

---

## 17. Open questions (deferred, NOT decided in v1)

1. **Event params:** do events need `{action, params}` (e.g. row id, confirmed dialog result)? Proposal for later: `params: {name: expression}` map. v1 ships without params to keep the contract minimal.
2. **Table interactivity:** row-click, sorting, pagination, selection model. Needs a data-provider/page protocol — deliberately excluded from v1 (datasets are opaque names).
3. **Select options source:** inline `<option>` only in v1. Dataset-driven options (`<select data="...">`) deferred.
4. **Kanban/list dedicated components:** deferred; v1 composes boards from `flex`/`grid` primitives. If usage shows repeated boilerplate, promote to first-class components in v1.x.
5. **Action allowlist:** should `Engine` accept an optional known-actions set for early typo detection, or stay purely shape-based? Leaning to optional allowlist in Phase 1 if it adds no global state.
6. **Context/options plumbing:** brief asks whether `Parse/Validate/Compile` need `context.Context` or options (limits, strictness). Proposal: `Engine` holds limits as config at construction (`New(opts...)`); methods take no context in v1 (no I/O except `ParseFile`, no cancellation need). Revisit if streaming/remote refs ever appear.
7. **Idempotent registration:** is re-registering an identical component definition an error or a no-op? Default proposal: error (surfaces double imports); revisit with evidence.
8. **Formatting/i18n:** number/date formatting, pluralization, message params — needs adapter + provider design; out of v1.
9. **Form validation language:** required/min/max/pattern rules — out of v1 (`required` boolean only).
10. **View composition:** `<include>`/fragments/layout slots — out of v1; copy-paste tolerated until a concrete reuse pain appears.
11. **Expression conformance fixtures:** truthiness and totality are fixed in §8.3; adapters MUST run the fixture table plus missing-field cases and add results to their guide. No per-adapter coercion tables.

---

## 18. Phase 1 implementation plan (proposal, awaiting approval)

Scope: foundations only — typed definitions, registry, XML parsing, structured errors, validation, tests. NO expressions evaluator, NO compiler, NO Svelte work.

Proposed increments (each with tests + `gofmt`/`go vet`/`go test`):

1. **Module + errors + config:** `go.mod` (module `github.com/tidjee-dev/goxmlview`), `config.go` (limits: max size, depth, attrs, expr length), `errors.go` (structured error with file/line/column/element/attribute path). Acceptance: error formatting golden test.
2. **Definition (AST) types:** `definition/` — `Document`, `View`, `Node`, `Property`, `Expression` (source-only stub), `Binding`, `Event` (typed, with locations). No logic. Acceptance: compile + construction unit test.
3. **Registry:** `registry/` — `ComponentDefinition`, `PropertyDefinition` (with interpretation kinds from §4.1), built-in core catalog (§6) as data, `Register` with duplicate detection + concurrency test. Acceptance: duplicate-registration error test, concurrent-register/lookup race test.
4. **Parser:** `parser/` — `encoding/xml`-only decoder enforcing §3/§5 (namespace, single root, limits, no DOCTYPE/entities/PIs, whitespace-only text, `bind:` handling as raw attributes). Produces AST with locations. Acceptance: valid fixtures (list/form/detail) + invalid fixtures (§16.3) + fuzz seed corpus + `bind:` dual-acceptance test (same document with and without the `xmlns:bind` declaration decodes to identical AST bindings).
5. **Validator:** `validator/` — checklist §12 against registry + expression _syntax_ check (full evaluator deferred to Phase 2; syntax stub validates namespace roots + balanced grammar via shared grammar doc). Acceptance: table-driven tests per rule; each invalid example maps to one test.
6. **Engine façade:** `engine.go` — `New(opts...)`, `Parse/ParseBytes/ParseString/ParseFile`, `Validate`, `RegisterComponent` delegating to registry/parser/validator. `Compile` stub returns "not implemented" error (compiler is Phase 3). Acceptance: end-to-end Parse→Validate test using the brief's target DX.
7. **Docs sync:** README skeleton + this spec link + `testdata/` valid/invalid XML fixtures checked in.

Explicitly NOT in Phase 1: expression lexer/parser/evaluator, bindings semantic evaluation, compiler/JSON golden tests, component libraries beyond core, localization provider impl, Svelte adapter.

---

_End of GXV v1 spec draft. Review requested before any Go implementation._
