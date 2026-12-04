package model

import (
	"time"
	"uuid"
)

type Event interface {
	EventName() string
}

type TrackCreated struct {
	TrackID   uuid.UUID
	AccountID uuid.UUID
	StartedAt time.Time
}

func (TrackCreated) EventName() string {
	return "TrackCreated"
}

type TrackCompleted struct {
	TrackID        uuid.UUID
	AccountID      uuid.UUID
	EndedAt        time.Time
	DistanceMeters float64
	PointCount     int
}

func (TrackCompleted) EventName() string {
	return "TrackCompleted"
}

type PointsRecorded struct {
	TrackID   uuid.UUID
	AccountID uuid.UUID
	Count     int
}

func (PointsRecorded) EventName() string {
	return "PointsRecorded"
}

type CellsExplored struct {
	AccountID uuid.UUID
	Count     int
}

func (CellsExplored) EventName() string {
	return "CellsExplored"
}
