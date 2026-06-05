package repository

import (
	"github.com/google/uuid"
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

func (r *BudgetRepo) FindByID(id, tenantID string) (*model.Budget, error) {
	var b model.Budget
	err := r.db.Get(&b, "SELECT * FROM budgets WHERE id = ? AND tenant_id = ?", id, tenantID)
	if err != nil { return nil, err }
	return &b, nil
}

func (r *BudgetRepo) Create(b *model.Budget) error {
	if b.ID == "" { b.ID = uuid.New().String() }
	_, err := r.db.Exec(
		"INSERT INTO budgets (id, tenant_id, department, amount, period) VALUES (?,?,?,?,?)",
		b.ID, b.TenantID, b.Department, b.Amount, b.Period,
	)
	return err
}

func (r *BudgetRepo) Update(id, tenantID string, amount float64) error {
	_, err := r.db.Exec("UPDATE budgets SET amount = ? WHERE id = ? AND tenant_id = ?", amount, id, tenantID)
	return err
}

func (r *BudgetRepo) Delete(id, tenantID string) error {
	_, err := r.db.Exec("DELETE FROM budgets WHERE id = ? AND tenant_id = ?", id, tenantID)
	return err
}
