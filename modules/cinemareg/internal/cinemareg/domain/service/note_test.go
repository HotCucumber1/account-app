package service

import (
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
)

type memoryNoteRepository struct {
	notes map[uuid.UUID]model.Note
}

func (r *memoryNoteRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *memoryNoteRepository) Store(note model.Note) error {
	r.notes[note.ID()] = note
	return nil
}

func (r *memoryNoteRepository) FindByID(movieID, id uuid.UUID) (model.Note, error) {
	note, ok := r.notes[id]
	if !ok || note.MovieID() != movieID {
		return model.Note{}, domain.ErrNoteNotFound
	}
	return note, nil
}

func (r *memoryNoteRepository) Delete(movieID, id uuid.UUID) error {
	note, ok := r.notes[id]
	if ok && note.MovieID() == movieID {
		delete(r.notes, id)
	}
	return nil
}

func newNoteService() (*NoteService, *memoryMovieRepository, *memoryNoteRepository, *memoryDispatcher) {
	movies := &memoryMovieRepository{movies: map[uuid.UUID]model.Movie{}}
	notes := &memoryNoteRepository{notes: map[uuid.UUID]model.Note{}}
	dispatcher := &memoryDispatcher{}
	return NewNoteService(notes, movies, dispatcher), movies, notes, dispatcher
}

func TestNoteLifecycle(t *testing.T) {
	service, movies, notes, dispatcher := newNoteService()
	accountID := uuid.NewV7()
	movie, err := NewMovieService(movies, dispatcher).Add(
		t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	note, err := service.Add(t.Context(), accountID, movie.ID(), " Неон очень красивый ")
	require.NoError(t, err)
	require.Equal(t, "Неон очень красивый", note.Body())
	require.Equal(t, movie.ID(), note.MovieID())
	require.Len(t, dispatcher.events, 2)
	require.Equal(t, model.NoteAdded{
		MovieID:   movie.ID(),
		AccountID: accountID,
		NoteID:    note.ID(),
	}, dispatcher.events[1])

	updated, err := service.Update(t.Context(), accountID, movie.ID(), note.ID(), " Обновлённая заметка ")
	require.NoError(t, err)
	require.Equal(t, "Обновлённая заметка", updated.Body())
	require.Len(t, dispatcher.events, 3)

	err = service.Remove(t.Context(), accountID, movie.ID(), note.ID())
	require.NoError(t, err)
	_, err = notes.FindByID(movie.ID(), note.ID())
	require.ErrorIs(t, err, domain.ErrNoteNotFound)
	require.Len(t, dispatcher.events, 4)
	require.Equal(t, model.NoteRemoved{
		MovieID:   movie.ID(),
		AccountID: accountID,
		NoteID:    note.ID(),
	}, dispatcher.events[3])
}

func TestNoteValidationAndOwnership(t *testing.T) {
	service, movies, _, dispatcher := newNoteService()
	accountID := uuid.NewV7()
	movie, err := NewMovieService(movies, dispatcher).Add(
		t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	for _, body := range []string{"", " ", "   "} {
		_, err = service.Add(t.Context(), accountID, movie.ID(), body)
		require.ErrorIs(t, err, domain.ErrInvalidNote)
	}
	_, err = service.Add(t.Context(), accountID, movie.ID(), strings.Repeat("я", maxNoteLength+1))
	require.ErrorIs(t, err, domain.ErrInvalidNote)

	_, err = service.Add(t.Context(), uuid.NewV7(), movie.ID(), "Чужой аккаунт")
	require.ErrorIs(t, err, domain.ErrMovieNotFound)

	_, err = service.Add(t.Context(), accountID, uuid.NewV7(), "Нет фильма")
	require.ErrorIs(t, domain.ErrMovieNotFound, err)
}
