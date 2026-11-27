package model

import (
	"time"
	"uuid"
)

type Status string

const (
	StatusQueued Status = "queued"
	StatusSent   Status = "sent"
	StatusFailed Status = "failed"
)

type Notification struct {
	ID        uuid.UUID
	Recipient string
	Subject   string
	Body      string
	Status    Status
	CreatedAt time.Time
	SentAt    *time.Time
	Failure   string
}

type Repository interface {
	NextID() (uuid.UUID, error)
	Store(Notification) error
	Find(id uuid.UUID) (Notification, error)
}
