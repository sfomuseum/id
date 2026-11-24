package id

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/aaronland/go-string/random"
)

func init() {
	MustRegisterProvider[string]("random", providerFactory[string](NewRandomStringProvider))
}

// NewRandomStringProvider creates a RandomStringProvider. It handles:
//
//	random://?length=N&chars=N&ascii=bool&alphanumeric=bool&base32=bool
func NewRandomStringProvider(ctx context.Context, uri string) (*RandomStringProvider, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()
	opts := random.DefaultOptions()

	ints := map[string]*int{
		"length": &opts.Length,
		"chars":  &opts.Chars,
	}

	for k, dest := range ints {

		if !q.Has(k) {
			continue
		}

		v, err := strconv.Atoi(q.Get(k))

		if err != nil {
			return nil, fmt.Errorf("invalid %s: %w", k, err)
		}

		*dest = v
	}

	flags := map[string]*bool{
		"ascii":        &opts.ASCII,
		"alphanumeric": &opts.AlphaNumeric,
		"base32":       &opts.Base32,
	}

	for k, dest := range flags {

		if !q.Has(k) {
			continue
		}

		v, err := strconv.ParseBool(q.Get(k))

		if err != nil {
			return nil, fmt.Errorf("invalid %s: %w", k, err)
		}

		*dest = v
	}

	return NewRandomStringProviderWithOptions(opts), nil
}

// RandomStringProvider is a Provider that generates version 4 (random) UUIDs.
type RandomStringProvider struct {
	options *random.Options
}

var _ Provider[string] = (*RandomStringProvider)(nil)

// NewRandomStringProviderWithOptions creates a RandomStringProvider from explicit options.
func NewRandomStringProviderWithOptions(opts *random.Options) *RandomStringProvider {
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
