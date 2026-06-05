package model

// DashboardOverview represents the dashboard KPI overview.
type DashboardOverview struct {
	MAAT           float64 `json:"maat"`
	P99Latency     float64 `json:"p99Latency"`
	TotalTokens    int64   `json:"totalTokens"`
	OnboardingRate float64 `json:"onboardingRate"`
	ErrorRate      float64 `json:"errorRate"`
	GatewayStatus  string  `json:"gatewayStatus"`
	ProviderCount  int     `json:"providerCount"`
	ModelCount     int     `json:"modelCount"`
	Uptime         string  `json:"uptime"`
	Cost           float64 `json:"cost"`
}

// CostOverview represents cost center overview.
type CostOverview struct {
	MonthlyTotal       float64 `json:"monthlyTotal"`
	BudgetUsedPercent  float64 `json:"budgetUsedPercent"`
	MonthlyBudget      float64 `json:"monthlyBudget"`
	TotalTokens        int64   `json:"totalTokens"`
	InputTokens        int64   `json:"inputTokens"`
	OutputTokens       int64   `json:"outputTokens"`
	AvgCostPer1kTokens float64 `json:"avgCostPer1kTokens"`
}

// TrendDataPoint represents a time-series data point.
type TrendDataPoint struct {
	Label         string  `json:"label"`
	Value         int     `json:"value"`
	PreviousValue int     `json:"previousValue,omitempty"`
}

// RealTimeMetrics represents live metrics pushed via WebSocket.
type RealTimeMetrics struct {
	Type string             `json:"type"`
	Data MetricsData        `json:"data"`
}

type MetricsData struct {
	Timestamp       int64   `json:"timestamp"`
	CallsPerMinute  int     `json:"callsPerMinute"`
	P50Latency      float64 `json:"p50Latency"`
	P99Latency      float64 `json:"p99Latency"`
	TokensPerMinute int64   `json:"tokensPerMinute"`
	ErrorRate       float64 `json:"errorRate"`
	ActiveProviders int     `json:"activeProviders"`
}

// MetricsSnapshot is the internal metrics state.
type MetricsSnapshot struct {
	P99Latency      float64 `json:"p99Latency"`
	ErrorRate       float64 `json:"errorRate"`
	CallsPerMinute  int     `json:"callsPerMinute"`
	TokensPerMinute int64   `json:"tokensPerMinute"`
	ActiveProviders int     `json:"activeProviders"`
}
