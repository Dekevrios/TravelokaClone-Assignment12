package handlers

import (
	"net/http"
	"strings"

	"inventory-service/config"
	"inventory-service/models"
	"inventory-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// POST /api/v1/admin/flights
func CreateFlight(c *gin.Context) {
	var req models.CreateFlightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !req.ArrivalTime.After(req.DepartureTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "arrival_time harus lebih besar dari departure_time"})
		return
	}

	flight := models.Flight{
		ID:             uuid.New().String(),
		FlightNumber:   strings.ToUpper(strings.TrimSpace(req.FlightNumber)),
		Airline:        strings.TrimSpace(req.Airline),
		Origin:         strings.ToUpper(strings.TrimSpace(req.Origin)),
		Destination:    strings.ToUpper(strings.TrimSpace(req.Destination)),
		DepartureTime:  req.DepartureTime,
		ArrivalTime:    req.ArrivalTime,
		Price:          req.Price,
		TotalSeats:     req.TotalSeats,
		AvailableSeats: req.TotalSeats,
	}

	if err := config.DB.Create(&flight).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Gagal membuat flight (kemungkinan flight_number sudah ada)"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:flights:*")
	c.JSON(http.StatusCreated, gin.H{"message": "Flight berhasil ditambahkan", "flight": flight})
}

// PUT /api/v1/admin/flights/:id
func UpdateFlight(c *gin.Context) {
	id := c.Param("id")
	var flight models.Flight
	if err := config.DB.Where("id = ?", id).First(&flight).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flight tidak ditemukan"})
		return
	}

	var req models.UpdateFlightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Airline != nil {
		flight.Airline = strings.TrimSpace(*req.Airline)
	}
	if req.Origin != nil {
		flight.Origin = strings.ToUpper(strings.TrimSpace(*req.Origin))
	}
	if req.Destination != nil {
		flight.Destination = strings.ToUpper(strings.TrimSpace(*req.Destination))
	}
	if req.DepartureTime != nil {
		flight.DepartureTime = *req.DepartureTime
	}
	if req.ArrivalTime != nil {
		flight.ArrivalTime = *req.ArrivalTime
	}
	if req.Price != nil {
		flight.Price = *req.Price
	}
	if req.AvailableSeats != nil {
		flight.AvailableSeats = *req.AvailableSeats
	}

	if err := config.DB.Save(&flight).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate flight"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:flights:*")
	c.JSON(http.StatusOK, gin.H{"message": "Flight berhasil diperbarui", "flight": flight})
}

// DELETE /api/v1/admin/flights/:id
func DeleteFlight(c *gin.Context) {
	id := c.Param("id")
	res := config.DB.Where("id = ?", id).Delete(&models.Flight{})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus flight"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flight tidak ditemukan"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:flights:*")
	c.JSON(http.StatusOK, gin.H{"message": "Flight berhasil dihapus"})
}

// POST /api/v1/admin/hotels
func CreateHotel(c *gin.Context) {
	var req models.CreateHotelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rating := req.Rating
	if rating == 0 {
		rating = 4.0
	}

	hotel := models.Hotel{
		ID:             uuid.New().String(),
		Name:           strings.TrimSpace(req.Name),
		City:           strings.TrimSpace(req.City),
		Address:        strings.TrimSpace(req.Address),
		RoomType:       strings.TrimSpace(req.RoomType),
		Rating:         rating,
		PricePerNight:  req.PricePerNight,
		TotalRooms:     req.TotalRooms,
		AvailableRooms: req.TotalRooms,
	}

	if err := config.DB.Create(&hotel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat hotel"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:hotels:*")
	c.JSON(http.StatusCreated, gin.H{"message": "Hotel berhasil ditambahkan", "hotel": hotel})
}

// PUT /api/v1/admin/hotels/:id
func UpdateHotel(c *gin.Context) {
	id := c.Param("id")
	var hotel models.Hotel
	if err := config.DB.Where("id = ?", id).First(&hotel).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hotel tidak ditemukan"})
		return
	}

	var req models.UpdateHotelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		hotel.Name = strings.TrimSpace(*req.Name)
	}
	if req.City != nil {
		hotel.City = strings.TrimSpace(*req.City)
	}
	if req.Address != nil {
		hotel.Address = strings.TrimSpace(*req.Address)
	}
	if req.RoomType != nil {
		hotel.RoomType = strings.TrimSpace(*req.RoomType)
	}
	if req.Rating != nil {
		hotel.Rating = *req.Rating
	}
	if req.PricePerNight != nil {
		hotel.PricePerNight = *req.PricePerNight
	}
	if req.AvailableRooms != nil {
		hotel.AvailableRooms = *req.AvailableRooms
	}

	if err := config.DB.Save(&hotel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate hotel"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:hotels:*")
	c.JSON(http.StatusOK, gin.H{"message": "Hotel berhasil diperbarui", "hotel": hotel})
}

// DELETE /api/v1/admin/hotels/:id
func DeleteHotel(c *gin.Context) {
	id := c.Param("id")
	res := config.DB.Where("id = ?", id).Delete(&models.Hotel{})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus hotel"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hotel tidak ditemukan"})
		return
	}

	utils.InvalidateCachePrefix(c.Request.Context(), "search:hotels:*")
	c.JSON(http.StatusOK, gin.H{"message": "Hotel berhasil dihapus"})
}
