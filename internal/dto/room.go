package dto

import (
	"time"

	"github.com/google/uuid"
)

type RoomRequest struct {
	RoomName   string    `json:"roomName" binding:"required"`
	RoomNumber string    `json:"roomNumber" binding:"required"`
	CreatedBy  uuid.UUID `json:"-"`
}

type RoomResponse struct {
	ID         uuid.UUID            `json:"id" format:"uuid"`
	RoomNumber string               `json:"roomNumber"`
	RoomName   string               `json:"roomName"`
	RoomCode   string               `json:"roomCode"`
	RoomMember []RoomMemberResponse `json:"roomMember,omitempty"`
	CreatedAt  time.Time            `json:"createdAt,omitempty" format:"date-time"`
	UpdatedAt  time.Time            `json:"updatedAt,omitempty" format:"date-time"`
}

type UpdateRoomRequest struct {
	RoomName   *string `json:"roomName" extensions:"x-nullable"`
	RoomNumber *string `json:"roomNumber" extensions:"x-nullable"`
}

type RoomMemberResponse struct {
	ID         uint       `json:"id"`
	Name       string     `json:"name"`
	ProfileUrl string     `json:"profileUrl"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	JoinedAt   time.Time  `json:"joinedAt" format:"date-time"`
	LeaveAt    *time.Time `json:"leaveAt,omitempty" format:"date-time" extensions:"x-nullable"`
	CreatedAt  time.Time  `json:"createdAt" format:"date-time"`
	UpdatedAt  time.Time  `json:"updatedAt" format:"date-time"`
}

type RoomMemberRequest struct {
	RoomID uuid.UUID `json:"roomId" binding:"required" format:"uuid"`
	UserID uuid.UUID `json:"userId" binding:"required" format:"uuid"`
}

type Status string

const (
	Pending  Status = "pending"
	Accepted Status = "accepted"
	Declined Status = "rejected"
)

type RoomInvitationRequest struct {
	RoomID    uuid.UUID `json:"roomId" binding:"required" format:"uuid"`
	InviteeID uuid.UUID `json:"inviteeId" binding:"required" format:"uuid"`
	Status    Status    `json:"status" binding:"required"`
	InviterID uuid.UUID `json:"inviterId" binding:"required" format:"uuid"`
}

type RoomInvitationResponse struct {
	ID        uint      `json:"id"`
	RoomID    uint      `json:"roomId"`
	InviterID uint      `json:"inviterId"`
	InviteeID uint      `json:"inviteeId"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}
