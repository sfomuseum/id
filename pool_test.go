package id

import (
	"context"
	"errors"
	"sync"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestSQLPool[T Id](t *testing.T) *SQLPool[T] {
	t.Helper()

	opts := &SQLPoolOptions{}

	p, err := NewSQLPoolWithOptions[T](context.Background(), opts)

	if err != nil {
		t.Fatalf("Failed to create SQL pool: %v", err)
	}

	return p
}

func testPoolFIFO[T Id](t *testing.T, p Pool[T], values []T) {
	t.Helper()

	ctx := context.Background()

	if _, err := p.Pop(ctx); !errors.Is(err, ErrPoolEmpty) {
		t.Fatalf("Expected ErrPoolEmpty, got %v", err)
	}

	for _, v := range values {
		if err := p.Push(ctx, v); err != nil {
			t.Fatalf("Push failed: %v", err)
		}
	}

	n, err := p.Len(ctx)
	if err != nil || n != len(values) {
		t.Fatalf("Expected length %d, got %d (%v)", len(values), n, err)
	}

	for _, expected := range values {
		v, err := p.Pop(ctx)
		if err != nil {
			t.Fatalf("Pop failed: %v", err)
		}
		if v != expected {
			t.Fatalf("Expected %v, got %v", expected, v)
		}
	}

	if _, err := p.Pop(ctx); !errors.Is(err, ErrPoolEmpty) {
		t.Fatalf("Expected ErrPoolEmpty after draining, got %v", err)
	}
}

func TestMemoryPool(t *testing.T) {
	testPoolFIFO[int64](t, mustMemoryPool[int64](t), []int64{3, 1, 2})
	testPoolFIFO[string](t, mustMemoryPool[string](t), []string{"c", "a", "b"})
}

func TestSQLPool(t *testing.T) {
	testPoolFIFO[int64](t, newTestSQLPool[int64](t), []int64{3, 1, 2})
}

func TestSQLPoolString(t *testing.T) {
	testPoolFIFO[string](t, newTestSQLPool[string](t), []string{"c", "a", "b"})
}

func TestSQLPoolConcurrentPop(t *testing.T) {
	ctx := context.Background()
	p := newTestSQLPool[int64](t)

	const total = 30
	for i := int64(1); i <= total; i++ {
		if err := p.Push(ctx, i); err != nil {
			t.Fatalf("Push failed: %v", err)
		}
	}

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen = make(map[int64]bool)
	)

	for w := 0; w < 5; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				v, err := p.Pop(ctx)
				if errors.Is(err, ErrPoolEmpty) {
					return
				}
				if err != nil {
					t.Errorf("Pop failed: %v", err)
					return
				}
				mu.Lock()
				if seen[v] {
					t.Errorf("Duplicate ID %d", v)
				}
				seen[v] = true
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if len(seen) != total {
		t.Fatalf("Expected %d IDs, got %d", total, len(seen))
	}
}

func TestProxyProviderWithSQLPool(t *testing.T) {
	ctx := context.Background()

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider: &mockInt64Provider{},
		Pool:     newTestSQLPool[int64](t),
		PoolSize: 4,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	if n := mustLen(t, p); n != 4 {
		t.Fatalf("Expected 4 pooled IDs, got %d", n)
	}

	v, err := p.NewId(ctx)
	if err != nil || v != 1 {
		t.Fatalf("Expected ID 1, got %d (%v)", v, err)
	}
}

func mustMemoryPool[T Id](t *testing.T) *MemoryPool[T] {
	t.Helper()

	p, err := NewMemoryPool[T](context.Background(), "memory://")

	if err != nil {
		t.Fatalf("Failed to create memory pool: %v", err)
	}

	return p
}
