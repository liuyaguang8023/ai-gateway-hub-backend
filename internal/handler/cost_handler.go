package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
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

func (h *CostHandler) CreateBudget(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	var req service.CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供部门名称和预算金额")
		return
	}

	budget, err := h.svc.CreateBudget(tenantID, req)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "创建预算失败")
		return
	}
	response.Created(c, budget)
}

func (h *CostHandler) UpdateBudget(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	var req struct {
		Amount float64 `json:"amount" binding:"required,min=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供有效的预算金额")
		return
	}

	budget, err := h.svc.UpdateBudget(tenantID, c.Param("id"), req.Amount)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "更新预算失败")
		return
	}
	response.Success(c, budget)
}

func (h *CostHandler) DeleteBudget(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	if err := h.svc.DeleteBudget(tenantID, c.Param("id")); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "删除预算失败")
		return
	}
	response.Message(c, "预算已删除")
}
