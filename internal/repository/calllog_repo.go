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

// GetMonthlyCostTrends returns monthly cost totals for the last N months.
func (r *CallLogRepo) GetMonthlyCostTrends(tenantID string, months int) ([]model.TrendDataPoint, error) {
	query := `SELECT strftime('%Y-%m', created_at) as period, COALESCE(SUM(cost), 0) as total
		FROM call_logs WHERE tenant_id = ? AND created_at >= date('now', ? || ' months')
		GROUP BY period ORDER BY period ASC`
	monthOffset := "-" + itoa(months-1)

	var rows []struct {
		Period string  `db:"period"`
		Total  float64 `db:"total"`
	}
	err := r.db.Select(&rows, query, tenantID, monthOffset)
	if err != nil { return nil, err }

	monthNames := []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
	result := make([]model.TrendDataPoint, 0, len(rows))
	for _, row := range rows {
		label := row.Period
		if len(row.Period) == 7 {
			monthIdx := int(row.Period[5]-'0')*10 + int(row.Period[6]-'0') - 1
			if monthIdx >= 0 && monthIdx < 12 {
				label = monthNames[monthIdx]
			}
		}
		result = append(result, model.TrendDataPoint{Label: label, Value: int(row.Total)})
	}
	return result, nil
}

// GetDailyCallTrends returns daily API call counts for dashboard charts.
func (r *CallLogRepo) GetDailyCallTrends(tenantID string, days int) ([]model.TrendDataPoint, error) {
	query := `SELECT date(created_at) as day, COUNT(*) as cnt
		FROM call_logs WHERE tenant_id = ? AND created_at >= date('now', ? || ' days')
		GROUP BY day ORDER BY day ASC`
	dayOffset := "-" + itoa(days-1)

	var rows []struct {
		Day string `db:"day"`
		Cnt int    `db:"cnt"`
	}
	err := r.db.Select(&rows, query, tenantID, dayOffset)
	if err != nil { return nil, err }

	dayNames := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	// Build a map from date to count
	countMap := make(map[string]int)
	for _, row := range rows {
		countMap[row.Day] = row.Cnt
	}

	// Fill all days in range with zero for missing days
	result := make([]model.TrendDataPoint, days)
	now := time.Now()
	for i := 0; i < days; i++ {
		d := now.AddDate(0, 0, -(days-1-i))
		dayKey := d.Format("2006-01-02")
		label := dayNames[int(d.Weekday())]
		cnt := countMap[dayKey]
		result[i] = model.TrendDataPoint{Label: label, Value: cnt}
	}
	return result, nil
}

// GetMetricsSnapshot computes real-time metrics from call_logs.
func (r *CallLogRepo) GetMetricsSnapshot(tenantID string) (*model.MetricsSnapshot, error) {
	now := time.Now()
	oneMinAgo := now.Add(-1 * time.Minute).Format("2006-01-02 15:04:05")

	var callsPerMin int
	r.db.Get(&callsPerMin, "SELECT COUNT(*) FROM call_logs WHERE tenant_id = ? AND created_at >= ?", tenantID, oneMinAgo)

	var tokensPerMin int64
	r.db.Get(&tokensPerMin, "SELECT COALESCE(SUM(request_tokens + response_tokens), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= ?", tenantID, oneMinAgo)

	var p99Latency float64
	r.db.Get(&p99Latency, `SELECT COALESCE(AVG(latency_ms), 0) FROM (
		SELECT latency_ms FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','-1 day') ORDER BY latency_ms DESC LIMIT (SELECT MAX(1, COUNT(*)/100) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','-1 day'))
	)`, tenantID, tenantID)
	if p99Latency == 0 {
		r.db.Get(&p99Latency, "SELECT COALESCE(AVG(latency_ms), 0) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','-1 day')", tenantID)
	}

	var errorRate float64
	var totalLastHour, errorsLastHour int
	r.db.Get(&totalLastHour, "SELECT COUNT(*) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','-1 hour')", tenantID)
	r.db.Get(&errorsLastHour, "SELECT COUNT(*) FROM call_logs WHERE tenant_id = ? AND status_code >= 400 AND created_at >= date('now','-1 hour')", tenantID)
	if totalLastHour > 0 {
		errorRate = (float64(errorsLastHour) / float64(totalLastHour)) * 100
	}

	var activeProviders int
	r.db.Get(&activeProviders, "SELECT COUNT(DISTINCT provider) FROM call_logs WHERE tenant_id = ? AND created_at >= date('now','-1 hour')", tenantID)

	return &model.MetricsSnapshot{
		P99Latency:      p99Latency,
		ErrorRate:       errorRate,
		CallsPerMinute:  callsPerMin,
		TokensPerMinute: tokensPerMin,
		ActiveProviders: activeProviders,
	}, nil
}

// CountDistinctActiveTenants counts tenants with calls this month.
func (r *CallLogRepo) CountDistinctActiveTenants() (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(DISTINCT tenant_id) FROM call_logs WHERE created_at >= date('now','start of month')")
	return count, err
}

func itoa(n int) string {
	if n == 0 { return "0" }
	s := ""
	neg := n < 0
	if neg { n = -n }
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg { s = "-" + s }
	return s
}
