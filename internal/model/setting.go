package model

type Setting struct {
	ID       string `db:"id" json:"id"`
	TenantID string `db:"tenant_id" json:"tenantId"`
	Key      string `db:"key" json:"key"`
	Value    string `db:"value" json:"value"`
}

// TenantSettings represents all settings for a tenant.
type TenantSettings struct {
	PlatformName     string `json:"platformName"`
	DefaultLanguage  string `json:"defaultLanguage"`
	Timezone         string `json:"timezone"`
	DataRetention    string `json:"dataRetention"`
	Theme            string `json:"theme"`
	Force2FA         bool   `json:"force2FA"`
	AutoKeyRotation  bool   `json:"autoKeyRotation"`
	IPWhitelist      bool   `json:"ipWhitelist"`
	SensitiveDataDet bool   `json:"sensitiveDataDet"`
}
