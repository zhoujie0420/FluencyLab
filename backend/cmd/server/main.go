package main

import (
	"log"

	"language-learning-platform/internal/config"
	"language-learning-platform/internal/model"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Initialize database
	db, err := model.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Verify connection
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get underlying sql.DB: %v", err)
	}
	defer sqlDB.Close()

	// Initialize Gin engine
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API v1 route group
	v1 := r.Group("/api/v1")
	{
		// Auth routes (to be implemented)
		_ = v1.Group("/auth")

		// Course routes (to be implemented)
		_ = v1.Group("/courses")

		// Learning routes (to be implemented)
		_ = v1.Group("/learning")

		// Voice routes (to be implemented)
		_ = v1.Group("/voice")
	}

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
