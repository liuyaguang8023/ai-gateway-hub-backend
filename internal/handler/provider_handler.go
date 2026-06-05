package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type ProviderHandler struct {
	svc *service.ProviderService
}

func NewProviderHandler(svc *service.ProviderService) *ProviderHandler {
	return &ProviderHandler{svc: svc}
}

func (h *ProviderHandler) List(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	providers, err := h.svc.List(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取 Provider 列表失败")
		return
	}
	response.Success(c, providers)
}

func (h *ProviderHandler) Create(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var req service.CreateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供 Provider 名称、供应商和接入点")
		return
	}

	provider, err := h.svc.Create(tenantID, req)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "创建 Provider 失败")
		return
	}

	response.Created(c, provider)
}

func (h *ProviderHandler) Get(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	provider, err := h.svc.Get(tenantID, c.Param("id"))
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "获取 Provider 失败")
		return
	}
	response.Success(c, provider)
}

func (h *ProviderHandler) Update(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请求数据格式错误")
		return
	}

	// Convert proxyEnabled if present as bool
	if pe, ok := updates["proxyEnabled"]; ok {
		switch v := pe.(type) {
		case bool:
			updates["proxyEnabled"] = v
		case float64:
			updates["proxyEnabled"] = v == 1
		}
	}

	if err := h.svc.Update(tenantID, c.Param("id"), updates); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "更新 Provider 失败")
		return
	}
	response.Message(c, "配置已保存")
}

func (h *ProviderHandler) Toggle(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请求数据格式错误")
		return
	}

	if err := h.svc.Toggle(tenantID, c.Param("id"), body.Enabled); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "操作失败")
		return
	}

	msg := "Provider 已启用"
	if !body.Enabled {
		msg = "Provider 已停用"
	}
	response.Message(c, msg)
}

// Need strconv for error handling
var _ = strconv.Itoa
