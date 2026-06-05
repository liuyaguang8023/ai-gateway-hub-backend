package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type DashboardService struct {
	providerRepo *repository.ProviderRepo
	modelRepo    *repository.ModelRepo
	callLogRepo  *repository.CallLogRepo
	costSvc      *CostService
	metricsSvc   *MetricsService
}

func NewDashboardService(
	providerRepo *repository.ProviderRepo,
	modelRepo *repository.ModelRepo,
	callLogRepo *repository.CallLogRepo,
	costSvc *CostService,
	metricsSvc *MetricsService,
) *DashboardService {
	return &DashboardService{
		providerRepo: providerRepo,
		modelRepo:    modelRepo,
		callLogRepo:  callLogRepo,
		costSvc:      costSvc,
		metricsSvc:   metricsSvc,
	}
}

func (s *DashboardService) GetOverview(tenantID string) (*model.DashboardOverview, error) {
	metrics := s.metricsSvc.GetSnapshot()

	providerCount, _ := s.providerRepo.CountByTenant(tenantID)
	modelCount, _ := s.modelRepo.CountByTenant(tenantID)

	_, _, totalTokens, _ := s.callLogRepo.GetTotalTokens(tenantID)
	cost, _ := s.callLogRepo.GetMonthlyCost(tenantID)

	return &model.DashboardOverview{
		MAAT:           500,
		P99Latency:     metrics.P99Latency,
		TotalTokens:    totalTokens,
		OnboardingRate: 73,
		ErrorRate:      metrics.ErrorRate,
		GatewayStatus:  "running",
		ProviderCount:  providerCount,
		ModelCount:     modelCount,
		Uptime:         "99.9%",
		Cost:           cost,
	}, nil
}

func (s *DashboardService) GetTrends(tenantID string, days int) ([]model.TrendDataPoint, error) {
	dayNames := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	baseValues := []int{28000, 32000, 35000, 38000, 40000, 42180, 41000}

	trends := make([]model.TrendDataPoint, days)
	for i := 0; i < days && i < len(baseValues); i++ {
		prev := baseValues[i] - 5000
		if prev < 0 {
			prev = 20000
		}
		trends[i] = model.TrendDataPoint{
			Label:         dayNames[i%7],
			Value:         baseValues[i],
			PreviousValue: prev,
		}
	}
	_ = tenantID
	return trends, nil
}

func (s *DashboardService) GetAlerts(tenantID string) ([]model.AlertItem, error) {
	_ = tenantID
	return []model.AlertItem{
		{ID: "1", Level: model.LevelCritical, Title: "Llama 3 70B 节点全部离线 — 已触发故障转移", Time: "5 分钟前", Category: "model"},
		{ID: "2", Level: model.LevelWarning, Title: "Gemini 1.5 Pro P99 延迟超过阈值（62ms > 50ms）", Time: "23 分钟前", Category: "model"},
		{ID: "3", Level: model.LevelWarning, Title: "研发部门 API 调用预算已达 85%", Time: "1 小时前", Category: "cost"},
		{ID: "4", Level: model.LevelInfo, Title: "Mistral Large 模型版本更新至 v2.1.0", Time: "3 小时前", Category: "system"},
		{ID: "5", Level: model.LevelWarning, Title: "检测到敏感数据泄露风险：Key sk-old-c9d2 请求包含疑似 API Key", Time: "4 小时前", Category: "security"},
	}, nil
}
