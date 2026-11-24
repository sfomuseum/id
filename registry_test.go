package id

import (
	"context"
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

	if v, err := u.NewId(ctx); err != nil || v == uuid.Nil().String() {
		t.Fatalf("bad uuid %v, %v", v, err)
	}

	s, err := NewStringProvider(ctx, "random://?length=16&alphanumeric=true")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if v, err := s.NewId(ctx); err != nil || v == "" {
		t.Fatalf("bad string %q, %v", v, err)
	}
}

func TestURIErrors(t *testing.T) {
	ctx := context.Background()

	if _, err := NewInt64Provider(ctx, "nope://"); err == nil {
		t.Error("expected unknown scheme error")
	}

	// The uuid scheme is not registered for int64.
	if _, err := NewInt64Provider(ctx, "uuid://"); err == nil {
		t.Error("expected scheme to be type specific")
	}

	if _, err := NewInt64Provider(ctx, "proxy://"); err == nil {
		t.Error("expected proxy scheme to be unregistered")
	}

	type named string

	if _, err := NewProviderFromURI[named](ctx, "random://"); err == nil {
		t.Error("expected unsupported type error")
	}
}

func TestRegisterProviderPerType(t *testing.T) {
	ctx := context.Background()

	err := RegisterProvider[int64]("testfixed", func(ctx context.Context, uri string) (Provider[int64], error) {
		return &mockInt64Provider{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewInt64Provider(ctx, "testfixed://"); err != nil {
		t.Fatal(err)
	}

	if _, err := NewStringProvider(ctx, "testfixed://"); err == nil {
		t.Error("scheme registered for int64 should not resolve for string")
	}

	if err := RegisterProvider[int64, Provider[int64]]("testfixed", nil); err == nil {
		t.Error("expected duplicate/invalid registration error")
	}
}
