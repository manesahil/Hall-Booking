package main

import (
	"log"
	"os"

	"hall-booking/config"
	"hall-booking/models"
	"hall-booking/routes"
	"hall-booking/seed"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect Database
	config.ConnectDB()

	// Auto Migrate Tables
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.OTP{},
		&models.Booking{},
		&models.Admin{},
	)
	if err != nil {
		log.Fatal("Migration failed ❌")
	}

	// Initialize Gin Router
	r := gin.Default()

	// Setup Routes
	routes.UserRoutes(r)
	routes.AuthRoutes(r)
	routes.BookingRoutes(r)
	routes.AdminRoutes(r)

	//JWT Auth
	secret := os.Getenv("JWT_SECRET")
	log.Println("JWT Secret loaded:", secret)

	//seed super admin
	seed.CreateSuperAdmin()

	// Start Server
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start ❌")
	}
}
