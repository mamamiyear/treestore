package db

import "context"

const (
	defaultReadConcurrency  = 64
	defaultWriteConcurrency = 16
)

// StoreConcurrencyOptions defines per-store read and write concurrency limits.
// Zero or negative values fall back to the package defaults. DisableLimiting
// can be used to bypass both read and write throttling explicitly.
type StoreConcurrencyOptions struct {
	ReadConcurrency  int
	WriteConcurrency int
	DisableLimiting  bool
}

// operationLimiter uses permits to bound concurrent operations of the same kind.
// It is intentionally lightweight so every store instance can maintain its own
// independent read/write limits without extra goroutine management.
type operationLimiter struct {
	permits  chan struct{}
	disabled bool
}

func newOperationLimiter(limit int, disabled bool) *operationLimiter {
	if limit <= 0 {
		limit = 1
	}
	if disabled {
		return &operationLimiter{disabled: true}
	}
	return &operationLimiter{
		permits: make(chan struct{}, limit),
	}
}

func (l *operationLimiter) acquire(ctx context.Context) error {
	if l.disabled {
		return nil
	}
	ctx = normalizeContext(ctx)
	select {
	case l.permits <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *operationLimiter) release() {
	if l.disabled {
		return
	}
	<-l.permits
}

func normalizeStoreConcurrencyOptions(options StoreConcurrencyOptions) StoreConcurrencyOptions {
	if options.ReadConcurrency <= 0 {
		options.ReadConcurrency = defaultReadConcurrency
	}
	if options.WriteConcurrency <= 0 {
		options.WriteConcurrency = defaultWriteConcurrency
	}
	return options
}

func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
