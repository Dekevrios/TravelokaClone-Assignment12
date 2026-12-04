package main

import (
	"log/slog"
	"net/http"
	"os"

	"inventory-service/config"
	"inventory-service/handlers"
	"inventory-service/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config.ConnectDB()
	config.ConnectRedis()

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.ObservabilityMiddleware("inventory-service"))

	router.GET("/health", func(c *gin.Context) {
		redisStatus := "ok"
		if err := config.RDB.Ping(c.Request.Context()).Err(); err != nil {
			redisStatus = "error"
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "inventory-service",
			"redis":   redisStatus,
		})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		// Public Search & Detail Endpoints (Cache-Aside Redis)
		search := api.Group("/search")
		{
			search.GET("/flights", handlers.SearchFlights)
			search.GET("/hotels", handlers.SearchHotels)
		}
		api.GET("/flights/:id", handlers.GetFlightDetail)
		api.GET("/hotels/:id", handlers.GetHotelDetail)

		// Admin Inventory Management (JWT + Role Admin)
		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
		{
			admin.POST("/flights", handlers.CreateFlight)
			admin.PUT("/flights/:id", handlers.UpdateFlight)
			admin.DELETE("/flights/:id", handlers.DeleteFlight)

			admin.POST("/hotels", handlers.CreateHotel)
			admin.PUT("/hotels/:id", handlers.UpdateHotel)
			admin.DELETE("/hotels/:id", handlers.DeleteHotel)
		}

		// Internal Endpoints (dipanggil booking-service)
		internal := api.Group("/internal/inventory")
		internal.Use(middleware.InternalMiddleware())
		{
			internal.POST("/reserve", handlers.ReserveInventory)
			internal.POST("/release", handlers.ReleaseInventory)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	slog.Info("inventory-service berjalan", "port", port)
	if err := router.Run(":" + port); err != nil {
		slog.Error("server berhenti dengan error", "error", err)
		os.Exit(1)
	}
}
