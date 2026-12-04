package event

import (
	"context"
	"math"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	cinemaregevents "cinemareg/api/events"
	"cinemareg/internal/cinemareg/domain/model"
	domainservice "cinemareg/internal/cinemareg/domain/service"
)

func NewDispatcher(factory *DispatcherFactory) domainservice.EventDispatcher {
	return &eventDispatcher{
		factory: factory,
	}
}

type eventDispatcher struct {
	factory *DispatcherFactory
}

func (d *eventDispatcher) Dispatch(ctx context.Context, domainEvent model.Event) error {
	message, err := toMessage(domainEvent)
	if err != nil {
		return err
	}
	dispatcher := d.factory.NewDispatcher(ctx)
	return errors.WithStack(dispatcher.Dispatch(message))
}

const protoRatingLimit = math.MaxInt32

func toProtoRating(rating int) int32 {
	if rating > protoRatingLimit {
		return math.MaxInt32
	}
	return int32(rating) //nolint:gosec
}

func toMessage(domainEvent model.Event) (proto.Message, error) {
	switch e := domainEvent.(type) {
	case model.MovieAdded:
		return &cinemaregevents.MovieAdded{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			Title:     e.Title,
			Status:    string(e.Status),
		}, nil
	case model.MovieUpdated:
		return &cinemaregevents.MovieUpdated{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			Status:    string(e.Status),
		}, nil
	case model.MovieRated:
		return &cinemaregevents.MovieRated{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			Rating:    toProtoRating(e.Rating),
		}, nil
	case model.MovieRemoved:
		return &cinemaregevents.MovieRemoved{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
		}, nil
	case model.NoteAdded:
		return &cinemaregevents.NoteAdded{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			NoteID:    e.NoteID.String(),
		}, nil
	case model.NoteUpdated:
		return &cinemaregevents.NoteUpdated{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			NoteID:    e.NoteID.String(),
		}, nil
	case model.NoteRemoved:
		return &cinemaregevents.NoteRemoved{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			NoteID:    e.NoteID.String(),
		}, nil
	case model.WatchLinkAdded:
		return &cinemaregevents.WatchLinkAdded{
			MovieID:     e.MovieID.String(),
			AccountID:   e.AccountID.String(),
			WatchLinkID: e.WatchLinkID.String(),
			URL:         e.URL,
		}, nil
	case model.WatchLinkRemoved:
		return &cinemaregevents.WatchLinkRemoved{
			MovieID:     e.MovieID.String(),
			AccountID:   e.AccountID.String(),
			WatchLinkID: e.WatchLinkID.String(),
		}, nil
	case model.MovieRecommended:
		recipients := make([]*cinemaregevents.RecommendationRecipient, 0, len(e.Recipients))
		for _, recipient := range e.Recipients {
			recipients = append(recipients, &cinemaregevents.RecommendationRecipient{
				AccountID: recipient.AccountID.String(),
				Email:     recipient.Email,
			})
		}
		return &cinemaregevents.MovieRecommended{
			MovieID:   e.MovieID.String(),
			AccountID: e.AccountID.String(),
			OwnerName: e.OwnerName,
			Movie: &cinemaregevents.MovieSummary{
				Title:         e.Movie.Title,
				OriginalTitle: e.Movie.OriginalTitle,
				Year:          toProtoRating(e.Movie.Year),
				Genres:        e.Movie.Genres,
				Description:   e.Movie.Description,
				PosterURL:     e.Movie.PosterURL,
			},
			Recipients: recipients,
		}, nil
	default:
		return nil, errors.Errorf("unsupported domain event %s", domainEvent.EventName())
	}
}
