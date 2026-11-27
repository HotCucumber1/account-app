package service

import (
	"context"
	"net/url"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/pkg/errors"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
	"cinemareg/internal/cinemareg/domain/repo"
)

const (
	maxWatchLinkURLLength   = 2048
	maxWatchLinkLabelLength = 255
)

type WatchLinkService struct {
	links      repo.WatchLinkRepository
	movies     repo.MovieRepository
	dispatcher EventDispatcher
}

func NewWatchLinkService(
	links repo.WatchLinkRepository,
	movies repo.MovieRepository,
	dispatcher EventDispatcher,
) *WatchLinkService {
	return &WatchLinkService{
		links:      links,
		movies:     movies,
		dispatcher: dispatcher,
	}
}

func (s *WatchLinkService) Add(
	ctx context.Context,
	accountID, movieID uuid.UUID,
	linkURL, kind, label string,
	isPrimary bool,
) (model.WatchLink, error) {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return model.WatchLink{}, err
	}
	if movie.AccountID() != accountID {
		return model.WatchLink{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	parsedKind, err := model.ParseLinkKind(kind)
	if err != nil {
		return model.WatchLink{}, err
	}
	link := model.NewWatchLink(
		s.links.NextID(),
		movieID,
		accountID,
		linkURL,
		parsedKind,
		label,
		isPrimary,
		time.Now().UTC(),
	)
	err = validateWatchLink(link)
	if err != nil {
		return model.WatchLink{}, err
	}
	if isPrimary {
		err = s.links.ClearPrimary(movieID)
		if err != nil {
			return model.WatchLink{}, err
		}
	}
	err = s.links.Store(link)
	if err != nil {
		return model.WatchLink{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.WatchLinkAdded{
		MovieID:     link.MovieID(),
		AccountID:   link.AccountID(),
		WatchLinkID: link.ID(),
		URL:         link.URL(),
	})
	if err != nil {
		return model.WatchLink{}, err
	}
	return link, nil
}

func (s *WatchLinkService) Update(
	_ context.Context,
	accountID, movieID, linkID uuid.UUID,
	apply func(link *model.WatchLink) (bool, error),
) (model.WatchLink, error) {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return model.WatchLink{}, err
	}
	if movie.AccountID() != accountID {
		return model.WatchLink{}, errors.WithStack(domain.ErrMovieNotFound)
	}
	link, err := s.links.FindByID(movieID, linkID)
	if err != nil {
		return model.WatchLink{}, err
	}
	changed, err := apply(&link)
	if err != nil {
		return model.WatchLink{}, err
	}
	err = validateWatchLink(link)
	if err != nil {
		return model.WatchLink{}, err
	}
	if !changed {
		return link, nil
	}
	if link.IsPrimary() {
		err = s.links.ClearPrimary(movieID)
		if err != nil {
			return model.WatchLink{}, err
		}
	}
	err = s.links.Store(link)
	if err != nil {
		return model.WatchLink{}, err
	}
	return link, nil
}

func (s *WatchLinkService) Remove(ctx context.Context, accountID, movieID, linkID uuid.UUID) error {
	movie, err := s.movies.FindByID(movieID)
	if err != nil {
		return err
	}
	if movie.AccountID() != accountID {
		return errors.WithStack(domain.ErrMovieNotFound)
	}
	link, err := s.links.FindByID(movieID, linkID)
	if err != nil {
		return err
	}
	err = s.links.Delete(link.MovieID(), link.ID())
	if err != nil {
		return err
	}
	return s.dispatcher.Dispatch(ctx, model.WatchLinkRemoved{
		MovieID:     link.MovieID(),
		AccountID:   link.AccountID(),
		WatchLinkID: link.ID(),
	})
}

func validateWatchLink(link model.WatchLink) error {
	if link.URL() == "" || utf8.RuneCountInString(link.URL()) > maxWatchLinkURLLength {
		return errors.WithStack(domain.ErrInvalidWatchLink)
	}
	parsed, err := url.Parse(link.URL())
	if err != nil || parsed.Host == "" {
		return errors.WithStack(domain.ErrInvalidWatchLink)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.WithStack(domain.ErrInvalidWatchLink)
	}
	if utf8.RuneCountInString(link.Label()) > maxWatchLinkLabelLength {
		return errors.WithStack(domain.ErrInvalidWatchLink)
	}
	return nil
}
