package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"user-service/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() *gorm.DB {
	if err := godotenv.Load(); err != nil {
		slog.Info("file .env tidak ditemukan, menggunakan environment variable")
	}

	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "user_db")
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

	if err = DB.AutoMigrate(&models.User{}); err != nil {
		slog.Error("gagal melakukan migrasi database", "error", err)
		os.Exit(1)
	}
	slog.Info("migrasi tabel user-service berhasil")

	return DB
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
