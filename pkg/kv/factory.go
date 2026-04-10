// Package kv provides a key-value storage interface and implementation
package kv

import (
	"github.com/mamamiyear/treestore/internal/db"
	"github.com/mamamiyear/treestore/pkg/kv/types"

	"gorm.io/gorm"
)

// NewSQLiteStore creates a new SQLite-based KV store
// dbPath is the path to the SQLite database file
// This function provides a convenient way for users to create a KV store
// without directly importing the internal/db package
func NewSQLiteStore(dbPath string) (types.Store, error) {
	return db.NewSQLiteStore(dbPath)
}

func NewGormStore(gormDB *gorm.DB, namespace string) (types.Store, error) {
	return db.NewGormStore(gormDB, namespace)
}
