package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

// ProxyHandler handles AI API proxy forwarding.
type ProxyHandler struct {
	cfg           *config.Config
	providerRepo  *repository.ProviderRepo
	apiKeyRepo    *repository.ApiKeyRepo
	callLogRepo   *repository.CallLogRepo
	httpClient    *http.Client
}

func NewProxyHandler(
	cfg *config.Config,
	providerRepo *repository.ProviderRepo,
	apiKeyRepo *repository.ApiKeyRepo,
	callLogRepo *repository.CallLogRepo,
) *ProxyHandler {
	return &ProxyHandler{
		cfg:          cfg,
		providerRepo: providerRepo,
		apiKeyRepo:   apiKeyRepo,
		callLogRepo:  callLogRepo,
		httpClient: &http.Client{
			Timeout: cfg.Proxy.DefaultTimeout,
		},
	}
}

// Proxy handles all incoming AI API proxy requests.
func (h *ProxyHandler) Proxy(c *gin.Context) {
	startTime := time.Now()

	// Get the provider and model from the path
	// Path format: /v1/{provider}/{model}/{...}
	path := c.Param("path")
	if path == "" {
		c.JSON(400, gin.H{"success": false, "error": "无效的代理路径"})
		return
	}

	// Determine target provider from path or header
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 1 {
		c.JSON(400, gin.H{"success": false, "error": "无效的代理路径"})
		return
	}

	// Find matching provider
	tenantID, _ := c.Get("tenantId")
	providers, err := h.providerRepo.ListByTenant(tenantID.(string))
	if err != nil {
		c.JSON(500, gin.H{"success": false, "error": "内部错误"})
		return
	}

	// Try to match provider from path or use default routing
	var targetProvider *model.Provider
	for i := range providers {
		if strings.EqualFold(parts[0], string(providers[i].Type)) ||
			strings.EqualFold(parts[0], providers[i].Name) {
			targetProvider = &providers[i]
			break
		}
	}

	if targetProvider == nil && len(providers) > 0 {
		// Use first online provider
		for i := range providers {
			if providers[i].Status == string(model.StatusOnline) {
				targetProvider = &providers[i]
				break
			}
		}
	}

	if targetProvider == nil {
		c.JSON(502, gin.H{"success": false, "error": "没有可用的 Provider"})
		return
	}

	// Build target URL
	targetURL, err := url.Parse(targetProvider.Endpoint)
	if err != nil {
		c.JSON(500, gin.H{"success": false, "error": "Provider 端点配置错误"})
		return
	}

	// Append the remaining path
	targetURL = targetURL.JoinPath(strings.TrimPrefix(path, "/"))

	// Copy query params
	targetURL.RawQuery = c.Request.URL.RawQuery

	// Read request body
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "error": "读取请求体失败"})
		return
	}

	// Create proxy request
	proxyReq, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, targetURL.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		c.JSON(500, gin.H{"success": false, "error": "创建代理请求失败"})
		return
	}

	// Copy headers (excluding hop-by-hop)
	for key, values := range c.Request.Header {
		if shouldSkipHeader(key) {
			continue
		}
		for _, v := range values {
			proxyReq.Header.Add(key, v)
		}
	}

	// Add API key if configured
	if targetProvider.APIKeyEncrypted != nil && *targetProvider.APIKeyEncrypted != "" {
		// In production, decrypt the key
		proxyReq.Header.Set("Authorization", "Bearer "+*targetProvider.APIKeyEncrypted)
	}

	// Set host header
	proxyReq.Header.Set("Host", targetURL.Host)

	// Execute the request
	resp, err := h.httpClient.Do(proxyReq)
	if err != nil {
		c.JSON(502, gin.H{"success": false, "error": "Provider 请求失败: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(502, gin.H{"success": false, "error": "读取 Provider 响应失败"})
		return
	}

	// Estimate token usage from response
	requestTokens := estimateRequestTokens(bodyBytes)
	responseTokens := estimateResponseTokens(respBody)

	// Calculate cost
	latencyMs := int(time.Since(startTime).Milliseconds())
	cost := calculateCost(targetProvider.Name, requestTokens, responseTokens)

	// Log the call
	apiKeyID, _ := c.Get("apiKeyId")
	apiKeyIDStr := ""
	if apiKeyID != nil {
		apiKeyIDStr = apiKeyID.(string)
	}

	callLog := &model.CallLog{
		ID:             uuid.New().String(),
		TenantID:       tenantID.(string),
		ApiKeyID:       &apiKeyIDStr,
		Provider:       targetProvider.Name,
		Model:          parts[len(parts)-1], // approximate model name from path
		RequestTokens:  requestTokens,
		ResponseTokens: responseTokens,
		LatencyMs:      latencyMs,
		StatusCode:     resp.StatusCode,
		Cost:           cost,
	}
	_ = h.callLogRepo.Create(callLog)

	// Copy response headers
	for key, values := range resp.Header {
		if shouldSkipHeader(key) {
			continue
		}
		for _, v := range values {
			c.Header(key, v)
		}
	}

	// Write response
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

func shouldSkipHeader(key string) bool {
	lower := strings.ToLower(key)
	switch lower {
	case "transfer-encoding", "connection", "keep-alive", "proxy-connection", "trailer", "upgrade":
		return true
	}
	return false
}

func estimateRequestTokens(body []byte) int {
	// Try to parse as OpenAI chat completion format
	var req map[string]interface{}
	if json.Unmarshal(body, &req) == nil {
		if messages, ok := req["messages"].([]interface{}); ok {
			totalChars := 0
			for _, m := range messages {
				if msg, ok := m.(map[string]interface{}); ok {
					if content, ok := msg["content"].(string); ok {
						totalChars += len(content)
					}
				}
			}
			return totalChars / 4 // rough estimate: 4 chars per token
		}
	}
	return len(body) / 4
}

func estimateResponseTokens(body []byte) int {
	// Try to parse as OpenAI chat completion response
	var resp map[string]interface{}
	if json.Unmarshal(body, &resp) == nil {
		if choices, ok := resp["choices"].([]interface{}); ok && len(choices) > 0 {
			if choice, ok := choices[0].(map[string]interface{}); ok {
				if msg, ok := choice["message"].(map[string]interface{}); ok {
					if content, ok := msg["content"].(string); ok {
						return len(content) / 4
					}
				}
			}
		}
		if usage, ok := resp["usage"].(map[string]interface{}); ok {
			if total, ok := usage["total_tokens"].(float64); ok {
				return int(total)
			}
		}
	}
	return len(body) / 4
}

func calculateCost(providerName string, inputTokens, outputTokens int) float64 {
	// Pricing per 1M tokens (USD)
	pricing := map[string]struct{ input, output float64 }{
		"OpenAI":    {5.0, 15.0},
		"Anthropic": {3.0, 15.0},
		"Google AI": {3.5, 10.5},
		"通义千问":     {0.4, 1.2},
		"文心一言":     {0.8, 2.4},
		"智谱 AI":    {0.5, 1.5},
	}

	p, ok := pricing[providerName]
	if !ok {
		p = struct{ input, output float64 }{1.0, 3.0}
	}

	inputCost := float64(inputTokens) / 1_000_000 * p.input
	outputCost := float64(outputTokens) / 1_000_000 * p.output
	return inputCost + outputCost
}
