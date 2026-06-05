package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type ModelHandler struct {
	svc *service.ModelService
}

func NewModelHandler(svc *service.ModelService) *ModelHandler {
	return &ModelHandler{svc: svc}
}

func (h *ModelHandler) List(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)
	search := c.Query("search")
	status := c.Query("status")
	provider := c.Query("provider")

	models, err := h.svc.List(tenantID, search, status, provider)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取模型列表失败")
		return
	}
	response.Success(c, models)
}

func (h *ModelHandler) Get(c *gin.Context) {
	model, err := h.svc.Get(c.Param("id"))
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			response.Error(c, appErr.StatusCode, appErr.Code, appErr.Message)
			return
		}
		response.Error(c, 500, "INTERNAL_ERROR", "获取模型详情失败")
		return
	}
	response.Success(c, model)
}
