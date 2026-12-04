package model

import (
	"time"
	"uuid"
)

type Cell struct {
	AccountID        uuid.UUID
	Row              int
	Column           int
	FirstVisitedAt   time.Time
	AreaSquareMeters float64
}
