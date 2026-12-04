package compiler

import (
	"strings"
	"testing"

	"github.com/tidjee-dev/goxmlview/definition"
)

func TestCompileStub(t *testing.T) {
	_, err := Compile(definition.Document{}, nil)
	if err == nil {
		t.Fatal("expected stub error, got nil")
	}
	if !strings.Contains(err.Error(), "Phase 3") {
		t.Errorf("stub error should point at Phase 3, got %v", err)
	}
}
