package definition

// Event maps an interaction slot (e.g. "click") to a registered action
// name. The application provides the implementation; v1 carries no params.
type Event struct {
	Name         string // e.g. "click", "change"
	Action       string
	Line, Column int
}
