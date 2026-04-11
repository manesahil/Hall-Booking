package handlers

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"hall-booking/config"
	"hall-booking/dto"
	"hall-booking/models"
	"hall-booking/utils"
)

// SIGNUP function to create a new user
func Signup(c *gin.Context) {
	var req dto.SignupRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// hash password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)

	user := models.User{
		Name:        req.Name,
		FlatNumber:  req.FlatNumber,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		Password:    string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

// LOGIN function to authenticate user and return token
func Login(c *gin.Context) {

	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var user models.User

	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid email"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "Invalid password"})
		return
	}

	//  Generate OTP
	otp := fmt.Sprintf("%06d", rand.Intn(1000000))

	otpRecord := models.OTP{
		Email:     user.Email,
		Code:      otp,
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Used:      false,
	}

	config.DB.Create(&otpRecord)

	//  Send email
	utils.SendOTPEmail(user.Email, otp)

	c.JSON(200, gin.H{
		"message": "OTP sent to email",
	})
}

// VERIFY OTP function to validate the OTP and return JWT token
func VerifyOTP(c *gin.Context) {

	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var otp models.OTP

	err := config.DB.
		Where("email = ? AND code = ? AND used = false", req.Email, req.OTP).
		Order("created_at desc").
		First(&otp).Error

	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid OTP"})
		return
	}

	//  check expiry
	if time.Now().After(otp.ExpiresAt) {
		c.JSON(400, gin.H{"error": "OTP expired"})
		return
	}

	// mark OTP as used
	otp.Used = true
	config.DB.Save(&otp)

	// get user
	var user models.User
	config.DB.Where("email = ?", req.Email).First(&user)

	// generate token
	token, _ := utils.GenerateToken(user.ID, user.Email, "USER")

	c.JSON(200, gin.H{
		"token": token,
	})
}

func LoginAdmin(c *gin.Context) {

	var req dto.AdminLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var admin models.Admin

	if err := config.DB.Where("email = ?", req.Email).First(&admin).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid email"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "Invalid password"})
		return
	}

	otp, err := utils.CreateOTP(admin.Email)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to create otp"})
		return
	}

	utils.SendOTPEmail(admin.Email, otp.Code)

	c.JSON(200, gin.H{
		"message": "OTP sent to email",
	})
}

func VerifyAdminOTP(c *gin.Context) {

	var req dto.VerifyAdminOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var otp models.OTP

	err := config.DB.
		Where("email = ? AND code = ? AND used = false", req.Email, req.OTP).
		Order("created_at desc").
		First(&otp).Error

	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid OTP"})
		return
	}

	// check expiry
	if time.Now().After(otp.ExpiresAt) {
		c.JSON(400, gin.H{"error": "OTP expired"})
		return
	}

	// mark OTP as used
	otp.Used = true
	config.DB.Save(&otp)

	// get admin
	var admin models.Admin

	if err := config.DB.Where("email = ?", req.Email).First(&admin).Error; err != nil {
		c.JSON(404, gin.H{"error": "admin not found"})
		return
	}

	// generate token
	token, err := utils.GenerateToken(admin.ID, admin.Email, admin.Role)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(200, gin.H{
		"token": token,
	})
}
