package dto

import (
	"time"

	"github.com/google/uuid"
)

type RoomBillRequest struct {
	RoomID          uuid.UUID  `json:"roomId" swaggerignore:"true" format:"uuid"`
	CategoryID      uuid.UUID  `json:"categoryId" binding:"required" format:"uuid"`
	Name            string     `json:"name" binding:"required"`
	Description     *string    `json:"description" extensions:"x-nullable"`
	Total           float64    `json:"total" binding:"required,gt=0"`
	Status          *string    `json:"status" swaggerignore:"true" extensions:"x-nullable"`
	DueDate         *time.Time `json:"dueDate" format:"date-time" extensions:"x-nullable"`
	ReceiptImageURL *string    `json:"receiptImageUrl" extensions:"x-nullable"`
	CreatedBy       uuid.UUID  `json:"createdBy" swaggerignore:"true" format:"uuid"`
}

type CreateRoomBillSharesRequest struct {
	Members []RoomBillShareItem `json:"members" binding:"required,min=1,dive"`
}

type RoomBillShareItem struct {
	UserID uuid.UUID `json:"userId" binding:"required" format:"uuid"`
	Amount float64   `json:"amount" binding:"required,gt=0"`
}

type CreateRoomBillPaymentRequest struct {
	BillShareID uuid.UUID `json:"billShareId" binding:"required" format:"uuid"`
	Note        *string   `json:"note" extensions:"x-nullable"`
	ProofURL    string    `json:"proofUrl" binding:"required"`
	Amount      float64   `json:"amount" binding:"required,gt=0"`
}
