package dto

type CreateUserRequest struct {
	Name        string `json:"name" binding:"required"`
	FlatNumber  string `json:"flat_number" binding:"required"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
}

type UpdateUserRequest struct {
	Name        string `json:"name"`
	FlatNumber  string `json:"flat_number"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}
