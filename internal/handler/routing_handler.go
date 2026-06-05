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

type createRoutingRuleRequest struct {
	Name          string   `json:"name" binding:"required"`
	ProviderID    string   `json:"providerId" binding:"required"`
	ModelID       string   `json:"modelId"`
	Strategy      string   `json:"strategy" binding:"required"`
	Weight        *float64 `json:"weight"`
	FallbackModelID string `json:"fallbackModelId"`
	TimeoutMs     int      `json:"timeout"`
	RateLimit     int      `json:"rateLimit"`
	Enabled       bool     `json:"enabled"`
}

func (h *RoutingHandler) Create(c *gin.Context) {
	var req createRoutingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供规则名称、Provider 和策略")
		return
	}
	tenantID, _ := middleware.GetTenantID(c)

	var modelIDPtr *string
	if req.ModelID != "" {
		modelIDPtr = &req.ModelID
	}
	var fallbackPtr *string
	if req.FallbackModelID != "" {
		fallbackPtr = &req.FallbackModelID
	}

	rule := &model.RoutingRule{
		TenantID:      tenantID,
		Name:          req.Name,
		ProviderID:    req.ProviderID,
		ModelID:       modelIDPtr,
		Strategy:      req.Strategy,
		Weight:        req.Weight,
		FallbackModelID: fallbackPtr,
		TimeoutMs:     req.TimeoutMs,
		RateLimit:     req.RateLimit,
		Enabled:       req.Enabled,
	}

	if rule.TimeoutMs == 0 { rule.TimeoutMs = 30000 }
	if rule.RateLimit == 0 { rule.RateLimit = 100 }

	if err := h.svc.Create(rule); err != nil {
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
