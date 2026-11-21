package id

import (
	"context"
	"errors"
	"testing"
	"uuid"
)

func TestUUIDProvider(t *testing.T) {
	ctx := context.Background()
	p, err := NewUUIDProvider(ctx, "uuid://")
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	a, err := p.NewId(ctx)
	if err != nil {
		t.Fatalf("NewId failed: %v", err)
	}

	b, err := p.NewId(ctx)
	if err != nil {
		t.Fatalf("NewId failed: %v", err)
	}

	if a == b || a == uuid.Nil() {
		t.Fatalf("Expected unique non-nil UUIDs, got %s and %s", a, b)
	}

	parsed, err := FromString[uuid.UUID](AsString(a))
	if err != nil || parsed != a {
		t.Fatalf("Round trip failed: %v", err)
	}

	cctx, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := p.NewId(cctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Expected context.Canceled, got %v", err)
	}
}

func TestProxyProviderUUID(t *testing.T) {
	ctx := context.Background()

	src, err := NewUUIDProvider(ctx, "uuid://")
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	p, err := NewProxyProviderWithOptions(ctx, &ProxyProviderOptions[uuid.UUID]{
		Provider: src,
		PoolSize: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	if _, err := p.NewId(ctx); err != nil {
		t.Fatalf("NewId failed: %v", err)
	}
}
