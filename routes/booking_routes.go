package routes

import (
	"hall-booking/handlers"
	"hall-booking/middleware"

	"github.com/gin-gonic/gin"
)

func BookingRoutes(r *gin.Engine) {

	booking := r.Group("/bookings")
	booking.Use(middleware.AuthMiddleware())

	{
		//User routes
		booking.POST("/", handlers.CreateBooking)       //user booking a hall
		booking.GET("/my", handlers.GetMyBookings)      //user viewing their own bookings list
		booking.GET("/:id", handlers.GetBookingByID)    //user viewing specific booking details
		booking.PUT("/:id", handlers.UpdateBookingByID) //user updating specific booking details
		booking.DELETE("/:id", handlers.CancelBooking)  //user cancelling specific booking

		//Admin routes
		booking.GET("/", handlers.GetAllBookings)                // admin viewing all bookings
		booking.PUT("/status/:id", handlers.UpdateBookingStatus) // admin updating booking status (approve/reject)
	}
}
