package id

import (
	"context"
	"uuid"
)

// UUIDProvider is a Provider that generates version 4 (random) UUIDs.
type UUIDProvider struct{}

var _ Provider[uuid.UUID] = (*UUIDProvider)(nil)

// NewUUIDProvider creates a UUIDProvider.
func NewUUIDProvider() *UUIDProvider {
	return &UUIDProvider{}
}

func (p *UUIDProvider) NewId(ctx context.Context) (uuid.UUID, error) {

	return uuid.NewV4(), nil
}

func (p *UUIDProvider) Close() error {
	return nil
}
