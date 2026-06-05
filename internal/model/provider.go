package model

type Provider struct {
	ID               string   `db:"id" json:"id"`
	TenantID         string   `db:"tenant_id" json:"tenantId"`
	Name             string   `db:"name" json:"name"`
	Type             string   `db:"type" json:"type"`
	Vendor           string   `db:"vendor" json:"vendor"`
	Endpoint         string   `db:"endpoint" json:"endpoint"`
	APIKeyEncrypted  *string  `db:"api_key_encrypted" json:"-"`
	APIKeyConfigured bool     `json:"apiKeyConfigured"`
	ProxyEnabled     bool     `db:"proxy_enabled" json:"proxyEnabled"`
	Status           string   `db:"status" json:"status"`
	LatencyMs        *int     `db:"latency_ms" json:"latency"`
	Models           []string `json:"models"`
	ModelsJSON       string   `db:"models" json:"-"`
	MonthlyCost      float64  `json:"monthlyCost"`
	CreatedAt        string   `db:"created_at" json:"createdAt"`
	UpdatedAt        string   `db:"updated_at" json:"updatedAt"`
}

// ProviderHealth represents provider health status for dashboard.
type ProviderHealth struct {
	ProviderName string        `json:"providerName"`
	Status       GatewayStatus `json:"status"`
	ModelsOnline int           `json:"modelsOnline"`
	ModelsTotal  int           `json:"modelsTotal"`
	Latency      *int          `json:"latency"`
}
