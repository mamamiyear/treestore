// Package kv provides a key-value storage interface and implementation
package kv

import (
	"github.com/mamamiyear/treestore/internal/db"
	"github.com/mamamiyear/treestore/pkg/kv/types"

	"gorm.io/gorm"
)

// StoreConcurrencyOptions defines per-store read and write concurrency limits.
// Zero or negative values fall back to the store defaults. DisableLimiting can
// be used to bypass both read and write throttling explicitly.
type StoreConcurrencyOptions struct {
	ReadConcurrency  int
	WriteConcurrency int
	DisableLimiting  bool
}

// MySQLConfig supports creating a store from either a full DSN or discrete
// connection fields. Namespace is optional and falls back to the store default.
type MySQLConfig struct {
	DSN         string
	Addr        string
	Port        int
	Database    string
	Username    string
	Password    string
	Params      map[string]string
	Namespace   string
	Concurrency StoreConcurrencyOptions
}

// PostgresConfig supports creating a store from either a full DSN or discrete
// connection fields. Namespace is optional and falls back to the store default.
type PostgresConfig struct {
	DSN         string
	Addr        string
	Port        int
	Database    string
	Username    string
	Password    string
	Params      map[string]string
	Namespace   string
	Concurrency StoreConcurrencyOptions
}

// NewSQLiteStore creates a new SQLite-based KV store
// dbPath is the path to the SQLite database file
// This function provides a convenient way for users to create a KV store
// without directly importing the internal/db package
func NewSQLiteStore(dbPath string) (types.Store, error) {
	return db.NewSQLiteStore(dbPath)
}

// NewSQLiteStoreWithOptions creates a SQLite-backed KV store with per-instance
// read/write concurrency limits.
func NewSQLiteStoreWithOptions(dbPath string, options StoreConcurrencyOptions) (types.Store, error) {
	return db.NewSQLiteStoreWithOptions(dbPath, db.StoreConcurrencyOptions{
		ReadConcurrency:  options.ReadConcurrency,
		WriteConcurrency: options.WriteConcurrency,
		DisableLimiting:  options.DisableLimiting,
	})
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
		Concurrency: db.StoreConcurrencyOptions{
			ReadConcurrency:  config.Concurrency.ReadConcurrency,
			WriteConcurrency: config.Concurrency.WriteConcurrency,
			DisableLimiting:  config.Concurrency.DisableLimiting,
		},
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
		Concurrency: db.StoreConcurrencyOptions{
			ReadConcurrency:  config.Concurrency.ReadConcurrency,
			WriteConcurrency: config.Concurrency.WriteConcurrency,
			DisableLimiting:  config.Concurrency.DisableLimiting,
		},
	})
}

func NewGormStore(gormDB *gorm.DB, namespace string) (types.Store, error) {
	return db.NewGormStore(gormDB, namespace)
}

// NewGormStoreWithOptions creates a store using an externally managed gorm.DB
// with per-instance read/write concurrency limits.
func NewGormStoreWithOptions(gormDB *gorm.DB, namespace string, options StoreConcurrencyOptions) (types.Store, error) {
	return db.NewGormStoreWithOptions(gormDB, namespace, db.StoreConcurrencyOptions{
		ReadConcurrency:  options.ReadConcurrency,
		WriteConcurrency: options.WriteConcurrency,
		DisableLimiting:  options.DisableLimiting,
	})
}
