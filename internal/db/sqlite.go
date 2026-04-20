package db

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SQLiteStore wraps GormStore and owns the SQLite connection it opens.
type SQLiteStore struct {
	*GormStore
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	return NewSQLiteStoreWithOptions(dbPath, StoreConcurrencyOptions{})
}

// NewSQLiteStoreWithOptions creates a SQLite-backed store with per-instance
// concurrency settings.
func NewSQLiteStoreWithOptions(dbPath string, options StoreConcurrencyOptions) (*SQLiteStore, error) {
	store, err := openOwnedGormStoreWithOptions(defaultNamespace, options, func() (*gorm.DB, error) {
		gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{TranslateError: true})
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
