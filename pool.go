package id

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

// ErrPoolEmpty is returned by Pool.Pop when the pool contains no IDs.
var ErrPoolEmpty = errors.New("pool is empty")

// Pool is a source agnostic store of pre-generated IDs. IDs are removed
// in the order they were added (FIFO). Implementations must be safe for
// concurrent use.
type Pool[T Id] interface {
	// Push adds an ID to the pool.
	Push(context.Context, T) error
	// Pop removes and returns the oldest ID in the pool or ErrPoolEmpty.
	Pop(context.Context) (T, error)
	// Len returns the number of IDs currently in the pool.
	Len(context.Context) (int, error)
	// Close releases any resources held by the pool.
	Close() error
}

// NewPool creates a Pool from a URI. An empty URI or "memory://" creates a
// MemoryPool. "sql://?driver=NAME&dsn=DSN[&table=NAME][&numbered=true]"
// creates a SQLPool using a database opened with the named, already
// registered, database/sql driver; closing the pool closes that database.
func NewPool[T Id](ctx context.Context, uri string) (Pool[T], error) {
	if uri == "" {
		return NewMemoryPool[T](), nil
	}

	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to parse pool URI, %w", err)
	}

	switch u.Scheme {
	case "memory":
		return NewMemoryPool[T](), nil
	case "sql":
		return newSQLPoolFromURI[T](ctx, u)
	default:
		return nil, fmt.Errorf("unsupported pool scheme '%s'", u.Scheme)
	}
}
