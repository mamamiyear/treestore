package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/mamamiyear/treestore/pkg/kv/types"

	"gorm.io/gorm"
)

const defaultNamespace = "default"

type GormStore struct {
	db           *gorm.DB
	sqlDB        *sql.DB
	namespace    string
	logger       moduleLogger
	readLimiter  *operationLimiter
	writeLimiter *operationLimiter
	closed       atomic.Bool
}

func NewGormStore(db *gorm.DB, namespace string) (*GormStore, error) {
	return NewGormStoreWithOptions(db, namespace, StoreConcurrencyOptions{})
}

// NewGormStoreWithOptions creates a store with per-instance read and write
// concurrency limits while keeping the supplied gorm.DB externally managed.
func NewGormStoreWithOptions(db *gorm.DB, namespace string, options StoreConcurrencyOptions) (*GormStore, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}
	if namespace == "" {
		namespace = defaultNamespace
	}

	if err := db.AutoMigrate(&kvNode{}, &kvNodeVersion{}); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	var sqlDB *sql.DB
	if raw, err := db.DB(); err == nil {
		sqlDB = raw
	}

	options = normalizeStoreConcurrencyOptions(options)

	return &GormStore{
		db:           db,
		sqlDB:        sqlDB,
		namespace:    namespace,
		logger:       newModuleLogger(nil),
		readLimiter:  newOperationLimiter(options.ReadConcurrency, options.DisableLimiting),
		writeLimiter: newOperationLimiter(options.WriteConcurrency, options.DisableLimiting),
	}, nil
}

// Close marks the store as closed and prevents further store operations.
// It does not close the underlying database connection because the gorm.DB
// instance is treated as an externally managed dependency.
func (s *GormStore) Close() error {
	if s.closed.Swap(true) {
		return nil
	}
	s.logger.DebugContext(context.Background(), "kv store closed", "namespace", s.namespace)
	return nil
}

func (s *GormStore) Put(ctx context.Context, key string, value any) (uint64, error) {
	var version uint64
	err := s.withWriteLimit(ctx, func() error {
		segments, err := parseKeyNonEmpty(key)
		if err != nil {
			return err
		}

		valueJSON, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("marshal value: %w", err)
		}

		for range 8 {
			var newVersion uint64
			err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				node, err := ensurePath(tx, s.namespace, segments)
				if err != nil {
					return err
				}

				oldLatest := node.LatestVersion
				newVersion = oldLatest + 1

				if err := createVersionRecord(tx, node.ID, newVersion, valueJSON); err != nil {
					return err
				}

				result := tx.Model(&kvNode{}).
					Where("id = ? AND latest_version = ?", node.ID, oldLatest).
					Updates(map[string]any{
						"latest_version": newVersion,
					})
				if result.Error != nil {
					return fmt.Errorf("update latest version: %w", result.Error)
				}
				if result.RowsAffected == 0 {
					return types.ErrWriteConflict
				}

				return nil
			})

			if err == nil {
				version = newVersion
				return nil
			}
			if errors.Is(err, types.ErrWriteConflict) {
				continue
			}
			return err
		}

		return types.ErrWriteConflict
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

func (s *GormStore) Get(ctx context.Context, key string) (json.RawMessage, uint64, error) {
	var raw json.RawMessage
	var version uint64
	err := s.withReadLimit(ctx, func() error {
		segments, err := parseKeyNonEmpty(key)
		if err != nil {
			return err
		}

		path := strings.Join(segments, ".")
		var node kvNode
		if err := s.db.WithContext(ctx).
			Where("namespace = ? AND path = ?", s.namespace, path).
			First(&node).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return types.ErrNodeNotFound
			}
			return fmt.Errorf("get node: %w", err)
		}

		if node.CurrentVersion == 0 {
			return types.ErrNoCurrentVersion
		}

		var ver kvNodeVersion
		if err := s.db.WithContext(ctx).
			Where("node_id = ? AND version = ?", node.ID, node.CurrentVersion).
			First(&ver).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return types.ErrVersionNotFound
			}
			return fmt.Errorf("get version: %w", err)
		}

		raw = json.RawMessage(ver.ValueJSON)
		version = node.CurrentVersion
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return raw, version, nil
}

func (s *GormStore) GetVersion(ctx context.Context, key string, version uint64) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.withReadLimit(ctx, func() error {
		if version == 0 {
			return types.ErrVersionNotFound
		}

		node, err := s.getNode(ctx, key)
		if err != nil {
			return err
		}

		var ver kvNodeVersion
		if err := s.db.WithContext(ctx).
			Where("node_id = ? AND version = ?", node.ID, version).
			First(&ver).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return types.ErrVersionNotFound
			}
			return fmt.Errorf("get version: %w", err)
		}

		raw = json.RawMessage(ver.ValueJSON)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func (s *GormStore) ListVersions(ctx context.Context, key string) ([]types.VersionInfo, error) {
	var out []types.VersionInfo
	err := s.withReadLimit(ctx, func() error {
		node, err := s.getNode(ctx, key)
		if err != nil {
			return err
		}

		var rows []kvNodeVersion
		if err := s.db.WithContext(ctx).
			Where("node_id = ?", node.ID).
			Order("version ASC").
			Find(&rows).Error; err != nil {
			return fmt.Errorf("list versions: %w", err)
		}

		out = make([]types.VersionInfo, 0, len(rows))
		for _, r := range rows {
			out = append(out, types.VersionInfo{
				Version:   r.Version,
				CreatedAt: r.CreatedAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *GormStore) SetCurrentVersion(ctx context.Context, key string, version uint64) error {
	return s.withWriteLimit(ctx, func() error {
		if version == 0 {
			return types.ErrVersionNotFound
		}

		node, err := s.getNode(ctx, key)
		if err != nil {
			return err
		}

		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var count int64
			if err := tx.Model(&kvNodeVersion{}).
				Where("node_id = ? AND version = ?", node.ID, version).
				Count(&count).Error; err != nil {
				return fmt.Errorf("check version exists: %w", err)
			}
			if count == 0 {
				return types.ErrVersionNotFound
			}

			if err := tx.Model(&kvNode{}).
				Where("id = ?", node.ID).
				Updates(map[string]any{
					"current_version": version,
				}).Error; err != nil {
				return fmt.Errorf("set current version: %w", err)
			}

			return nil
		})
	})
}

func (s *GormStore) ListChildren(ctx context.Context, key string) ([]types.Child, error) {
	var out []types.Child
	err := s.withReadLimit(ctx, func() error {
		var parentID *uint
		var parentPath string
		if key != "" {
			segments, err := parseKeyNonEmpty(key)
			if err != nil {
				return err
			}
			parentPath = strings.Join(segments, ".")

			var node kvNode
			if err := s.db.WithContext(ctx).
				Where("namespace = ? AND path = ?", s.namespace, parentPath).
				First(&node).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return types.ErrNodeNotFound
				}
				return fmt.Errorf("get parent: %w", err)
			}
			parentID = &node.ID
		}

		var nodes []kvNode
		q := s.db.WithContext(ctx).Where("namespace = ? AND parent_id IS NULL", s.namespace)
		if parentID != nil {
			q = s.db.WithContext(ctx).Where("namespace = ? AND parent_id = ?", s.namespace, *parentID)
		}
		if err := q.Order("path ASC").Find(&nodes).Error; err != nil {
			return fmt.Errorf("list children: %w", err)
		}

		out = make([]types.Child, 0, len(nodes))
		for _, n := range nodes {
			name := n.Path
			if parentPath != "" {
				name = strings.TrimPrefix(n.Path, parentPath+".")
			} else if idx := strings.LastIndex(n.Path, "."); idx >= 0 {
				name = n.Path[idx+1:]
			}
			out = append(out, types.Child{
				Key:  n.Path,
				Name: name,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *GormStore) Delete(ctx context.Context, key string) error {
	return s.withWriteLimit(ctx, func() error {
		node, err := s.getNode(ctx, key)
		if err != nil {
			return err
		}

		return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var count int64
			if err := tx.Model(&kvNode{}).
				Where("namespace = ? AND parent_id = ?", s.namespace, node.ID).
				Count(&count).Error; err != nil {
				return fmt.Errorf("check children: %w", err)
			}
			if count > 0 {
				return types.ErrNodeHasChildren
			}

			if err := tx.Unscoped().Where("node_id = ?", node.ID).Delete(&kvNodeVersion{}).Error; err != nil {
				return fmt.Errorf("delete versions: %w", err)
			}
			if err := tx.Unscoped().Where("id = ?", node.ID).Delete(&kvNode{}).Error; err != nil {
				return fmt.Errorf("delete node: %w", err)
			}

			return nil
		})
	})
}

func (s *GormStore) getNode(ctx context.Context, key string) (kvNode, error) {
	segments, err := parseKeyNonEmpty(key)
	if err != nil {
		return kvNode{}, err
	}
	path := strings.Join(segments, ".")

	var node kvNode
	if err := s.db.WithContext(ctx).
		Where("namespace = ? AND path = ?", s.namespace, path).
		First(&node).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return kvNode{}, types.ErrNodeNotFound
		}
		return kvNode{}, fmt.Errorf("get node: %w", err)
	}
	return node, nil
}

func ensurePath(tx *gorm.DB, namespace string, segments []string) (kvNode, error) {
	var parentID *uint
	var current kvNode
	for i := range segments {
		path := strings.Join(segments[:i+1], ".")
		var node kvNode
		err := tx.Where("namespace = ? AND path = ?", namespace, path).First(&node).Error
		if err == nil {
			parentID = &node.ID
			current = node
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return kvNode{}, fmt.Errorf("get node %q: %w", path, err)
		}

		create := kvNode{
			Namespace: namespace,
			Path:      path,
			ParentID:  parentID,
			Depth:     i + 1,
		}

		if err := tx.Create(&create).Error; err != nil {
			err2 := tx.Where("namespace = ? AND path = ?", namespace, path).First(&node).Error
			if err2 == nil {
				parentID = &node.ID
				current = node
				continue
			}
			return kvNode{}, fmt.Errorf("create node %q: %w", path, err)
		}

		parentID = &create.ID
		current = create
	}

	return current, nil
}

// createVersionRecord keeps driver-specific duplicate-key details out of the
// main Put flow and maps version races to ErrWriteConflict for retry handling.
func createVersionRecord(tx *gorm.DB, nodeID uint, version uint64, valueJSON []byte) error {
	if err := tx.Create(&kvNodeVersion{
		NodeID:    nodeID,
		Version:   version,
		ValueJSON: valueJSON,
	}).Error; err != nil {
		return normalizeVersionCreateError(err)
	}

	return nil
}

// normalizeVersionCreateError converts unique-key failures into the store's
// retryable conflict error so optimistic retries stay independent of the
// configured database driver and GORM settings.
func normalizeVersionCreateError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return types.ErrWriteConflict
	}

	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "duplicate key") ||
		strings.Contains(message, "duplicated key") {
		return types.ErrWriteConflict
	}

	return fmt.Errorf("create version: %w", err)
}

func (s *GormStore) withReadLimit(ctx context.Context, fn func() error) error {
	return s.withLimiter(ctx, s.readLimiter, fn)
}

func (s *GormStore) withWriteLimit(ctx context.Context, fn func() error) error {
	return s.withLimiter(ctx, s.writeLimiter, fn)
}

func (s *GormStore) withLimiter(ctx context.Context, limiter *operationLimiter, fn func() error) error {
	if s.closed.Load() {
		return types.ErrStoreClosed
	}
	if err := limiter.acquire(ctx); err != nil {
		return err
	}
	defer limiter.release()

	if s.closed.Load() {
		return types.ErrStoreClosed
	}

	return fn()
}

func parseKeyNonEmpty(key string) ([]string, error) {
	if key == "" {
		return nil, types.ErrInvalidKey
	}
	segments := strings.Split(key, ".")
	if slices.Contains(segments, "") {
		return nil, types.ErrInvalidKey
	}
	return segments, nil
}
