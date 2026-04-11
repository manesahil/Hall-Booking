package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"hall-booking/config"
	"hall-booking/dto"
	"hall-booking/models"
	"hall-booking/utils"
)

// CreateBooking function to create a new booking
func CreateBooking(c *gin.Context) {

	var req dto.CreateBookingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TEMP: replace later with JWT user
	userID := c.GetUint("user_id")

	// Parse booking date (assuming format: "2006-01-02")
	bookingDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 1. Date validation (no past dates)
	if bookingDate.Before(today) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot book for past dates"})
		return
	}

	// 2. Time validation (only if booking is for today)
	if bookingDate.Equal(today) {

		// assuming TimeSlot format like "15:00" or "15:00-16:00"
		slotStartStr := req.TimeSlot

		// If format is "15:00-16:00", take start time
		if strings.Contains(slotStartStr, "-") {
			slotStartStr = strings.Split(slotStartStr, "-")[0]
		}

		slotTime, err := time.Parse("15:04", strings.TrimSpace(slotStartStr))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid time slot format. Use HH:MM or HH:MM-HH:MM"})
			return
		}

		// Combine today's date with slot time
		bookingDateTime := time.Date(
			now.Year(), now.Month(), now.Day(),
			slotTime.Hour(), slotTime.Minute(), 0, 0,
			now.Location(),
		)

		if bookingDateTime.Before(now) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot book a past time slot"})
			return
		}
	}

	// Prevent duplicate booking (same hall + same slot)
	var existing models.Booking

	err = config.DB.Where(
		"hall_id = ? AND date = ? AND time_slot = ? AND status != ?",
		req.HallID, req.Date, req.TimeSlot, models.Rejected,
	).First(&existing).Error

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Slot already booked"})
		return
	}

	booking := models.Booking{
		UserID:   userID,
		HallID:   req.HallID,
		Date:     req.Date,
		TimeSlot: req.TimeSlot,
		Status:   models.Pending,
	}

	config.DB.Create(&booking)

	c.JSON(http.StatusCreated, booking)
}

// GetMyBookings function for user to view their own bookings list
func GetMyBookings(c *gin.Context) {

	userID := c.GetUint("user_id")

	var bookings []models.Booking

	config.DB.Where("user_id = ?", userID).Find(&bookings)

	c.JSON(http.StatusOK, bookings)
}

// GetBookingByID function for user to view specific booking details
func GetBookingByID(c *gin.Context) {

	id := c.Param("id")

	var booking models.Booking

	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	userID := c.GetUint("user_id")

	// only owner can view
	if booking.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed"})
		return
	}

	c.JSON(http.StatusOK, booking)
}

// UpdateBookingByID function for user to update their booking (only if pending)
func UpdateBookingByID(c *gin.Context) {

	id := c.Param("id")

	var booking models.Booking

	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// TEMP user
	userID := c.GetUint("user_id")

	// check owner
	if booking.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed"})
		return
	}

	// allow update only if pending
	if booking.Status != models.Pending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot update after approval/rejection"})
		return
	}

	var req dto.UpdateBookingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// -------------------------------
	// DATE + TIME VALIDATION
	// -------------------------------

	var newDateStr string
	var newTimeSlot string

	if req.Date != "" {
		newDateStr = req.Date
	} else {
		newDateStr = booking.Date
	}

	if req.TimeSlot != "" {
		newTimeSlot = req.TimeSlot
	} else {
		newTimeSlot = booking.TimeSlot
	}

	// Parse date
	bookingDate, err := time.Parse("2006-01-02", newDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 1. Past date check
	if bookingDate.Before(today) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot set past date"})
		return
	}

	// 2. Time validation if today
	if bookingDate.Equal(today) {

		slotStart := newTimeSlot

		if strings.Contains(slotStart, "-") {
			slotStart = strings.Split(slotStart, "-")[0]
		}

		slotTime, err := time.Parse("15:04", strings.TrimSpace(slotStart))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid time slot format"})
			return
		}

		bookingDateTime := time.Date(
			now.Year(), now.Month(), now.Day(),
			slotTime.Hour(), slotTime.Minute(), 0, 0,
			now.Location(),
		)

		if bookingDateTime.Before(now) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot set past time slot"})
			return
		}
	}

	// -------------------------------
	// SLOT CONFLICT CHECK (IMPORTANT)
	// -------------------------------

	var conflict models.Booking
	err = config.DB.Where(
		"hall_id = ? AND date = ? AND time_slot = ? AND id != ? AND status != ?",
		booking.HallID, newDateStr, newTimeSlot, booking.ID, models.Rejected,
	).First(&conflict).Error

	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Slot already booked"})
		return
	}

	// -------------------------------
	// APPLY UPDATES
	// -------------------------------

	if req.Date != "" {
		booking.Date = req.Date
	}
	if req.TimeSlot != "" {
		booking.TimeSlot = req.TimeSlot
	}

	config.DB.Save(&booking)

	c.JSON(http.StatusOK, booking)
}

// CancelBooking function for user to cancel their booking
func CancelBooking(c *gin.Context) {

	id := c.Param("id")

	var booking models.Booking

	// find booking
	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// ❌ prevent cancelling already processed booking (optional rule)
	if booking.Status == models.Approved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Approved booking cannot be cancelled"})
		return
	}

	// update status
	booking.Status = models.Cancelled

	// (optional audit fields)
	now := time.Now()
	booking.ProcessedAt = &now

	// TEMP: later from JWT
	userID := c.GetUint("user_id")
	booking.ApprovedBy = &userID

	config.DB.Save(&booking)

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking cancelled successfully",
		"booking": booking,
	})
}

// get all bookings for admin
func GetAllBookings(c *gin.Context) {

	admin, ok := utils.ValidateAdmin(c)
	if !ok {
		return
	}

	if admin.Role != models.RoleAdmin && admin.Role != models.RoleSuperAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "only admin can view bookings"})
		return
	}

	var bookings []models.Booking

	if err := config.DB.Find(&bookings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bookings)
}

// UpdateBookingStatus function for admin to approve/reject booking
func UpdateBookingStatus(c *gin.Context) {

	admin, ok := utils.ValidateAdmin(c)
	if !ok {
		return
	}

	if admin.Role != models.RoleAdmin && admin.Role != models.RoleSuperAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "only admin can update booking status"})
		return
	}

	id := c.Param("id")

	var booking models.Booking

	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
		return
	}

	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status != string(models.Approved) &&
		req.Status != string(models.Rejected) &&
		req.Status != string(models.Pending) {

		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	booking.Status = models.BookingStatus(req.Status)

	adminID := admin.ID
	booking.ApprovedBy = &adminID

	now := time.Now()
	booking.ProcessedAt = &now

	if err := config.DB.Save(&booking).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking)
}
