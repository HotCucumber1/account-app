package app

import (
	"context"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	"explorer/internal/explorer/domain/geo"
	"explorer/internal/explorer/domain/model"
	domainservice "explorer/internal/explorer/domain/service"
	"explorer/internal/explorer/infra/mysql"
)

type DispatcherFactory interface {
	NewEventDispatcher(ctx context.Context) domainservice.EventDispatcher
}

type Service struct {
	unit              uow.UnitOfWorkWithRepositoryProvider[*mysql.RepositoryProvider]
	dispatcherFactory DispatcherFactory
}

func NewService(
	unit uow.UnitOfWorkWithRepositoryProvider[*mysql.RepositoryProvider],
	dispatcherFactory DispatcherFactory,
) *Service {
	return &Service{
		unit:              unit,
		dispatcherFactory: dispatcherFactory,
	}
}

func (s *Service) CreateTrack(ctx context.Context, input CreateTrackInput) (TrackData, error) {
	var track model.Track
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *mysql.RepositoryProvider) error {
		svc := domainservice.NewTrackService(defaultGrid(), provider.Track(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		startedAt := input.StartedAt
		if startedAt == nil {
			now := time.Now().UTC()
			startedAt = &now
		}
		var err error
		track, err = svc.Create(ctx, input.AccountID, *startedAt)
		return err
	})
	if err != nil {
		return TrackData{}, err
	}
	return toTrackData(track), nil
}

func (s *Service) RecordPoints(ctx context.Context, input RecordPointsInput) (PointsRecordedResult, error) {
	var appendResult domainservice.AppendResult
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *mysql.RepositoryProvider) error {
		svc := domainservice.NewTrackService(defaultGrid(), provider.Track(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		inputs := make([]domainservice.PointInput, 0, len(input.Points))
		for _, point := range input.Points {
			inputs = append(inputs, domainservice.PointInput{
				Latitude:      point.Latitude,
				Longitude:     point.Longitude,
				Timestamp:     point.Timestamp,
				Accuracy:      point.Accuracy,
				ExploreRadius: point.ExploreRadius,
			})
		}
		var err error
		appendResult, _, err = svc.AppendPoints(ctx, input.AccountID, input.TrackID, inputs)
		return err
	})
	if err != nil {
		return PointsRecordedResult{}, err
	}
	return PointsRecordedResult{
		Recorded:      appendResult.Recorded,
		CellsExplored: appendResult.CellsExplored,
	}, nil
}

func (s *Service) CompleteTrack(ctx context.Context, input CompleteTrackInput) (TrackData, error) {
	var track model.Track
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *mysql.RepositoryProvider) error {
		svc := domainservice.NewTrackService(defaultGrid(), provider.Track(ctx), s.dispatcherFactory.NewEventDispatcher(ctx))
		var err error
		track, err = svc.Complete(ctx, input.AccountID, input.TrackID, input.EndedAt)
		return err
	})
	if err != nil {
		return TrackData{}, err
	}
	return toTrackData(track), nil
}

func defaultGrid() geo.Grid {
	return geo.NewDefaultGrid()
}
