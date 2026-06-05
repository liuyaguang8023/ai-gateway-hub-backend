package model

// GatewayStatus represents provider/model operational status.
type GatewayStatus string

const (
	StatusOnline     GatewayStatus = "online"
	StatusDegraded   GatewayStatus = "degraded"
	StatusOffline    GatewayStatus = "offline"
	StatusProcessing GatewayStatus = "processing"
	StatusPaused     GatewayStatus = "paused"
)

// LogLevel represents audit log severity.
type LogLevel string

const (
	LevelCritical LogLevel = "critical"
	LevelWarning  LogLevel = "warning"
	LevelInfo     LogLevel = "info"
)

// ApiKeyStatus represents API key lifecycle state.
type ApiKeyStatus string

const (
	KeyStatusActive  ApiKeyStatus = "active"
	KeyStatusExpired ApiKeyStatus = "expired"
	KeyStatusRevoked ApiKeyStatus = "revoked"
)

// OrgRole represents user role in the organization.
type OrgRole string

const (
	RoleAdmin     OrgRole = "admin"
	RoleManager   OrgRole = "manager"
	RoleDeveloper OrgRole = "developer"
	RoleViewer    OrgRole = "viewer"
)

// ProviderType represents AI provider vendor type.
type ProviderType string

const (
	ProviderOpenAI    ProviderType = "openai"
	ProviderAnthropic ProviderType = "anthropic"
	ProviderGoogle    ProviderType = "google"
	ProviderTongyi    ProviderType = "tongyi"
	ProviderWenxin    ProviderType = "wenxin"
	ProviderZhipu     ProviderType = "zhipu"
)

// RoutingStrategy represents load balancing strategy.
type RoutingStrategy string

const (
	StrategyWeighted        RoutingStrategy = "weighted"
	StrategyLeastConnections RoutingStrategy = "least_connections"
	StrategyRandom          RoutingStrategy = "random"
	StrategyLatencyFirst    RoutingStrategy = "latency_first"
)

// KeyScope represents API key permission scope.
type KeyScope string

const (
	ScopeFull   KeyScope = "full"
	ScopeRead   KeyScope = "read"
	ScopeInvoke KeyScope = "invoke"
)

// UserStatus represents user account status.
type UserStatus string

const (
	UserActive   UserStatus = "active"
	UserInvited  UserStatus = "invited"
	UserDisabled UserStatus = "disabled"
)

// RoleLevel returns numeric hierarchy level for RBAC checks.
func RoleLevel(role OrgRole) int {
	switch role {
	case RoleAdmin:
		return 4
	case RoleManager:
		return 3
	case RoleDeveloper:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}
