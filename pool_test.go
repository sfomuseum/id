package id

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestSQLPool[T Id](t *testing.T) *SQLPool[T] {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	// A single connection avoids in-memory database lock contention.
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE id_pool (seq INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL UNIQUE)`)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	p, err := NewSQLPool[T](&SQLPoolOptions{DB: db})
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
	testPoolFIFO[int64](t, NewMemoryPool[int64](), []int64{3, 1, 2})
	testPoolFIFO[string](t, NewMemoryPool[string](), []string{"c", "a", "b"})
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

func TestSQLPoolInvalidOptions(t *testing.T) {
	if _, err := NewSQLPool[int64](nil); err == nil {
		t.Fatalf("Expected error for nil options")
	}

	if _, err := NewSQLPool[int64](&SQLPoolOptions{DB: &sql.DB{}, Table: "x; DROP TABLE y"}); err == nil {
		t.Fatalf("Expected error for invalid table name")
	}
}

func TestProxyProviderWithSQLPool(t *testing.T) {
	ctx := context.Background()

	p, err := NewProxyProviderWithOptions(ctx, &ProxyProviderOptions[int64]{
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
