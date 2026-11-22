package id

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"uuid"
)

const uuidScheme = "uuid"

func init() {
	if err := RegisterProvider[uuid.UUID](context.Background(), uuidScheme, NewUUIDProvider); err != nil {
		panic(err)
	}
}

// UUIDProvider is a Provider that generates version 4 (random) UUIDs.
type UUIDProvider struct{}

var _ Provider[uuid.UUID] = (*UUIDProvider)(nil)

// NewUUIDProvider creates a UUIDProvider from a "uuid://" URI.
func NewUUIDProvider(ctx context.Context, uri string) (Provider[uuid.UUID], error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URI, %w", err)
	}

	if !strings.EqualFold(u.Scheme, uuidScheme) {
		return nil, fmt.Errorf("invalid scheme '%s', expected '%s'", u.Scheme, uuidScheme)
	}

	return &UUIDProvider{}, nil
}

func (p *UUIDProvider) NewId(ctx context.Context) (uuid.UUID, error) {
	if err := ctx.Err(); err != nil {
		return uuid.UUID{}, err
	}

	return uuid.NewV4(), nil
}
