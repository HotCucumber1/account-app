package repo

import (
	"uuid"

	"cinemareg/internal/cinemareg/domain/model"
)

type WatchLinkRepository interface {
	NextID() uuid.UUID
	Store(link model.WatchLink) error
	FindByID(movieID, id uuid.UUID) (model.WatchLink, error)
	Delete(movieID, id uuid.UUID) error
	ClearPrimary(movieID uuid.UUID) error
}
