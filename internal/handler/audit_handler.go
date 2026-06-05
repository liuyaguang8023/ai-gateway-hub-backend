package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/response"
	"github.com/ai-gateway-hub/backend/internal/service"
)

type AuditHandler struct {
	svc *service.AuditService
}

func NewAuditHandler(svc *service.AuditService) *AuditHandler {
	return &AuditHandler{svc: svc}
}

func (h *AuditHandler) ListLogs(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var q service.AuditLogQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		// Use defaults
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 10
	}

	logs, total, err := h.svc.List(tenantID, q)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "获取审计日志失败")
		return
	}

	response.SuccessWithPagination(c, logs, q.Page, q.PageSize, total)
}

func (h *AuditHandler) Export(c *gin.Context) {
	tenantID, _ := middleware.GetTenantID(c)

	var q service.AuditLogQuery
	c.ShouldBindQuery(&q)

	csv, err := h.svc.Export(tenantID, q)
	if err != nil {
		response.Error(c, 500, "INTERNAL_ERROR", "导出日志失败")
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=audit_logs.csv")
	c.String(200, csv)
}
