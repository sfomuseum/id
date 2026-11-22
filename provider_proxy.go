package id

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

const PROXY_SCHEME = "proxy"

const DefaultPoolSize = 10

var ErrProxyProviderClosed = errors.New("proxy provider is closed")

var (
	_ Provider[int64]  = (*ProxyProvider[int64])(nil)
	_ Provider[string] = (*ProxyProvider[string])(nil)
)

type ProxyProviderOptions[T Id] struct {
	// Provider is the source of IDs used to fill the pool.
	Provider Provider[T]
	// Pool holds pre-fetched IDs. Defaults to a new MemoryPool. The
	// ProxyProvider takes ownership of the pool and closes it on Close.
	Pool Pool[T]
	// PoolSize is the target number of IDs to keep in the pool.
	PoolSize int
	// MinPoolSize is the level at or below which a background refresh is
	// started. Defaults to half of PoolSize.
	MinPoolSize int
}

// ProxyProvider draws IDs from a Pool which is filled from another Provider.
type ProxyProvider[T Id] struct {
	source      Provider[T]
	pool        Pool[T]
	poolSize    int
	minPoolSize int
	mu          sync.Mutex
	refreshing  bool
	closed      bool
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewProxyProvider creates a ProxyProvider from a URI of the form:
//
//	proxy://?source=uuid%3A%2F%2F&pool=memory%3A%2F%2F&size=20&min=5
//
// "source" is a provider URI (see NewProvider) and is required. "pool" is a
// pool URI (see NewPool) and defaults to "memory://". "size" and "min" set
// PoolSize and MinPoolSize. The returned Provider is a *ProxyProvider[T] and
// implements io.Closer.
func NewProxyProvider[T Id](ctx context.Context, uri string) (Provider[T], error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URI, %w", err)
	}

	if !strings.EqualFold(u.Scheme, PROXY_SCHEME) {
		return nil, fmt.Errorf("invalid scheme '%s', expected '%s'", u.Scheme, PROXY_SCHEME)
	}

	q := u.Query()

	sourceURI := q.Get("source")
	if sourceURI == "" {
		return nil, errors.New("missing ?source= parameter")
	}

	opts := &ProxyProviderOptions[T]{}

	for param, dest := range map[string]*int{"size": &opts.PoolSize, "min": &opts.MinPoolSize} {
		if v := q.Get(param); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid ?%s= parameter, %w", param, err)
			}
			*dest = n
		}
	}

	source, err := NewProvider[T](ctx, sourceURI)
	if err != nil {
		return nil, fmt.Errorf("failed to create source provider, %w", err)
	}

	opts.Provider = source

	pool, err := NewPool[T](ctx, q.Get("pool"))
	if err != nil {
		return nil, fmt.Errorf("failed to create pool, %w", err)
	}

	opts.Pool = pool

	p, err := NewProxyProviderWithOptions(ctx, opts)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return p, nil
}

// NewProxyProviderWithOptions creates a ProxyProvider from explicit options.
func NewProxyProviderWithOptions[T Id](ctx context.Context, opts *ProxyProviderOptions[T]) (*ProxyProvider[T], error) {
	if opts == nil || opts.Provider == nil {
		return nil, errors.New("source provider is required")
	}

	poolSize := opts.PoolSize
	if poolSize <= 0 {
		poolSize = DefaultPoolSize
	}

	minPoolSize := opts.MinPoolSize
	if minPoolSize < 0 {
		return nil, errors.New("min pool size cannot be negative")
	}
	if minPoolSize == 0 {
		minPoolSize = poolSize / 2
	}
	if minPoolSize >= poolSize {
		minPoolSize = poolSize - 1
	}

	pool := opts.Pool
	if pool == nil {
		pool = NewMemoryPool[T]()
	}

	bgCtx, cancel := context.WithCancel(context.Background())

	p := &ProxyProvider[T]{
		source:      opts.Provider,
		pool:        pool,
		poolSize:    poolSize,
		minPoolSize: minPoolSize,
		ctx:         bgCtx,
		cancel:      cancel,
	}

	if err := p.Refresh(ctx); err != nil {
		cancel()
		return nil, err
	}

	return p, nil
}

func (p *ProxyProvider[T]) NewId(ctx context.Context) (T, error) {
	var zero T

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	if p.isClosed() {
		return zero, ErrProxyProviderClosed
	}

	v, err := p.pool.Pop(ctx)

	switch {
	case err == nil:
		if n, lenErr := p.pool.Len(ctx); lenErr == nil && n <= p.minPoolSize {
			p.startAsyncRefresh()
		}
		return v, nil
	case errors.Is(err, ErrPoolEmpty):
		p.startAsyncRefresh()
		return p.source.NewId(ctx)
	default:
		return zero, err
	}
}

// Refresh fills the pool from the source provider up to the pool size.
func (p *ProxyProvider[T]) Refresh(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		if p.isClosed() {
			return ErrProxyProviderClosed
		}

		n, err := p.pool.Len(ctx)
		if err != nil {
			return err
		}

		if n >= p.poolSize {
			return nil
		}

		v, err := p.source.NewId(ctx)
		if err != nil {
			return err
		}

		if err := p.pool.Push(ctx, v); err != nil {
			return err
		}
	}
}

// Len returns the number of IDs currently in the pool.
func (p *ProxyProvider[T]) Len(ctx context.Context) (int, error) {
	return p.pool.Len(ctx)
}

// Close stops background refreshes and closes the pool.
func (p *ProxyProvider[T]) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	p.mu.Unlock()

	p.cancel()
	p.wg.Wait()

	return p.pool.Close()
}

func (p *ProxyProvider[T]) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *ProxyProvider[T]) startAsyncRefresh() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed || p.refreshing {
		return
	}

	p.refreshing = true
	p.wg.Add(1)

	go func() {
		defer p.wg.Done()
		defer func() {
			p.mu.Lock()
			p.refreshing = false
			p.mu.Unlock()
		}()

		_ = p.Refresh(p.ctx)
	}()
}
