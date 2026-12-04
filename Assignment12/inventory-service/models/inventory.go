package models

import "time"

type Flight struct {
	ID             string    `gorm:"type:varchar(255);primaryKey" json:"id"`
	FlightNumber   string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"flight_number"`
	Airline        string    `gorm:"type:varchar(100);index;not null" json:"airline"`
	Origin         string    `gorm:"type:varchar(100);index;not null" json:"origin"`
	Destination    string    `gorm:"type:varchar(100);index;not null" json:"destination"`
	DepartureTime  time.Time `gorm:"index;not null" json:"departure_time"`
	ArrivalTime    time.Time `gorm:"not null" json:"arrival_time"`
	Price          float64   `gorm:"index;not null" json:"price"`
	TotalSeats     int       `gorm:"not null" json:"total_seats"`
	AvailableSeats int       `gorm:"not null" json:"available_seats"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Hotel struct {
	ID             string    `gorm:"type:varchar(255);primaryKey" json:"id"`
	Name           string    `gorm:"type:varchar(255);not null" json:"name"`
	City           string    `gorm:"type:varchar(100);index;not null" json:"city"`
	Address        string    `gorm:"type:text" json:"address"`
	RoomType       string    `gorm:"type:varchar(100);not null" json:"room_type"`
	Rating         float64   `gorm:"index;default:4.0" json:"rating"`
	PricePerNight  float64   `gorm:"index;not null" json:"price_per_night"`
	TotalRooms     int       `gorm:"not null" json:"total_rooms"`
	AvailableRooms int       `gorm:"not null" json:"available_rooms"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateFlightRequest struct {
	FlightNumber  string    `json:"flight_number" binding:"required"`
	Airline       string    `json:"airline" binding:"required"`
	Origin        string    `json:"origin" binding:"required"`
	Destination   string    `json:"destination" binding:"required"`
	DepartureTime time.Time `json:"departure_time" binding:"required"`
	ArrivalTime   time.Time `json:"arrival_time" binding:"required"`
	Price         float64   `json:"price" binding:"required,gt=0"`
	TotalSeats    int       `json:"total_seats" binding:"required,gt=0"`
}

type UpdateFlightRequest struct {
	Airline        *string    `json:"airline"`
	Origin         *string    `json:"origin"`
	Destination    *string    `json:"destination"`
	DepartureTime  *time.Time `json:"departure_time"`
	ArrivalTime    *time.Time `json:"arrival_time"`
	Price          *float64   `json:"price"`
	AvailableSeats *int       `json:"available_seats"`
}

type CreateHotelRequest struct {
	Name          string  `json:"name" binding:"required"`
	City          string  `json:"city" binding:"required"`
	Address       string  `json:"address"`
	RoomType      string  `json:"room_type" binding:"required"`
	Rating        float64 `json:"rating" binding:"omitempty,gte=1,lte=5"`
	PricePerNight float64 `json:"price_per_night" binding:"required,gt=0"`
	TotalRooms    int     `json:"total_rooms" binding:"required,gt=0"`
}

type UpdateHotelRequest struct {
	Name           *string  `json:"name"`
	City           *string  `json:"city"`
	Address        *string  `json:"address"`
	RoomType       *string  `json:"room_type"`
	Rating         *float64 `json:"rating"`
	PricePerNight  *float64 `json:"price_per_night"`
	AvailableRooms *int     `json:"available_rooms"`
}

type InventoryActionRequest struct {
	ItemType string `json:"item_type" binding:"required,oneof=flight hotel"`
	ItemID   string `json:"item_id" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,gt=0"`
}
