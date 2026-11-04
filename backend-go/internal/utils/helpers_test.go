package utils

import "testing"

func TestEmptyToNil(t *testing.T) {
	blank := "   "
	if EmptyToNil(&blank) != nil {
		t.Error("blank text should become nil")
	}
	if EmptyToNil(nil) != nil {
		t.Error("nil should stay nil")
	}

	name := "  Ada  "
	result := EmptyToNil(&name)
	if result == nil || *result != "Ada" {
		t.Errorf("text should be trimmed, got %v", result)
	}
}
