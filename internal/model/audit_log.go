package model

type AuditLog struct {
	ID          string  `db:"id" json:"id"`
	TenantID    string  `db:"tenant_id" json:"tenantId"`
	EventType   string  `db:"event_type" json:"eventType"`
	Level       string  `db:"level" json:"level"`
	Operator    string  `db:"operator" json:"operator"`
	Description string  `db:"description" json:"description"`
	IP          string  `db:"ip" json:"ip"`
	Model       *string `db:"model" json:"model"`
	CreatedAt   string  `db:"created_at" json:"createdAt"`
	Time        string  `json:"time"` // formatted display string
}

// AlertItem represents a dashboard alert.
type AlertItem struct {
	ID       string   `json:"id"`
	Level    LogLevel `json:"level"`
	Title    string   `json:"title"`
	Time     string   `json:"time"`
	Category string   `json:"category"` // model, cost, security, system
}
