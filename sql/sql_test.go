package sql

import "testing"

func TestIsInMemoryDatabaseURI(t *testing.T) {
	tests := map[string]bool{
		"sql://sqlite?dsn=:memory:":                   true,
		"sql://sqlite?dsn=:memory:&cache=shared":      true,
		"sql://sqlite?dsn=file::memory:?cache=shared": true,
		"sql://sqlite?dsn=file:x?mode=memory":         true,
		"sql://sqlite?dsn=/tmp/test.db":               false,
		"sql://postgres?dsn=host=localhost":           false,
	}

	for uri, expected := range tests {
		if IsInMemoryDatabaseURI(uri) != expected {
			t.Errorf("%s: expected %t", uri, expected)
		}
	}
}
