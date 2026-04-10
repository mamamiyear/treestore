package db

import "gorm.io/gorm"

// openOwnedGormStore centralizes the lifecycle for stores that create and own
// their own gorm/sql connections, so driver-specific constructors only need to
// focus on building the dialector and connection settings.
func openOwnedGormStore(namespace string, open func() (*gorm.DB, error)) (*GormStore, error) {
	gormDB, err := open()
	if err != nil {
		return nil, err
	}

	store, err := NewGormStore(gormDB, namespace)
	if err != nil {
		if sqlDB, dbErr := gormDB.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
		return nil, err
	}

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
