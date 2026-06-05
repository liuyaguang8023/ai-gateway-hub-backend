package service

import (
	"time"

	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type CostService struct {
	callLogRepo *repository.CallLogRepo
	budgetRepo  *repository.BudgetRepo
}

func NewCostService(callLogRepo *repository.CallLogRepo, budgetRepo *repository.BudgetRepo) *CostService {
	return &CostService{callLogRepo: callLogRepo, budgetRepo: budgetRepo}
}

func (s *CostService) GetOverview(tenantID string) (*model.CostOverview, error) {
	monthlyCost, err := s.callLogRepo.GetMonthlyCost(tenantID)
	if err != nil {
		return nil, err
	}

	inputTokens, outputTokens, totalTokens, err := s.callLogRepo.GetTotalTokens(tenantID)
	if err != nil {
		return nil, err
	}

	monthlyBudget, err := s.budgetRepo.GetMonthlyBudget(tenantID)
	if err != nil {
		monthlyBudget = 18500 // fallback
	}

	budgetPercent := 0.0
	if monthlyBudget > 0 {
		budgetPercent = (monthlyCost / monthlyBudget) * 100
	}

	avgCost := 0.0
	if totalTokens > 0 {
		avgCost = (monthlyCost / float64(totalTokens)) * 1000
	}

	return &model.CostOverview{
		MonthlyTotal:       monthlyCost,
		BudgetUsedPercent:  budgetPercent,
		MonthlyBudget:      monthlyBudget,
		TotalTokens:        totalTokens,
		InputTokens:        inputTokens,
		OutputTokens:       outputTokens,
		AvgCostPer1kTokens: avgCost,
	}, nil
}

func (s *CostService) GetTokenCosts(tenantID string) ([]model.TokenCostItem, error) {
	return s.callLogRepo.GetTokenCosts(tenantID)
}

func (s *CostService) GetDeptCosts(tenantID string) ([]model.DeptCostItem, error) {
	return s.callLogRepo.GetDeptCosts(tenantID)
}

func (s *CostService) GetTrends(tenantID string) ([]model.TrendDataPoint, error) {
	trends, err := s.callLogRepo.GetMonthlyCostTrends(tenantID, 7)
	if err != nil {
		return nil, err
	}
	// If no data yet, return empty instead of hardcoded values
	return trends, nil
}

func (s *CostService) GetBudgets(tenantID string) ([]model.Budget, error) {
	period := time.Now().Format("2006-01")
	budgets, err := s.budgetRepo.ListByTenant(tenantID, period)
	if err != nil {
		return nil, err
	}
	return budgets, nil
}

type CreateBudgetRequest struct {
	Department string  `json:"department" binding:"required"`
	Amount     float64 `json:"amount" binding:"required,min=0"`
}

func (s *CostService) CreateBudget(tenantID string, req CreateBudgetRequest) (*model.Budget, error) {
	b := &model.Budget{
		TenantID:   tenantID,
		Department: req.Department,
		Amount:     req.Amount,
		Period:     time.Now().Format("2006-01"),
	}
	if err := s.budgetRepo.Create(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *CostService) UpdateBudget(tenantID, id string, amount float64) (*model.Budget, error) {
	b, err := s.budgetRepo.FindByID(id, tenantID)
	if err != nil {
		return nil, &apperror.AppError{StatusCode: 404, Code: "NOT_FOUND", Message: "预算记录不存在"}
	}
	b.Amount = amount
	if err := s.budgetRepo.Update(id, tenantID, amount); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *CostService) DeleteBudget(tenantID, id string) error {
	_, err := s.budgetRepo.FindByID(id, tenantID)
	if err != nil {
		return &apperror.AppError{StatusCode: 404, Code: "NOT_FOUND", Message: "预算记录不存在"}
	}
	return s.budgetRepo.Delete(id, tenantID)
}
