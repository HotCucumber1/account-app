package model

import (
	"time"
	"uuid"
)

type Point struct {
	id            uuid.UUID
	trackID       uuid.UUID
	accountID     uuid.UUID
	latitude      float64
	longitude     float64
	timestamp     time.Time
	accuracy      *float64
	exploreRadius float64
	createdAt     time.Time
}

func NewPoint(
	id, trackID, accountID uuid.UUID,
	latitude, longitude float64,
	timestamp time.Time,
	accuracy *float64,
	exploreRadius float64,
	createdAt time.Time,
) Point {
	return Point{
		id:            id,
		trackID:       trackID,
		accountID:     accountID,
		latitude:      latitude,
		longitude:     longitude,
		timestamp:     timestamp,
		accuracy:      accuracy,
		exploreRadius: exploreRadius,
		createdAt:     createdAt,
	}
}

func (p *Point) ID() uuid.UUID {
	return p.id
}

func (p *Point) TrackID() uuid.UUID {
	return p.trackID
}

func (p *Point) AccountID() uuid.UUID {
	return p.accountID
}

func (p *Point) Latitude() float64 {
	return p.latitude
}

func (p *Point) Longitude() float64 {
	return p.longitude
}

func (p *Point) Timestamp() time.Time {
	return p.timestamp
}

func (p *Point) Accuracy() *float64 {
	return p.accuracy
}

func (p *Point) ExploreRadius() float64 {
	return p.exploreRadius
}

func (p *Point) CreatedAt() time.Time {
	return p.createdAt
}
