package definition

import "testing"

func TestListViewConstruction(t *testing.T) {
	doc := Document{View: View{ID: "contacts.list", Type: "list", Line: 1, Root: Node{
		Component: "flex", Line: 2,
		Properties: []Property{{Name: "direction", Kind: KindString, Value: "vertical", Line: 2}},
		Children: []Node{
			{Component: "input", Line: 4,
				Bindings: []Binding{{Property: "value", Ref: "ui.search", Mode: ModeTwoWay, Line: 4}}},
			{Component: "table", Line: 5,
				Properties: []Property{{Name: "data", Kind: KindDataset, Value: "contacts", Line: 5}},
				Children: []Node{
					{Component: "column", Line: 6, Properties: []Property{{Name: "field", Kind: KindField, Value: "name", Line: 6}}},
					{Component: "column", Line: 7, Properties: []Property{{Name: "field", Kind: KindField, Value: "email", Line: 7}}},
				}},
		},
	}}}
	if doc.View.ID != "contacts.list" {
		t.Fatalf("ID = %q", doc.View.ID)
	}
	kids := doc.View.Root.Children
	if len(kids) != 2 || kids[0].Component != "input" || kids[1].Component != "table" {
		t.Fatalf("unexpected children: %+v", kids)
	}
	b := kids[0].Bindings[0]
	if b.Mode != ModeTwoWay || b.Ref != "ui.search" {
		t.Errorf("binding = %+v", b)
	}
	if cols := kids[1].Children; len(cols) != 2 || cols[1].Properties[0].Value != "email" {
		t.Errorf("columns = %+v", cols)
	}
}

// TestBindingModeValues pins the exact wire strings of the runtime JSON
// contract (§11.4). The construction test above only compares constants
// to themselves, so it cannot catch a drift like "two-way" vs "twoWay".
func TestBindingModeValues(t *testing.T) {
	if string(ModeOneWay) != "oneWay" {
		t.Errorf("ModeOneWay = %q, want %q", string(ModeOneWay), "oneWay")
	}
	if string(ModeTwoWay) != "twoWay" {
		t.Errorf("ModeTwoWay = %q, want %q", string(ModeTwoWay), "twoWay")
	}
}
