package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type AuditService struct {
	repo *repository.AuditLogRepo
}

func NewAuditService(repo *repository.AuditLogRepo) *AuditService {
	return &AuditService{repo: repo}
}

type AuditLogQuery struct {
	EventType string `form:"eventType"`
	Level     string `form:"level"`
	Search    string `form:"search"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
}

func (s *AuditService) List(tenantID string, q AuditLogQuery) ([]model.AuditLog, int, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 10
	}
	return s.repo.List(tenantID, q.EventType, q.Level, q.Search, q.StartDate, q.EndDate, q.Page, q.PageSize)
}

func (s *AuditService) Export(tenantID string, q AuditLogQuery) (string, error) {
	return s.repo.ExportCSV(tenantID, q.EventType, q.Level, q.Search, q.StartDate, q.EndDate)
}
