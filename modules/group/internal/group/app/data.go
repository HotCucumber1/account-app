package app

import (
	"time"
	"uuid"
)

type GroupData struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
}

type GroupDetails struct {
	GroupData
	MemberIDs []uuid.UUID
}

type MemberInput struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
}

type ShareGroupInput struct {
	GroupID    uuid.UUID
	Name       string
	AccountIDs []uuid.UUID
	RoleID     uuid.UUID
}
