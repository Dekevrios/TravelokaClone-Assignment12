package config

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"inventory-service/models"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	RDB *redis.Client
)

func ConnectDB() *gorm.DB {
	if err := godotenv.Load(); err != nil {
		slog.Info("file .env tidak ditemukan, menggunakan environment variable")
	}

	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "inventory_db")
	port := getEnv("DB_PORT", "5432")
	sslMode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbName, port, sslMode,
	)

	var err error
	maxRetries := 10
	for i := 1; i <= maxRetries; i++ {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			slog.Info("koneksi ke PostgreSQL berhasil", "database", dbName)
			break
		}
		slog.Warn("gagal terhubung ke database, mencoba lagi", "attempt", i, "max_retries", maxRetries, "error", err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		slog.Error("gagal terhubung ke database setelah beberapa percobaan", "error", err)
		os.Exit(1)
	}

	if err = DB.AutoMigrate(&models.Flight{}, &models.Hotel{}); err != nil {
		slog.Error("gagal melakukan migrasi database", "error", err)
		os.Exit(1)
	}
	slog.Info("migrasi tabel inventory-service berhasil")

	return DB
}

func ConnectRedis() *redis.Client {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	RDB = redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := RDB.Ping(ctx).Err(); err != nil {
		slog.Warn("gagal ping Redis saat startup", "addr", redisAddr, "error", err)
	} else {
		slog.Info("koneksi ke Redis berhasil", "addr", redisAddr)
	}

	return RDB
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
