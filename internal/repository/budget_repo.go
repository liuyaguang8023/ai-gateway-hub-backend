package repository

import (
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type BudgetRepo struct{ db *sqlx.DB }

func NewBudgetRepo(db *sqlx.DB) *BudgetRepo { return &BudgetRepo{db: db} }

func (r *BudgetRepo) ListByTenant(tenantID, period string) ([]model.Budget, error) {
	var budgets []model.Budget
	err := r.db.Select(&budgets, "SELECT * FROM budgets WHERE tenant_id = ? AND period = ?", tenantID, period)
	if err != nil { return nil, err }

	for i := range budgets {
		var used float64
		r.db.Get(&used, `
			SELECT COALESCE(SUM(cl.cost), 0) FROM call_logs cl
			JOIN api_keys ak ON cl.api_key_id = ak.id
			JOIN users u ON ak.user_id = u.id
			WHERE u.department = ? AND cl.tenant_id = ? AND cl.created_at >= date(?||'-01')`,
			budgets[i].Department, tenantID, period)
		budgets[i].Used = used
	}
	return budgets, nil
}

func (r *BudgetRepo) GetMonthlyBudget(tenantID string) (float64, error) {
	var total float64
	err := r.db.Get(&total, "SELECT COALESCE(SUM(amount), 0) FROM budgets WHERE tenant_id = ? AND period = strftime('%Y-%m','now')", tenantID)
	return total, err
}
