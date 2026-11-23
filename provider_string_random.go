package id

import (
	"context"

	"github.com/aaronland/go-string/random"
)

// RandomStringProvider is a Provider that generates version 4 (random) UUIDs.
type RandomStringProvider struct {
	options *random.Options
}

var _ Provider[string] = (*RandomStringProvider)(nil)

// NewRandomString creates a RandomString.
func NewRandomStringProvider(opts *random.Options) *RandomStringProvider {
	return &RandomStringProvider{
		options: opts,
	}
}

func (p *RandomStringProvider) NewId(ctx context.Context) (string, error) {

	return random.String(p.options)
}

func (p *RandomStringProvider) Close() error {
	return nil
}
