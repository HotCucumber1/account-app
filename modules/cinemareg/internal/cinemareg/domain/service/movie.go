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

const (
	maxTitleLength      = 255
	maxDirectorLength   = 255
	maxPosterURLLength  = 1024
	maxExternalIDLength = 128
	minYear             = 1888
	maxYear             = 2100
	minRating           = 1
	maxRating           = 10
	unsetRating         = 0
	unsetYear           = 0
)

type MovieService struct {
	movies     repo.MovieRepository
	dispatcher EventDispatcher
}

func NewMovieService(movies repo.MovieRepository, dispatcher EventDispatcher) *MovieService {
	return &MovieService{
		movies:     movies,
		dispatcher: dispatcher,
	}
}

func (s *MovieService) Add(
	ctx context.Context,
	accountID uuid.UUID,
	title, origTitle string,
	year int,
	genres []string,
	director, description, posterURL, externalID string,
	status model.Status,
) (model.Movie, error) {
	movie := model.NewMovie(
		s.movies.NextID(),
		accountID,
		strings.TrimSpace(title), origTitle, year, genres, director, description, posterURL, externalID,
		status, unsetRating,
		time.Now().UTC(), time.Now().UTC(),
	)
	err := validateMovie(movie)
	if err != nil {
		return model.Movie{}, err
	}
	err = s.movies.Store(movie)
	if err != nil {
		return model.Movie{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.MovieAdded{
		MovieID:   movie.ID(),
		AccountID: movie.AccountID(),
		Title:     movie.Title(),
		Status:    movie.Status(),
	})
	if err != nil {
		return model.Movie{}, err
	}
	return movie, nil
}

func (s *MovieService) Update(
	ctx context.Context,
	accountID, id uuid.UUID,
	apply func(movie *model.Movie) bool,
) (model.Movie, error) {
	movie, err := s.movies.FindByID(id)
	if err != nil {
		return model.Movie{}, err
	}
	if movie.AccountID() != accountID {
		return model.Movie{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	changed := apply(&movie)
	err = validateMovie(movie)
	if err != nil {
		return model.Movie{}, err
	}
	if !changed {
		return movie, nil
	}
	err = s.movies.Store(movie)
	if err != nil {
		return model.Movie{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.MovieUpdated{
		MovieID:   movie.ID(),
		AccountID: movie.AccountID(),
		Status:    movie.Status(),
	})
	if err != nil {
		return model.Movie{}, err
	}
	return movie, nil
}

func (s *MovieService) Remove(ctx context.Context, accountID, id uuid.UUID) error {
	movie, err := s.movies.FindByID(id)
	if err != nil {
		return err
	}
	if movie.AccountID() != accountID {
		return errors.WithStack(domain.ErrMovieNotFound)
	}
	err = s.movies.Delete(movie.ID())
	if err != nil {
		return err
	}
	return s.dispatcher.Dispatch(ctx, model.MovieRemoved{
		MovieID:   movie.ID(),
		AccountID: movie.AccountID(),
	})
}

func (s *MovieService) Recommend(ctx context.Context, accountID, id uuid.UUID, ownerName string, recipients []model.MovieRecipient) error {
	movie, err := s.movies.FindByID(id)
	if err != nil {
		return err
	}
	if movie.AccountID() != accountID {
		return errors.WithStack(domain.ErrMovieNotFound)
	}
	return s.dispatcher.Dispatch(ctx, model.MovieRecommended{
		MovieID:   movie.ID(),
		AccountID: movie.AccountID(),
		OwnerName: ownerName,
		Movie: model.MovieSummary{
			Title:         movie.Title(),
			OriginalTitle: movie.OriginalTitle(),
			Year:          movie.Year(),
			Genres:        movie.Genres(),
			Description:   movie.Description(),
			PosterURL:     movie.PosterURL(),
		},
		Recipients: recipients,
	})
}

func (s *MovieService) Rate(ctx context.Context, accountID, id uuid.UUID, rating int) (model.Movie, error) {
	if rating < minRating || rating > maxRating {
		return model.Movie{}, errors.WithStack(domain.ErrInvalidMovie)
	}
	movie, err := s.movies.FindByID(id)
	if err != nil {
		return model.Movie{}, err
	}
	if movie.AccountID() != accountID {
		return model.Movie{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	if movie.Rating() == rating {
		return movie, nil
	}
	movie.SetRating(rating)
	err = s.movies.Store(movie)
	if err != nil {
		return model.Movie{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.MovieRated{
		MovieID:   movie.ID(),
		AccountID: movie.AccountID(),
		Rating:    rating,
	})
	if err != nil {
		return model.Movie{}, err
	}
	return movie, nil
}

func validateMovie(movie model.Movie) error {
	title := movie.Title()
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	if utf8.RuneCountInString(movie.OriginalTitle()) > maxTitleLength {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	year := movie.Year()
	if year != unsetYear && (year < minYear || year > maxYear) {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	if utf8.RuneCountInString(movie.Director()) > maxDirectorLength {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	if utf8.RuneCountInString(movie.PosterURL()) > maxPosterURLLength {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	if utf8.RuneCountInString(movie.ExternalID()) > maxExternalIDLength {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	rating := movie.Rating()
	if rating != unsetRating && (rating < minRating || rating > maxRating) {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	switch movie.Status() {
	case model.StatusPlanned, model.StatusWatching, model.StatusWatched, model.StatusDropped:
	default:
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	return nil
}
