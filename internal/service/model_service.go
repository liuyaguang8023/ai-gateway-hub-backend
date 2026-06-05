package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type ModelService struct {
	repo         *repository.ModelRepo
	providerRepo *repository.ProviderRepo
}

func NewModelService(repo *repository.ModelRepo, providerRepo *repository.ProviderRepo) *ModelService {
	return &ModelService{repo: repo, providerRepo: providerRepo}
}

func (s *ModelService) List(tenantID, search, status, provider string) ([]model.ModelDef, error) {
	return s.repo.List(tenantID, search, status, provider)
}

func (s *ModelService) Get(id string) (*model.ModelDef, error) {
	m, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.NotFoundError("模型")
	}
	return m, nil
}

type UpdateModelRequest struct {
	Status        string  `json:"status"`
	ContextWindow string  `json:"contextWindow"`
	ModelType     string  `json:"modelType"`
	PricingInput  float64 `json:"pricingInput"`
	PricingOutput float64 `json:"pricingOutput"`
	TodayCalls    int     `json:"todayCalls"`
	AvgLatencyMs  *int    `json:"avgLatencyMs"`
}

type CreateModelRequest struct {
	Name          string  `json:"name" binding:"required"`
	ProviderID    string  `json:"providerId" binding:"required"`
	Version       string  `json:"version"`
	ContextWindow string  `json:"contextWindow"`
	ModelType     string  `json:"modelType"`
	PricingInput  float64 `json:"pricingInput"`
	PricingOutput float64 `json:"pricingOutput"`
}

func (s *ModelService) Create(tenantID string, req CreateModelRequest) (*model.ModelDef, error) {
	// Validate the provider belongs to this tenant
	providers, err := s.providerRepo.ListByTenant(tenantID)
	if err != nil {
		return nil, apperror.InternalError("查询 Provider 失败")
	}
	found := false
	for _, p := range providers {
		if p.ID == req.ProviderID {
			found = true
			break
		}
	}
	if !found {
		return nil, &apperror.AppError{StatusCode: 400, Code: "INVALID_PROVIDER", Message: "Provider 不存在或无权访问"}
	}

	version := req.Version
	if version == "" { version = "v1.0.0" }

	m := &model.ModelDef{
		ProviderID:    req.ProviderID,
		Name:          req.Name,
		Version:       version,
		ContextWindow: req.ContextWindow,
		ModelType:     req.ModelType,
		PricingInput:  req.PricingInput,
		PricingOutput: req.PricingOutput,
		Status:        string(model.StatusOnline),
	}

	if err := s.repo.Create(m); err != nil {
		return nil, apperror.InternalError("创建模型失败")
	}
	return m, nil
}

func (s *ModelService) Update(id string, req UpdateModelRequest) (*model.ModelDef, error) {
	m, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperror.NotFoundError("模型")
	}

	if req.Status != "" {
		m.Status = req.Status
	}
	if req.ContextWindow != "" {
		m.ContextWindow = req.ContextWindow
	}
	if req.ModelType != "" {
		m.ModelType = req.ModelType
	}
	if req.PricingInput > 0 {
		m.PricingInput = req.PricingInput
	}
	if req.PricingOutput > 0 {
		m.PricingOutput = req.PricingOutput
	}
	m.TodayCalls = req.TodayCalls
	m.AvgLatencyMs = req.AvgLatencyMs

	if err := s.repo.Update(id, m); err != nil {
		return nil, err
	}
	return m, nil
}
