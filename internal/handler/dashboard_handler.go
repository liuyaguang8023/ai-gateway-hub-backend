package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/repository"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type DashboardHandler struct {
	dashboardSvc *service.DashboardService
	providerSvc  *service.ProviderService
	metricsSvc   *service.MetricsService
	modelRepo    *repository.ModelRepo
}

func NewDashboardHandler(
	dashboardSvc *service.DashboardService,
	providerSvc *service.ProviderService,
	metricsSvc *service.MetricsService,
	modelRepo *repository.ModelRepo,
) *DashboardHandler {
	return &DashboardHandler{
		dashboardSvc: dashboardSvc,
		providerSvc:  providerSvc,
		metricsSvc:   metricsSvc,
		modelRepo:    modelRepo,
	}
}

func (h *DashboardHandler) Overview(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	overview, err := h.dashboardSvc.GetOverview(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取概览失败")
		return
	}
	response.Success(c, overview)
}

func (h *DashboardHandler) Metrics(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	h.metricsSvc.RefreshFromDB(tenantID)
	metrics := h.metricsSvc.GetSnapshot()
	response.Success(c, metrics)
}

func (h *DashboardHandler) Trends(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	trends, err := h.dashboardSvc.GetTrends(tenantID, days)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取趋势失败")
		return
	}
	response.Success(c, trends)
}

func (h *DashboardHandler) Health(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	health, err := h.providerSvc.GetHealth(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取健康状态失败")
		return
	}
	response.Success(c, health)
}

func (h *DashboardHandler) Alerts(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	alerts, err := h.dashboardSvc.GetAlerts(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取告警失败")
		return
	}
	response.Success(c, alerts)
}
