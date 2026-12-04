package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"booking-service/config"
	"booking-service/middleware"
	"booking-service/models"
	"booking-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var releaseLockScript = redis.NewScript(`
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
end
return 0
`)

// POST /api/v1/bookings/hold
func HoldBooking(c *gin.Context) {
	var req models.HoldBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	holdMinutes := req.HoldMinutes
	if holdMinutes == 0 {
		holdMinutes = 10
	}

	ctx := c.Request.Context()

	// Distributed Lock di Redis untuk mencegah race condition / double booking pada item yang sama
	if config.RDB != nil {
		lockKey := fmt.Sprintf("lock:booking:%s:%s", req.ItemType, req.ItemID)
		lockVal := uuid.New().String()

		acquired, err := config.RDB.SetNX(ctx, lockKey, lockVal, 5*time.Second).Result()
		if err != nil {
			slog.Warn("gagal mengakses Redis lock, lanjut dengan proteksi DB", "error", err)
		} else if !acquired {
			c.JSON(http.StatusConflict, gin.H{"error": "Item sedang diproses oleh user lain, silakan coba beberapa saat lagi"})
			return
		} else {
			defer func() {
				_ = releaseLockScript.Run(context.Background(), config.RDB, []string{lockKey}, lockVal).Err()
			}()
		}
	}

	reserveResp, err := utils.ReserveInventory(ctx, req.ItemType, req.ItemID, req.Quantity)
	if err != nil {
		var invErr *utils.InventoryError
		if errors.As(err, &invErr) {
			c.JSON(invErr.StatusCode, gin.H{"error": invErr.Message})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "Gagal menghubungi inventory-service"})
		return
	}

	booking := models.Booking{
		ID:          uuid.New().String(),
		UserID:      c.GetString("userID"),
		UserEmail:   c.GetString("userEmail"),
		ItemType:    req.ItemType,
		ItemID:      req.ItemID,
		ItemName:    reserveResp.ItemName,
		Quantity:    req.Quantity,
		UnitPrice:   reserveResp.UnitPrice,
		TotalAmount: reserveResp.UnitPrice * float64(req.Quantity),
		Status:      models.BookingStatusHeld,
		ExpiresAt:   time.Now().Add(time.Duration(holdMinutes) * time.Minute),
	}

	if err := config.DB.Create(&booking).Error; err != nil {
		// Compensating action: kembalikan kuota jika penyimpanan booking gagal
		if relErr := utils.ReleaseInventory(context.Background(), req.ItemType, req.ItemID, req.Quantity); relErr != nil {
			slog.Error("gagal melakukan kompensasi release inventory", "item_id", req.ItemID, "error", relErr)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data booking"})
		return
	}

	middleware.BookingsTotal.WithLabelValues(models.BookingStatusHeld, booking.ItemType).Inc()

	c.JSON(http.StatusCreated, gin.H{
		"message":         "Temporary hold berhasil dibuat. Selesaikan pembayaran sebelum expires_at.",
		"remaining_quota": reserveResp.RemainingQuota,
		"booking":         booking,
	})
}

// POST /api/v1/bookings/:id/pay
func PayBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID := c.GetString("userID")

	var req models.PayBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var booking models.Booking
	var payment models.Payment
	var expiredNow bool
	var paymentFailed bool

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", bookingID, userID).
			First(&booking).Error; err != nil {
			return err
		}

		if booking.Status != models.BookingStatusHeld {
			return fmt.Errorf("booking berstatus %s, tidak dapat dibayar", booking.Status)
		}

		if time.Now().After(booking.ExpiresAt) {
			expiredNow = true
			return tx.Model(&booking).Update("status", models.BookingStatusExpired).Error
		}

		refCode := "PAY-" + strings.ToUpper(uuid.New().String()[:8])
		if req.SimulateResult == "fail" {
			paymentFailed = true
			payment = models.Payment{
				ID:            uuid.New().String(),
				BookingID:     booking.ID,
				Amount:        booking.TotalAmount,
				PaymentMethod: req.PaymentMethod,
				Status:        models.PaymentStatusFailed,
				ReferenceCode: refCode,
			}
			return tx.Create(&payment).Error
		}

		payment = models.Payment{
			ID:            uuid.New().String(),
			BookingID:     booking.ID,
			Amount:        booking.TotalAmount,
			PaymentMethod: req.PaymentMethod,
			Status:        models.PaymentStatusSuccess,
			ReferenceCode: refCode,
		}
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}

		booking.Status = models.BookingStatusConfirmed
		return tx.Model(&booking).Update("status", models.BookingStatusConfirmed).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Booking tidak ditemukan"})
			return
		}
		if strings.Contains(err.Error(), "booking berstatus") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses pembayaran"})
		return
	}

	if expiredNow {
		if relErr := utils.ReleaseInventory(context.Background(), booking.ItemType, booking.ItemID, booking.Quantity); relErr != nil {
			slog.Error("gagal release inventory untuk hold kadaluarsa", "booking_id", booking.ID, "error", relErr)
		}
		middleware.BookingsTotal.WithLabelValues(models.BookingStatusExpired, booking.ItemType).Inc()
		c.JSON(http.StatusGone, gin.H{"error": "Waktu temporary hold sudah habis, booking dibatalkan otomatis"})
		return
	}

	if paymentFailed {
		c.JSON(http.StatusPaymentRequired, gin.H{
			"error":   "Simulasi pembayaran gagal. Anda masih bisa mencoba bayar ulang sebelum hold kadaluarsa.",
			"payment": payment,
		})
		return
	}

	middleware.BookingsTotal.WithLabelValues(models.BookingStatusConfirmed, booking.ItemType).Inc()

	c.JSON(http.StatusOK, gin.H{
		"message": "Pembayaran berhasil! Booking terkonfirmasi.",
		"booking": booking,
		"payment": payment,
	})
}

// POST /api/v1/bookings/:id/cancel
func CancelBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID := c.GetString("userID")

	var booking models.Booking
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", bookingID, userID).
			First(&booking).Error; err != nil {
			return err
		}

		if booking.Status != models.BookingStatusHeld {
			return fmt.Errorf("hanya booking berstatus HELD yang dapat dibatalkan (status saat ini: %s)", booking.Status)
		}

		booking.Status = models.BookingStatusCancelled
		return tx.Model(&booking).Update("status", models.BookingStatusCancelled).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Booking tidak ditemukan"})
			return
		}
		if strings.Contains(err.Error(), "hanya booking") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membatalkan booking"})
		return
	}

	if relErr := utils.ReleaseInventory(context.Background(), booking.ItemType, booking.ItemID, booking.Quantity); relErr != nil {
		slog.Error("gagal release inventory saat cancel booking", "booking_id", booking.ID, "error", relErr)
	}
	middleware.BookingsTotal.WithLabelValues(models.BookingStatusCancelled, booking.ItemType).Inc()

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking berhasil dibatalkan dan kuota dikembalikan",
		"booking": booking,
	})
}

// GET /api/v1/bookings
func GetMyBookings(c *gin.Context) {
	userID := c.GetString("userID")
	var bookings []models.Booking
	if err := config.DB.Preload("Payments").Where("user_id = ?", userID).Order("created_at DESC").Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar booking"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(bookings), "bookings": bookings})
}

// GET /api/v1/bookings/:id
func GetBookingDetail(c *gin.Context) {
	bookingID := c.Param("id")
	userID := c.GetString("userID")
	var booking models.Booking
	if err := config.DB.Preload("Payments").Where("id = ? AND user_id = ?", bookingID, userID).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"booking": booking})
}

// GET /api/v1/admin/analytics/bookings
func GetBookingAnalytics(c *gin.Context) {
	type StatusCount struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	type ItemTypeStats struct {
		ItemType     string  `json:"item_type"`
		TotalBooking int64   `json:"total_booking"`
		TotalRevenue float64 `json:"total_revenue"`
	}

	var totalBookings int64
	config.DB.Model(&models.Booking{}).Count(&totalBookings)

	var statusBreakdown []StatusCount
	config.DB.Model(&models.Booking{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&statusBreakdown)

	var itemBreakdown []ItemTypeStats
	config.DB.Model(&models.Booking{}).
		Select("item_type, COUNT(*) as total_booking, COALESCE(SUM(CASE WHEN status = ? THEN total_amount ELSE 0 END), 0) as total_revenue", models.BookingStatusConfirmed).
		Group("item_type").
		Scan(&itemBreakdown)

	var confirmedAgg struct {
		TotalRevenue  float64
		TotalQuantity int64
	}
	config.DB.Model(&models.Booking{}).
		Select("COALESCE(SUM(total_amount), 0) as total_revenue, COALESCE(SUM(quantity), 0) as total_quantity").
		Where("status = ?", models.BookingStatusConfirmed).
		Scan(&confirmedAgg)

	c.JSON(http.StatusOK, gin.H{
		"total_bookings":            totalBookings,
		"total_confirmed_revenue":   confirmedAgg.TotalRevenue,
		"total_confirmed_units":     confirmedAgg.TotalQuantity,
		"status_breakdown":          statusBreakdown,
		"item_type_breakdown":       itemBreakdown,
	})
}
