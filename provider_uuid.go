package id

import (
	"context"
	"uuid"
)

func init() {
	MustRegisterProvider[string]("uuid", providerFactory[string](NewUUIDProvider))
}

// UUIDProvider is a Provider that generates version 4 (random) UUIDs as strings.
type UUIDProvider struct{}

var _ Provider[string] = (*UUIDProvider)(nil)

// NewUUIDProvider creates a UUIDProvider.
func NewUUIDProvider(ctx context.Context, uri string) (*UUIDProvider, error) {
	return &UUIDProvider{}, nil
}

func (p *UUIDProvider) NewId(ctx context.Context) (string, error) {
	return uuid.NewV4().String(), nil
}

func (p *UUIDProvider) Close() error {
	return nil
}
