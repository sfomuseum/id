package id

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"sync"
)

type Provider[T Id] interface {
	NewId(context.Context) (T, error)
}

// ProviderInitializer creates a Provider from a URI.
type ProviderInitializer[T Id] func(ctx context.Context, uri string) (Provider[T], error)

type providerKey struct {
	scheme string
	typ    reflect.Type
}

var (
	providersMu sync.RWMutex
	providers   = make(map[providerKey]any)
)

// RegisterProvider registers an initializer for the URI scheme and ID type T.
func RegisterProvider[T Id](scheme string, init ProviderInitializer[T]) error {
	providersMu.Lock()
	defer providersMu.Unlock()

	key := providerKey{scheme: scheme, typ: reflect.TypeFor[T]()}

	if _, exists := providers[key]; exists {
		return fmt.Errorf("provider '%s' is already registered for %s", scheme, key.typ)
	}

	providers[key] = init
	return nil
}

// NewProvider creates a Provider for the URI using the initializer registered
// for its scheme and ID type T. The "proxy" scheme is always available.
func NewProvider[T Id](ctx context.Context, uri string) (Provider[T], error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to parse provider URI, %w", err)
	}

	if u.Scheme == proxyScheme {
		return NewProxyProvider[T](ctx, uri)
	}

	providersMu.RLock()
	init, ok := providers[providerKey{scheme: u.Scheme, typ: reflect.TypeFor[T]()}]
	providersMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("unsupported provider scheme '%s' for %s", u.Scheme, reflect.TypeFor[T]())
	}

	return init.(ProviderInitializer[T])(ctx, uri)
}
