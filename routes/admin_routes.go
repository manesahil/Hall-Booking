package routes

import (
	"hall-booking/handlers"
	"hall-booking/middleware"

	"github.com/gin-gonic/gin"
)

func AdminRoutes(r *gin.Engine) {

	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware())
	{
		admin.POST("/", handlers.CreateAdmin)
		admin.GET("/", handlers.GetAdmins)
		admin.DELETE("/:id", handlers.DeleteAdmin)

	}
}
