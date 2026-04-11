package utils

import (
	"fmt"
	"hall-booking/config"
	"hall-booking/models"
	"math/rand"
	"time"
)

func GenerateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func CreateOTP(email string) (models.OTP, error) {

	otp := models.OTP{
		Email:     email,
		Code:      GenerateOTP(),
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Used:      false,
	}

	err := config.DB.Create(&otp).Error
	return otp, err
}
