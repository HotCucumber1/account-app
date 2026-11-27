package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/pkg/errors"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
	"cinemareg/internal/cinemareg/domain/repo"
)

const maxNoteLength = 10000

type NoteService struct {
	notes      repo.NoteRepository
	movies     repo.MovieRepository
	dispatcher EventDispatcher
}

func NewNoteService(notes repo.NoteRepository, movies repo.MovieRepository, dispatcher EventDispatcher) *NoteService {
	return &NoteService{
		notes:      notes,
		movies:     movies,
		dispatcher: dispatcher,
	}
}

func (s *NoteService) Add(ctx context.Context, accountID, movieID uuid.UUID, body string) (model.Note, error) {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return model.Note{}, err
	}
	if movie.AccountID() != accountID {
		return model.Note{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	note := model.NewNote(
		s.notes.NextID(),
		movieID,
		accountID,
		strings.TrimSpace(body),
		time.Now().UTC(), time.Now().UTC(),
	)
	err = validateNote(note)
	if err != nil {
		return model.Note{}, err
	}
	err = s.notes.Store(note)
	if err != nil {
		return model.Note{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.NoteAdded{
		MovieID:   note.MovieID(),
		AccountID: note.AccountID(),
		NoteID:    note.ID(),
	})
	if err != nil {
		return model.Note{}, err
	}
	return note, nil
}

func (s *NoteService) Update(ctx context.Context, accountID, movieID, noteID uuid.UUID, body string) (model.Note, error) {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return model.Note{}, err
	}
	if movie.AccountID() != accountID {
		return model.Note{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	note, err := s.notes.FindByID(movieID, noteID)
	if err != nil {
		return model.Note{}, err
	}
	note.SetBody(strings.TrimSpace(body))
	err = validateNote(note)
	if err != nil {
		return model.Note{}, err
	}
	err = s.notes.Store(note)
	if err != nil {
		return model.Note{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.NoteUpdated{
		MovieID:   note.MovieID(),
		AccountID: note.AccountID(),
		NoteID:    note.ID(),
	})
	if err != nil {
		return model.Note{}, err
	}
	return note, nil
}

func (s *NoteService) Remove(ctx context.Context, accountID, movieID, noteID uuid.UUID) error {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return err
	}
	if movie.AccountID() != accountID {
		return errors.WithStack(domain.ErrMovieNotFound)
	}
	note, err := s.notes.FindByID(movieID, noteID)
	if err != nil {
		return err
	}
	err = s.notes.Delete(note.MovieID(), note.ID())
	if err != nil {
		return err
	}
	return s.dispatcher.Dispatch(ctx, model.NoteRemoved{
		MovieID:   note.MovieID(),
		AccountID: note.AccountID(),
		NoteID:    note.ID(),
	})
}

func validateNote(note model.Note) error {
	if note.Body() == "" || utf8.RuneCountInString(note.Body()) > maxNoteLength {
		return errors.WithStack(domain.ErrInvalidNote)
	}
	return nil
}
