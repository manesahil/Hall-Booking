package routes

import (
	"hall-booking/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {

	user := r.Group("/users")
	{
		user.POST("/", handlers.CreateUser)
		user.GET("/", handlers.GetUsers)
		user.GET("/:id", handlers.GetUserByID)
		user.PUT("/:id", handlers.UpdateUser)
		user.DELETE("/:id", handlers.DeleteUser)
	}
}
