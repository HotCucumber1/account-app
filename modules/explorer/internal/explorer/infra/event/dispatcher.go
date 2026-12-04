package event

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	explorerevents "explorer/api/events"
	"explorer/internal/explorer/domain/model"
	domainservice "explorer/internal/explorer/domain/service"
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

func toMessage(domainEvent model.Event) (proto.Message, error) {
	switch e := domainEvent.(type) {
	case model.TrackCreated:
		return &explorerevents.TrackCreated{
			TrackID:   e.TrackID.String(),
			AccountID: e.AccountID.String(),
			StartedAt: timestamp(e.StartedAt),
		}, nil
	case model.TrackCompleted:
		return &explorerevents.TrackCompleted{
			TrackID:        e.TrackID.String(),
			AccountID:      e.AccountID.String(),
			EndedAt:        timestamp(e.EndedAt),
			DistanceMeters: e.DistanceMeters,
			PointCount:     int32(e.PointCount), //nolint:gosec
		}, nil
	case model.PointsRecorded:
		return &explorerevents.PointsRecorded{
			TrackID:   e.TrackID.String(),
			AccountID: e.AccountID.String(),
			Count:     int32(e.Count), //nolint:gosec
		}, nil
	case model.CellsExplored:
		return &explorerevents.CellsExplored{
			AccountID: e.AccountID.String(),
			Count:     int32(e.Count), //nolint:gosec
		}, nil
	default:
		return nil, errors.Errorf("unsupported domain event %s", domainEvent.EventName())
	}
}

func timestamp(value time.Time) *timestamppb.Timestamp {
	return timestamppb.New(value)
}
