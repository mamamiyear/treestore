package db

import (
	"fmt"
	"log/slog"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SQLiteStore wraps GormStore and owns the SQLite connection it opens.
type SQLiteStore struct {
	*GormStore
}

// SQLiteConfig groups the options used when the store creates the underlying
// SQLite-backed gorm.DB itself. Logger is optional and only affects this owned
// initialization path.
type SQLiteConfig struct {
	Path        string
	Concurrency StoreConcurrencyOptions
	Logger      *slog.Logger
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	return NewSQLiteStoreWithConfig(SQLiteConfig{Path: dbPath})
}

// NewSQLiteStoreWithOptions creates a SQLite-backed store with per-instance
// concurrency settings.
func NewSQLiteStoreWithOptions(dbPath string, options StoreConcurrencyOptions) (*SQLiteStore, error) {
	return NewSQLiteStoreWithConfig(SQLiteConfig{
		Path:        dbPath,
		Concurrency: options,
	})
}

// NewSQLiteStoreWithConfig creates a SQLite-backed store with owned gorm
// initialization options such as concurrency and an optional logger.
func NewSQLiteStoreWithConfig(config SQLiteConfig) (*SQLiteStore, error) {
	store, err := openOwnedGormStoreWithOptions(defaultNamespace, config.Concurrency, config.Logger, func() (*gorm.DB, error) {
		gormDB, err := gorm.Open(sqlite.Open(config.Path), newOwnedStoreGormConfig(OwnedStoreGormOptions{
			Logger: config.Logger,
		}))
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
		return gormDB, nil
	})
	if err != nil {
		return nil, err
	}

	return &SQLiteStore{GormStore: store}, nil
}

// Close closes the store state first, then releases the SQLite connection that
// is created and owned by SQLiteStore itself.
func (s *SQLiteStore) Close() error {
	if s == nil {
		return nil
	}
	return closeOwnedGormStore(s.GormStore)
}
