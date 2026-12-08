package dto

import (
	"time"

	"github.com/google/uuid"
)

// UserRequest is the payload for creating a user.
// Server-managed timestamps are intentionally not accepted from clients.
type UserRequest struct {
	Name       string  `json:"name" binding:"required"`
	Email      string  `json:"email" binding:"required,email"`
	ProfileUrl *string `json:"profileUrl" extensions:"x-nullable"`
}

type UserResponse struct {
	ID         uuid.UUID `json:"id,omitempty" format:"uuid"`
	Name       string    `json:"name"`
	ProfileUrl string    `json:"profileUrl,omitempty"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"createdAt,omitempty" format:"date-time"`
	UpdatedAt  time.Time `json:"updatedAt,omitempty" format:"date-time"`
}

type UserUpdateRequest struct {
	Name       *string `json:"name" extensions:"x-nullable"`
	Email      *string `json:"email" binding:"omitempty,email" extensions:"x-nullable"`
	ProfileUrl *string `json:"profileUrl" extensions:"x-nullable"`
}

type MeResponse struct {
	User  UserResponse   `json:"user"`
	Room  *RoomResponse  `json:"room,omitempty"`
	Theme *ThemeResponse `json:"theme,omitempty"`
}
