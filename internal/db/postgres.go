package db

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const defaultPostgresPort = 5432

// PostgresConfig accepts either a ready-to-use DSN or discrete connection
// fields. This keeps URL assembly and default query options isolated from the
// store implementation itself.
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
	Logger      *slog.Logger
}

// PostgresStore wraps GormStore and owns the PostgreSQL connection it opens.
type PostgresStore struct {
	*GormStore
}

func NewPostgresStore(config PostgresConfig) (*PostgresStore, error) {
	dsn, err := buildPostgresDSN(config)
	if err != nil {
		return nil, err
	}

	store, err := openOwnedGormStoreWithOptions(config.Namespace, config.Concurrency, config.Logger, func() (*gorm.DB, error) {
		gormDB, openErr := gorm.Open(postgres.Open(dsn), newOwnedStoreGormConfig(OwnedStoreGormOptions{
			Logger: config.Logger,
		}))
		if openErr != nil {
			return nil, fmt.Errorf("open postgres: %w", openErr)
		}
		return gormDB, nil
	})
	if err != nil {
		return nil, err
	}

	return &PostgresStore{GormStore: store}, nil
}

// Close releases the owned PostgreSQL connection after the store state is closed.
func (s *PostgresStore) Close() error {
	if s == nil {
		return nil
	}
	return closeOwnedGormStore(s.GormStore)
}

func buildPostgresDSN(config PostgresConfig) (string, error) {
	if config.DSN != "" {
		return config.DSN, nil
	}
	if config.Addr == "" {
		return "", fmt.Errorf("postgres addr is required when dsn is empty")
	}
	if config.Database == "" {
		return "", fmt.Errorf("postgres database is required when dsn is empty")
	}

	params := cloneParams(config.Params)
	if _, ok := params["sslmode"]; !ok {
		params["sslmode"] = "disable"
	}

	query := url.Values{}
	for key, value := range params {
		query.Set(key, value)
	}

	u := &url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(config.Addr, strconv.Itoa(normalizePort(config.Port, defaultPostgresPort))),
		Path:     config.Database,
		RawQuery: query.Encode(),
	}

	if config.Username != "" && config.Password != "" {
		u.User = url.UserPassword(config.Username, config.Password)
	} else if config.Username != "" {
		u.User = url.User(config.Username)
	}

	return u.String(), nil
}
