package service

import (
	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/crypto"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type ProviderService struct {
	repo *repository.ProviderRepo
	cfg  *config.Config
}

func NewProviderService(repo *repository.ProviderRepo, cfg *config.Config) *ProviderService {
	return &ProviderService{repo: repo, cfg: cfg}
}

func (s *ProviderService) List(tenantID string) ([]model.Provider, error) {
	return s.repo.ListByTenant(tenantID)
}

func (s *ProviderService) Get(tenantID, id string) (*model.Provider, error) {
	p, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return nil, apperror.NotFoundError("Provider")
	}
	return p, nil
}

func (s *ProviderService) Update(tenantID, id string, updates map[string]interface{}) error {
	_, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return apperror.NotFoundError("Provider")
	}

	// If API key is being updated, encrypt it
	if apiKey, ok := updates["apiKey"]; ok && apiKey.(string) != "" && apiKey.(string) != "••••••••••••••••" {
		encrypted, err := crypto.Encrypt(apiKey.(string), s.cfg.Auth.EncryptionKey)
		if err != nil {
			return apperror.InternalError("API Key 加密失败")
		}
		updates["api_key_encrypted"] = encrypted
		delete(updates, "apiKey")
	}

	// Convert proxyEnabled to int
	if pe, ok := updates["proxyEnabled"]; ok {
		if pe.(bool) {
			updates["proxy_enabled"] = 1
		} else {
			updates["proxy_enabled"] = 0
		}
		delete(updates, "proxyEnabled")
	}

	if err := s.repo.Update(id, updates); err != nil {
		return apperror.InternalError("保存配置失败")
	}
	return nil
}

func (s *ProviderService) Toggle(tenantID, id string, enabled bool) error {
	_, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return apperror.NotFoundError("Provider")
	}
	return s.repo.Toggle(id, enabled)
}

type CreateProviderRequest struct {
	Name    string   `json:"name" binding:"required"`
	Vendor  string   `json:"vendor" binding:"required"`
	Type    string   `json:"type"`
	Endpoint string  `json:"endpoint" binding:"required"`
	ApiKey  string   `json:"apiKey"`
	Models  []string `json:"models"`
}

func (s *ProviderService) Create(tenantID string, req CreateProviderRequest) (*model.Provider, error) {
	var encryptedKey *string
	if req.ApiKey != "" {
		enc, err := crypto.Encrypt(req.ApiKey, s.cfg.Auth.EncryptionKey)
		if err != nil {
			return nil, apperror.InternalError("API Key 加密失败")
		}
		encryptedKey = &enc
	}

	providerType := req.Type
	if providerType == "" {
		providerType = req.Vendor
	}

	models := req.Models
	if len(models) == 0 {
		models = []string{}
	}

	p := &model.Provider{
		TenantID:        tenantID,
		Name:            req.Name,
		Type:            providerType,
		Vendor:          req.Vendor,
		Endpoint:        req.Endpoint,
		APIKeyEncrypted: encryptedKey,
		APIKeyConfigured: req.ApiKey != "",
		ProxyEnabled:    false,
		Status:          string(model.StatusOnline),
		Models:          models,
	}

	if err := s.repo.Create(p); err != nil {
		return nil, apperror.InternalError("创建 Provider 失败")
	}
	return p, nil
}

func (s *ProviderService) GetHealth(tenantID string) ([]model.ProviderHealth, error) {
	providers, err := s.repo.ListByTenant(tenantID)
	if err != nil {
		return nil, err
	}

	health := make([]model.ProviderHealth, len(providers))
	for i, p := range providers {
		modelsOnline := 0
		for _, _ = range p.Models {
			// In a real implementation, we'd check model statuses
			if p.Status == string(model.StatusOnline) {
				modelsOnline = len(p.Models)
			} else if p.Status == string(model.StatusDegraded) {
				modelsOnline = len(p.Models) / 2
			}
		}
		health[i] = model.ProviderHealth{
			ProviderName: p.Name,
			Status:       model.GatewayStatus(p.Status),
			ModelsOnline: modelsOnline,
			ModelsTotal:  len(p.Models),
			Latency:      p.LatencyMs,
		}
	}
	return health, nil
}
