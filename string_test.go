package id

import (
	"testing"
)

func TestStringId(t *testing.T) {

	v := "hello"

	id := NewId(v)

	if !IsString(id) {
		t.Errorf("Expected string, got %T", id)
	}

	if id != v {
		t.Fatalf("Unexpected string value, '%v'", id)
	}

	if AsString(id) != v {
		t.Fatalf("Failed AsString test")
	}
}
