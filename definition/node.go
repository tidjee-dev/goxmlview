package definition

// Node is one component element. Children preserve document order;
// duplicates and misplaced children are the validator's problem, which
// is why these are slices and not maps.
type Node struct {
	Component    string
	Properties   []Property
	Bindings     []Binding
	Events       []Event
	Children     []Node
	Line, Column int
}
