package models

import "time"

type User struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	FlatNumber  string `json:"flat_number"`
	PhoneNumber string `json:"phone_number"`
	Email       string `gorm:"unique" json:"email"`
	Password    string `json:"-"`

	CreatedAt time.Time `json:"created_at"`

	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy *uint     `json:"updated_by"`

	DeletedAt *time.Time `gorm:"index" json:"deleted_at"`
	DeletedBy *uint      `json:"deleted_by"`
}
