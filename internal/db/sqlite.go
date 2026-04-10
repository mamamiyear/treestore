package db

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type SQLiteStore struct {
	*GormStore
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	store, err := NewGormStore(gormDB, defaultNamespace)
	if err != nil {
		return nil, err
	}

	return &SQLiteStore{GormStore: store}, nil
}

// Close closes the store state first, then releases the SQLite connection that
// is created and owned by SQLiteStore itself.
func (s *SQLiteStore) Close() error {
	if s == nil || s.GormStore == nil {
		return nil
	}
	if s.closed.Load() {
		return nil
	}
	if err := s.GormStore.Close(); err != nil {
		return err
	}
	if s.sqlDB == nil {
		return nil
	}
	return s.sqlDB.Close()
}
