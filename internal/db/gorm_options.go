package db

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"errors"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// OwnedStoreGormOptions captures gorm-layer options that only apply when the
// store itself creates the gorm.DB instance. This keeps externally managed
// gorm.DB initialization separate from internal driver-backed initialization.
type OwnedStoreGormOptions struct {
	Logger *slog.Logger
}

// newOwnedStoreGormConfig keeps the default GORM behavior centralized for all
// internally opened stores while allowing callers to override the logger only
// when they explicitly provide one.
func newOwnedStoreGormConfig(options OwnedStoreGormOptions) *gorm.Config {
	config := &gorm.Config{TranslateError: true}
	if options.Logger != nil {
		config.Logger = newSlogGormLogger(options.Logger)
	}
	return config
}

// moduleLogger keeps the module's own logging dependency aligned with the same
// slog.Logger instance that is adapted for GORM.
type moduleLogger struct {
	base *slog.Logger
}

func newModuleLogger(logger *slog.Logger) moduleLogger {
	return moduleLogger{base: logger}
}

func (l moduleLogger) DebugContext(ctx context.Context, msg string, args ...any) {
	if l.base != nil {
		l.base.DebugContext(normalizeContext(ctx), msg, args...)
	}
}

type slogGormLogger struct {
	base                 *slog.Logger
	level                gormlogger.LogLevel
	slowThreshold        time.Duration
	ignoreRecordNotFound bool
}

func newSlogGormLogger(logger *slog.Logger) gormlogger.Interface {
	return slogGormLogger{
		base:                 logger,
		level:                gormlogger.Warn,
		slowThreshold:        200 * time.Millisecond,
		ignoreRecordNotFound: true,
	}
}

func (l slogGormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	l.level = level
	return l
}

func (l slogGormLogger) Info(ctx context.Context, msg string, data ...any) {
	if l.base == nil || l.level < gormlogger.Info {
		return
	}
	l.base.InfoContext(normalizeContext(ctx), fmt.Sprintf(msg, data...))
}

func (l slogGormLogger) Warn(ctx context.Context, msg string, data ...any) {
	if l.base == nil || l.level < gormlogger.Warn {
		return
	}
	l.base.WarnContext(normalizeContext(ctx), fmt.Sprintf(msg, data...))
}

func (l slogGormLogger) Error(ctx context.Context, msg string, data ...any) {
	if l.base == nil || l.level < gormlogger.Error {
		return
	}
	l.base.ErrorContext(normalizeContext(ctx), fmt.Sprintf(msg, data...))
}

func (l slogGormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.base == nil || l.level == gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()
	ctx = normalizeContext(ctx)
	attrs := []any{
		"elapsed", elapsed,
		"rows", rows,
		"sql", sql,
	}

	switch {
	case err != nil && l.level >= gormlogger.Error && (!l.ignoreRecordNotFound || !errors.Is(err, gorm.ErrRecordNotFound)):
		l.base.ErrorContext(ctx, "gorm query failed", append(attrs, "error", err)...)
	case l.slowThreshold > 0 && elapsed > l.slowThreshold && l.level >= gormlogger.Warn:
		l.base.WarnContext(ctx, "gorm slow query", append(attrs, "slow_threshold", l.slowThreshold)...)
	case l.level >= gormlogger.Info:
		l.base.DebugContext(ctx, "gorm query", attrs...)
	}
}
