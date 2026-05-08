package db

import (
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strconv"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const defaultMySQLPort = 3306

// MySQLConfig accepts either a ready-to-use DSN or discrete connection fields.
// Keeping the normalization in one place lets the public factory stay simple
// while preserving a single MySQL dialing policy across the project.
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
	Logger      *slog.Logger
}

// MySQLStore wraps GormStore and owns the MySQL connection it opens.
type MySQLStore struct {
	*GormStore
}

func NewMySQLStore(config MySQLConfig) (*MySQLStore, error) {
	dsn, err := buildMySQLDSN(config)
	if err != nil {
		return nil, err
	}

	store, err := openOwnedGormStoreWithOptions(config.Namespace, config.Concurrency, config.Logger, func() (*gorm.DB, error) {
		gormDB, openErr := gorm.Open(mysql.Open(dsn), newOwnedStoreGormConfig(OwnedStoreGormOptions{
			Logger: config.Logger,
		}))
		if openErr != nil {
			return nil, fmt.Errorf("open mysql: %w", openErr)
		}
		return gormDB, nil
	})
	if err != nil {
		return nil, err
	}

	return &MySQLStore{GormStore: store}, nil
}

// Close releases the owned MySQL connection after the store state is closed.
func (s *MySQLStore) Close() error {
	if s == nil {
		return nil
	}
	return closeOwnedGormStore(s.GormStore)
}

func buildMySQLDSN(config MySQLConfig) (string, error) {
	if config.DSN != "" {
		return config.DSN, nil
	}
	if config.Addr == "" {
		return "", fmt.Errorf("mysql addr is required when dsn is empty")
	}
	if config.Database == "" {
		return "", fmt.Errorf("mysql database is required when dsn is empty")
	}

	params := cloneParams(config.Params)
	if _, ok := params["parseTime"]; !ok {
		params["parseTime"] = "true"
	}

	dsnConfig := mysqlDriver.NewConfig()
	dsnConfig.Net = "tcp"
	dsnConfig.Addr = net.JoinHostPort(config.Addr, strconv.Itoa(normalizePort(config.Port, defaultMySQLPort)))
	dsnConfig.DBName = config.Database
	dsnConfig.User = config.Username
	dsnConfig.Passwd = config.Password
	dsnConfig.Params = params

	return dsnConfig.FormatDSN(), nil
}

func cloneParams(params map[string]string) map[string]string {
	if len(params) == 0 {
		return map[string]string{}
	}

	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	cloned := make(map[string]string, len(params))
	for _, key := range keys {
		cloned[key] = params[key]
	}
	return cloned
}

func normalizePort(port int, defaultPort int) int {
	if port > 0 {
		return port
	}
	return defaultPort
}
