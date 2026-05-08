package db

import (
	"bytes"
	"context"
	"testing"

	"log/slog"
)

func TestNewOwnedStoreGormConfigKeepsDefaultsWithoutLogger(t *testing.T) {
	config := newOwnedStoreGormConfig(OwnedStoreGormOptions{})
	if !config.TranslateError {
		t.Fatalf("expected TranslateError to remain enabled")
	}
	if config.Logger != nil {
		t.Fatalf("expected logger to remain unset when no custom logger is provided")
	}
}

func TestNewOwnedStoreGormConfigAppliesCustomLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	config := newOwnedStoreGormConfig(OwnedStoreGormOptions{Logger: logger})
	if !config.TranslateError {
		t.Fatalf("expected TranslateError to remain enabled")
	}
	if config.Logger == nil {
		t.Fatalf("expected custom gorm logger adapter to be applied")
	}
}

func TestModuleLoggerUsesProvidedSlogLogger(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buffer, &slog.HandlerOptions{Level: slog.LevelDebug}))

	module := newModuleLogger(logger)
	module.DebugContext(context.Background(), "module debug log", "component", "db")

	if buffer.Len() == 0 {
		t.Fatalf("expected module logger to write through the provided slog logger")
	}
}
