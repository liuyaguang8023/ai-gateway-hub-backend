package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type RoutingRuleRepo struct{ db *sqlx.DB }

func NewRoutingRuleRepo(db *sqlx.DB) *RoutingRuleRepo { return &RoutingRuleRepo{db: db} }

func (r *RoutingRuleRepo) ListByTenant(tenantID string) ([]model.RoutingRule, error) {
	query := `SELECT rr.*, p.name as provider_name, m.name as model_name, fm.name as fallback_model_name
		FROM routing_rules rr
		JOIN providers p ON rr.provider_id = p.id
		LEFT JOIN models m ON rr.model_id = m.id
		LEFT JOIN models fm ON rr.fallback_model_id = fm.id
		WHERE rr.tenant_id = ?
		ORDER BY rr.name`

	var rows []struct {
		model.RoutingRule
		ProviderName       string  `db:"provider_name"`
		ModelName          *string `db:"model_name"`
		FallbackModelName  *string `db:"fallback_model_name"`
	}
	err := r.db.Select(&rows, query, tenantID)
	if err != nil { return nil, err }

	rules := make([]model.RoutingRule, len(rows))
	for i, row := range rows {
		rule := row.RoutingRule
		rule.Provider = row.ProviderName
		if row.ModelName != nil { rule.Model = *row.ModelName }
		rule.FallbackModel = row.FallbackModelName
		rules[i] = rule
	}
	return rules, nil
}

func (r *RoutingRuleRepo) FindByID(tenantID, id string) (*model.RoutingRule, error) {
	var rule model.RoutingRule
	err := r.db.Get(&rule, "SELECT * FROM routing_rules WHERE id = ? AND tenant_id = ?", id, tenantID)
	if err != nil { return nil, err }
	return &rule, nil
}

func (r *RoutingRuleRepo) Create(rule *model.RoutingRule) error {
	if rule.ID == "" { rule.ID = uuid.New().String() }
	rule.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	rule.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	_, err := r.db.Exec(
		"INSERT INTO routing_rules (id, tenant_id, name, provider_id, model_id, strategy, weight, fallback_model_id, timeout_ms, rate_limit, enabled, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)",
		rule.ID, rule.TenantID, rule.Name, rule.ProviderID, rule.ModelID, rule.Strategy,
		rule.Weight, rule.FallbackModelID, rule.TimeoutMs, rule.RateLimit, boolToInt(rule.Enabled),
		rule.CreatedAt, rule.UpdatedAt,
	)
	return err
}

func (r *RoutingRuleRepo) Update(id string, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().Format("2006-01-02 15:04:05")
	q := "UPDATE routing_rules SET "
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

func (r *RoutingRuleRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM routing_rules WHERE id = ?", id)
	return err
}
