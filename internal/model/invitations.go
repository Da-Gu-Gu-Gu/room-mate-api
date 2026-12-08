package model

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	InvitationPending  Status = "pending"
	InvitationAccepted Status = "accepted"
	InvitationDeclined Status = "rejected"
)

type Invitation struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey" format:"uuid"`
	RoomID    uuid.UUID `json:"roomId" gorm:"type:uuid;not null" format:"uuid"`
	InviterID uuid.UUID `json:"inviterId" gorm:"type:uuid;not null" format:"uuid"`
	InviteeID uuid.UUID `json:"inviteeId" gorm:"type:uuid;not null" format:"uuid"`
	Status    Status    `json:"status" gorm:"type:status;not null;default:pending"`
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime" format:"date-time"`

	Room Room `json:"room" gorm:"foreignKey:RoomID;references:ID"`
}

func (Invitation) TableName() string { return "room_invitations" }
