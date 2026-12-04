package model

import (
	"time"

	"uuid"

	"github.com/pkg/errors"

	"explorer/internal/explorer/domain"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
)

func ParseStatus(value string) (Status, error) {
	switch Status(value) {
	case StatusActive, StatusCompleted:
		return Status(value), nil
	default:
		return "", domain.ErrInvalidRequest
	}
}

type Track struct {
	id             uuid.UUID
	accountID      uuid.UUID
	status         Status
	startedAt      time.Time
	endedAt        *time.Time
	distanceMeters float64
	pointCount     int
	createdAt      time.Time
	updatedAt      time.Time
}

func NewTrack(id, accountID uuid.UUID, startedAt, createdAt, updatedAt time.Time) Track {
	return Track{
		id:             id,
		accountID:      accountID,
		status:         StatusActive,
		startedAt:      startedAt,
		distanceMeters: 0,
		pointCount:     0,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
	}
}

func NewTrackFromStorage(
	id, accountID uuid.UUID,
	status Status,
	startedAt time.Time,
	endedAt *time.Time,
	distanceMeters float64,
	pointCount int,
	createdAt, updatedAt time.Time,
) Track {
	return Track{
		id:             id,
		accountID:      accountID,
		status:         status,
		startedAt:      startedAt,
		endedAt:        endedAt,
		distanceMeters: distanceMeters,
		pointCount:     pointCount,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
	}
}

func (t *Track) ID() uuid.UUID {
	return t.id
}

func (t *Track) AccountID() uuid.UUID {
	return t.accountID
}

func (t *Track) Status() Status {
	return t.status
}

func (t *Track) StartedAt() time.Time {
	return t.startedAt
}

func (t *Track) EndedAt() *time.Time {
	return t.endedAt
}

func (t *Track) DistanceMeters() float64 {
	return t.distanceMeters
}

func (t *Track) PointCount() int {
	return t.pointCount
}

func (t *Track) CreatedAt() time.Time {
	return t.createdAt
}

func (t *Track) UpdatedAt() time.Time {
	return t.updatedAt
}

func (t *Track) Complete(endedAt time.Time) error {
	if t.status == StatusCompleted {
		return errors.WithStack(domain.ErrInvalidTrack)
	}
	if endedAt.Before(t.startedAt) {
		return errors.WithStack(domain.ErrInvalidTrack)
	}
	t.status = StatusCompleted
	t.endedAt = &endedAt
	return nil
}

func (t *Track) AddDistance(meters float64) {
	if meters > 0 {
		t.distanceMeters += meters
	}
}

func (t *Track) AddPoints(count int) {
	t.pointCount += count
}
