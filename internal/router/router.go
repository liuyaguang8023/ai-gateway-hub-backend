package router

import (
	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/database"
	"github.com/ai-gateway-hub/backend/internal/handler"
	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
	"github.com/ai-gateway-hub/backend/internal/service"
)

// Setup configures all routes on the Gin engine.
func Setup(r *gin.Engine, cfg *config.Config) {
	db := database.MustGet()

	// Initialize repositories
	userRepo := repository.NewUserRepo(db)
	providerRepo := repository.NewProviderRepo(db)
	modelRepo := repository.NewModelRepo(db)
	apiKeyRepo := repository.NewApiKeyRepo(db)
	callLogRepo := repository.NewCallLogRepo(db)
	auditLogRepo := repository.NewAuditLogRepo(db)
	budgetRepo := repository.NewBudgetRepo(db)
	routingRuleRepo := repository.NewRoutingRuleRepo(db)
	settingRepo := repository.NewSettingRepo(db)

	// Initialize services
	authSvc := service.NewAuthService(userRepo, cfg)
	providerSvc := service.NewProviderService(providerRepo, cfg)
	modelSvc := service.NewModelService(modelRepo, providerRepo)
	apiKeySvc := service.NewApiKeyService(apiKeyRepo, cfg)
	costSvc := service.NewCostService(callLogRepo, budgetRepo)
	auditSvc := service.NewAuditService(auditLogRepo)
	metricsSvc := service.NewMetricsService(cfg, callLogRepo)
	dashboardSvc := service.NewDashboardService(providerRepo, modelRepo, callLogRepo, auditLogRepo, userRepo, costSvc, metricsSvc)
	routingSvc := service.NewRoutingService(routingRuleRepo)
	settingSvc := service.NewSettingService(settingRepo)

	// Initialize handlers
	healthH := handler.NewHealthHandler()
	authH := handler.NewAuthHandler(authSvc)
	providerH := handler.NewProviderHandler(providerSvc)
	modelH := handler.NewModelHandler(modelSvc)
	apiKeyH := handler.NewApiKeyHandler(apiKeySvc)
	costH := handler.NewCostHandler(costSvc)
	dashboardH := handler.NewDashboardHandler(dashboardSvc, providerSvc, metricsSvc, modelRepo)
	auditH := handler.NewAuditHandler(auditSvc)
	orgH := handler.NewOrgHandler(userRepo)
	routingH := handler.NewRoutingHandler(routingSvc)
	settingsH := handler.NewSettingsHandler(settingSvc)
	wsH := handler.NewWSHandler(metricsSvc, &cfg.Auth)
	proxyH := handler.NewProxyHandler(cfg, providerRepo, apiKeyRepo, callLogRepo)

	// Health
	r.GET("/health", healthH.Health)

	// Auth (public)
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)
		auth.GET("/me", middleware.JWTAuth(), authH.Me)
		auth.PUT("/password", middleware.JWTAuth(), authH.ChangePassword)
	}

	// Proxy routes (API Key auth)
	r.Any("/v1/*path", middleware.APIKeyAuth(func(keyStr string) (*model.ApiKey, error) {
		return apiKeySvc.ValidateKey(keyStr)
	}), proxyH.Proxy)

	// WebSocket (token auth via query param)
	r.GET("/ws/metrics", wsH.HandleMetrics)

	// Protected API routes
	api := r.Group("/api")
	api.Use(middleware.JWTAuth())
	{
		// Dashboard
		dash := api.Group("/dashboard")
		{
			dash.GET("/overview", dashboardH.Overview)
			dash.GET("/metrics", dashboardH.Metrics)
			dash.GET("/trends", dashboardH.Trends)
			dash.GET("/health", dashboardH.Health)
			dash.GET("/alerts", dashboardH.Alerts)
		}

		// Providers
		providers := api.Group("/providers")
		{
			providers.GET("", providerH.List)
			providers.POST("", middleware.RequireManager, providerH.Create)
			providers.GET("/:id", providerH.Get)
			providers.PUT("/:id", middleware.RequireManager, providerH.Update)
			providers.PATCH("/:id/toggle", middleware.RequireManager, providerH.Toggle)
		}

		// Models
		models := api.Group("/models")
		{
			models.GET("", modelH.List)
			models.POST("", middleware.RequireManager, modelH.Create)
			models.GET("/:id", modelH.Get)
			models.PUT("/:id", middleware.RequireManager, modelH.Update)
		}

		// Cost Center
		cost := api.Group("/cost")
		{
			cost.GET("/overview", costH.Overview)
			cost.GET("/token-costs", costH.TokenCosts)
			cost.GET("/dept-costs", costH.DeptCosts)
			cost.GET("/trends", costH.Trends)
			cost.GET("/budgets", costH.Budgets)
			cost.POST("/budgets", middleware.RequireManager, costH.CreateBudget)
			cost.PUT("/budgets/:id", middleware.RequireManager, costH.UpdateBudget)
			cost.DELETE("/budgets/:id", middleware.RequireManager, costH.DeleteBudget)
		}

		// API Keys
		apiKeys := api.Group("/api-keys")
		{
			apiKeys.GET("", apiKeyH.List)
			apiKeys.POST("", middleware.RequireDeveloper, apiKeyH.Create)
			apiKeys.POST("/:id/rotate", middleware.RequireDeveloper, apiKeyH.Rotate)
			apiKeys.POST("/:id/renew", middleware.RequireDeveloper, apiKeyH.Renew)
			apiKeys.DELETE("/:id", middleware.RequireDeveloper, apiKeyH.Revoke)
		}

		// Organization
		org := api.Group("/org")
		{
			org.GET("/members", orgH.ListMembers)
			org.POST("/members", middleware.RequireAdmin, orgH.InviteMember)
			org.PUT("/members/:id/role", middleware.RequireAdmin, orgH.UpdateRole)
			org.PUT("/members/:id/status", middleware.RequireAdmin, orgH.UpdateStatus)
			org.DELETE("/members/:id", middleware.RequireAdmin, orgH.RemoveMember)
			org.GET("/permissions", orgH.Permissions)
		}

		// Audit Log
		audit := api.Group("/audit")
		{
			audit.GET("/logs", auditH.ListLogs)
			audit.GET("/export", auditH.Export)
		}

		// Settings
		settings := api.Group("/settings")
		{
			settings.GET("", settingsH.Get)
			settings.PUT("", middleware.RequireManager, settingsH.Update)
		}

		// Routing
		routing := api.Group("/routing")
		{
			routing.GET("", routingH.List)
			routing.POST("", middleware.RequireManager, routingH.Create)
			routing.PUT("/:id", middleware.RequireManager, routingH.Update)
			routing.DELETE("/:id", middleware.RequireManager, routingH.Delete)
		}
	}
}
