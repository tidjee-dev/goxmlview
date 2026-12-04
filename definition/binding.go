package definition

// BindingMode records whether a binding reads (oneWay: value="...")
// or reads and writes back (twoWay: bind:value="..."). The strings match
// the runtime JSON contract (§11.4) exactly.
type BindingMode string

const (
	ModeOneWay BindingMode = "oneWay"
	ModeTwoWay BindingMode = "twoWay"
)

// Binding connects a property to frontend or business state.
// Ref is the verbatim source; the validator restricts two-way Refs to
// bare ui.* / state.* references (§9).
type Binding struct {
	Property     string
	Ref          string
	Mode         BindingMode
	Line, Column int
}
