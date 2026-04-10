package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"hall-booking/config"
	"hall-booking/dto"
	"hall-booking/models"
)


// CREATE ADMIN (ONLY SUPER ADMIN)
func CreateAdmin(c *gin.Context) {
	requesterRole := c.GetString("role")

	if requesterRole != models.RoleSuperAdmin {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "only super admin can create admins",
		})
		return
	}

	var req dto.CreateAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to hash password",
		})
		return
	}

	// default role handling
	role := req.Role
	if role == "" {
		role = models.RoleAdmin
	}

	admin := models.Admin{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := config.DB.Create(&admin).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// hide password in response
	admin.Password = ""

	c.JSON(http.StatusCreated, admin)
}


// GET ALL ADMINS
func GetAdmins(c *gin.Context) {
	var admins []models.Admin

	if err := config.DB.Find(&admins).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// remove passwords
	for i := range admins {
		admins[i].Password = ""
	}

	c.JSON(http.StatusOK, admins)
}


// DELETE ADMIN (ONLY SUPER ADMIN)
func DeleteAdmin(c *gin.Context) {
	requesterRole := c.GetString("role")

	if requesterRole != models.RoleSuperAdmin {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "only super admin can delete admins",
		})
		return
	}

	id := c.Param("id")

	if err := config.DB.Delete(&models.Admin{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "admin deleted successfully",
	})
}