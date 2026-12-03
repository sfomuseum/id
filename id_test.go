package id

import (
	"math"
	"testing"
)

type testInt64ID int64
type testStringID string

func testRoundTrip[T Id](t *testing.T, v T, expected string) {
	t.Helper()

	s := AsString(v)

	if s != expected {
		t.Fatalf("Unexpected AsString result for %T(%v), expected '%s', got '%s'", v, v, expected, s)
	}

	rt, err := FromString[T](s)

	if err != nil {
		t.Fatalf("FromString failed for %T(%v): %v", v, v, err)
	}

	if rt != v {
		t.Fatalf("Round trip mismatch for %T, expected %v, got %v", v, v, rt)
	}
}

func TestAsStringFromStringRoundTrip(t *testing.T) {

	testRoundTrip[int64](t, 0, "0")
	testRoundTrip[int64](t, -42, "-42")
	testRoundTrip[int64](t, math.MaxInt64, "9223372036854775807")
	testRoundTrip[int64](t, math.MinInt64, "-9223372036854775808")

	testRoundTrip[string](t, "", "")
	testRoundTrip[string](t, "hello", "hello")
	testRoundTrip[string](t, "123", "123")
}

// Types whose underlying type is int64 or string satisfy Id so they must
// round trip too.
func TestAsStringFromStringRoundTripNamedTypes(t *testing.T) {

	testRoundTrip[testInt64ID](t, 123, "123")
	testRoundTrip[testInt64ID](t, -1, "-1")

	testRoundTrip[testStringID](t, "hello", "hello")
	testRoundTrip[testStringID](t, "", "")
}

func TestFromStringInvalid(t *testing.T) {

	for _, s := range []string{"", "abc", "1.5", " 1", "9223372036854775808"} {

		if _, err := FromString[int64](s); err == nil {
			t.Errorf("Expected error parsing '%s' as int64", s)
		}

		if _, err := FromString[testInt64ID](s); err == nil {
			t.Errorf("Expected error parsing '%s' as named int64", s)
		}
	}
}

func TestIsInt64IsStringNamedTypes(t *testing.T) {

	if !IsInt64(testInt64ID(1)) || IsString(testInt64ID(1)) {
		t.Errorf("Expected named int64 type to be int64 only")
	}

	if !IsString(testStringID("a")) || IsInt64(testStringID("a")) {
		t.Errorf("Expected named string type to be string only")
	}
}
