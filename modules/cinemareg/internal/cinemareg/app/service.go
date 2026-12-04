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

type AccountProvider interface {
	GetInfo(ctx context.Context, accountID uuid.UUID) (AccountInfo, error)
}

type AccountInfo struct {
	Email string
	Name  string
}

const fallbackOwnerName = "Кинорегистр"

type Service struct {
	unit              uow.UnitOfWorkWithRepositoryProvider[*inframysql.RepositoryProvider]
	dispatcherFactory DispatcherFactory
	metadata          MetadataProvider
	accounts          AccountProvider
}

func NewService(
	unit uow.UnitOfWorkWithRepositoryProvider[*inframysql.RepositoryProvider],
	dispatcherFactory DispatcherFactory,
	metadata MetadataProvider,
	accounts AccountProvider,
) *Service {
	return &Service{
		unit:              unit,
		dispatcherFactory: dispatcherFactory,
		metadata:          metadata,
		accounts:          accounts,
	}
}

func (s *Service) SuggestMovies(ctx context.Context, query string, limit int) ([]SuggestionData, error) {
	if s.metadata == nil {
		return []SuggestionData{}, nil
	}
	suggestions, err := s.metadata.Suggest(ctx, query, limit)
	if err != nil {
		return []SuggestionData{}, nil
	}
	result := make([]SuggestionData, 0, len(suggestions))
	for _, suggestion := range suggestions {
		result = append(result, toSuggestionData(suggestion))
	}
	return result, nil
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
	metadata := s.enrich(ctx, input)
	var movie model.Movie
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		movie, err = svc.Add(
			ctx,
			input.AccountID,
			metadata.Title, metadata.OriginalTitle, metadata.Year, metadata.Genres,
			metadata.Director, metadata.Description, metadata.PosterURL, metadata.ExternalID,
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

func (s *Service) enrich(ctx context.Context, input AddMovieInput) AddMovieInput {
	if s.metadata == nil || input.PosterURL != "" && input.ExternalID == "" {
		return input
	}
	if input.ExternalID != "" {
		return s.enrichByExternalID(ctx, input)
	}
	return s.enrichByTitle(ctx, input)
}

func (s *Service) enrichByExternalID(ctx context.Context, input AddMovieInput) AddMovieInput {
	suggestion, found, err := s.metadata.Find(ctx, input.ExternalID)
	if err != nil || !found {
		return input
	}
	if input.Title == "" {
		input.Title = suggestion.Title
	}
	if input.OriginalTitle == "" {
		input.OriginalTitle = suggestion.OriginalTitle
	}
	if input.Year == 0 {
		input.Year = suggestion.Year
	}
	if len(input.Genres) == 0 {
		input.Genres = suggestion.Genres
	}
	if input.Director == "" {
		input.Director = suggestion.Director
	}
	if input.Description == "" {
		input.Description = suggestion.Description
	}
	if input.PosterURL == "" {
		input.PosterURL = suggestion.PosterURL
	}
	return input
}

func (s *Service) enrichByTitle(ctx context.Context, input AddMovieInput) AddMovieInput {
	suggestions, err := s.metadata.Suggest(ctx, input.Title, 1)
	if err != nil || len(suggestions) == 0 {
		return input
	}
	input.PosterURL = suggestions[0].PosterURL
	return input
}

func (s *Service) RecommendMovie(ctx context.Context, input RecommendMovieInput) error {
	recipients := normalizeRecipients(input.AccountID, input.RecipientAccountIDs)
	if len(recipients) == 0 {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	recipientsWithEmails := make([]model.MovieRecipient, 0, len(recipients))
	for _, recipient := range recipients {
		info, err := s.accounts.GetInfo(ctx, recipient)
		if err != nil {
			continue
		}
		recipientsWithEmails = append(recipientsWithEmails, model.MovieRecipient{
			AccountID: recipient,
			Email:     info.Email,
		})
	}
	if len(recipientsWithEmails) == 0 {
		return errors.WithStack(domain.ErrInvalidMovie)
	}
	ownerName := fallbackOwnerName
	if info, err := s.accounts.GetInfo(ctx, input.AccountID); err == nil && info.Name != "" {
		ownerName = info.Name
	}

	return s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *inframysql.RepositoryProvider) error {
		svc := domainservice.NewMovieService(provider.Movie(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		return svc.Recommend(ctx, input.AccountID, input.MovieID, ownerName, recipientsWithEmails)
	})
}

func normalizeRecipients(owner uuid.UUID, recipients []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(recipients))
	result := make([]uuid.UUID, 0, len(recipients))
	for _, recipient := range recipients {
		if recipient == owner || recipient == uuid.Nil() {
			continue
		}
		if _, duplicate := seen[recipient]; duplicate {
			continue
		}
		seen[recipient] = struct{}{}
		result = append(result, recipient)
	}
	return result
}
