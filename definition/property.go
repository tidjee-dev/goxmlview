package definition

// PropertyKind names the §4.1 interpretation of a Property.
// The parser never guesses: the registry declares each property's Kind.
type PropertyKind string

const (
	KindString       PropertyKind = "string"
	KindInteger      PropertyKind = "integer"
	KindBoolean      PropertyKind = "boolean"
	KindTranslatable PropertyKind = "translatable"
	KindExpression   PropertyKind = "expression"
	KindBinding      PropertyKind = "binding"
	KindDataset      PropertyKind = "dataset"
	KindField        PropertyKind = "field"
	KindAction       PropertyKind = "action"
)

// Property is one attribute. Value carries the literal, the expression
// source, or the dataset/field/action name depending on Kind. Key carries
// the translation key when Kind is KindTranslatable (exactly one of
// Value, Key is set — enforced by the validator, not here).
type Property struct {
	Name         string
	Kind         PropertyKind
	Value        string
	Key          string
	Line, Column int
}
