package seed

import (
	"golang.org/x/crypto/bcrypt"

	"hall-booking/config"
	"hall-booking/models"
)

func CreateSuperAdmin() {
	var count int64

	config.DB.Model(&models.Admin{}).Where("role = ?", models.RoleSuperAdmin).Count(&count)

	if count > 0 {
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin@123"), bcrypt.DefaultCost)

	admin := models.Admin{
		Name:     "Super Admin",
		Email:    "admin@hall.com",
		Password: string(hashedPassword),
		Role:     models.RoleSuperAdmin,
	}

	config.DB.Create(&admin)
}
