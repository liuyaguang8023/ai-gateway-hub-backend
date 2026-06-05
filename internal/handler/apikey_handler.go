package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type ApiKeyHandler struct {
	svc *service.ApiKeyService
}

func NewApiKeyHandler(svc *service.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{svc: svc}
}

func (h *ApiKeyHandler) List(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	keys, err := h.svc.List(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取 API Key 列表失败")
		return
	}
	response.Success(c, keys)
}

func (h *ApiKeyHandler) Create(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	userID, _ := middleware.GetUserID(c)

	var req service.CreateApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请提供 Key 名称")
		return
	}

	key, err := h.svc.Create(tenantID, userID, req)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "创建 API Key 失败")
		return
	}

	response.Created(c, key)
}

func (h *ApiKeyHandler) Rotate(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	key, err := h.svc.Rotate(tenantID, c.Param("id"))
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "轮换 API Key 失败")
		return
	}

	response.Success(c, key)
}

func (h *ApiKeyHandler) Revoke(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	if err := h.svc.Revoke(tenantID, c.Param("id")); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "吊销 API Key 失败")
		return
	}

	response.Message(c, "API Key 已吊销")
}

func (h *ApiKeyHandler) Renew(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	key, err := h.svc.Renew(tenantID, c.Param("id"))
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "续期 API Key 失败")
		return
	}

	response.Success(c, key)
}
