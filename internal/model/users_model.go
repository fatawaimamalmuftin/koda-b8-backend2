package model

import "time"

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Pass      string    `json:"pass"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Profile   *string   `json:"profile"`
}

type CreateUserRequest struct {
	Email string `json:"email"` // form:"email" binding:"required.email"
	Pass  string `json:"pass"`  // form:"pass" binding:"required"
}
