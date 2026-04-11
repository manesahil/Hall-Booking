package utils

import (
	"hall-booking/config"
	"hall-booking/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ValidateAdmin(c *gin.Context) (*models.Admin, bool) {
	userID := c.GetUint("user_id")

	var admin models.Admin

	if err := config.DB.First(&admin, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Admin not found"})
		return nil, false
	}

	return &admin, true
}
