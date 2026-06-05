package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type ApiKeyRepo struct{ db *sqlx.DB }

func NewApiKeyRepo(db *sqlx.DB) *ApiKeyRepo { return &ApiKeyRepo{db: db} }

func (r *ApiKeyRepo) ListByTenant(tenantID string) ([]model.ApiKey, error) {
	query := `SELECT ak.*, u.name as owner_name, COALESCE(m.name, '全部模型') as model_name
		FROM api_keys ak
		LEFT JOIN users u ON ak.user_id = u.id
		LEFT JOIN models m ON ak.model_id = m.id
		WHERE ak.tenant_id = ?
		ORDER BY ak.created_at DESC`

	var rows []struct {
		model.ApiKey
		OwnerName string `db:"owner_name"`
		ModelName string `db:"model_name"`
	}
	err := r.db.Select(&rows, query, tenantID)
	if err != nil { return nil, err }

	keys := make([]model.ApiKey, len(rows))
	for i, row := range rows {
		k := row.ApiKey
		k.Owner = row.OwnerName
		k.Model = row.ModelName
		if len(k.KeyPrefix) > 15 {
			k.KeyPreview = k.KeyPrefix[:8] + "..." + k.KeyPrefix[len(k.KeyPrefix)-4:]
		} else {
			k.KeyPreview = k.KeyPrefix
		}
		keys[i] = k
	}
	return keys, nil
}

func (r *ApiKeyRepo) FindByHash(keyHash string) (*model.ApiKey, error) {
	var k model.ApiKey
	err := r.db.Get(&k, "SELECT * FROM api_keys WHERE key_hash = ?", keyHash)
	if err != nil { return nil, err }
	return &k, nil
}

func (r *ApiKeyRepo) Create(key *model.ApiKey) error {
	if key.ID == "" { key.ID = uuid.New().String() }
	key.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	_, err := r.db.Exec(
		"INSERT INTO api_keys (id, tenant_id, user_id, name, key_hash, key_prefix, scope, model_id, expires_at, status, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
		key.ID, key.TenantID, key.UserID, key.Name, key.KeyHash, key.KeyPrefix,
		key.Scope, key.ModelID, key.ExpiresAt, key.Status, key.CreatedAt,
	)
	// Set the owner and model info
	var ownerName, modelName string
	r.db.Get(&ownerName, "SELECT name FROM users WHERE id = ?", key.UserID)
	if key.ModelID != nil && *key.ModelID != "" {
		r.db.Get(&modelName, "SELECT name FROM models WHERE id = ?", *key.ModelID)
	} else { modelName = "全部模型" }
	key.Owner = ownerName
	key.Model = modelName
	return err
}

func (r *ApiKeyRepo) UpdateStatus(id string, status string) error {
	_, err := r.db.Exec("UPDATE api_keys SET status = ? WHERE id = ?", status, id)
	return err
}

func (r *ApiKeyRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM api_keys WHERE id = ?", id)
	return err
}

func (r *ApiKeyRepo) Rotate(id, newKeyHash, newKeyPrefix string) error {
	_, err := r.db.Exec("UPDATE api_keys SET key_hash = ?, key_prefix = ? WHERE id = ?", newKeyHash, newKeyPrefix, id)
	return err
}

func (r *ApiKeyRepo) Renew(id, newKeyHash, newKeyPrefix, expiresAt string) error {
	_, err := r.db.Exec("UPDATE api_keys SET key_hash = ?, key_prefix = ?, expires_at = ?, status = 'active' WHERE id = ?",
		newKeyHash, newKeyPrefix, expiresAt, id)
	return err
}
