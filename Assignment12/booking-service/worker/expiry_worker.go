package worker

import (
	"context"
	"log/slog"
	"time"

	"booking-service/config"
	"booking-service/middleware"
	"booking-service/models"
	"booking-service/utils"
)

// StartExpiryWorker menjalankan background job untuk melepaskan booking HELD yang sudah lewat expires_at.
func StartExpiryWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	slog.Info("expiry worker dimulai", "interval", interval.String())

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				slog.Info("expiry worker berhenti")
				return
			case <-ticker.C:
				releaseExpiredHolds(ctx)
			}
		}
	}()
}

func releaseExpiredHolds(ctx context.Context) {
	var expired []models.Booking
	if err := config.DB.Where("status = ? AND expires_at < ?", models.BookingStatusHeld, time.Now()).
		Limit(50).
		Find(&expired).Error; err != nil {
		slog.Error("expiry worker gagal query booking kadaluarsa", "error", err)
		return
	}

	for _, b := range expired {
		// Update kondisional atomik agar tidak bentrok dengan request /pay yang masuk di detik yang sama
		res := config.DB.Model(&models.Booking{}).
			Where("id = ? AND status = ?", b.ID, models.BookingStatusHeld).
			Update("status", models.BookingStatusExpired)

		if res.Error != nil {
			slog.Error("gagal update status booking expired", "booking_id", b.ID, "error", res.Error)
			continue
		}
		if res.RowsAffected == 0 {
			continue
		}

		if err := utils.ReleaseInventory(ctx, b.ItemType, b.ItemID, b.Quantity); err != nil {
			slog.Error("gagal release inventory untuk booking expired", "booking_id", b.ID, "error", err)
			continue
		}

		middleware.BookingsTotal.WithLabelValues(models.BookingStatusExpired, b.ItemType).Inc()
		slog.Info("booking hold expired, kuota dikembalikan",
			"booking_id", b.ID,
			"item_type", b.ItemType,
			"item_id", b.ItemID,
			"quantity", b.Quantity,
		)
	}
}
