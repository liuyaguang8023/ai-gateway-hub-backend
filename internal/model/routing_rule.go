package model

type RoutingRule struct {
	ID              string          `db:"id" json:"id"`
	TenantID        string          `db:"tenant_id" json:"-"`
	Name            string          `db:"name" json:"name"`
	ProviderID      string          `db:"provider_id" json:"-"`
	Provider        string          `json:"provider"`  // populated via JOIN
	ModelID         *string         `db:"model_id" json:"-"`
	Model           string          `json:"model"`     // populated via JOIN
	Strategy        string   `db:"strategy" json:"strategy"`
	Weight          *float64        `db:"weight" json:"weight"`
	FallbackModelID *string         `db:"fallback_model_id" json:"-"`
	FallbackModel   *string         `json:"fallbackModel"` // populated via JOIN
	TimeoutMs       int             `db:"timeout_ms" json:"timeout"`
	RateLimit       int             `db:"rate_limit" json:"rateLimit"`
	Enabled         bool            `db:"enabled" json:"enabled"`
	CreatedAt       string   `db:"created_at" json:"-"`
	UpdatedAt       string   `db:"updated_at" json:"-"`
}
