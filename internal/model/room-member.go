package model

import (
	"time"

	"github.com/google/uuid"
)

type RoleEnum = string

const (
	RoleAdmin  RoleEnum = "owner"
	RoleMember RoleEnum = "member"
)

type RoomMember struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" format:"uuid"`
	RoomID    uuid.UUID  `json:"roomId" gorm:"type:uuid;not null" format:"uuid"`
	UserID    uuid.UUID  `json:"userId" gorm:"type:uuid;not null" format:"uuid"`
	Role      RoleEnum   `json:"role" gorm:"type:role;not null"`
	JoinedAt  *time.Time `json:"joinedAt" format:"date-time" extensions:"x-nullable"`
	LeaveAt   *time.Time `json:"leaveAt,omitempty" format:"date-time" extensions:"x-nullable"`
	CreatedAt time.Time  `json:"createdAt" gorm:"autoCreateTime" format:"date-time"`
	UpdatedAt time.Time  `json:"updatedAt" gorm:"autoUpdateTime" format:"date-time"`

	User User `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Room Room `json:"-" gorm:"foreignKey:RoomID;references:ID"`
}
