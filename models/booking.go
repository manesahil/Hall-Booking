package models

import "time"

type BookingStatus string

const (
	Pending   BookingStatus = "PENDING"
	Approved  BookingStatus = "APPROVED"
	Rejected  BookingStatus = "REJECTED"
	Cancelled BookingStatus = "CANCELED"
)

type Booking struct {
	ID uint `gorm:"primaryKey" json:"id"`

	UserID uint `json:"user_id"`
	HallID uint `json:"hall_id"`

	Date     string `json:"date"`
	TimeSlot string `json:"time_slot"`

	Status BookingStatus `gorm:"default:PENDING" json:"status"`

	ApprovedBy  *uint      `json:"approved_by"`
	ProcessedAt *time.Time `json:"processed_at"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
