package repository

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/model"
)

type AuditLogRepo struct{ db *sqlx.DB }

func NewAuditLogRepo(db *sqlx.DB) *AuditLogRepo { return &AuditLogRepo{db: db} }

func (r *AuditLogRepo) List(tenantID, eventType, level, search, startDate, endDate string, page, pageSize int) ([]model.AuditLog, int, error) {
	where := "tenant_id = ?"
	args := []interface{}{tenantID}

	if eventType != "" { where += " AND event_type = ?"; args = append(args, eventType) }
	if level != "" { where += " AND level = ?"; args = append(args, level) }
	if search != "" {
		where += " AND (operator LIKE ? OR ip LIKE ? OR description LIKE ?)"
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}
	if startDate != "" { where += " AND created_at >= ?"; args = append(args, startDate) }
	if endDate != "" { where += " AND created_at <= ?"; args = append(args, endDate+" 23:59:59") }

	var total int
	r.db.Get(&total, "SELECT COUNT(*) FROM audit_logs WHERE "+where, args...)

	offset := (page - 1) * pageSize
	query := fmt.Sprintf("SELECT * FROM audit_logs WHERE %s ORDER BY created_at DESC LIMIT ? OFFSET ?", where)
	args = append(args, pageSize, offset)

	var logs []model.AuditLog
	err := r.db.Select(&logs, query, args...)
	if err != nil { return nil, 0, err }

	for i := range logs {
		logs[i].Time = logs[i].CreatedAt
	}

	return logs, total, nil
}

func (r *AuditLogRepo) Create(log *model.AuditLog) error {
	if log.ID == "" { log.ID = uuid.New().String() }
	log.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	_, err := r.db.Exec(
		"INSERT INTO audit_logs (id, tenant_id, event_type, level, operator, description, ip, model, created_at) VALUES (?,?,?,?,?,?,?,?,?)",
		log.ID, log.TenantID, log.EventType, log.Level, log.Operator, log.Description, log.IP, log.Model, log.CreatedAt,
	)
	return err
}

func (r *AuditLogRepo) ExportCSV(tenantID, eventType, level, search, startDate, endDate string) (string, error) {
	logs, _, err := r.List(tenantID, eventType, level, search, startDate, endDate, 1, 10000)
	if err != nil { return "", err }

	var sb strings.Builder
	sb.WriteString("时间,事件类型,级别,操作人,描述,IP,模型\n")
	for _, l := range logs {
		modelStr := ""
		if l.Model != nil { modelStr = *l.Model }
		sb.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s\n",
			l.Time, l.EventType, l.Level, l.Operator, l.Description, l.IP, modelStr))
	}
	return sb.String(), nil
}
