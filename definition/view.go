package definition

// View is a <view> root: identity plus a single root component Node.
// Type is one of generic, list, form, detail, kanban (checked later).
type View struct {
	ID, Type     string
	Root         Node
	Line, Column int
}
