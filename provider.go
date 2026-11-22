package id

import (
	"context"
	"reflect"
	"sync"

	"github.com/aaronland/go-roster/v2"
)

type Provider[T Id] interface {
	NewId(context.Context) (T, error)
}

// ProviderInitializationFunc creates a Provider from a URI.
type ProviderInitializationFunc[T Id] = roster.Factory[Provider[T]]

// go-roster registries are not generic over the ID type so there is one
// registry per ID type, created on first use with the "proxy" scheme
// already registered.
var (
	registries_mu sync.Mutex
	registries   = make(map[reflect.Type]any)
)

func providerRegistry[T Id]() *roster.Registry[Provider[T]] {
	
	registries_mu.Lock()
	defer registries_mu.Unlock()

	typ := reflect.TypeFor[T]()

	if r, ok := registries[typ]; ok {
		return r.(*roster.Registry[Provider[T]])
	}

	r := roster.NewRegistry[Provider[T]]()
	r.MustRegister(context.Background(), PROXY_SCHEME, NewProxyProvider[T])

	registries[typ] = r
	return r
}

// RegisterProvider registers an initializer for the URI scheme and ID type T.
func RegisterProvider[T Id](ctx context.Context, scheme string, f ProviderInitializationFunc[T]) error {
	return providerRegistry[T]().Register(ctx, scheme, f)
}

// NewProvider creates a Provider for the URI using the initializer registered
// for its scheme and ID type T. The "proxy" scheme is always available.
func NewProvider[T Id](ctx context.Context, uri string) (Provider[T], error) {
	return providerRegistry[T]().New(ctx, uri)
}

// ProviderSchemes returns the sorted list of schemes registered for ID type T.
func ProviderSchemes[T Id](ctx context.Context) []string {
	return providerRegistry[T]().Schemes(ctx)
}
