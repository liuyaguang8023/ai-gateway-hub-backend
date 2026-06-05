package database

import (
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/pkg/logger"
)

func RunMigrations(db *sqlx.DB) error {
	// Create migrations tracking table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (datetime('now'))
		)
	`)
	if err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	// Get current version
	var currentVersion int
	err = db.Get(&currentVersion, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("get migration version: %w", err)
	}

	logger.Log.Info("current schema version", slog.Int("version", currentVersion))

	// Run pending migrations
	migrations := getMigrations()
	for _, m := range migrations {
		if m.version > currentVersion {
			logger.Log.Info("applying migration", slog.Int("version", m.version), slog.String("name", m.name))
			if err := m.up(db); err != nil {
				return fmt.Errorf("migration %d (%s) failed: %w", m.version, m.name, err)
			}
			db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", m.version)
		}
	}

	return nil
}

type migration struct {
	version int
	name    string
	up      func(*sqlx.DB) error
}

func getMigrations() []migration {
	return []migration{
		{1, "initial_schema", migrateV1},
	}
}

func migrateV1(db *sqlx.DB) error {
	schema := `
	-- Tenants
	CREATE TABLE IF NOT EXISTS tenants (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		plan TEXT NOT NULL DEFAULT 'free',
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);

	-- Users
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		email TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'developer' CHECK(role IN ('admin','manager','developer','viewer')),
		password_hash TEXT NOT NULL,
		department TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','invited','disabled')),
		last_active TEXT,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_users_tenant ON users(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

	-- Providers
	CREATE TABLE IF NOT EXISTS providers (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		vendor TEXT NOT NULL,
		endpoint TEXT NOT NULL,
		api_key_encrypted TEXT,
		proxy_enabled INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'online',
		latency_ms INTEGER,
		models TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_providers_tenant ON providers(tenant_id);

	-- Models
	CREATE TABLE IF NOT EXISTS models (
		id TEXT PRIMARY KEY,
		provider_id TEXT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT 'v1.0.0',
		context_window TEXT,
		model_type TEXT,
		pricing_input REAL NOT NULL DEFAULT 0,
		pricing_output REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'online',
		today_calls INTEGER NOT NULL DEFAULT 0,
		avg_latency_ms INTEGER,
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_models_provider ON models(provider_id);
	CREATE INDEX IF NOT EXISTS idx_models_name ON models(name);
	CREATE INDEX IF NOT EXISTS idx_models_status ON models(status);

	-- API Keys
	CREATE TABLE IF NOT EXISTS api_keys (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		user_id TEXT REFERENCES users(id),
		name TEXT NOT NULL,
		key_hash TEXT NOT NULL UNIQUE,
		key_prefix TEXT NOT NULL,
		scope TEXT NOT NULL DEFAULT 'full' CHECK(scope IN ('full','read','invoke')),
		model_id TEXT REFERENCES models(id),
		expires_at TEXT,
		status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','expired','revoked')),
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_api_keys_tenant ON api_keys(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_api_keys_prefix ON api_keys(key_prefix);
	CREATE INDEX IF NOT EXISTS idx_api_keys_status ON api_keys(status);

	-- Routing Rules
	CREATE TABLE IF NOT EXISTS routing_rules (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		name TEXT NOT NULL,
		provider_id TEXT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
		model_id TEXT REFERENCES models(id) ON DELETE SET NULL,
		strategy TEXT NOT NULL DEFAULT 'weighted',
		weight REAL DEFAULT 100,
		fallback_model_id TEXT REFERENCES models(id),
		timeout_ms INTEGER NOT NULL DEFAULT 30000,
		rate_limit INTEGER NOT NULL DEFAULT 100,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL DEFAULT (datetime('now')),
		updated_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_routing_tenant ON routing_rules(tenant_id);

	-- Call Logs
	CREATE TABLE IF NOT EXISTS call_logs (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		api_key_id TEXT REFERENCES api_keys(id),
		provider TEXT NOT NULL,
		model TEXT NOT NULL,
		request_tokens INTEGER NOT NULL DEFAULT 0,
		response_tokens INTEGER NOT NULL DEFAULT 0,
		latency_ms INTEGER NOT NULL DEFAULT 0,
		status_code INTEGER NOT NULL DEFAULT 200,
		cost REAL NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_call_logs_tenant_time ON call_logs(tenant_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_call_logs_model ON call_logs(model);

	-- Audit Logs
	CREATE TABLE IF NOT EXISTS audit_logs (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		event_type TEXT NOT NULL,
		level TEXT NOT NULL DEFAULT 'info' CHECK(level IN ('critical','warning','info')),
		operator TEXT NOT NULL,
		description TEXT NOT NULL,
		ip TEXT,
		model TEXT,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_time ON audit_logs(tenant_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_level ON audit_logs(level);

	-- Budgets
	CREATE TABLE IF NOT EXISTS budgets (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		department TEXT NOT NULL,
		amount REAL NOT NULL DEFAULT 0,
		period TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT (datetime('now'))
	);
	CREATE INDEX IF NOT EXISTS idx_budgets_tenant_period ON budgets(tenant_id, period);

	-- Settings
	CREATE TABLE IF NOT EXISTS settings (
		id TEXT PRIMARY KEY,
		tenant_id TEXT NOT NULL REFERENCES tenants(id),
		key TEXT NOT NULL,
		value TEXT NOT NULL,
		UNIQUE(tenant_id, key)
	);
	CREATE INDEX IF NOT EXISTS idx_settings_tenant ON settings(tenant_id);
	`

	_, err := db.Exec(schema)
	return err
}
