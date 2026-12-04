package runtime

import (
	"encoding/json"
	"testing"
)

// TestPropertyValueShapes pins every §11.3 wire shape verbatim, including
// the case a generic map encoding gets wrong: false/0/"" payloads must
// survive. If this table and the spec disagree, the spec wins.
func TestPropertyValueShapes(t *testing.T) {
	tests := []struct {
		name string
		val  PropertyValue
		want string
	}{
		{"string", PropertyValue{Kind: KindString, Value: "hi"}, `{"kind":"string","value":"hi"}`},
		{"empty string survives", PropertyValue{Kind: KindString, Value: ""}, `{"kind":"string","value":""}`},
		{"integer", PropertyValue{Kind: KindInteger, Value: 4}, `{"kind":"integer","value":4}`},
		{"zero survives", PropertyValue{Kind: KindInteger, Value: 0}, `{"kind":"integer","value":0}`},
		{"number", PropertyValue{Kind: KindNumber, Value: 4.5}, `{"kind":"number","value":4.5}`},
		{"boolean true", PropertyValue{Kind: KindBoolean, Value: true}, `{"kind":"boolean","value":true}`},
		{"false survives", PropertyValue{Kind: KindBoolean, Value: false}, `{"kind":"boolean","value":false}`},
		{"enum", PropertyValue{Kind: KindEnum, Value: "vertical"}, `{"kind":"enum","value":"vertical"}`},
		{"translation", PropertyValue{Kind: KindTranslation, Key: "common.save"}, `{"kind":"translation","key":"common.save"}`},
		{"expression", PropertyValue{Kind: KindExpression, Source: "state.saving"}, `{"kind":"expression","source":"state.saving"}`},
		{"dataset", PropertyValue{Kind: KindDataset, Name: "contacts"}, `{"kind":"dataset","name":"contacts"}`},
		{"field", PropertyValue{Kind: KindField, Path: "address.city"}, `{"kind":"field","path":"address.city"}`},
		{"action", PropertyValue{Kind: KindAction, Name: "contacts.save"}, `{"kind":"action","name":"contacts.save"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.val)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestPropertyValueUnknownKind(t *testing.T) {
	if _, err := json.Marshal(PropertyValue{Kind: "mystery"}); err == nil {
		t.Error("expected error for unknown kind, got nil")
	}
}

func TestNodeEnvelopeKeys(t *testing.T) {
	// The §11.2 envelope keys, pinned against drift.
	n := Node{
		Type:       "flex",
		Properties: map[string]PropertyValue{},
		Bindings:   map[string]Binding{},
		Events:     map[string]Event{},
		Children:   []Node{},
	}
	got, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"flex","properties":{},"bindings":{},"events":{},"children":[]}`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
