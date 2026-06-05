package repository

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type SettingRepo struct{ db *sqlx.DB }

func NewSettingRepo(db *sqlx.DB) *SettingRepo { return &SettingRepo{db: db} }

func (r *SettingRepo) GetByTenant(tenantID string) (map[string]string, error) {
	var settings []model.Setting
	err := r.db.Select(&settings, "SELECT * FROM settings WHERE tenant_id = ?", tenantID)
	if err != nil { return nil, err }

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}
	return result, nil
}

func (r *SettingRepo) Upsert(tenantID, key, value string) error {
	existing := model.Setting{}
	err := r.db.Get(&existing, "SELECT * FROM settings WHERE tenant_id = ? AND key = ?", tenantID, key)
	if err != nil {
		// Insert
		id := uuid.New().String()
		_, err = r.db.Exec("INSERT INTO settings (id, tenant_id, key, value) VALUES (?,?,?,?)", id, tenantID, key, value)
		return err
	}
	// Update
	_, err = r.db.Exec("UPDATE settings SET value = ? WHERE tenant_id = ? AND key = ?", value, tenantID, key)
	return err
}
