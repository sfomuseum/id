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

// testPoolContract exercises behaviour that every Pool implementation must share.
func testPoolContract[T Id](t *testing.T, newPool func(t *testing.T) Pool[T], values []T) {
	t.Helper()

	t.Run("fifo", func(t *testing.T) {
		p := newPool(t)
		defer p.Close()

		testPoolFIFO(t, p, values)
	})

	t.Run("len tracks push and pop", func(t *testing.T) {
		ctx := context.Background()

		p := newPool(t)
		defer p.Close()

		for i, v := range values {
			if err := p.Push(ctx, v); err != nil {
				t.Fatalf("Push failed: %v", err)
			}

			n, err := p.Len(ctx)
			if err != nil || n != i+1 {
				t.Fatalf("Expected length %d after push, got %d (%v)", i+1, n, err)
			}
		}

		for i := range values {
			if _, err := p.Pop(ctx); err != nil {
				t.Fatalf("Pop failed: %v", err)
			}

			n, err := p.Len(ctx)
			if err != nil || n != len(values)-i-1 {
				t.Fatalf("Expected length %d after pop, got %d (%v)", len(values)-i-1, n, err)
			}
		}
	})

	t.Run("reuse after drain", func(t *testing.T) {
		ctx := context.Background()

		p := newPool(t)
		defer p.Close()

		testPoolFIFO(t, p, values)

		if err := p.Push(ctx, values[0]); err != nil {
			t.Fatalf("Push after drain failed: %v", err)
		}

		v, err := p.Pop(ctx)
		if err != nil || v != values[0] {
			t.Fatalf("Expected %v, got %v (%v)", values[0], v, err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		p := newPool(t)
		defer p.Close()

		if err := p.Push(context.Background(), values[0]); err != nil {
			t.Fatalf("Push failed: %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if err := p.Push(ctx, values[1]); err == nil {
			t.Errorf("Expected Push to fail with cancelled context")
		}

		if _, err := p.Pop(ctx); err == nil {
			t.Errorf("Expected Pop to fail with cancelled context")
		}

		// A failed Pop must not consume the ID.
		n, err := p.Len(context.Background())
		if err != nil || n != 1 {
			t.Errorf("Expected length 1 after cancelled operations, got %d (%v)", n, err)
		}
	})
}

func TestPoolContract(t *testing.T) {

	int64_values := []int64{3, 1, 2, 100}
	string_values := []string{"c", "a", "b", "zzz"}

	newMemoryInt64 := func(t *testing.T) Pool[int64] { return mustMemoryPool[int64](t) }
	newMemoryString := func(t *testing.T) Pool[string] { return mustMemoryPool[string](t) }
	newSQLInt64 := func(t *testing.T) Pool[int64] { return newTestSQLPool[int64](t) }
	newSQLString := func(t *testing.T) Pool[string] { return newTestSQLPool[string](t) }

	t.Run("memory int64", func(t *testing.T) { testPoolContract(t, newMemoryInt64, int64_values) })
	t.Run("memory string", func(t *testing.T) { testPoolContract(t, newMemoryString, string_values) })
	t.Run("sql int64", func(t *testing.T) { testPoolContract(t, newSQLInt64, int64_values) })
	t.Run("sql string", func(t *testing.T) { testPoolContract(t, newSQLString, string_values) })
}
