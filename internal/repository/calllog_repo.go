package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type CallLogRepo struct{ db *sqlx.DB }

func NewCallLogRepo(db *sqlx.DB) *CallLogRepo { return &CallLogRepo{db: db} }

func (r *CallLogRepo) Create(log *model.CallLog) error {
	if log.ID == "" { log.ID = uuid.New().String() }
	log.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	_, err := r.db.Exec(
		"INSERT INTO call_logs (id, tenant_id, api_key_id, provider, model, request_tokens, response_tokens, latency_ms, status_code, cost, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		log.ID, log.TenantID, log.ApiKeyID, log.Provider, log.Model,
		log.RequestTokens, log.ResponseTokens, log.LatencyMs, log.StatusCode, log.Cost, log.CreatedAt,
	)
	return err
}

func (r *CallLogRepo) GetTokenCosts(tenantID string) ([]model.TokenCostItem, error) {
	query := `SELECT model,
		SUM(request_tokens) as input_tokens,
		SUM(response_tokens) as output_tokens,
		SUM(request_tokens + response_tokens) as total_tokens,
		SUM(cost) as cost
		FROM call_logs
		WHERE tenant_id = ? AND created_at >= date('now','-30 days')
		GROUP BY model ORDER BY cost DESC`

	var rows []struct {
		Model        string  `db:"model"`
		InputTokens  int     `db:"input_tokens"`
		OutputTokens int     `db:"output_tokens"`
		TotalTokens  int     `db:"total_tokens"`
		Cost         float64 `db:"cost"`
	}
	err := r.db.Select(&rows, query, tenantID)
	if err != nil { return nil, err }

	totalCost := 0.0
	for _, row := range rows { totalCost += row.Cost }

	colors := []string{"#0066FF", "#5B5FC7", "#0D9F6E", "#F59E0B", "#8B5CF6"}
	items := make([]model.TokenCostItem, len(rows))
	for i, row := range rows {
		pct := 0.0
		if totalCost > 0 { pct = (row.Cost / totalCost) * 100 }
		items[i] = model.TokenCostItem{
			Model: row.Model, InputTokens: row.InputTokens,
			OutputTokens: row.OutputTokens, TotalTokens: row.TotalTokens,
			Cost: row.Cost, Percentage: pct,
			Color: colors[i%len(colors)],
		}
	}
	return items, nil
}

func (r *CallLogRepo) GetDeptCosts(tenantID string) ([]model.DeptCostItem, error) {
	query := `SELECT u.department,
		SUM(cl.cost) as cost,
		SUM(cl.request_tokens + cl.response_tokens) as tokens
		FROM call_logs cl
		JOIN api_keys ak ON cl.api_key_id = ak.id
		JOIN users u ON ak.user_id = u.id
		WHERE cl.tenant_id = ? AND cl.created_at >= date('now','-30 days')
		GROUP BY u.department ORDER BY cost DESC`

	var rows []struct {
		Department string  `db:"department"`
		Cost       float64 `db:"cost"`
		Tokens     int     `db:"tokens"`
	}
	err := r.db.Select(&rows, query, tenantID)
	if err != nil { return nil, err }

	totalCost := 0.0
	for _, row := range rows { totalCost += row.Cost }

	colors := []string{"#0066FF", "#5B5FC7", "#0D9F6E", "#F59E0B", "#8B5CF6"}
	items := make([]model.DeptCostItem, len(rows))
	for i, row := range rows {
		pct := 0.0
		if totalCost > 0 { pct = (row.Cost / totalCost) * 100 }
		items[i] = model.DeptCostItem{
			Department: row.Department, Cost: row.Cost,
			Tokens: row.Tokens, Percentage: pct,
			Color: colors[i%len(colors)],
		}
	}
	return items, nil
}

func (r *CallLogRepo) GetMonthlyCost(tenantID string) (float64, error) {
	var cost float64
	err := r.db.Get(&cost, "SELECT COALESCE(SUM(cost), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','start of month')", tenantID)
	return cost, err
}

func (r *CallLogRepo) GetTotalTokens(tenantID string) (int64, int64, int64, error) {
	var input, output, total int64
	err := r.db.Get(&input, "SELECT COALESCE(SUM(request_tokens), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','start of month')", tenantID)
	if err != nil { return 0, 0, 0, err }
	err = r.db.Get(&output, "SELECT COALESCE(SUM(response_tokens), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','start of month')", tenantID)
	if err != nil { return 0, 0, 0, err }
	err = r.db.Get(&total, "SELECT COALESCE(SUM(request_tokens + response_tokens), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','start of month')", tenantID)
	return input, output, total, err
}
