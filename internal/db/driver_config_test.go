package db

import (
	"strings"
	"testing"
)

func TestBuildMySQLDSN(t *testing.T) {
	testCases := []struct {
		name        string
		config      MySQLConfig
		wantParts   []string
		wantErrText string
	}{
		{
			name: "use provided dsn",
			config: MySQLConfig{
				DSN: "user:pass@tcp(localhost:3306)/tree",
			},
			wantParts: []string{"user:pass@tcp(localhost:3306)/tree"},
		},
		{
			name: "build from fields with defaults",
			config: MySQLConfig{
				Addr:     "127.0.0.1",
				Database: "tree",
				Username: "root",
				Password: "secret",
			},
			wantParts: []string{
				"root:secret@tcp(127.0.0.1:3306)/tree",
				"parseTime=true",
			},
		},
		{
			name: "reject missing addr",
			config: MySQLConfig{
				Database: "tree",
			},
			wantErrText: "mysql addr is required",
		},
		{
			name: "reject missing database",
			config: MySQLConfig{
				Addr: "127.0.0.1",
			},
			wantErrText: "mysql database is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dsn, err := buildMySQLDSN(tc.config)
			if tc.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrText) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErrText, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("build mysql dsn: %v", err)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(dsn, part) {
					t.Fatalf("expected DSN %q to contain %q", dsn, part)
				}
			}
		})
	}
}

func TestBuildPostgresDSN(t *testing.T) {
	testCases := []struct {
		name        string
		config      PostgresConfig
		wantParts   []string
		wantErrText string
	}{
		{
			name: "use provided dsn",
			config: PostgresConfig{
				DSN: "postgres://user:pass@localhost:5432/tree?sslmode=require",
			},
			wantParts: []string{"postgres://user:pass@localhost:5432/tree?sslmode=require"},
		},
		{
			name: "build from fields with defaults",
			config: PostgresConfig{
				Addr:     "127.0.0.1",
				Database: "tree",
				Username: "postgres",
				Password: "secret",
			},
			wantParts: []string{
				"postgres://postgres:secret@127.0.0.1:5432/tree",
				"sslmode=disable",
			},
		},
		{
			name: "reject missing addr",
			config: PostgresConfig{
				Database: "tree",
			},
			wantErrText: "postgres addr is required",
		},
		{
			name: "reject missing database",
			config: PostgresConfig{
				Addr: "127.0.0.1",
			},
			wantErrText: "postgres database is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dsn, err := buildPostgresDSN(tc.config)
			if tc.wantErrText != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErrText) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErrText, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("build postgres dsn: %v", err)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(dsn, part) {
					t.Fatalf("expected DSN %q to contain %q", dsn, part)
				}
			}
		})
	}
}
