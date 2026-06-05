package repository

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type ModelRepo struct{ db *sqlx.DB }

func NewModelRepo(db *sqlx.DB) *ModelRepo { return &ModelRepo{db: db} }

func (r *ModelRepo) List(tenantID, search, status, provider string) ([]model.ModelDef, error) {
	query := "SELECT m.*, p.name as provider_name FROM models m LEFT JOIN providers p ON m.provider_id = p.id WHERE p.tenant_id = ?"
	args := []interface{}{tenantID}

	if search != "" { query += " AND m.name LIKE ?"; args = append(args, "%"+search+"%") }
	if status != "" { query += " AND m.status = ?"; args = append(args, status) }
	if provider != "" { query += " AND p.name = ?"; args = append(args, provider) }
	query += " ORDER BY m.name"

	var rows []struct {
		model.ModelDef
		ProviderName string `db:"provider_name"`
	}
	err := r.db.Select(&rows, query, args...)
	if err != nil { return nil, err }

	models := make([]model.ModelDef, len(rows))
	for i, row := range rows {
		m := row.ModelDef
		m.Provider = row.ProviderName
		m.Pricing = fmt.Sprintf("$%.4g/1M input · $%.4g/1M output", m.PricingInput, m.PricingOutput)
		if m.PricingInput == 0 && m.PricingOutput == 0 {
			m.Pricing = "免费（自托管）"
		}
		models[i] = m
	}
	return models, nil
}

func (r *ModelRepo) FindByID(id string) (*model.ModelDef, error) {
	var row struct {
		model.ModelDef
		ProviderName string `db:"provider_name"`
	}
	err := r.db.Get(&row, "SELECT m.*, p.name as provider_name FROM models m LEFT JOIN providers p ON m.provider_id = p.id WHERE m.id = ?", id)
	if err != nil { return nil, err }
	m := row.ModelDef
	m.Provider = row.ProviderName
	m.Pricing = fmt.Sprintf("$%.4g/1M input · $%.4g/1M output", m.PricingInput, m.PricingOutput)
	if m.PricingInput == 0 && m.PricingOutput == 0 {
		m.Pricing = "免费（自托管）"
	}
	return &m, nil
}

func (r *ModelRepo) CountByTenant(tenantID string) (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(*) FROM models m JOIN providers p ON m.provider_id = p.id WHERE p.tenant_id = ?", tenantID)
	return count, err
}

// Create inserts a new model row.
func (r *ModelRepo) Create(m *model.ModelDef) error {
	if m.ID == "" { m.ID = uuid.New().String() }
	now := time.Now().Format("2006-01-02 15:04:05")
	m.CreatedAt = now
	m.UpdatedAt = now
	_, err := r.db.Exec(`
		INSERT INTO models (id, provider_id, name, version, context_window, model_type,
		pricing_input, pricing_output, status, today_calls, avg_latency_ms, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.ID, m.ProviderID, m.Name, m.Version, m.ContextWindow, m.ModelType,
		m.PricingInput, m.PricingOutput, m.Status, m.TodayCalls, m.AvgLatencyMs,
		m.CreatedAt, m.UpdatedAt,
	)
	return err
}

// Update updates model fields that are safe to change: status, context_window, model_type,
// pricing_input, pricing_output, today_calls, avg_latency_ms.
func (r *ModelRepo) Update(id string, m *model.ModelDef) error {
	_, err := r.db.Exec(`
		UPDATE models SET status=?, context_window=?, model_type=?,
		pricing_input=?, pricing_output=?, today_calls=?, avg_latency_ms=?,
		updated_at=datetime('now')
		WHERE id=?`,
		m.Status, m.ContextWindow, m.ModelType,
		m.PricingInput, m.PricingOutput, m.TodayCalls, m.AvgLatencyMs,
		id,
	)
	return err
}
