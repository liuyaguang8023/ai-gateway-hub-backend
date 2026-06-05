package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/pkg/logger"
)

// DB wraps sqlx.DB for application-wide access.
var DB *sqlx.DB

// Connect initializes the database connection.
func Connect(cfg *config.DatabaseConfig) (*sqlx.DB, error) {
	var driverName string
	var dsn string

	switch cfg.Driver {
	case "sqlite":
		driverName = "sqlite"
		dsn = cfg.DSN
		// Ensure data directory exists
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
		// Add pragmas for better SQLite performance
		dsn += "?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_synchronous=NORMAL"
	case "postgres":
		driverName = "postgres"
		dsn = cfg.DSN
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	db, err := sqlx.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxConns)
	db.SetMaxIdleConns(cfg.MaxConns / 5)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	DB = db
	logger.Log.Info("database connected", "driver", cfg.Driver, "dsn", cfg.DSN)
	return db, nil
}

// Close closes the database connection.
func Close() {
	if DB != nil {
		DB.Close()
	}
}

// MustGet returns the database instance or panics.
func MustGet() *sqlx.DB {
	if DB == nil {
		panic("database not initialized")
	}
	return DB
}

// GetSQLDB returns the underlying *sql.DB for use with transaction helpers.
func GetSQLDB() *sql.DB {
	return MustGet().DB
}

// Querier interface for testability (works with *sql.DB, *sql.Tx).
type Querier interface {
	QueryRowContext(ctx interface{}, query string, args ...interface{}) *sql.Row
	QueryContext(ctx interface{}, query string, args ...interface{}) (*sql.Rows, error)
	ExecContext(ctx interface{}, query string, args ...interface{}) (sql.Result, error)
}
