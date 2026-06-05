package service

import (
	"time"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/crypto"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type ApiKeyService struct {
	repo *repository.ApiKeyRepo
	cfg  *config.Config
}

func NewApiKeyService(repo *repository.ApiKeyRepo, cfg *config.Config) *ApiKeyService {
	return &ApiKeyService{repo: repo, cfg: cfg}
}

type CreateApiKeyRequest struct {
	Name   string `json:"name" binding:"required"`
	Model  string `json:"model"`
	Scope  string `json:"scope"`
	Expiry string `json:"expiry"`
	Note   string `json:"note"`
}

func (s *ApiKeyService) List(tenantID string) ([]model.ApiKey, error) {
	return s.repo.ListByTenant(tenantID)
}

func (s *ApiKeyService) Create(tenantID, userID string, req CreateApiKeyRequest) (*model.ApiKey, error) {
	scope := req.Scope
	if scope == "" {
		scope = string(model.ScopeFull)
	}

	fullKey := crypto.GenerateAPIKey(s.cfg.Auth.APIKeyPrefix)
	keyHash := crypto.HashAPIKey(fullKey)
	keyPreview := crypto.ExtractKeyPrefix(fullKey)

	// Calculate expiry
	var expiresAt string
	switch req.Expiry {
	case "1year":
		expiresAt = time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	case "6months":
		expiresAt = time.Now().AddDate(0, 6, 0).Format("2006-01-02")
	case "90days":
		expiresAt = time.Now().AddDate(0, 0, 90).Format("2006-01-02")
	default:
		expiresAt = time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	}

	var modelID *string
	if req.Model != "" && req.Model != "all" {
		modelID = &req.Model
	}

	key := &model.ApiKey{
		TenantID:  tenantID,
		UserID:    userID,
		Name:      req.Name,
		KeyHash:   keyHash,
		KeyPrefix: keyPreview,
		Scope:     scope,
		ModelID:   modelID,
		ExpiresAt: &expiresAt,
		Status:    string(model.KeyStatusActive),
	}

	if err := s.repo.Create(key); err != nil {
		return nil, apperror.InternalError("创建 API Key 失败")
	}

	key.FullKey = fullKey
	key.KeyPreview = keyPreview
	return key, nil
}

func (s *ApiKeyService) Revoke(tenantID, id string) error {
	keys, err := s.repo.ListByTenant(tenantID)
	if err != nil {
		return err
	}
	found := false
	for _, k := range keys {
		if k.ID == id {
			found = true
			break
		}
	}
	if !found {
		return apperror.NotFoundError("API Key")
	}
	return s.repo.UpdateStatus(id, string(model.KeyStatusRevoked))
}

func (s *ApiKeyService) Rotate(tenantID, id string) (*model.ApiKey, error) {
	keys, err := s.repo.ListByTenant(tenantID)
	if err != nil {
		return nil, err
	}
	found := false
	for _, k := range keys {
		if k.ID == id {
			found = true
			break
		}
	}
	if !found {
		return nil, apperror.NotFoundError("API Key")
	}

	newFullKey := crypto.GenerateAPIKey(s.cfg.Auth.APIKeyPrefix)
	newKeyHash := crypto.HashAPIKey(newFullKey)
	newKeyPreview := crypto.ExtractKeyPrefix(newFullKey)

	if err := s.repo.Rotate(id, newKeyHash, newKeyPreview); err != nil {
		return nil, apperror.InternalError("轮换 API Key 失败")
	}

	return &model.ApiKey{FullKey: newFullKey, KeyPreview: newKeyPreview}, nil
}

// Renew extends the expiry of an expired key by 1 year.
func (s *ApiKeyService) Renew(tenantID, id string) (*model.ApiKey, error) {
	keys, err := s.repo.ListByTenant(tenantID)
	if err != nil {
		return nil, err
	}
	found := false
	var target *model.ApiKey
	for i, k := range keys {
		if k.ID == id {
			found = true
			target = &keys[i]
			break
		}
	}
	if !found {
		return nil, apperror.NotFoundError("API Key")
	}
	if target.Status != string(model.KeyStatusExpired) {
		return nil, &apperror.AppError{StatusCode: 400, Code: "INVALID_STATE", Message: "只有已过期的 Key 才能续期"}
	}

	newExpiry := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	newFullKey := crypto.GenerateAPIKey(s.cfg.Auth.APIKeyPrefix)
	newKeyHash := crypto.HashAPIKey(newFullKey)
	newKeyPreview := crypto.ExtractKeyPrefix(newFullKey)

	if err := s.repo.Renew(id, newKeyHash, newKeyPreview, newExpiry); err != nil {
		return nil, apperror.InternalError("续期 API Key 失败")
	}

	return &model.ApiKey{ID: id, FullKey: newFullKey, KeyPreview: newKeyPreview, Status: string(model.KeyStatusActive), ExpiresAt: &newExpiry}, nil
}

func (s *ApiKeyService) ValidateKey(keyStr string) (*model.ApiKey, error) {
	keyHash := crypto.HashAPIKey(keyStr)
	key, err := s.repo.FindByHash(keyHash)
	if err != nil {
		return nil, apperror.AuthError("API Key 无效")
	}
	if key.Status != string(model.KeyStatusActive) {
		return nil, apperror.AuthError("API Key 已失效")
	}
	if key.ExpiresAt != nil {
		expiry, err := time.Parse("2006-01-02", *key.ExpiresAt)
		if err == nil && time.Now().After(expiry) {
			return nil, apperror.AuthError("API Key 已过期")
		}
	}
	return key, nil
}
