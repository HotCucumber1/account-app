package repo

import (
	"uuid"

	"cinemareg/internal/cinemareg/domain/model"
)

type NoteRepository interface {
	NextID() uuid.UUID
	Store(note model.Note) error
	FindByID(movieID, id uuid.UUID) (model.Note, error)
	Delete(movieID, id uuid.UUID) error
}
