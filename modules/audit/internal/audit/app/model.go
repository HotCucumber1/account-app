package app

import (
	"context"
	"time"
	"uuid"
)

type Event struct {
	ID            uuid.UUID
	Type          string
	Producer      string
	OccurredAt    time.Time
	CorrelationID string
	Payload       []byte
}

type EventRepository interface {
	Store(ctx context.Context, event Event) error
}
