// Package runtime holds the compiled, frontend-independent view
// definition (docs/GXV-SPEC.md §11): the JSON-serializable form the
// compiler emits and frontend adapters consume.
//
// Two contract rules live here, not in the compiler:
//   - PropertyValue marshals to exactly the per-kind shapes of §11.3
//     (custom MarshalJSON; no omitempty tricks). Unmarshal is not
//     supported in v1: adapters parse JSON natively, and Go never
//     reads compiled output back.
//   - Collections are the caller's responsibility to initialize: nil
//     maps marshal as null, but the contract demands {}. The compiler
//     always initializes; hand-built values must too (golden tests
//     assert the wire shape, not Go zero values).
package runtime
