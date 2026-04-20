package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mamamiyear/treestore/pkg/kv/types"
)

func TestNormalizeStoreConcurrencyOptions(t *testing.T) {
	options := normalizeStoreConcurrencyOptions(StoreConcurrencyOptions{})
	if options.ReadConcurrency != defaultReadConcurrency {
		t.Fatalf("expected default read concurrency %d, got %d", defaultReadConcurrency, options.ReadConcurrency)
	}
	if options.WriteConcurrency != defaultWriteConcurrency {
		t.Fatalf("expected default write concurrency %d, got %d", defaultWriteConcurrency, options.WriteConcurrency)
	}
}

func TestNewOperationLimiterCanBeDisabledExplicitly(t *testing.T) {
	limiter := newOperationLimiter(1, true)
	if !limiter.disabled {
		t.Fatalf("expected limiter to be disabled explicitly")
	}
	if err := limiter.acquire(context.Background()); err != nil {
		t.Fatalf("acquire disabled limiter: %v", err)
	}
	limiter.release()
}

func TestOperationLimiterRespectsContextCancellation(t *testing.T) {
	limiter := newOperationLimiter(1, false)
	if err := limiter.acquire(context.Background()); err != nil {
		t.Fatalf("acquire first permit: %v", err)
	}
	defer limiter.release()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := limiter.acquire(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	if time.Since(start) < 15*time.Millisecond {
		t.Fatalf("acquire returned before waiting for context cancellation")
	}
}

func TestWithLimiterReturnsStoreClosedAfterClose(t *testing.T) {
	store := &GormStore{
		readLimiter:  newOperationLimiter(1, false),
		writeLimiter: newOperationLimiter(1, false),
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	err := store.withReadLimit(context.Background(), func() error {
		t.Fatalf("read function should not run after close")
		return nil
	})
	if !errors.Is(err, types.ErrStoreClosed) {
		t.Fatalf("expected ErrStoreClosed, got %v", err)
	}
}
