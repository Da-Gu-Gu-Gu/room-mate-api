package model

import (
	"github.com/google/uuid"
	"time"
)

type Task struct {
	ID                 uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey" format:"uuid"`
	RoomID             uuid.UUID    `json:"roomId" format:"uuid"`
	Name               string       `json:"name"`
	Description        *string      `json:"description" extensions:"x-nullable"`
	ScheduleType       string       `json:"scheduleType"`
	CreatedBy          uuid.UUID    `json:"createdBy" format:"uuid"`
	FirstDueAt         time.Time    `json:"firstDueAt" format:"date-time"`
	RepeatUntil        *time.Time   `json:"repeatUntil" format:"date-time" extensions:"x-nullable"`
	Frequency          *string      `json:"frequency" extensions:"x-nullable"`
	Timezone           string       `json:"timezone"`
	GracePeriodMinutes int          `json:"gracePeriodMinutes"`
	Status             string       `json:"status"`
	NextDueAt          *time.Time   `json:"-"`
	LastOrderNo        int          `json:"-"`
	CreatedAt          time.Time    `json:"createdAt" format:"date-time"`
	UpdatedAt          time.Time    `json:"updatedAt" format:"date-time"`
	Members            []TaskMember `json:"members" gorm:"foreignKey:TaskID"`
}

type TaskMember struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey" format:"uuid"`
	TaskID    uuid.UUID `json:"taskId" format:"uuid"`
	MemberID  uuid.UUID `json:"memberId" format:"uuid"`
	OrderNo   int       `json:"orderNo"`
	CreatedAt time.Time `json:"createdAt" format:"date-time"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time"`
}

type TaskOccurrence struct {
	ID                  uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey" format:"uuid"`
	TaskID              uuid.UUID  `json:"taskId" format:"uuid"`
	DueAt               time.Time  `json:"dueAt" format:"date-time"`
	ExpiresAt           time.Time  `json:"expiresAt" format:"date-time"`
	AssignedMemberID    uuid.UUID  `json:"assignedMemberId" format:"uuid"`
	Status              string     `json:"status"`
	CompletedByMemberID *uuid.UUID `json:"completedByMemberId" format:"uuid" extensions:"x-nullable"`
	CompletedAt         *time.Time `json:"completedAt" format:"date-time" extensions:"x-nullable"`
	ProofURL            *string    `json:"proofUrl" extensions:"x-nullable"`
	CreatedAt           time.Time  `json:"createdAt" format:"date-time"`
	UpdatedAt           time.Time  `json:"updatedAt" format:"date-time"`
}
