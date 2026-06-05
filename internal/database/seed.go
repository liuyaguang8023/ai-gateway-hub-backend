package database

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/ai-gateway-hub/backend/internal/pkg/crypto"
)

const tenantID = "tenant-001"

// Seed inserts demo data if the database is empty.
func Seed(db *sqlx.DB) error {
	var count int
	if err := db.Get(&count, "SELECT COUNT(*) FROM tenants"); err != nil {
		return err
	}
	if count > 0 {
		return nil // Already seeded
	}

	// Use a fixed seed for reproducible demo data
	rng := rand.New(rand.NewSource(42))

	// Tenant
	db.Exec("INSERT INTO tenants (id, name, plan) VALUES (?, ?, ?)", tenantID, "AI Gateway Hub", "enterprise")

	// Users (password: admin123)
	adminHash, _ := crypto.HashPassword("admin123")
	users := []struct {
		ID, Email, Name, Role, Dept, Status string
	}{
		{"u1", "admin@corp.com", "张伟", "admin", "技术部", "active"},
		{"u2", "manager@corp.com", "李明", "manager", "技术部", "active"},
		{"u3", "dev1@corp.com", "陈雨", "developer", "研发部", "active"},
		{"u4", "dev2@corp.com", "王芳", "developer", "研发部", "active"},
		{"u5", "viewer@corp.com", "刘洋", "viewer", "产品部", "active"},
		{"u6", "manager2@corp.com", "赵敏", "manager", "产品部", "invited"},
		{"u7", "dev3@corp.com", "孙浩", "developer", "数据部", "disabled"},
	}
	for _, u := range users {
		db.Exec(
			"INSERT INTO users (id, tenant_id, email, name, role, password_hash, department, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			u.ID, tenantID, u.Email, u.Name, u.Role, adminHash, u.Dept, u.Status,
		)
	}

	// Providers
	providers := []struct {
		ID, Name, Type, Vendor, Endpoint, Status string
		LatencyMs                                 *int
		Models                                    string
		ProxyEnabled                              int
	}{
		{"p1", "OpenAI", "openai", "OpenAI", "https://api.openai.com/v1", "online", intPtr(32), `["GPT-4o","GPT-4 Turbo","GPT-3.5 Turbo"]`, 1},
		{"p2", "Anthropic", "anthropic", "Anthropic", "https://api.anthropic.com/v1", "online", intPtr(28), `["Claude 3.5 Sonnet","Claude 3 Haiku"]`, 1},
		{"p3", "Google AI", "google", "Google", "https://generativelanguage.googleapis.com/v1", "degraded", intPtr(62), `["Gemini 1.5 Pro","Gemini 1.5 Flash"]`, 1},
		{"p4", "通义千问", "tongyi", "阿里云", "https://dashscope.aliyuncs.com/api/v1", "online", intPtr(18), `["Qwen-Max","Qwen-Plus","Qwen-Turbo"]`, 0},
		{"p5", "文心一言", "wenxin", "百度", "https://aip.baidubce.com/rpc/2.0/ai_custom/v1", "online", intPtr(22), `["ERNIE 4.0","ERNIE 3.5"]`, 0},
		{"p6", "智谱 AI", "zhipu", "智谱华章", "https://open.bigmodel.cn/api/paas/v4", "processing", nil, `["GLM-4","GLM-4V"]`, 0},
	}
	for _, p := range providers {
		db.Exec(
			"INSERT INTO providers (id, tenant_id, name, type, vendor, endpoint, status, latency_ms, models, proxy_enabled) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			p.ID, tenantID, p.Name, p.Type, p.Vendor, p.Endpoint, p.Status, p.LatencyMs, p.Models, p.ProxyEnabled,
		)
	}

	// Models
	models := []struct {
		ID, ProviderID, Name, Version, ContextWindow, ModelType, Status string
		PricingInput, PricingOutput                                     float64
		TodayCalls                                                       int
		AvgLatencyMs                                                    *int
	}{
		{"m1", "p1", "GPT-4o", "v1.2.0", "128K tokens", "多模态大语言模型", "online", 5.0, 15.0, 12450, intPtr(32)},
		{"m2", "p2", "Claude 3.5 Sonnet", "v2.0.1", "200K tokens", "大语言模型", "online", 3.0, 15.0, 8920, intPtr(28)},
		{"m3", "p3", "Gemini 1.5 Pro", "v1.0.3", "1M tokens", "多模态大语言模型", "degraded", 3.5, 10.5, 5100, intPtr(62)},
		{"m4", "p1", "GPT-4 Turbo", "v1.1.2", "128K tokens", "大语言模型", "online", 10.0, 30.0, 6780, intPtr(45)},
		{"m5", "p2", "Claude 3 Haiku", "v1.0.0", "200K tokens", "轻量大语言模型", "online", 0.25, 1.25, 3450, intPtr(18)},
		{"m6", "p2", "Llama 3 70B", "v0.9.1", "8K tokens", "开源大语言模型", "offline", 0, 0, 0, nil},
		{"m7", "p3", "Mistral Large", "v2.1.0", "32K tokens", "大语言模型", "processing", 4.0, 12.0, 1230, nil},
		{"m8", "p4", "Qwen-Max", "v1.0.0", "32K tokens", "大语言模型", "paused", 0.4, 1.2, 0, nil},
	}
	for _, m := range models {
		db.Exec(
			"INSERT INTO models (id, provider_id, name, version, context_window, model_type, pricing_input, pricing_output, status, today_calls, avg_latency_ms) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			m.ID, m.ProviderID, m.Name, m.Version, m.ContextWindow, m.ModelType, m.PricingInput, m.PricingOutput, m.Status, m.TodayCalls, m.AvgLatencyMs,
		)
	}

	// API Keys
	fullKey1 := "sk-proj-a8f3b2c1d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e1f2g3h4i5j6k7l8m9"
	fullKey2 := "sk-gpt4-d7e2f8g3h1i4j5k6l7m8n9o0p1q2r3s4t5u6v7w8x9y0z1a2b3c4d5e6f7g8h9i0j1k2l3m4n5"
	fullKey3 := "sk-test-b2c7d8e9f0g1h2i3j4k5l6m7n8o9p0q1r2s3t4u5v6w7x8y9z0a1b2c3d4e5f6g7h8i9j0"
	apiKeys := []struct {
		ID, UserID, Name, KeyHash, KeyPrefix, Scope, ModelID, Status string
	}{
		{"k1", "u1", "生产环境主 Key", crypto.HashAPIKey(fullKey1), "sk-proj-a8f3...k2m9", "full", "", "active"},
		{"k2", "u2", "GPT-4o 专用 Key", crypto.HashAPIKey(fullKey2), "sk-gpt4-d7e2...m5n8", "full", "m1", "active"},
		{"k3", "u3", "测试环境 Key", crypto.HashAPIKey(fullKey3), "sk-test-b2c7...p4n1", "read", "", "active"},
	}
	now := time.Now()
	for _, k := range apiKeys {
		expires := now.AddDate(1, 0, 0).Format("2006-01-02")
		db.Exec(
			"INSERT INTO api_keys (id, tenant_id, user_id, name, key_hash, key_prefix, scope, model_id, expires_at, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			k.ID, tenantID, k.UserID, k.Name, k.KeyHash, k.KeyPrefix, k.Scope, k.ModelID, expires, k.Status,
		)
	}

	// Generate 30 days of call logs
	modelsForLogs := []struct {
		provider, model string
		inputPrice, outputPrice float64
	}{
		{"OpenAI", "GPT-4o", 5.0, 15.0},
		{"Anthropic", "Claude 3.5 Sonnet", 3.0, 15.0},
		{"Google AI", "Gemini 1.5 Pro", 3.5, 10.5},
		{"OpenAI", "GPT-4 Turbo", 10.0, 30.0},
		{"Anthropic", "Claude 3 Haiku", 0.25, 1.25},
	}
	for i := 30; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		callsPerDay := 5 + rng.Intn(16) // 5-20 calls per day
		for j := 0; j < callsPerDay; j++ {
			ml := modelsForLogs[rng.Intn(len(modelsForLogs))]
			inputTokens := 500 + rng.Intn(5000)
			outputTokens := 100 + rng.Intn(2000)
			cost := float64(inputTokens)/1_000_000*ml.inputPrice + float64(outputTokens)/1_000_000*ml.outputPrice
			db.Exec(
				"INSERT INTO call_logs (id, tenant_id, api_key_id, provider, model, request_tokens, response_tokens, latency_ms, status_code, cost, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
				uuid.New().String(), tenantID, "k1", ml.provider, ml.model, inputTokens, outputTokens,
				15+rng.Intn(80), 200, cost,
				day.Format("2006-01-02")+fmt.Sprintf(" %02d:%02d:%02d", rng.Intn(24), rng.Intn(60), rng.Intn(60)),
			)
		}
	}

	// Audit Logs
	auditLogs := []struct {
		ID, EventType, Level, Operator, Description, IP, Model string
		CreatedAt                                               string
	}{
		{"a1", "配置变更", "warning", "admin@corp.com", "修改 GPT-4o 路由策略：超时从 30s 调整为 45s", "10.0.1.42", "GPT-4o", timeStr(now, -0, 14, 32, 18)},
		{"a2", "认证事件", "critical", "unknown@ext.com", "连续 5 次认证失败，IP 已被临时封禁", "203.0.113.42", "", timeStr(now, -0, 14, 28, 5)},
		{"a3", "API 调用", "info", "manager@corp.com", "通过 API Key sk-proj-a8f3 调用 Claude 3.5 Sonnet — 消耗 12,450 tokens", "10.0.2.88", "Claude 3.5 Sonnet", timeStr(now, -0, 13, 55, 42)},
		{"a4", "数据访问", "info", "dev1@corp.com", "导出 6 月份成本报告 (PDF)", "10.0.1.15", "", timeStr(now, -0, 13, 40, 11)},
		{"a5", "权限变更", "info", "admin@corp.com", "新增 API Key：GPT-4o 专用 Key，权限范围：Full Access", "10.0.0.1", "", timeStr(now, -0, 12, 15, 33)},
		{"a6", "API 调用", "warning", "system", "Llama 3 70B 调用超时，触发故障转移至 GPT-4 Turbo", "10.0.0.5", "Llama 3 70B", timeStr(now, -0, 11, 2, 8)},
		{"a7", "Provider 操作", "info", "admin@corp.com", "Mistral Large 模型版本更新至 v2.1.0", "10.0.0.1", "Mistral Large", timeStr(now, -0, 9, 30, 0)},
		{"a8", "认证事件", "warning", "dev2@corp.com", "API Key 即将过期提醒（30天内），Key: sk-test-b2c7", "10.0.1.20", "", timeStr(now, -0, 8, 15, 0)},
	}
	for _, a := range auditLogs {
		modelPtr := (*string)(nil)
		if a.Model != "" {
			modelPtr = &a.Model
		}
		db.Exec(
			"INSERT INTO audit_logs (id, tenant_id, event_type, level, operator, description, ip, model, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			a.ID, tenantID, a.EventType, a.Level, a.Operator, a.Description, a.IP, modelPtr, a.CreatedAt,
		)
	}

	// Budgets
	budgets := []struct {
		ID, Department string
		Amount         float64
	}{
		{"b1", "研发部", 9200},
		{"b2", "产品部", 6000},
		{"b3", "数据部", 3300},
	}
	for _, b := range budgets {
		db.Exec("INSERT INTO budgets (id, tenant_id, department, amount, period) VALUES (?, ?, ?, ?, ?)",
			b.ID, tenantID, b.Department, b.Amount, now.Format("2006-01"),
		)
	}

	// Routing Rules
	routingRules := []struct {
		ID, Name, ProviderID, ModelID, Strategy string
		Weight                                   *float64
		FallbackModelID                          string
		TimeoutMs, RateLimit                     int
		Enabled                                  int
	}{
		{"r1", "GPT-4o 主路由", "p1", "m1", "weighted", floatPtr(100), "m4", 45000, 100, 1},
		{"r2", "Claude 负载均衡", "p2", "m2", "least_connections", nil, "m5", 30000, 200, 1},
		{"r3", "Gemini 降级策略", "p3", "m3", "latency_first", nil, "m7", 60000, 50, 1},
	}
	for _, r := range routingRules {
		db.Exec(
			"INSERT INTO routing_rules (id, tenant_id, name, provider_id, model_id, strategy, weight, fallback_model_id, timeout_ms, rate_limit, enabled) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			r.ID, tenantID, r.Name, r.ProviderID, r.ModelID, r.Strategy, r.Weight, r.FallbackModelID, r.TimeoutMs, r.RateLimit, r.Enabled,
		)
	}

	// Settings
	settings := map[string]string{
		"platformName":    "AI Gateway Hub",
		"defaultLanguage": "zh-CN",
		"timezone":        "Asia/Shanghai",
		"dataRetention":   "90days",
		"theme":           "light",
		"force2FA":        "true",
		"autoKeyRotation": "true",
		"ipWhitelist":     "false",
		"sensitiveDataDet": "false",
	}
	for key, value := range settings {
		db.Exec("INSERT INTO settings (id, tenant_id, key, value) VALUES (?, ?, ?, ?)",
			uuid.New().String(), tenantID, key, value,
		)
	}

	return nil
}

func intPtr(v int) *int        { return &v }
func floatPtr(v float64) *float64 { return &v }

func timeStr(base time.Time, dayOffset, hour, min, sec int) string {
	t := base.AddDate(0, 0, dayOffset)
	return fmt.Sprintf("%s %02d:%02d:%02d", t.Format("2006-01-02"), hour, min, sec)
}
