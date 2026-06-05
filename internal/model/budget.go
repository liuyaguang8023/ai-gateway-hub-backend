package model

type Budget struct {
	ID         string  `db:"id" json:"id"`
	TenantID   string  `db:"tenant_id" json:"tenantId"`
	Department string  `db:"department" json:"department"`
	Amount     float64 `db:"amount" json:"total"`
	Period     string  `db:"period" json:"period"`
	CreatedAt  string  `db:"created_at" json:"-"`
	Used       float64 `json:"used"` // computed from call_logs
}
