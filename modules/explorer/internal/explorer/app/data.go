package app

import (
	"time"
	"uuid"
)

type CreateTrackInput struct {
	AccountID uuid.UUID
	StartedAt *time.Time
}

type PointInput struct {
	Latitude      float64
	Longitude     float64
	Timestamp     time.Time
	Accuracy      *float64
	ExploreRadius float64
}

type RecordPointsInput struct {
	AccountID uuid.UUID
	TrackID   uuid.UUID
	Points    []PointInput
}

type CompleteTrackInput struct {
	AccountID uuid.UUID
	TrackID   uuid.UUID
	EndedAt   time.Time
}

type TrackData struct {
	ID             uuid.UUID
	AccountID      uuid.UUID
	Status         string
	StartedAt      time.Time
	EndedAt        *time.Time
	DistanceMeters float64
	PointCount     int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PointData struct {
	ID            uuid.UUID
	TrackID       uuid.UUID
	Latitude      float64
	Longitude     float64
	Timestamp     time.Time
	Accuracy      *float64
	ExploreRadius float64
	CreatedAt     time.Time
}

type PointsRecordedResult struct {
	Recorded      int
	CellsExplored int
}

type TrackFilter struct {
	AccountID uuid.UUID
	Status    string
	Limit     int
	Offset    int
}

type TrackList struct {
	Items []TrackData
	Total int
}

type PointFilter struct {
	AccountID uuid.UUID
	TrackID   uuid.UUID
	After     *time.Time
	Limit     int
}

type PointList struct {
	Items []PointData
}

type ExplorerStats struct {
	TrackCount            int
	CompletedTrackCount   int
	TotalDistanceMeters   float64
	ExploredCellCount     int
	TotalAreaSquareMeters float64
}

type OverviewStats struct {
	UserCount             int
	TrackCount            int
	TotalDistanceMeters   float64
	ExploredCellCount     int
	TotalAreaSquareMeters float64
}

type LeaderboardFilter struct {
	Limit int
}

type LeaderboardEntry struct {
	Rank                  int
	AccountID             uuid.UUID
	TrackCount            int
	TotalDistanceMeters   float64
	ExploredCellCount     int
	TotalAreaSquareMeters float64
}

type Leaderboard struct {
	Items []LeaderboardEntry
}
