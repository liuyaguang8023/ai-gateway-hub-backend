package model

type CallLog struct {
	ID             string  `db:"id" json:"id"`
	TenantID       string  `db:"tenant_id" json:"tenantId"`
	ApiKeyID       *string `db:"api_key_id" json:"apiKeyId"`
	Provider       string  `db:"provider" json:"provider"`
	Model          string  `db:"model" json:"model"`
	RequestTokens  int     `db:"request_tokens" json:"requestTokens"`
	ResponseTokens int     `db:"response_tokens" json:"responseTokens"`
	LatencyMs      int     `db:"latency_ms" json:"latencyMs"`
	StatusCode     int     `db:"status_code" json:"statusCode"`
	Cost           float64 `db:"cost" json:"cost"`
	CreatedAt      string  `db:"created_at" json:"createdAt"`
}

// TokenCostItem represents cost breakdown per model.
type TokenCostItem struct {
	Model        string  `json:"model"`
	InputTokens  int     `json:"inputTokens"`
	OutputTokens int     `json:"outputTokens"`
	TotalTokens  int     `json:"totalTokens"`
	Cost         float64 `json:"cost"`
	Percentage   float64 `json:"percentage"`
	Color        string  `json:"color"`
}

// DeptCostItem represents cost breakdown per department.
type DeptCostItem struct {
	Department string  `json:"department"`
	Cost       float64 `json:"cost"`
	Tokens     int     `json:"tokens"`
	Percentage float64 `json:"percentage"`
	Color      string  `json:"color"`
}
