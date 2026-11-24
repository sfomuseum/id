package id

import (
	"context"
	"encoding/base32"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/aaronland/go-string/random"
)

func TestRandomStringProviderDefaults(t *testing.T) {
	ctx := context.Background()
	p := NewRandomStringProviderWithOptions(random.DefaultOptions())
	defer p.Close()

	seen := map[string]bool{}

	for i := 0; i < 50; i++ {
		s, err := p.NewId(ctx)
		if err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
		if s == "" || len(s) > random.DefaultOptions().Length {
			t.Fatalf("Unexpected length %d for %q", len(s), s)
		}
		if seen[s] {
			t.Fatalf("Duplicate ID %q", s)
		}
		seen[s] = true
	}
}

func TestRandomStringProviderAlphaNumeric(t *testing.T) {
	ctx := context.Background()

	opts := random.DefaultOptions()
	opts.AlphaNumeric = true
	opts.Length = 40

	p := NewRandomStringProviderWithOptions(opts)

	for i := 0; i < 20; i++ {
		s, err := p.NewId(ctx)
		if err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
		if len(s) != opts.Length {
			t.Fatalf("Expected length %d, got %d (%q)", opts.Length, len(s), s)
		}
		for _, r := range s {
			if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
				t.Fatalf("Non alphanumeric rune %q in %q", r, s)
			}
		}
	}
}

func TestRandomStringProviderASCII(t *testing.T) {
	ctx := context.Background()

	opts := random.DefaultOptions()
	opts.ASCII = true

	p := NewRandomStringProviderWithOptions(opts)

	for i := 0; i < 20; i++ {
		s, err := p.NewId(ctx)
		if err != nil {
			t.Fatalf("NewId failed: %v", err)
		}
		for _, r := range s {
			if r > 127 {
				t.Fatalf("Non ASCII rune %q in %q", r, s)
			}
		}
		if !utf8.ValidString(s) {
			t.Fatalf("Invalid UTF-8 in %q", s)
		}
	}
}

func TestRandomStringProviderBase32(t *testing.T) {
	ctx := context.Background()

	opts := random.DefaultOptions()
	opts.Base32 = true

	p := NewRandomStringProviderWithOptions(opts)

	s, err := p.NewId(ctx)
	if err != nil {
		t.Fatalf("NewId failed: %v", err)
	}
	if _, err := base32.StdEncoding.DecodeString(s); err != nil {
		t.Fatalf("Expected base32 string, got %q: %v", s, err)
	}
}

func TestRandomStringProviderFromString(t *testing.T) {
	ctx := context.Background()

	opts := random.DefaultOptions()
	opts.AlphaNumeric = true

	p := NewRandomStringProviderWithOptions(opts)

	s, err := p.NewId(ctx)
	if err != nil {
		t.Fatalf("NewId failed: %v", err)
	}

	parsed, err := FromString[string](AsString(s))
	if err != nil || parsed != s {
		t.Fatalf("Round trip failed: %q vs %q (%v)", parsed, s, err)
	}
}

func TestRandomStringProviderConcurrent(t *testing.T) {
	ctx := context.Background()
	p := NewRandomStringProviderWithOptions(random.DefaultOptions())

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if _, err := p.NewId(ctx); err != nil {
					t.Errorf("NewId failed: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRandomStringProviderNilOptions(t *testing.T) {
	s, err := NewRandomStringProviderWithOptions(nil).NewId(context.Background())
	if err != nil || s == "" {
		t.Fatalf("Expected default options to be used, got %q, %v", s, err)
	}
}

func TestProxyProviderRandomString(t *testing.T) {
	ctx := context.Background()

	opts := random.DefaultOptions()
	opts.AlphaNumeric = true

	p, err := NewProxyProvider(ctx, &ProxyProviderOptions[string]{
		Provider: NewRandomStringProviderWithOptions(opts),
		PoolSize: 4,
	})
	if err != nil {
		t.Fatalf("Failed to create proxy provider: %v", err)
	}
	defer p.Close()

	if s, err := p.NewId(ctx); err != nil || s == "" {
		t.Fatalf("NewId failed: %q, %v", s, err)
	}
}
