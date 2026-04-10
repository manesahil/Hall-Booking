package dto

type CreateBookingRequest struct {
	HallID   uint   `json:"hall_id" binding:"required"`
	Date     string `json:"date" binding:"required"`
	TimeSlot string `json:"time_slot" binding:"required"`
}

type UpdateBookingRequest struct {
	Date     string `json:"date"`
	TimeSlot string `json:"time_slot"`
}
