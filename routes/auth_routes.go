package routes

import (
	"hall-booking/handlers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine) {

	auth := r.Group("/auth")
	{
		auth.POST("/signup", handlers.Signup)
		auth.POST("/login", handlers.Login)
		auth.POST("/verify-otp", handlers.VerifyOTP)

	}

	admin := r.Group("/api/admin")
	{
		admin.POST("/login", handlers.LoginAdmin)
		admin.GET("/verify-otp", handlers.VerifyAdminOTP)
	}
}
