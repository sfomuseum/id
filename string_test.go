package id

import (
	"testing"
)

func TestStringId(t *testing.T) {

	id := NewId("hello") 

	if !IsString(id){
		t.Errorf("Expected string, got %T", id)
	}
	
	if id != "hello" {
		t.Fatalf("Unexpected string value, '%v'", id)
	}	
}
