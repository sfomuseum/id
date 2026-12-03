package id

import (
	"context"
	"sync"
	"testing"
	"uuid"

	_ "modernc.org/sqlite"
)

func TestNewProvidersFromURI(t *testing.T) {

	ctx := context.Background()

	u, err := NewStringProvider(ctx, "uuid://")

	if err != nil {
		t.Fatal(err)
	}

	defer u.Close()

	v, err := u.NewId(ctx)

	if err != nil || v == uuid.Nil().String() {
		t.Fatalf("bad uuid %v, %v", v, err)
	}

	s, err := NewStringProvider(ctx, "random://?length=16&alphanumeric=true")

	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	v, err = s.NewId(ctx)

	if err != nil || v == "" {
		t.Fatalf("bad string %q, %v", v, err)
	}
}

func TestURIErrors(t *testing.T) {

	ctx := context.Background()

	_, err := NewInt64Provider(ctx, "nope://")

	if err == nil {
		t.Error("expected unknown scheme error")
	}

	// The uuid scheme is not registered for int64.

	_, err = NewInt64Provider(ctx, "uuid://")

	if err == nil {
		t.Error("expected scheme to be type specific")
	}

	_, err = NewInt64Provider(ctx, "proxy://")

	if err == nil {
		t.Error("expected proxy scheme to be unregistered")
	}

	type named string

	_, err = NewProviderFromURI[named](ctx, "random://")

	if err == nil {
		t.Error("expected unsupported type error")
	}
}

// Registration is global and permanent so it must happen once per process,
// otherwise -count=N fails with a duplicate registration error.
var registerTestFixedOnce sync.Once

func TestRegisterProviderPerType(t *testing.T) {

	ctx := context.Background()

	registerTestFixedOnce.Do(func() {

		err := RegisterProvider[int64]("testfixed", func(ctx context.Context, uri string) (Provider[int64], error) {
			return &mockInt64Provider{}, nil
		})

		if err != nil {
			t.Fatal(err)
		}
	})

	_, err := NewInt64Provider(ctx, "testfixed://")

	if err != nil {
		t.Fatal(err)
	}

	_, err = NewStringProvider(ctx, "testfixed://")

	if err == nil {
		t.Error("scheme registered for int64 should not resolve for string")
	}

	err = RegisterProvider[int64, Provider[int64]]("testfixed", nil)

	if err == nil {
		t.Error("expected duplicate/invalid registration error")
	}
}
