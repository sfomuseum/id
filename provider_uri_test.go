package id

import (
	"context"
	"io"
	"net/url"
	"testing"
	"uuid"
)

func TestNewProviderUUID(t *testing.T) {
	ctx := context.Background()

	p, err := NewProvider[uuid.UUID](ctx, "uuid://")
	if err != nil {
		t.Fatalf("NewProvider failed: %v", err)
	}

	if _, err := p.NewId(ctx); err != nil {
		t.Fatalf("NewId failed: %v", err)
	}

	if _, err := NewProvider[int64](ctx, "uuid://"); err == nil {
		t.Fatalf("Expected error for uuid scheme with int64 IDs")
	}

	if _, err := NewProvider[uuid.UUID](ctx, "bogus://"); err == nil {
		t.Fatalf("Expected error for unknown scheme")
	}

	if _, err := NewUUIDProvider(ctx, "bogus://"); err == nil {
		t.Fatalf("Expected error for invalid scheme")
	}
}

func TestNewProxyProviderURI(t *testing.T) {
	ctx := context.Background()

	q := url.Values{}
	q.Set("source", "uuid://")
	q.Set("size", "4")
	q.Set("min", "1")

	p, err := NewProxyProvider[uuid.UUID](ctx, "proxy://?"+q.Encode())
	if err != nil {
		t.Fatalf("NewProxyProvider failed: %v", err)
	}
	defer p.(io.Closer).Close()

	pp := p.(*ProxyProvider[uuid.UUID])

	if n, _ := pp.Len(ctx); n != 4 {
		t.Fatalf("Expected 4 pooled IDs, got %d", n)
	}

	if _, err := p.NewId(ctx); err != nil {
		t.Fatalf("NewId failed: %v", err)
	}

	// Proxies can also be nested via NewProvider.
	q.Set("source", "proxy://?source=uuid%3A%2F%2F")
	nested, err := NewProvider[uuid.UUID](ctx, "proxy://?"+q.Encode())
	if err != nil {
		t.Fatalf("Nested proxy failed: %v", err)
	}
	nested.(io.Closer).Close()

	for _, bad := range []string{
		"proxy://",
		"proxy://?source=uuid%3A%2F%2F&size=abc",
		"proxy://?source=uuid%3A%2F%2F&pool=bogus%3A%2F%2F",
		"uuid://",
	} {
		if _, err := NewProxyProvider[uuid.UUID](ctx, bad); err == nil {
			t.Fatalf("Expected error for %q", bad)
		}
	}
}

func TestNewPoolURI(t *testing.T) {
	ctx := context.Background()

	for _, uri := range []string{"", "memory://"} {
		if _, err := NewPool[int64](ctx, uri); err != nil {
			t.Fatalf("NewPool(%q) failed: %v", uri, err)
		}
	}

	if _, err := NewPool[int64](ctx, "bogus://"); err == nil {
		t.Fatalf("Expected error for unknown pool scheme")
	}

	if _, err := NewPool[int64](ctx, "sql://"); err == nil {
		t.Fatalf("Expected error for sql pool without driver")
	}
}

func TestProviderRegistry(t *testing.T) {
	ctx := context.Background()

	schemes := ProviderSchemes[uuid.UUID](ctx)
	if len(schemes) != 2 || schemes[0] != "proxy://" || schemes[1] != "uuid://" {
		t.Fatalf("Unexpected schemes: %v", schemes)
	}

	if err := RegisterProvider[uuid.UUID](ctx, "UUID", NewUUIDProvider); err == nil {
		t.Fatalf("Expected duplicate registration to fail")
	}

	// Registries are per ID type.
	if schemes := ProviderSchemes[int64](ctx); len(schemes) != 1 || schemes[0] != "proxy://" {
		t.Fatalf("Unexpected int64 schemes: %v", schemes)
	}

	if _, err := NewProvider[uuid.UUID](ctx, "UUID://"); err != nil {
		t.Fatalf("Expected case-insensitive scheme to work: %v", err)
	}
}
