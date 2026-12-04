package definition

// Node is one component element. Children preserve document order;
// duplicates and misplaced children are the validator's problem, which
// is why these are slices and not maps.
//
// Span/HasSpan carry the grid-item hint (span="..."): meaningful only
// when the parent is a grid. The parser fills them (rejecting
// non-integers and values < 1 as malformed); the validator checks the
// range against the parent's columns. Absent means single-track.
type Node struct {
	Component    string
	Properties   []Property
	Bindings     []Binding
	Events       []Event
	Children     []Node
	Span         int
	HasSpan      bool
	Line, Column int
}
