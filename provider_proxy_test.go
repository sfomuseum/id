package id

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func mustLen[T Id](t *testing.T, p *ProxyProvider[T]) int {
	t.Helper()

	n, err := p.Len(context.Background())
	if err != nil {
		t.Fatalf("Failed to get pool length: %v", err)
	}
	return n
}

type mockInt64Provider struct {
	counter atomic.Int64
	err     error
	mu      sync.Mutex
	delay   time.Duration
}

func (m *mockInt64Provider) setError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
}

func (m *mockInt64Provider) NewId(ctx context.Context) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	m.mu.Lock()
	delay := m.delay
	err := m.err
	m.mu.Unlock()

	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}

	if err != nil {
		return 0, err
	}

	return m.counter.Add(1), nil
}

type mockStringProvider struct {
	counter atomic.Int64
}

func (m *mockInt64Provider) Close() error  { return nil }
func (m *mockStringProvider) Close() error { return nil }

func (m *mockStringProvider) NewId(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf("id-%d", m.counter.Add(1)), nil
}

func TestProxyProviderInt64(t *testing.T) {
	ctx := context.Background()
	src := &mockInt64Provider{}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    src,
		PoolSize:    5,
		MinPoolSize: 2,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	if mustLen(t, p) != 5 {
		t.Fatalf("Expected initial pool size 5, got %d", mustLen(t, p))
	}

	seen := make(map[int64]bool)
	for i := 0; i < 12; i++ {
		v, err := p.NewId(ctx)
		if err != nil {
			t.Fatalf("NewId failed at iteration %d: %v", i, err)
		}
		if seen[v] {
			t.Fatalf("Duplicate ID returned: %d", v)
		}
		seen[v] = true
	}
}

func TestProxyProviderString(t *testing.T) {
	ctx := context.Background()
	src := &mockStringProvider{}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[string]{
		Provider: src,
		PoolSize: 4,
	})
	if err != nil {
		t.Fatalf("Failed to create string proxy provider: %v", err)
	}
	defer p.Close()

	v, err := p.NewId(ctx)
	if err != nil {
		t.Fatalf("NewId failed: %v", err)
	}
	if v != "id-1" {
		t.Fatalf("Expected id-1, got %q", v)
	}
}

func TestProxyProviderRefresh(t *testing.T) {
	ctx := context.Background()
	src := &mockInt64Provider{}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    src,
		PoolSize:    6,
		MinPoolSize: 1,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	// Draw 3 IDs (pool drops to 3, above MinPoolSize of 1 so no async refresh yet)
	for i := 0; i < 3; i++ {
		if _, err := p.NewId(ctx); err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
	}

	if mustLen(t, p) != 3 {
		t.Fatalf("Expected pool length 3, got %d", mustLen(t, p))
	}

	if err := p.Refresh(ctx); err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}

	if mustLen(t, p) != 6 {
		t.Fatalf("Expected pool length 6 after Refresh, got %d", mustLen(t, p))
	}
}

func TestProxyProviderConcurrent(t *testing.T) {
	ctx := context.Background()
	src := &mockInt64Provider{delay: time.Millisecond}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    src,
		PoolSize:    8,
		MinPoolSize: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	const workers = 10
	const perWorker = 10

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen = make(map[int64]bool, workers*perWorker)
	)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				v, err := p.NewId(ctx)
				if err != nil {
					t.Errorf("NewId failed: %v", err)
					return
				}
				mu.Lock()
				if seen[v] {
					t.Errorf("Duplicate ID: %d", v)
				}
				seen[v] = true
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if len(seen) != workers*perWorker {
		t.Fatalf("Expected %d unique IDs, got %d", workers*perWorker, len(seen))
	}
}

func TestProxyProviderErrorsAndClose(t *testing.T) {
	ctx := context.Background()

	if _, err := NewProxyProvider[int64](ctx, nil); err == nil {
		t.Fatalf("Expected error for nil options")
	}

	if _, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{}); err == nil {
		t.Fatalf("Expected error for nil source provider")
	}

	src := &mockInt64Provider{}
	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    src,
		PoolSize:    2,
		MinPoolSize: 1,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}

	// Simulate source failure after pool is populated; existing pooled IDs should still work
	srcErr := errors.New("upstream unavailable")
	src.setError(srcErr)

	for i := 0; i < 2; i++ {
		if _, err := p.NewId(ctx); err != nil {
			t.Fatalf("Expected pooled ID to succeed despite source error: %v", err)
		}
	}

	// Pool is now empty and source is failing
	if _, err := p.NewId(ctx); !errors.Is(err, srcErr) {
		t.Fatalf("Expected upstream error, got %v", err)
	}

	if err := p.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	if _, err := p.NewId(ctx); !errors.Is(err, ErrProxyProviderClosed) {
		t.Fatalf("Expected ErrProxyProviderClosed after Close, got %v", err)
	}

	if err := p.Refresh(ctx); !errors.Is(err, ErrProxyProviderClosed) {
		t.Fatalf("Expected ErrProxyProviderClosed on Refresh after Close, got %v", err)
	}
}

func TestNewPooledProvider(t *testing.T) {
	ctx := context.Background()

	p, err := NewPooledProvider[string](ctx, "uuid://", "memory://")

	if err != nil {
		t.Fatal(err)
	}

	defer p.Close()

	if _, ok := p.(*ProxyProvider[string]); !ok {
		t.Errorf("expected ProxyProvider, got %T", p)
	}

	if _, err := p.NewId(ctx); err != nil {
		t.Fatal(err)
	}

	p2, err := NewPooledProvider[int64](ctx, "snowflake://", "")

	if err != nil {
		t.Fatal(err)
	}

	if _, ok := p2.(*SnowflakeProvider); !ok {
		t.Errorf("expected SnowflakeProvider, got %T", p2)
	}

	if _, err := NewPooledProvider[int64](ctx, "snowflake://", "bogus://"); err == nil {
		t.Error("expected unknown pool scheme error")
	}
}

// closeSpyPool wraps a Pool and counts calls to Close.
type closeSpyPool[T Id] struct {
	Pool[T]
	closed atomic.Int32
}

func (p *closeSpyPool[T]) Close() error {
	p.closed.Add(1)
	return p.Pool.Close()
}

func TestProxyProviderCloseTwice(t *testing.T) {
	ctx := context.Background()

	spy := &closeSpyPool[int64]{Pool: mustMemoryPool[int64](t)}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    &mockInt64Provider{},
		Pool:        spy,
		PoolSize:    4,
		MinPoolSize: 1,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}

	for i := 0; i < 3; i++ {
		if err := p.Close(); err != nil {
			t.Fatalf("Close %d failed: %v", i+1, err)
		}
	}

	if n := spy.closed.Load(); n != 1 {
		t.Errorf("Expected pool to be closed once, got %d", n)
	}
}

func TestProxyProviderCloseConcurrent(t *testing.T) {
	ctx := context.Background()

	spy := &closeSpyPool[int64]{Pool: mustMemoryPool[int64](t)}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    &mockInt64Provider{delay: time.Millisecond},
		Pool:        spy,
		PoolSize:    8,
		MinPoolSize: 4,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}

	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_, err := p.NewId(ctx)
				if err != nil && !errors.Is(err, ErrProxyProviderClosed) {
					t.Errorf("Unexpected NewId error: %v", err)
					return
				}
				err = p.Refresh(ctx)
				if err != nil && !errors.Is(err, ErrProxyProviderClosed) {
					t.Errorf("Unexpected Refresh error: %v", err)
					return
				}
			}
		}()
	}

	time.Sleep(5 * time.Millisecond)

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.Close(); err != nil {
				t.Errorf("Close failed: %v", err)
			}
		}()
	}

	wg.Wait()

	if n := spy.closed.Load(); n != 1 {
		t.Errorf("Expected pool to be closed once, got %d", n)
	}

	if _, err := p.NewId(ctx); !errors.Is(err, ErrProxyProviderClosed) {
		t.Errorf("Expected ErrProxyProviderClosed after Close, got %v", err)
	}
}

func TestProxyProviderCloseStopsRefresh(t *testing.T) {
	ctx := context.Background()

	before := runtime.NumGoroutine()

	src := &mockInt64Provider{delay: time.Millisecond}

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider:    src,
		PoolSize:    4,
		MinPoolSize: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}

	// Drain below the threshold so background refreshes are started.
	for i := 0; i < 4; i++ {
		if _, err := p.NewId(ctx); err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
	}

	if err := p.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Close waits for refreshers, so the source must be quiescent afterwards.
	count := src.counter.Load()
	time.Sleep(20 * time.Millisecond)

	if src.counter.Load() != count {
		t.Errorf("Source was still being called after Close")
	}

	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}

	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("Expected at most %d goroutines after Close, got %d", before, n)
	}
}
