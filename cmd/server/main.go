package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/config"
	"github.com/ai-gateway-hub/backend/internal/database"
	"github.com/ai-gateway-hub/backend/internal/middleware"
	"github.com/ai-gateway-hub/backend/internal/pkg/logger"
	"github.com/ai-gateway-hub/backend/internal/router"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init("info")
	logger.Log.Info("starting AI Gateway Hub backend")

	// Set JWT secret for middleware
	middleware.JWTSecret = cfg.Auth.JWTSecret

	// Connect to database
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		logger.Log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		logger.Log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	// Seed demo data
	if err := database.Seed(db); err != nil {
		logger.Log.Error("failed to seed database", "error", err)
		os.Exit(1)
	}

	// Setup Gin
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(cfg.Server.CORSAllowOrigin))

	// Setup routes
	router.Setup(r, cfg)

	// Graceful shutdown
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		logger.Log.Info("shutting down server")
		database.Close()
		os.Exit(0)
	}()

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Log.Info("server starting", "addr", addr)
	if err := r.Run(addr); err != nil {
		logger.Log.Error("server failed", "error", err)
		os.Exit(1)
	}
}
