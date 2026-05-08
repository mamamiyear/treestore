package db

import (
	"log/slog"

	"gorm.io/gorm"
)

// openOwnedGormStoreWithOptions matches openOwnedGormStore but allows callers
// to provide per-instance concurrency options while keeping connection ownership
// with the wrapper store.
func openOwnedGormStoreWithOptions(
	namespace string,
	options StoreConcurrencyOptions,
	logger *slog.Logger,
	open func() (*gorm.DB, error),
) (*GormStore, error) {
	gormDB, err := open()
	if err != nil {
		return nil, err
	}

	store, err := NewGormStoreWithOptions(gormDB, namespace, options)
	if err != nil {
		if sqlDB, dbErr := gormDB.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, err
	}
	store.logger = newModuleLogger(logger)

	return store, nil
}

// closeOwnedGormStore keeps the ownership rule explicit: the wrapper closes the
// shared store state first and then releases the sql.DB that it created itself.
func closeOwnedGormStore(store *GormStore) error {
	if store == nil {
		return nil
	}
	if store.closed.Load() {
		return nil
	}
	if err := store.Close(); err != nil {
		return err
	}
	if store.sqlDB == nil {
		return nil
	}
	return store.sqlDB.Close()
}
