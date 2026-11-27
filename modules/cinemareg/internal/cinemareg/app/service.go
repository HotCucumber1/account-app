package app

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	"github.com/pkg/errors"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
	domainservice "cinemareg/internal/cinemareg/domain/service"
	inframysql "cinemareg/internal/cinemareg/infra/mysql"
)

type DispatcherFactory interface {
	NewEventDispatcher(ctx context.Context) domainservice.EventDispatcher
}

type Service struct {
	unit              uow.UnitOfWorkWithRepositoryProvider[*inframysql.RepositoryProvider]
	dispatcherFactory DispatcherFactory
}

func NewService(
	unit uow.UnitOfWorkWithRepositoryProvider[*inframysql.RepositoryProvider],
	dispatcherFactory DispatcherFactory,
) *Service {
	return &Service{
		unit:              unit,
		dispatcherFactory: dispatcherFactory,
	}
}

func (s *Service) AddMovie(ctx context.Context, input AddMovieInput) (MovieData, error) {
	status := model.StatusPlanned
	if input.Status != "" {
		parsed, err := model.ParseStatus(input.Status)
		if err != nil {
			return MovieData{}, errors.WithStack(domain.ErrInvalidMovie)
		}
		status = parsed
	}
	var movie model.Movie
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		movie, err = svc.Add(
			ctx,
			input.AccountID,
			input.Title, input.OriginalTitle, input.Year, input.Genres,
			input.Director, input.Description, input.PosterURL, input.ExternalID,
			status,
		)
		return err
	})
	if err != nil {
		return MovieData{}, err
	}
	return toMovieData(movie), nil
}

func (s *Service) UpdateMovie(ctx context.Context, input UpdateMovieInput) (MovieData, error) {
	status := model.Status("")
	if input.Status != "" {
		parsed, err := model.ParseStatus(input.Status)
		if err != nil {
			return MovieData{}, errors.WithStack(domain.ErrInvalidMovie)
		}
		status = parsed
	}
	var movie model.Movie
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		movie, err = svc.Update(ctx, input.AccountID, input.MovieID, func(movie *model.Movie) bool {
			return applyMoviePatch(movie, input, status)
		})
		return err
	})
	if err != nil {
		return MovieData{}, err
	}
	return toMovieData(movie), nil
}

func (s *Service) RateMovie(ctx context.Context, accountID, movieID uuid.UUID, rating int) (MovieData, error) {
	var movie model.Movie
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		if rating == 0 {
			movie, err = svc.Update(ctx, accountID, movieID, func(movie *model.Movie) bool {
				if movie.Rating() == 0 {
					return false
				}
				movie.SetRating(0)
				return true
			})
			return err
		}
		movie, err = svc.Rate(ctx, accountID, movieID, rating)
		return err
	})
	if err != nil {
		return MovieData{}, err
	}
	return toMovieData(movie), nil
}

func (s *Service) AddNote(ctx context.Context, input AddNoteInput) (NoteData, error) {
	var note model.Note
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewNoteService(provider.Note(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		note, err = svc.Add(ctx, input.AccountID, input.MovieID, input.Body)
		return err
	})
	if err != nil {
		return NoteData{}, err
	}
	return toNoteData(note), nil
}

func (s *Service) UpdateNote(ctx context.Context, input UpdateNoteInput) (NoteData, error) {
	var note model.Note
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewNoteService(provider.Note(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		note, err = svc.Update(ctx, input.AccountID, input.MovieID, input.NoteID, input.Body)
		return err
	})
	if err != nil {
		return NoteData{}, err
	}
	return toNoteData(note), nil
}

func (s *Service) RemoveNote(ctx context.Context, accountID, movieID, noteID uuid.UUID) error {
	return s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewNoteService(provider.Note(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		return svc.Remove(ctx, accountID, movieID, noteID)
	})
}

func (s *Service) AddWatchLink(ctx context.Context, input AddWatchLinkInput) (WatchLinkData, error) {
	var link model.WatchLink
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewWatchLinkService(provider.WatchLink(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		link, err = svc.Add(ctx, input.AccountID, input.MovieID, input.URL, input.Kind, input.Label, input.IsPrimary)
		return err
	})
	if err != nil {
		return WatchLinkData{}, err
	}
	return toWatchLinkData(link), nil
}

func (s *Service) UpdateWatchLink(ctx context.Context, input UpdateWatchLinkInput) (WatchLinkData, error) {
	var link model.WatchLink
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewWatchLinkService(provider.WatchLink(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		link, err = svc.Update(ctx, input.AccountID, input.MovieID, input.LinkID, func(link *model.WatchLink) (bool, error) {
			changed := false
			if input.URL != nil && *input.URL != link.URL() {
				link.SetURL(*input.URL)
				changed = true
			}
			if input.Kind != "" {
				kind, err := model.ParseLinkKind(input.Kind)
				if err != nil {
					return false, err
				}
				if kind != link.Kind() {
					link.SetKind(kind)
					changed = true
				}
			}
			if input.Label != nil && *input.Label != link.Label() {
				link.SetLabel(*input.Label)
				changed = true
			}
			if input.IsPrimary != nil && *input.IsPrimary != link.IsPrimary() {
				link.SetPrimary(*input.IsPrimary)
				changed = true
			}
			return changed, nil
		})
		return err
	})
	if err != nil {
		return WatchLinkData{}, err
	}
	return toWatchLinkData(link), nil
}

func (s *Service) RemoveWatchLink(ctx context.Context, accountID, movieID, linkID uuid.UUID) error {
	return s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewWatchLinkService(provider.WatchLink(ctx), provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		return svc.Remove(ctx, accountID, movieID, linkID)
	})
}

func (s *Service) RemoveMovie(ctx context.Context, accountID, movieID uuid.UUID) error {
	return s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		return svc.Remove(ctx, accountID, movieID)
	})
}

func applyMoviePatch(movie *model.Movie, input UpdateMovieInput, status model.Status) bool {
	changed := false
	if input.Title != nil && *input.Title != movie.Title() {
		movie.SetTitle(*input.Title)
		changed = true
	}
	if input.OriginalTitle != nil && *input.OriginalTitle != movie.OriginalTitle() {
		movie.SetOriginalTitle(*input.OriginalTitle)
		changed = true
	}
	if input.Year != nil && *input.Year != movie.Year() {
		movie.SetYear(*input.Year)
		changed = true
	}
	if input.Genres != nil && !equalGenres(input.Genres, movie.Genres()) {
		movie.SetGenres(input.Genres)
		changed = true
	}
	if input.Director != nil && *input.Director != movie.Director() {
		movie.SetDirector(*input.Director)
		changed = true
	}
	if input.Description != nil && *input.Description != movie.Description() {
		movie.SetDescription(*input.Description)
		changed = true
	}
	if input.PosterURL != nil && *input.PosterURL != movie.PosterURL() {
		movie.SetPosterURL(*input.PosterURL)
		changed = true
	}
	if status != "" && status != movie.Status() {
		movie.SetStatus(status)
		changed = true
	}
	return changed
}

func equalGenres(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
