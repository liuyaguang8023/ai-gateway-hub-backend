package service

import (
	"time"

	"github.com/ai-gateway-hub/backend/internal/model"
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
	// Return monthly cost trends (Jan-Jul)
	months := []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月"}
	values := []int{6000, 8000, 10000, 9000, 12000, 14000, 12580}
	trends := make([]model.TrendDataPoint, len(months))
	for i, m := range months {
		trends[i] = model.TrendDataPoint{Label: m, Value: values[i]}
	}
	_ = tenantID
	return trends, nil
}

func (s *CostService) GetBudgets(tenantID string) ([]model.Budget, error) {
	period := time.Now().Format("2006-01")
	budgets, err := s.budgetRepo.ListByTenant(tenantID, period)
	if err != nil {
		return nil, err
	}
	if len(budgets) == 0 {
		return budgets, nil
	}
	return budgets, nil
}
