package main

import (
	"ipam/config"
	"ipam/database"
	"ipam/pkg/logging"
	"ipam/routes"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize logger
	logging.InitLogger(cfg.IsDebugMode())
	logging.Info("DebugMode value:", zap.Bool("debug", cfg.IsDebugMode()))
	if !cfg.IsDebugMode() {
		gin.SetMode(gin.ReleaseMode)
		logging.Info("Release mode enabled")
	}

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		logging.Fatal("Failed to initialize database", zap.Error(err))
	}

	// Create Gin router
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r, cfg)

	// Start server
	addr := ":" + cfg.GetServerPort()
	logging.Info("Starting IPAM server", zap.String("address", addr))
	logging.Info("Static files directory", zap.String("path", filepath.Join(".", "static")))
	if err := r.Run(addr); err != nil {
		logging.Fatal("Failed to start server", zap.Error(err))
	}
}
