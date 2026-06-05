package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type SettingsHandler struct {
	svc *service.SettingService
}

func NewSettingsHandler(svc *service.SettingService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

func (h *SettingsHandler) Get(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	settings, err := h.svc.Get(tenantID)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取设置失败")
		return
	}
	response.Success(c, settings)
}

func (h *SettingsHandler) Update(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, 400, "VALIDATION_ERROR", "请求数据格式错误")
		return
	}

	if err := h.svc.Update(tenantID, updates); err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "保存设置失败")
		return
	}

	response.Message(c, "设置已保存")
}
