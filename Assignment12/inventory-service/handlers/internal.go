package handlers

import (
	"errors"
	"net/http"

	"inventory-service/config"
	"inventory-service/models"
	"inventory-service/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var errInsufficientQuota = errors.New("insufficient quota")

// POST /api/v1/internal/inventory/reserve
// Dipanggil oleh booking-service untuk mengunci kuota secara atomik agar mencegah double booking.
func ReserveInventory(c *gin.Context) {
	var req models.InventoryActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var itemName string
	var unitPrice float64
	var remaining int

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		switch req.ItemType {
		case "flight":
			var flight models.Flight
			if err := tx.Where("id = ?", req.ItemID).First(&flight).Error; err != nil {
				return err
			}
			res := tx.Model(&models.Flight{}).
				Where("id = ? AND available_seats >= ?", req.ItemID, req.Quantity).
				UpdateColumn("available_seats", gorm.Expr("available_seats - ?", req.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errInsufficientQuota
			}
			itemName = flight.Airline + " " + flight.FlightNumber + " (" + flight.Origin + "-" + flight.Destination + ")"
			unitPrice = flight.Price
			remaining = flight.AvailableSeats - req.Quantity

		case "hotel":
			var hotel models.Hotel
			if err := tx.Where("id = ?", req.ItemID).First(&hotel).Error; err != nil {
				return err
			}
			res := tx.Model(&models.Hotel{}).
				Where("id = ? AND available_rooms >= ?", req.ItemID, req.Quantity).
				UpdateColumn("available_rooms", gorm.Expr("available_rooms - ?", req.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errInsufficientQuota
			}
			itemName = hotel.Name + " - " + hotel.RoomType
			unitPrice = hotel.PricePerNight
			remaining = hotel.AvailableRooms - req.Quantity
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item inventory tidak ditemukan"})
			return
		}
		if errors.Is(err, errInsufficientQuota) {
			c.JSON(http.StatusConflict, gin.H{"error": "Kuota tidak mencukupi (sudah dipesan user lain)"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereservasi inventory"})
		return
	}

	if req.ItemType == "flight" {
		utils.InvalidateCachePrefix(c.Request.Context(), "search:flights:*")
	} else {
		utils.InvalidateCachePrefix(c.Request.Context(), "search:hotels:*")
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "Inventory berhasil di-hold",
		"item_type":       req.ItemType,
		"item_id":         req.ItemID,
		"item_name":       itemName,
		"unit_price":      unitPrice,
		"remaining_quota": remaining,
	})
}

// POST /api/v1/internal/inventory/release
// Dipanggil oleh booking-service ketika hold expired atau dibatalkan.
func ReleaseInventory(c *gin.Context) {
	var req models.InventoryActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var res *gorm.DB
	switch req.ItemType {
	case "flight":
		res = config.DB.Model(&models.Flight{}).
			Where("id = ?", req.ItemID).
			UpdateColumn("available_seats", gorm.Expr("LEAST(total_seats, available_seats + ?)", req.Quantity))
	case "hotel":
		res = config.DB.Model(&models.Hotel{}).
			Where("id = ?", req.ItemID).
			UpdateColumn("available_rooms", gorm.Expr("LEAST(total_rooms, available_rooms + ?)", req.Quantity))
	}

	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengembalikan kuota inventory"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item inventory tidak ditemukan"})
		return
	}

	if req.ItemType == "flight" {
		utils.InvalidateCachePrefix(c.Request.Context(), "search:flights:*")
	} else {
		utils.InvalidateCachePrefix(c.Request.Context(), "search:hotels:*")
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kuota inventory berhasil dikembalikan"})
}
