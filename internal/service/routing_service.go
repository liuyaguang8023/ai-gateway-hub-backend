package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type RoutingService struct {
	repo *repository.RoutingRuleRepo
}

func NewRoutingService(repo *repository.RoutingRuleRepo) *RoutingService {
	return &RoutingService{repo: repo}
}

func (s *RoutingService) List(tenantID string) ([]model.RoutingRule, error) {
	return s.repo.ListByTenant(tenantID)
}

func (s *RoutingService) Create(rule *model.RoutingRule) error {
	return s.repo.Create(rule)
}

func (s *RoutingService) Update(tenantID, id string, updates map[string]interface{}) error {
	_, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return apperror.NotFoundError("路由规则")
	}
	return s.repo.Update(id, updates)
}

func (s *RoutingService) Delete(tenantID, id string) error {
	_, err := s.repo.FindByID(tenantID, id)
	if err != nil {
		return apperror.NotFoundError("路由规则")
	}
	return s.repo.Delete(id)
}
