package id

import (
	"testing"
)

func TestInt64Id(t *testing.T) {

	v := int64(123)
	str_v := "123"

	id := NewId(v)

	if !IsInt64(id) {
		t.Errorf("Expected int64, got %T", id)
	}

	if id != v {
		t.Fatalf("Unexpected int64 value, '%v'", id)
	}

	if AsString(id) != str_v {
		t.Fatalf("Failed AsString test")
	}
}
