package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type CostHandler struct {
	svc *service.CostService
}

func NewCostHandler(svc *service.CostService) *CostHandler {
	return &CostHandler{svc: svc}
}

func (h *CostHandler) Overview(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	overview, err := h.svc.GetOverview(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取成本概览失败")
		return
	}
	response.Success(c, overview)
}

func (h *CostHandler) TokenCosts(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	costs, err := h.svc.GetTokenCosts(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取 Token 成本失败")
		return
	}
	response.Success(c, costs)
}

func (h *CostHandler) DeptCosts(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	costs, err := h.svc.GetDeptCosts(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取部门成本失败")
		return
	}
	response.Success(c, costs)
}

func (h *CostHandler) Trends(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	trends, err := h.svc.GetTrends(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取成本趋势失败")
		return
	}
	response.Success(c, trends)
}

func (h *CostHandler) Budgets(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	budgets, err := h.svc.GetBudgets(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取预算数据失败")
		return
	}
	response.Success(c, budgets)
}
