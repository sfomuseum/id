package id

import (
	"context"
	"sync"
	"testing"
)

func TestSnowflakeProvider(t *testing.T) {

	ctx := context.Background()

	p, err := NewInt64Provider(ctx, "snowflake://?node=7")

	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	const workers, each = 8, 500

	var (
		mu   sync.Mutex
		seen = make(map[int64]bool)
		wg   sync.WaitGroup
	)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				v, err := p.NewId(ctx)
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				if v <= 0 || seen[v] {
					t.Errorf("bad or duplicate ID %d", v)
				}
				seen[v] = true
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if len(seen) != workers*each {
		t.Fatalf("expected %d unique IDs, got %d", workers*each, len(seen))
	}
}

func TestSnowflakeProviderInvalid(t *testing.T) {
	ctx := context.Background()

	for _, uri := range []string{"snowflake://?node=5000", "snowflake://?node=-1", "snowflake://?node=x"} {
		if _, err := NewInt64Provider(ctx, uri); err == nil {
			t.Errorf("%s: expected error", uri)
		}
	}
}
