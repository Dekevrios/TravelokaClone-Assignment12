package main

import (
	"log/slog"
	"net/http"
	"os"

	"user-service/config"
	"user-service/handlers"
	"user-service/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Setup structured JSON logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config.ConnectDB()

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.ObservabilityMiddleware("user-service"))

	// Healthcheck & Prometheus metrics
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "user-service"})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware())
		{
			users.GET("/profile", handlers.GetProfile)
			users.PUT("/profile", handlers.UpdateProfile)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	slog.Info("user-service berjalan", "port", port)
	if err := router.Run(":" + port); err != nil {
		slog.Error("server berhenti dengan error", "error", err)
		os.Exit(1)
	}
}
