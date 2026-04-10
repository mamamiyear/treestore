package types

import (
	"context"
	"encoding/json"
	"time"
)

type Store interface {
	Put(ctx context.Context, key string, value any) (uint64, error)
	Get(ctx context.Context, key string) (json.RawMessage, uint64, error)
	GetVersion(ctx context.Context, key string, version uint64) (json.RawMessage, error)
	ListChildren(ctx context.Context, key string) ([]Child, error)
	ListVersions(ctx context.Context, key string) ([]VersionInfo, error)
	SetCurrentVersion(ctx context.Context, key string, version uint64) error
	Delete(ctx context.Context, key string) error
	Close() error
}

type Child struct {
	Key  string
	Name string
}

type VersionInfo struct {
	Version   uint64
	CreatedAt time.Time
}
