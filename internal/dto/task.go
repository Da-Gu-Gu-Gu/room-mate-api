package dto

import (
	"github.com/google/uuid"
	"time"
)

type CreateTaskRequest struct {
	Name               string      `json:"name" validate:"required"`
	Description        *string     `json:"description" extensions:"x-nullable"`
	ScheduleType       string      `json:"scheduleType" validate:"required" enums:"one_time,recurring"`
	FirstDueAt         time.Time   `json:"firstDueAt" validate:"required" format:"date-time"`
	RepeatUntil        *time.Time  `json:"repeatUntil" format:"date-time" extensions:"x-nullable"`
	Frequency          *string     `json:"frequency" enums:"daily,weekly,monthly" extensions:"x-nullable"`
	Timezone           string      `json:"timezone" validate:"required" example:"Asia/Bangkok"`
	GracePeriodMinutes *int        `json:"gracePeriodMinutes" minimum:"0" maximum:"10080" default:"1440" extensions:"x-nullable"`
	MemberIDs          []uuid.UUID `json:"memberIds" validate:"required,min=1,unique"`
}

type CompleteTaskRequest struct {
	ProofURL *string `json:"proofUrl" format:"uri" extensions:"x-nullable"`
}
