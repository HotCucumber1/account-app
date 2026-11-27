package repo

import (
	"uuid"

	"cinemareg/internal/cinemareg/domain/model"
)

type MovieRepository interface {
	NextID() uuid.UUID
	Store(movie model.Movie) error
	FindByID(id uuid.UUID) (model.Movie, error)
	Delete(id uuid.UUID) error
}
