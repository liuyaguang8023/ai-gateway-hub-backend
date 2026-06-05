package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type DashboardService struct {
	providerRepo *repository.ProviderRepo
	modelRepo    *repository.ModelRepo
	callLogRepo  *repository.CallLogRepo
	auditLogRepo *repository.AuditLogRepo
	userRepo     *repository.UserRepo
	costSvc      *CostService
	metricsSvc   *MetricsService
}

func NewDashboardService(
	providerRepo *repository.ProviderRepo,
	modelRepo *repository.ModelRepo,
	callLogRepo *repository.CallLogRepo,
	auditLogRepo *repository.AuditLogRepo,
	userRepo *repository.UserRepo,
	costSvc *CostService,
	metricsSvc *MetricsService,
) *DashboardService {
	return &DashboardService{
		providerRepo: providerRepo,
		modelRepo:    modelRepo,
		callLogRepo:  callLogRepo,
		auditLogRepo: auditLogRepo,
		userRepo:     userRepo,
		costSvc:      costSvc,
		metricsSvc:   metricsSvc,
	}
}

func (s *DashboardService) GetOverview(tenantID string) (*model.DashboardOverview, error) {
	metrics, err := s.callLogRepo.GetMetricsSnapshot(tenantID)
	if err != nil {
		// Fallback to in-memory snapshot if DB query fails
		metrics = s.metricsSvc.GetSnapshot()
	}

	providerCount, _ := s.providerRepo.CountByTenant(tenantID)
	modelCount, _ := s.modelRepo.CountByTenant(tenantID)

	_, _, totalTokens, _ := s.callLogRepo.GetTotalTokens(tenantID)
	cost, _ := s.callLogRepo.GetMonthlyCost(tenantID)

	// Real MAAT: count distinct tenants active this month
	maat, _ := s.callLogRepo.CountDistinctActiveTenants()

	// Real onboarding rate: active users / total users for this tenant
	totalUsers, _ := s.userRepo.CountByTenant(tenantID)
	activeUsers, _ := s.userRepo.CountActiveByTenant(tenantID)
	onboardingRate := 0.0
	if totalUsers > 0 {
		onboardingRate = (float64(activeUsers) / float64(totalUsers)) * 100
	}

	return &model.DashboardOverview{
		MAAT:           float64(maat),
		P99Latency:     metrics.P99Latency,
		TotalTokens:    totalTokens,
		OnboardingRate: onboardingRate,
		ErrorRate:      metrics.ErrorRate,
		GatewayStatus:  "running",
		ProviderCount:  providerCount,
		ModelCount:     modelCount,
		Uptime:         "99.9%",
		Cost:           cost,
	}, nil
}

func (s *DashboardService) GetTrends(tenantID string, days int) ([]model.TrendDataPoint, error) {
	trends, err := s.callLogRepo.GetDailyCallTrends(tenantID, days)
	if err != nil {
		return nil, err
	}
	return trends, nil
}

func (s *DashboardService) GetAlerts(tenantID string) ([]model.AlertItem, error) {
	// Pull recent warning/critical audit logs as alerts
	logs, _, err := s.auditLogRepo.List(tenantID, "", "warning,critical", "", "", "", 1, 20)
	if err != nil {
		return []model.AlertItem{}, nil
	}

	alerts := make([]model.AlertItem, 0, len(logs))
	for _, l := range logs {
		level := model.LogLevel(l.Level)
		category := "system"
		switch l.EventType {
		case "model.status_change", "model.error", "model.latency":
			category = "model"
		case "budget.warning", "budget.exceeded", "cost.spike":
			category = "cost"
		case "security.auth_failure", "security.suspicious", "security.data_leak":
			category = "security"
		}
		alerts = append(alerts, model.AlertItem{
			ID:       l.ID,
			Level:    level,
			Title:    l.Description,
			Time:     l.CreatedAt,
			Category: category,
		})
	}

	// If no alerts from DB, return empty (not hardcoded)
	return alerts, nil
}
