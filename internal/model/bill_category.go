package model

import (
	"time"

	"github.com/google/uuid"
)

type BillCategory struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey" format:"uuid"`
	Name      string    `json:"name" gorm:"not null"`
	ImageUrl  string    `json:"imageUrl" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime" format:"date-time"`
}
