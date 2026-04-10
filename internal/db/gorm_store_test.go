package db

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/mamamiyear/treestore/pkg/kv/types"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestNewGormStoreCloseDoesNotCloseSharedDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "shared.db")

	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatalf("open shared gorm db: %v", err)
	}

	store, err := NewGormStore(gormDB, "test")
	if err != nil {
		t.Fatalf("create gorm store: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	if err := gormDB.Exec("SELECT 1").Error; err != nil {
		t.Fatalf("shared gorm db should remain usable: %v", err)
	}
}

func TestSQLiteStoreCloseClosesOwnedDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "sqlite-store.db")

	store, err := NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("create sqlite store: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close sqlite store: %v", err)
	}

	if err := store.db.Exec("SELECT 1").Error; err == nil {
		t.Fatalf("owned sqlite db should be closed")
	}
}

func TestNormalizeVersionCreateError(t *testing.T) {
	testCases := []struct {
		name           string
		err            error
		expectConflict bool
	}{
		{
			name:           "gorm duplicated key",
			err:            gorm.ErrDuplicatedKey,
			expectConflict: true,
		},
		{
			name:           "sqlite unique constraint",
			err:            errors.New("UNIQUE constraint failed: kv_node_versions.node_id, kv_node_versions.version"),
			expectConflict: true,
		},
		{
			name:           "postgres duplicate key",
			err:            errors.New("duplicate key value violates unique constraint \"idx_kv_node_versions_node_version\""),
			expectConflict: true,
		},
		{
			name:           "non conflict error",
			err:            errors.New("disk full"),
			expectConflict: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeVersionCreateError(tc.err)
			if tc.expectConflict {
				if !errors.Is(got, types.ErrWriteConflict) {
					t.Fatalf("expected ErrWriteConflict, got %v", got)
				}
				return
			}

			if errors.Is(got, types.ErrWriteConflict) {
				t.Fatalf("expected non-conflict error, got %v", got)
			}
			if got == nil || got.Error() != "create version: disk full" {
				t.Fatalf("unexpected wrapped error: %v", got)
			}
		})
	}
}
