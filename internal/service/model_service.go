package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type ModelService struct {
	repo *repository.ModelRepo
}

func NewModelService(repo *repository.ModelRepo) *ModelService {
	return &ModelService{repo: repo}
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
