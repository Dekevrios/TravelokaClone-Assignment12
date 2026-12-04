package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"inventory-service/config"
	"inventory-service/middleware"
	"inventory-service/models"

	"github.com/gin-gonic/gin"
)

const searchCacheTTL = 2 * time.Minute

// GET /api/v1/search/flights?origin=CGK&destination=DPS&date=2026-12-20&max_price=1500000&airline=Garuda
func SearchFlights(c *gin.Context) {
	origin := strings.ToUpper(strings.TrimSpace(c.Query("origin")))
	destination := strings.ToUpper(strings.TrimSpace(c.Query("destination")))
	airline := strings.TrimSpace(c.Query("airline"))
	dateStr := strings.TrimSpace(c.Query("date"))
	maxPriceStr := strings.TrimSpace(c.Query("max_price"))

	cacheKey := fmt.Sprintf("search:flights:o=%s:d=%s:a=%s:dt=%s:mp=%s",
		origin, destination, strings.ToLower(airline), dateStr, maxPriceStr,
	)

	ctx := c.Request.Context()
	if config.RDB != nil {
		if cached, err := config.RDB.Get(ctx, cacheKey).Result(); err == nil {
			var flights []models.Flight
			if err := json.Unmarshal([]byte(cached), &flights); err == nil {
				middleware.CacheRequestsTotal.WithLabelValues("flights", "HIT").Inc()
				c.JSON(http.StatusOK, gin.H{
					"cache":   "HIT",
					"count":   len(flights),
					"flights": flights,
				})
				return
			}
		}
	}

	middleware.CacheRequestsTotal.WithLabelValues("flights", "MISS").Inc()

	query := config.DB.Model(&models.Flight{}).Where("available_seats > 0")
	if origin != "" {
		query = query.Where("origin = ?", origin)
	}
	if destination != "" {
		query = query.Where("destination = ?", destination)
	}
	if airline != "" {
		query = query.Where("airline ILIKE ?", "%"+airline+"%")
	}
	if dateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format date harus YYYY-MM-DD"})
			return
		}
		nextDay := parsedDate.Add(24 * time.Hour)
		query = query.Where("departure_time >= ? AND departure_time < ?", parsedDate, nextDay)
	}
	if maxPriceStr != "" {
		maxPrice, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "max_price harus berupa angka"})
			return
		}
		query = query.Where("price <= ?", maxPrice)
	}

	var flights []models.Flight
	if err := query.Order("price ASC, departure_time ASC").Find(&flights).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencari penerbangan"})
		return
	}

	if config.RDB != nil {
		if payload, err := json.Marshal(flights); err == nil {
			config.RDB.Set(ctx, cacheKey, payload, searchCacheTTL)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"cache":   "MISS",
		"count":   len(flights),
		"flights": flights,
	})
}

// GET /api/v1/search/hotels?city=Bali&max_price=1000000&min_rating=4.0
func SearchHotels(c *gin.Context) {
	city := strings.TrimSpace(c.Query("city"))
	roomType := strings.TrimSpace(c.Query("room_type"))
	maxPriceStr := strings.TrimSpace(c.Query("max_price"))
	minRatingStr := strings.TrimSpace(c.Query("min_rating"))

	cacheKey := fmt.Sprintf("search:hotels:c=%s:rt=%s:mp=%s:mr=%s",
		strings.ToLower(city), strings.ToLower(roomType), maxPriceStr, minRatingStr,
	)

	ctx := c.Request.Context()
	if config.RDB != nil {
		if cached, err := config.RDB.Get(ctx, cacheKey).Result(); err == nil {
			var hotels []models.Hotel
			if err := json.Unmarshal([]byte(cached), &hotels); err == nil {
				middleware.CacheRequestsTotal.WithLabelValues("hotels", "HIT").Inc()
				c.JSON(http.StatusOK, gin.H{
					"cache":  "HIT",
					"count":  len(hotels),
					"hotels": hotels,
				})
				return
			}
		}
	}

	middleware.CacheRequestsTotal.WithLabelValues("hotels", "MISS").Inc()

	query := config.DB.Model(&models.Hotel{}).Where("available_rooms > 0")
	if city != "" {
		query = query.Where("city ILIKE ?", "%"+city+"%")
	}
	if roomType != "" {
		query = query.Where("room_type ILIKE ?", "%"+roomType+"%")
	}
	if maxPriceStr != "" {
		maxPrice, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "max_price harus berupa angka"})
			return
		}
		query = query.Where("price_per_night <= ?", maxPrice)
	}
	if minRatingStr != "" {
		minRating, err := strconv.ParseFloat(minRatingStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "min_rating harus berupa angka"})
			return
		}
		query = query.Where("rating >= ?", minRating)
	}

	var hotels []models.Hotel
	if err := query.Order("price_per_night ASC, rating DESC").Find(&hotels).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencari hotel"})
		return
	}

	if config.RDB != nil {
		if payload, err := json.Marshal(hotels); err == nil {
			config.RDB.Set(ctx, cacheKey, payload, searchCacheTTL)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"cache":  "MISS",
		"count":  len(hotels),
		"hotels": hotels,
	})
}

// GET /api/v1/flights/:id
func GetFlightDetail(c *gin.Context) {
	var flight models.Flight
	if err := config.DB.Where("id = ?", c.Param("id")).First(&flight).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Flight tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"flight": flight})
}

// GET /api/v1/hotels/:id
func GetHotelDetail(c *gin.Context) {
	var hotel models.Hotel
	if err := config.DB.Where("id = ?", c.Param("id")).First(&hotel).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hotel tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"hotel": hotel})
}
