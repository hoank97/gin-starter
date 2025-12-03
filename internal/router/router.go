package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hoank/gin-api/config"
	"github.com/hoank/gin-api/internal/handler"
	"github.com/hoank/gin-api/internal/middleware"
)

// Router holds all handlers
type Router struct {
	userHandler   *handler.UserHandler
	healthHandler *handler.HealthHandler
	jwtCfg        *config.JWTConfig
}

// NewRouter creates a new router
func NewRouter(
	userHandler *handler.UserHandler,
	healthHandler *handler.HealthHandler,
	jwtCfg *config.JWTConfig,
) *Router {
	return &Router{
		userHandler:   userHandler,
		healthHandler: healthHandler,
		jwtCfg:        jwtCfg,
	}
}

// Setup configures all routes
func (r *Router) Setup() *gin.Engine {
	// Create Gin engine
	router := gin.Default()

	// Apply global middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", r.healthHandler.Check)

	// API routes
	api := router.Group("/api")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
		}

		// User routes (protected)
		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware(r.jwtCfg))
		{
			users.GET("/profile", r.userHandler.GetProfile)
			users.PUT("/profile", r.userHandler.UpdateUser)
			users.GET("", r.userHandler.GetAllUsers)
			users.GET("/:id", r.userHandler.GetUser)
			users.DELETE("/:id", r.userHandler.DeleteUser)
		}
	}

	return router
}
