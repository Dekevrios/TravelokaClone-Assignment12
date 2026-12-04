package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"booking-service/config"
	"booking-service/handlers"
	"booking-service/middleware"
	"booking-service/worker"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config.ConnectDB()
	config.ConnectRedis()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Jalankan background worker setiap 15 detik untuk melepaskan hold kadaluarsa
	worker.StartExpiryWorker(ctx, 15*time.Second)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.ObservabilityMiddleware("booking-service"))

	router.GET("/health", func(c *gin.Context) {
		redisStatus := "ok"
		if err := config.RDB.Ping(c.Request.Context()).Err(); err != nil {
			redisStatus = "error"
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "booking-service",
			"redis":   redisStatus,
		})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		bookings := api.Group("/bookings")
		bookings.Use(middleware.AuthMiddleware())
		{
			bookings.POST("/hold", handlers.HoldBooking)
			bookings.POST("/:id/pay", handlers.PayBooking)
			bookings.POST("/:id/cancel", handlers.CancelBooking)
			bookings.GET("", handlers.GetMyBookings)
			bookings.GET("/:id", handlers.GetBookingDetail)
		}

		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
		{
			admin.GET("/analytics/bookings", handlers.GetBookingAnalytics)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		slog.Info("booking-service berjalan", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server berhenti dengan error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("mematikan booking-service secara graceful...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("gagal shutdown server", "error", err)
	}
}
