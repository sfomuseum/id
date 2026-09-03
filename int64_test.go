package id

import (
	"testing"
)

func TestInt64Id(t *testing.T) {

	v := int64(123)
	
	id := NewId(v) 

	if !IsInt64(id){
		t.Errorf("Expected int64, got %T", id)
	}
	
	if id != v {
		t.Fatalf("Unexpected int64 value, '%v'", id)
	}	
}
