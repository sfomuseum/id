package id

import (
	"context"
	"sync"
)

func init() {
	MustRegisterPool[int64]("memory", poolFactory[int64](NewMemoryPool[int64]))
	MustRegisterPool[string]("memory", poolFactory[string](NewMemoryPool[string]))
}

// MemoryPool is an in-memory Pool implementation.
type MemoryPool[T Id] struct {
	mu    sync.Mutex
	items []T
}

var _ Pool[int64] = (*MemoryPool[int64])(nil)

// NewMemoryPool creates a MemoryPool. It handles: memory://
func NewMemoryPool[T Id](ctx context.Context, uri string) (*MemoryPool[T], error) {
	return &MemoryPool[T]{}, nil
}

func (p *MemoryPool[T]) Push(ctx context.Context, v T) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.items = append(p.items, v)
	return nil
}

func (p *MemoryPool[T]) Pop(ctx context.Context) (T, error) {
	var zero T

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.items) == 0 {
		return zero, ErrPoolEmpty
	}

	v := p.items[0]
	p.items[0] = zero
	p.items = p.items[1:]

	return v, nil
}

func (p *MemoryPool[T]) Len(ctx context.Context) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.items), nil
}

func (p *MemoryPool[T]) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.items = nil
	return nil
}
