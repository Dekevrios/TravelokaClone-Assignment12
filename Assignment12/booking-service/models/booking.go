package models

import "time"

const (
	BookingStatusHeld      = "HELD"
	BookingStatusConfirmed = "CONFIRMED"
	BookingStatusExpired   = "EXPIRED"
	BookingStatusCancelled = "CANCELLED"

	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusFailed  = "FAILED"
)

type Booking struct {
	ID          string    `gorm:"type:varchar(255);primaryKey" json:"id"`
	UserID      string    `gorm:"type:varchar(255);index;not null" json:"user_id"`
	UserEmail   string    `gorm:"type:varchar(255);not null" json:"user_email"`
	ItemType    string    `gorm:"type:varchar(50);index;not null" json:"item_type"`
	ItemID      string    `gorm:"type:varchar(255);index;not null" json:"item_id"`
	ItemName    string    `gorm:"type:varchar(255);not null" json:"item_name"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	UnitPrice   float64   `gorm:"not null" json:"unit_price"`
	TotalAmount float64   `gorm:"not null" json:"total_amount"`
	Status      string    `gorm:"type:varchar(50);index;not null" json:"status"`
	ExpiresAt   time.Time `gorm:"index;not null" json:"expires_at"`
	Payments    []Payment `gorm:"foreignKey:BookingID" json:"payments,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Payment struct {
	ID            string    `gorm:"type:varchar(255);primaryKey" json:"id"`
	BookingID     string    `gorm:"type:varchar(255);index;not null" json:"booking_id"`
	Amount        float64   `gorm:"not null" json:"amount"`
	PaymentMethod string    `gorm:"type:varchar(50);not null" json:"payment_method"`
	Status        string    `gorm:"type:varchar(50);not null" json:"status"`
	ReferenceCode string    `gorm:"type:varchar(100);not null" json:"reference_code"`
	CreatedAt     time.Time `json:"created_at"`
}

type HoldBookingRequest struct {
	ItemType    string `json:"item_type" binding:"required,oneof=flight hotel"`
	ItemID      string `json:"item_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,gt=0"`
	HoldMinutes int    `json:"hold_minutes" binding:"omitempty,gte=1,lte=30"`
}

type PayBookingRequest struct {
	PaymentMethod  string `json:"payment_method" binding:"required,oneof=credit_card bank_transfer ewallet"`
	SimulateResult string `json:"simulate_result" binding:"omitempty,oneof=success fail"`
}
