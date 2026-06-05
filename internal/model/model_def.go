package model

// ModelDef represents an AI model in the catalog.
type ModelDef struct {
	ID            string    `db:"id" json:"id"`
	ProviderID    string    `db:"provider_id" json:"providerId"`
	Name          string    `db:"name" json:"name"`
	Version       string    `db:"version" json:"version"`
	Provider      string    `json:"provider"` // populated via JOIN
	Status        string    `db:"status" json:"status"`
	TodayCalls    int       `db:"today_calls" json:"todayCalls"`
	AvgLatencyMs  *int      `db:"avg_latency_ms" json:"avgLatency"`
	ContextWindow string    `db:"context_window" json:"contextWindow"`
	ModelType     string    `db:"model_type" json:"modelType"`
	PricingInput  float64   `db:"pricing_input" json:"pricingInput"`
	PricingOutput float64   `db:"pricing_output" json:"pricingOutput"`
	Pricing       string    `json:"pricing"` // formatted display string
	CreatedAt     string `db:"created_at" json:"createdAt"`
	UpdatedAt     string `db:"updated_at" json:"updatedAt"`
}
