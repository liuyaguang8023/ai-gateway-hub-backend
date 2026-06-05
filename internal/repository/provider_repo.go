package repository

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type ProviderRepo struct{ db *sqlx.DB }

func NewProviderRepo(db *sqlx.DB) *ProviderRepo { return &ProviderRepo{db: db} }

func nowStr() string { return time.Now().Format("2006-01-02 15:04:05") }

type providerRow struct {
	ID              string  `db:"id"`
	TenantID        string  `db:"tenant_id"`
	Name            string  `db:"name"`
	Type            string  `db:"type"`
	Vendor          string  `db:"vendor"`
	Endpoint        string  `db:"endpoint"`
	APIKeyEncrypted *string `db:"api_key_encrypted"`
	ProxyEnabled    int     `db:"proxy_enabled"`
	Status          string  `db:"status"`
	LatencyMs       *int    `db:"latency_ms"`
	Models          string  `db:"models"`
	CreatedAt       string  `db:"created_at"`
	UpdatedAt       string  `db:"updated_at"`
}

func (r *ProviderRepo) ListByTenant(tenantID string) ([]model.Provider, error) {
	var rows []providerRow
	err := r.db.Select(&rows, "SELECT * FROM providers WHERE tenant_id = ? ORDER BY name", tenantID)
	if err != nil { return nil, err }

	providers := make([]model.Provider, len(rows))
	for i, row := range rows {
		var models []string
		json.Unmarshal([]byte(row.Models), &models)
		providers[i] = model.Provider{
			ID: row.ID, TenantID: row.TenantID, Name: row.Name,
			Type: row.Type, Vendor: row.Vendor,
			Endpoint: row.Endpoint, APIKeyEncrypted: row.APIKeyEncrypted,
			APIKeyConfigured: row.APIKeyEncrypted != nil && *row.APIKeyEncrypted != "",
			ProxyEnabled: row.ProxyEnabled == 1,
			Status: row.Status,
			LatencyMs: row.LatencyMs, Models: models,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
		var cost float64
		r.db.Get(&cost, "SELECT COALESCE(SUM(cost), 0) FROM call_logs WHERE provider = ? AND created_at >= date('now','-30 days')", row.Name)
		providers[i].MonthlyCost = cost
	}
	return providers, nil
}

func (r *ProviderRepo) FindByID(tenantID, id string) (*model.Provider, error) {
	var row providerRow
	err := r.db.Get(&row, "SELECT * FROM providers WHERE id = ? AND tenant_id = ?", id, tenantID)
	if err != nil { return nil, err }

	var models []string
	json.Unmarshal([]byte(row.Models), &models)
	p := &model.Provider{
		ID: row.ID, TenantID: row.TenantID, Name: row.Name,
		Type: row.Type, Vendor: row.Vendor,
		Endpoint: row.Endpoint, APIKeyEncrypted: row.APIKeyEncrypted,
		APIKeyConfigured: row.APIKeyEncrypted != nil && *row.APIKeyEncrypted != "",
		ProxyEnabled: row.ProxyEnabled == 1,
		Status: row.Status,
		LatencyMs: row.LatencyMs, Models: models,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	var cost float64
	r.db.Get(&cost, "SELECT COALESCE(SUM(cost), 0) FROM call_logs WHERE provider = ? AND created_at >= date('now','-30 days')", row.Name)
	p.MonthlyCost = cost
	return p, nil
}

func (r *ProviderRepo) CountByTenant(tenantID string) (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM providers WHERE tenant_id = ?", tenantID)
	return count, err
}

func (r *ProviderRepo) Update(id string, updates map[string]interface{}) error {
	updates["updated_at"] = nowStr()
	q := "UPDATE providers SET "
	args := []interface{}{}
	i := 0
	for k, v := range updates {
		if i > 0 { q += ", " }
		q += k + " = ?"
		args = append(args, v)
		i++
	}
	q += " WHERE id = ?"
	args = append(args, id)
	_, err := r.db.Exec(q, args...)
	return err
}

func (r *ProviderRepo) Toggle(id string, enabled bool) error {
	status := string(model.StatusPaused)
	if enabled { status = string(model.StatusOnline) }
	_, err := r.db.Exec("UPDATE providers SET status = ?, updated_at = ? WHERE id = ?", status, nowStr(), id)
	return err
}

func (r *ProviderRepo) Create(provider *model.Provider) error {
	if provider.ID == "" { provider.ID = uuid.New().String() }
	modelsJSON, _ := json.Marshal(provider.Models)
	_, err := r.db.Exec(
		"INSERT INTO providers (id, tenant_id, name, type, vendor, endpoint, api_key_encrypted, proxy_enabled, status, latency_ms, models, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
		provider.ID, provider.TenantID, provider.Name, provider.Type, provider.Vendor, provider.Endpoint,
		provider.APIKeyEncrypted, boolToInt(provider.ProxyEnabled), provider.Status,
		provider.LatencyMs, string(modelsJSON), nowStr(), nowStr(),
	)
	return err
}

func boolToInt(b bool) int { if b { return 1 }; return 0 }
