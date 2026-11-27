package service

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
)

type memoryMovieRepository struct {
	movies map[uuid.UUID]model.Movie
}

func (r *memoryMovieRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *memoryMovieRepository) Store(movie model.Movie) error {
	r.movies[movie.ID()] = movie
	return nil
}

func (r *memoryMovieRepository) FindByID(id uuid.UUID) (model.Movie, error) {
	movie, ok := r.movies[id]
	if !ok {
		return model.Movie{}, domain.ErrMovieNotFound
	}
	return movie, nil
}

func (r *memoryMovieRepository) Delete(id uuid.UUID) error {
	delete(r.movies, id)
	return nil
}

type memoryDispatcher struct {
	events []model.Event
}

func (d *memoryDispatcher) Dispatch(_ context.Context, event model.Event) error {
	d.events = append(d.events, event)
	return nil
}

func newMovieService() (*MovieService, *memoryMovieRepository, *memoryDispatcher) {
	repository := &memoryMovieRepository{movies: map[uuid.UUID]model.Movie{}}
	dispatcher := &memoryDispatcher{}
	return NewMovieService(repository, dispatcher), repository, dispatcher
}

func TestAddMovie(t *testing.T) {
	service, _, dispatcher := newMovieService()
	accountID := uuid.NewV7()

	movie, err := service.Add(t.Context(), accountID, "Матрица", "The Matrix", 1999,
		[]string{"sci-fi", "action"}, "Вачовски", "Симуляция", "http://poster", "tmdb:603", model.StatusPlanned)
	require.NoError(t, err)
	require.Equal(t, "Матрица", movie.Title())
	require.Equal(t, accountID, movie.AccountID())
	require.Equal(t, model.StatusPlanned, movie.Status())
	require.Equal(t, 0, movie.Rating())
	require.Len(t, dispatcher.events, 1)
	require.Equal(t, model.MovieAdded{
		MovieID:   movie.ID(),
		AccountID: accountID,
		Title:     "Матрица",
		Status:    model.StatusPlanned,
	}, dispatcher.events[0])

	for _, title := range []string{"", " "} {
		_, err = service.Add(t.Context(), accountID, title, "", 0, nil, "", "", "", "", model.StatusPlanned)
		require.ErrorIs(t, err, domain.ErrInvalidMovie)
	}
	_, err = service.Add(t.Context(), accountID, "Ок", "", 1887, nil, "", "", "", "", model.StatusPlanned)
	require.ErrorIs(t, err, domain.ErrInvalidMovie)
	_, err = service.Add(t.Context(), accountID, "Ок", "", 2101, nil, "", "", "", "", model.StatusPlanned)
	require.ErrorIs(t, err, domain.ErrInvalidMovie)
	_, err = service.Add(t.Context(), accountID, "Ок", "", 0, nil, "", "", "", "", model.Status("unknown"))
	require.ErrorIs(t, err, domain.ErrInvalidMovie)
}

func TestUpdateMovie(t *testing.T) {
	service, _, dispatcher := newMovieService()
	accountID := uuid.NewV7()
	movie, err := service.Add(t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	updated, err := service.Update(t.Context(), accountID, movie.ID(), func(movie *model.Movie) bool {
		movie.SetStatus(model.StatusWatching)
		return true
	})
	require.NoError(t, err)
	require.Equal(t, model.StatusWatching, updated.Status())
	require.Len(t, dispatcher.events, 2)
	require.Equal(t, model.MovieUpdated{
		MovieID:   movie.ID(),
		AccountID: accountID,
		Status:    model.StatusWatching,
	}, dispatcher.events[1])

	unchanged, err := service.Update(t.Context(), accountID, movie.ID(), func(_ *model.Movie) bool {
		return false
	})
	require.NoError(t, err)
	require.Equal(t, model.StatusWatching, unchanged.Status())
	require.Len(t, dispatcher.events, 2)

	_, err = service.Update(t.Context(), uuid.NewV7(), movie.ID(), func(_ *model.Movie) bool {
		return true
	})
	require.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestRateMovie(t *testing.T) {
	service, _, dispatcher := newMovieService()
	accountID := uuid.NewV7()
	movie, err := service.Add(t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	rated, err := service.Rate(t.Context(), accountID, movie.ID(), 10)
	require.NoError(t, err)
	require.Equal(t, 10, rated.Rating())
	require.Len(t, dispatcher.events, 2)
	require.Equal(t, model.MovieRated{
		MovieID:   movie.ID(),
		AccountID: accountID,
		Rating:    10,
	}, dispatcher.events[1])

	rated, err = service.Rate(t.Context(), accountID, movie.ID(), 10)
	require.NoError(t, err)
	require.Len(t, dispatcher.events, 2)

	for _, rating := range []int{-1, 0, 11} {
		_, err = service.Rate(t.Context(), accountID, movie.ID(), rating)
		require.ErrorIs(t, err, domain.ErrInvalidMovie)
	}

	_, err = service.Rate(t.Context(), uuid.NewV7(), movie.ID(), 5)
	require.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestRemoveMovie(t *testing.T) {
	service, repository, dispatcher := newMovieService()
	accountID := uuid.NewV7()
	movie, err := service.Add(t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	err = service.Remove(t.Context(), uuid.NewV7(), movie.ID())
	require.ErrorIs(t, err, domain.ErrMovieNotFound)

	err = service.Remove(t.Context(), accountID, movie.ID())
	require.NoError(t, err)
	_, err = repository.FindByID(movie.ID())
	require.ErrorIs(t, err, domain.ErrMovieNotFound)
	require.Len(t, dispatcher.events, 2)
	require.Equal(t, model.MovieRemoved{
		MovieID:   movie.ID(),
		AccountID: accountID,
	}, dispatcher.events[1])
}
