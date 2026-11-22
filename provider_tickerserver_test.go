package id

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestTicketServer(t *testing.T) *TicketServerProvider {
	t.Helper()
	return newTestTicketServerWithRange(t, 0, 0)
}

func newTestTicketServerWithRange(t *testing.T, start, inc int64) *TicketServerProvider {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE Tickets64 (id INTEGER PRIMARY KEY AUTOINCREMENT, stub TEXT NOT NULL UNIQUE)`)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	p, err := NewTicketServerProvider(&TicketServerProviderOptions{DB: db, StartID: start, Increment: inc})
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	return p
}

func TestTicketServerProviderSequential(t *testing.T) {
	ctx := context.Background()
	p := newTestTicketServer(t)

	var last int64
	for i := 0; i < 5; i++ {
		v, err := p.NewId(ctx)
		if err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
		if v <= last {
			t.Fatalf("Expected increasing IDs, got %d after %d", v, last)
		}
		last = v
	}
}

func TestTicketServerProviderConcurrent(t *testing.T) {
	ctx := context.Background()
	p := newTestTicketServer(t)

	var mu sync.Mutex
	var wg sync.WaitGroup
	seen := map[int64]bool{}

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := p.NewId(ctx)
			if err != nil {
				t.Errorf("NewId failed: %v", err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if seen[v] {
				t.Errorf("Duplicate ID %d", v)
			}
			seen[v] = true
		}()
	}
	wg.Wait()
}

func TestTicketServerProviderStartAndIncrement(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		start, inc int64
		want       []int64
	}{
		{0, 0, []int64{1, 2, 3}},
		{1000, 0, []int64{1000, 1001, 1002}},
		{2, 2, []int64{2, 4, 6}},
		{1, 2, []int64{1, 3, 5}},
	} {
		t.Run(fmt.Sprintf("start%d_inc%d", tc.start, tc.inc), func(t *testing.T) {
			p := newTestTicketServerWithRange(t, tc.start, tc.inc)

			for _, w := range tc.want {
				v, err := p.NewId(ctx)
				if err != nil || v != w {
					t.Fatalf("expected %d, got %d (%v)", w, v, err)
				}
			}
		})
	}
}

func TestTicketServerProviderInvalidRange(t *testing.T) {
	db, _ := sql.Open("sqlite", "file:badrange?mode=memory")
	defer db.Close()

	if _, err := NewTicketServerProvider(&TicketServerProviderOptions{DB: db, StartID: -1}); err == nil {
		t.Fatal("Expected error for negative start ID")
	}
	if _, err := NewTicketServerProvider(&TicketServerProviderOptions{DB: db, Increment: -1}); err == nil {
		t.Fatal("Expected error for negative increment")
	}
}

func TestTicketServerProviderOptions(t *testing.T) {
	if _, err := NewTicketServerProvider(nil); err == nil {
		t.Fatal("Expected error for nil options")
	}

	db, _ := sql.Open("sqlite", "file:badtable?mode=memory")
	defer db.Close()

	if _, err := NewTicketServerProvider(&TicketServerProviderOptions{DB: db, Table: "x; DROP"}); err == nil {
		t.Fatal("Expected error for invalid table name")
	}
}

func TestProxyProviderTicketServer(t *testing.T) {
	ctx := context.Background()

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[int64]{
		Provider: newTestTicketServer(t),
		PoolSize: 4,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	if _, err := p.NewId(ctx); err != nil {
		t.Fatalf("NewId failed: %v", err)
	}
}
