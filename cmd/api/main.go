package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/hoank/gin-api/config"
	"github.com/hoank/gin-api/internal/database"
	"github.com/hoank/gin-api/internal/handler"
	"github.com/hoank/gin-api/internal/model"
	"github.com/hoank/gin-api/internal/repository"
	"github.com/hoank/gin-api/internal/router"
	"github.com/hoank/gin-api/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Auto-migrate database schema
	if err := database.GetDB().AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(database.GetDB())

	// Initialize services
	userService := service.NewUserService(userRepo, &cfg.JWT)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	healthHandler := handler.NewHealthHandler()

	// Setup router
	r := router.NewRouter(userHandler, healthHandler, &cfg.JWT)
	engine := r.Setup()

	// Start server
	log.Printf("Starting server on %s", cfg.Server.GetAddress())

	// Graceful shutdown
	go func() {
		if err := engine.Run(cfg.Server.GetAddress()); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
