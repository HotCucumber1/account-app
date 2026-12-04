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
