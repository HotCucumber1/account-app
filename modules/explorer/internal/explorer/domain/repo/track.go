package repo

import (
	"uuid"

	"explorer/internal/explorer/domain/model"
)

type TrackRepository interface {
	NextID() uuid.UUID
	Store(track model.Track) error
	FindByID(id uuid.UUID) (model.Track, error)
	FindLastPoint(trackID uuid.UUID) (model.Point, error)
	StorePoints(points []model.Point) error
	StoreCells(cells []model.Cell) (int, error)
}
