package model

import (
	"time"

	"github.com/google/uuid"
)

type RoomBill struct {
	ID              uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()" format:"uuid"`
	RoomId          uuid.UUID  `json:"roomId" gorm:"type:uuid;not null" format:"uuid"`
	CategoryId      uuid.UUID  `json:"categoryId" gorm:"type:uuid;not null" format:"uuid"`
	Name            string     `json:"name" gorm:"not null"`
	Description     *string    `json:"description" extensions:"x-nullable"`
	Total           float64    `json:"total" gorm:"type:numeric(12,2);not null;check:total >= 0"`
	Status          string     `json:"status" gorm:"type:text;not null;default:pending"`
	DueDate         *time.Time `json:"dueDate" gorm:"type:timestamptz" format:"date-time" extensions:"x-nullable"`
	CreatedBy       uuid.UUID  `json:"createdBy" gorm:"type:uuid;not null" format:"uuid"`
	ReceiptImageKey *string    `json:"-" gorm:"column:receipt_image_key"`
	ReceiptImageURL *string    `json:"receiptImageUrl,omitempty" gorm:"column:receipt_image_url" extensions:"x-nullable"`
	CreatedAt       time.Time  `json:"createdAt" gorm:"autoCreateTime" format:"date-time"`
	UpdatedAt       time.Time  `json:"updatedAt" gorm:"autoUpdateTime" format:"date-time"`

	Room         Room         `json:"room" gorm:"foreignKey:RoomId;references:ID"`
	BillCategory BillCategory `json:"billCategory" gorm:"foreignKey:CategoryId;references:ID"`
	Creator      User         `json:"creator" gorm:"foreignKey:CreatedBy;references:ID"`
}
