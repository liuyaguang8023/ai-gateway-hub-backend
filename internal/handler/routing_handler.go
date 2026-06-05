package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type RoutingHandler struct {
	svc *service.RoutingService
}

func NewRoutingHandler(svc *service.RoutingService) *RoutingHandler {
	return &RoutingHandler{svc: svc}
}

func (h *RoutingHandler) List(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	rules, err := h.svc.List(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取路由规则失败")
		return
	}
	response.Success(c, rules)
}

func (h *RoutingHandler) Create(c *gin.Context) {
	var rule model.RoutingRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请求数据格式错误")
		return
	}
	tenantID, _ := middleware.GetTenantID(c)
	rule.TenantID = tenantID

	if err := h.svc.Create(&rule); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "创建路由规则失败")
		return
	}

	response.Created(c, rule)
}

func (h *RoutingHandler) Update(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请求数据格式错误")
		return
	}

	if err := h.svc.Update(tenantID, c.Param("id"), updates); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "更新路由规则失败")
		return
	}

	response.Message(c, "路由规则已更新")
}

func (h *RoutingHandler) Delete(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	if err := h.svc.Delete(tenantID, c.Param("id")); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "删除路由规则失败")
		return
	}

	response.Message(c, "路由规则已删除")
}
