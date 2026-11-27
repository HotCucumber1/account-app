package service

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
)

type memoryWatchLinkRepository struct {
	links map[uuid.UUID]model.WatchLink
}

func (r *memoryWatchLinkRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *memoryWatchLinkRepository) Store(link model.WatchLink) error {
	r.links[link.ID()] = link
	return nil
}

func (r *memoryWatchLinkRepository) FindByID(movieID, id uuid.UUID) (model.WatchLink, error) {
	link, ok := r.links[id]
	if !ok || link.MovieID() != movieID {
		return model.WatchLink{}, domain.ErrWatchLinkNotFound
	}
	return link, nil
}

func (r *memoryWatchLinkRepository) Delete(movieID, id uuid.UUID) error {
	link, ok := r.links[id]
	if ok && link.MovieID() == movieID {
		delete(r.links, id)
	}
	return nil
}

func (r *memoryWatchLinkRepository) ClearPrimary(movieID uuid.UUID) error {
	for id, link := range r.links {
		if link.MovieID() == movieID && link.IsPrimary() {
			link.SetPrimary(false)
			r.links[id] = link
		}
	}
	return nil
}

func newWatchLinkService() (*WatchLinkService, *memoryMovieRepository, *memoryWatchLinkRepository, *memoryDispatcher) {
	movies := &memoryMovieRepository{movies: map[uuid.UUID]model.Movie{}}
	links := &memoryWatchLinkRepository{links: map[uuid.UUID]model.WatchLink{}}
	dispatcher := &memoryDispatcher{}
	return NewWatchLinkService(links, movies, dispatcher), movies, links, dispatcher
}

func TestWatchLinkLifecycle(t *testing.T) {
	service, movies, links, dispatcher := newWatchLinkService()
	accountID := uuid.NewV7()
	movie, err := NewMovieService(movies, dispatcher).Add(
		t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	link, err := service.Add(t.Context(), accountID, movie.ID(),
		"https://kino.example/matrix", "streaming", "Kino Example", true)
	require.NoError(t, err)
	require.True(t, link.IsPrimary())
	require.Len(t, dispatcher.events, 2)
	require.Equal(t, model.WatchLinkAdded{
		MovieID:     movie.ID(),
		AccountID:   accountID,
		WatchLinkID: link.ID(),
		URL:         "https://kino.example/matrix",
	}, dispatcher.events[1])

	other, err := service.Add(t.Context(), accountID, movie.ID(),
		"https://trailer.example/matrix", "trailer", "", false)
	require.NoError(t, err)
	require.False(t, other.IsPrimary())

	primary, err := service.Update(t.Context(), accountID, movie.ID(), other.ID(),
		func(link *model.WatchLink) (bool, error) {
			link.SetPrimary(true)
			return true, nil
		})
	require.NoError(t, err)
	require.True(t, primary.IsPrimary())
	stored, err := links.FindByID(movie.ID(), link.ID())
	require.NoError(t, err)
	require.False(t, stored.IsPrimary())

	err = service.Remove(t.Context(), accountID, movie.ID(), other.ID())
	require.NoError(t, err)
	_, err = links.FindByID(movie.ID(), other.ID())
	require.ErrorIs(t, err, domain.ErrWatchLinkNotFound)
	require.Len(t, dispatcher.events, 4)
	require.Equal(t, model.WatchLinkRemoved{
		MovieID:     movie.ID(),
		AccountID:   accountID,
		WatchLinkID: other.ID(),
	}, dispatcher.events[3])
}

func TestWatchLinkValidation(t *testing.T) {
	service, movies, _, dispatcher := newWatchLinkService()
	accountID := uuid.NewV7()
	movie, err := NewMovieService(movies, dispatcher).Add(
		t.Context(), accountID, "Матрица", "", 0, nil, "", "", "", "", model.StatusPlanned)
	require.NoError(t, err)

	for _, linkURL := range []string{"", "not-a-url", "ftp://only-scheme", "https://"} {
		_, err = service.Add(t.Context(), accountID, movie.ID(), linkURL, "streaming", "", false)
		require.ErrorIs(t, err, domain.ErrInvalidWatchLink)
	}
	_, err = service.Add(t.Context(), accountID, movie.ID(), "https://ok.example", "bogus", "", false)
	require.ErrorIs(t, domain.ErrInvalidWatchLink, err)

	_, err = service.Add(t.Context(), uuid.NewV7(), movie.ID(), "https://ok.example", "streaming", "", false)
	require.ErrorIs(t, err, domain.ErrMovieNotFound)
}
