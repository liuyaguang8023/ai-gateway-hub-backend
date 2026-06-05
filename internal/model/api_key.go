package model

type ApiKey struct {
	ID        string  `db:"id" json:"id"`
	TenantID  string  `db:"tenant_id" json:"tenantId"`
	UserID    string  `db:"user_id" json:"userId"`
	Name      string  `db:"name" json:"name"`
	KeyHash   string  `db:"key_hash" json:"-"`
	KeyPrefix string  `db:"key_prefix" json:"keyPrefix"`
	Scope     string  `db:"scope" json:"scope"`
	ModelID   *string `db:"model_id" json:"modelId"`
	ExpiresAt *string `db:"expires_at" json:"expiresAt"`
	Status    string  `db:"status" json:"status"`
	CreatedAt string  `db:"created_at" json:"createdAt"`

	// Non-db fields for responses
	Owner      string `json:"owner,omitempty"`
	Model      string `json:"model,omitempty"`
	KeyPreview string `json:"keyPreview,omitempty"`
	FullKey    string `json:"fullKey,omitempty"` // only returned on creation
}
