// Package kv provides a key-value storage interface and implementation
package kv

import (
	"github.com/mamamiyear/treestore/internal/db"
	"github.com/mamamiyear/treestore/pkg/kv/types"

	"gorm.io/gorm"
)

// MySQLConfig supports creating a store from either a full DSN or discrete
// connection fields. Namespace is optional and falls back to the store default.
type MySQLConfig struct {
	DSN       string
	Addr      string
	Port      int
	Database  string
	Username  string
	Password  string
	Params    map[string]string
	Namespace string
}

// PostgresConfig supports creating a store from either a full DSN or discrete
// connection fields. Namespace is optional and falls back to the store default.
type PostgresConfig struct {
	DSN       string
	Addr      string
	Port      int
	Database  string
	Username  string
	Password  string
	Params    map[string]string
	Namespace string
}

// NewSQLiteStore creates a new SQLite-based KV store
// dbPath is the path to the SQLite database file
// This function provides a convenient way for users to create a KV store
// without directly importing the internal/db package
func NewSQLiteStore(dbPath string) (types.Store, error) {
	return db.NewSQLiteStore(dbPath)
}

// NewMySQLStore creates a MySQL-backed KV store with either a DSN or discrete
// connection fields.
func NewMySQLStore(config MySQLConfig) (types.Store, error) {
	return db.NewMySQLStore(db.MySQLConfig{
		DSN:       config.DSN,
		Addr:      config.Addr,
		Port:      config.Port,
		Database:  config.Database,
		Username:  config.Username,
		Password:  config.Password,
		Params:    config.Params,
		Namespace: config.Namespace,
	})
}

// NewPostgresStore creates a PostgreSQL-backed KV store with either a DSN or
// discrete connection fields.
func NewPostgresStore(config PostgresConfig) (types.Store, error) {
	return db.NewPostgresStore(db.PostgresConfig{
		DSN:       config.DSN,
		Addr:      config.Addr,
		Port:      config.Port,
		Database:  config.Database,
		Username:  config.Username,
		Password:  config.Password,
		Params:    config.Params,
		Namespace: config.Namespace,
	})
}

func NewGormStore(gormDB *gorm.DB, namespace string) (types.Store, error) {
	return db.NewGormStore(gormDB, namespace)
}
