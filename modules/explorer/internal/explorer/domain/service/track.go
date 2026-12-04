package service

import (
	"context"
	"time"
	"uuid"

	"github.com/pkg/errors"

	"explorer/internal/explorer/domain"
	"explorer/internal/explorer/domain/geo"
	"explorer/internal/explorer/domain/model"
	"explorer/internal/explorer/domain/repo"
)

const (
	maxTrackBatchPoints = 1000

	maxExploreRadiusMeters = 1000
	minExploreRadiusMeters = 1

	maxAccuracyMeters = 10000

	storageTimestampTolerance = time.Second
)

type TrackService struct {
	grid       geo.Grid
	tracks     repo.TrackRepository
	dispatcher EventDispatcher
}

func NewTrackService(grid geo.Grid, tracks repo.TrackRepository, dispatcher EventDispatcher) *TrackService {
	return &TrackService{
		grid:       grid,
		tracks:     tracks,
		dispatcher: dispatcher,
	}
}

// AppendResult is the outcome of appending a batch of points to a track.
type AppendResult struct {
	Recorded      int
	CellsExplored int
}

func (s *TrackService) Create(ctx context.Context, accountID uuid.UUID, startedAt time.Time) (model.Track, error) {
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	track := model.NewTrack(s.tracks.NextID(), accountID, startedAt.UTC(), time.Now().UTC(), time.Now().UTC())
	err := validateTrack(track)
	if err != nil {
		return model.Track{}, err
	}
	err = s.tracks.Store(track)
	if err != nil {
		return model.Track{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.TrackCreated{
		TrackID:   track.ID(),
		AccountID: track.AccountID(),
		StartedAt: track.StartedAt(),
	})
	if err != nil {
		return model.Track{}, err
	}
	return track, nil
}

func (s *TrackService) AppendPoints(
	ctx context.Context,
	accountID, trackID uuid.UUID,
	inputs []PointInput,
) (AppendResult, model.Track, error) {
	if len(inputs) == 0 {
		return AppendResult{}, model.Track{}, errors.WithStack(domain.ErrInvalidPoint)
	}
	if len(inputs) > maxTrackBatchPoints {
		return AppendResult{}, model.Track{}, errors.WithStack(domain.ErrInvalidPoint)
	}
	track, err := s.tracks.FindByID(trackID)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}
	if track.AccountID() != accountID {
		return AppendResult{}, model.Track{}, errors.WithStack(domain.ErrTrackNotFound)
	}
	if track.Status() != model.StatusActive {
		return AppendResult{}, model.Track{}, errors.WithStack(domain.ErrInvalidTrack)
	}

	points, err := buildPoints(s.tracks, track, accountID, inputs)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}

	distance := 0.0
	last, err := s.tracks.FindLastPoint(trackID)
	switch {
	case err == nil:
		distance += geo.HaversineMeters(last.Latitude(), last.Longitude(), points[0].Latitude(), points[0].Longitude())
	case errors.Is(err, domain.ErrPointNotFound):
	default:
		return AppendResult{}, model.Track{}, err
	}
	for index := 1; index < len(points); index++ {
		previous := points[index-1]
		current := points[index]
		distance += geo.HaversineMeters(previous.Latitude(), previous.Longitude(), current.Latitude(), current.Longitude())
	}

	err = s.tracks.StorePoints(points)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}

	cells, err := s.cellsForPoints(accountID, points)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}
	newCells, err := s.tracks.StoreCells(cells)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}

	track.AddDistance(distance)
	track.AddPoints(len(points))
	err = s.tracks.Store(track)
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}

	err = s.dispatcher.Dispatch(ctx, model.PointsRecorded{
		TrackID:   track.ID(),
		AccountID: accountID,
		Count:     len(points),
	})
	if err != nil {
		return AppendResult{}, model.Track{}, err
	}
	if newCells > 0 {
		err = s.dispatcher.Dispatch(ctx, model.CellsExplored{
			AccountID: accountID,
			Count:     newCells,
		})
		if err != nil {
			return AppendResult{}, model.Track{}, err
		}
	}
	return AppendResult{Recorded: len(points), CellsExplored: newCells}, track, nil
}

func (s *TrackService) Complete(ctx context.Context, accountID, trackID uuid.UUID, endedAt time.Time) (model.Track, error) {
	track, err := s.tracks.FindByID(trackID)
	if err != nil {
		return model.Track{}, err
	}
	if track.AccountID() != accountID {
		return model.Track{}, errors.WithStack(domain.ErrTrackNotFound)
	}
	// Storage rounds timestamps, so the stored start may be up to half a
	// second after the instant the track was actually created.
	if endedAt.Before(track.StartedAt()) && track.StartedAt().Sub(endedAt) < storageTimestampTolerance {
		endedAt = track.StartedAt()
	}
	err = track.Complete(endedAt.UTC())
	if err != nil {
		return model.Track{}, err
	}
	err = s.tracks.Store(track)
	if err != nil {
		return model.Track{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.TrackCompleted{
		TrackID:        track.ID(),
		AccountID:      accountID,
		EndedAt:        *track.EndedAt(),
		DistanceMeters: track.DistanceMeters(),
		PointCount:     track.PointCount(),
	})
	if err != nil {
		return model.Track{}, err
	}
	return track, nil
}

func (s *TrackService) cellsForPoints(accountID uuid.UUID, points []model.Point) ([]model.Cell, error) {
	cells := make([]model.Cell, 0, len(points))
	seen := make(map[geo.CellKey]struct{})
	for _, point := range points {
		for _, key := range s.grid.CellsWithinRadius(point.Latitude(), point.Longitude(), point.ExploreRadius()) {
			if _, duplicate := seen[key]; duplicate {
				continue
			}
			seen[key] = struct{}{}
			cells = append(cells, model.Cell{
				AccountID:        accountID,
				Row:              key.Row,
				Column:           key.Column,
				FirstVisitedAt:   point.Timestamp(),
				AreaSquareMeters: s.grid.CellAreaSquareMeters(key.Row),
			})
		}
	}
	return cells, nil
}

type PointInput struct {
	Latitude      float64
	Longitude     float64
	Timestamp     time.Time
	Accuracy      *float64
	ExploreRadius float64
}

func buildPoints(
	tracks repo.TrackRepository,
	track model.Track,
	accountID uuid.UUID,
	inputs []PointInput,
) ([]model.Point, error) {
	points := make([]model.Point, 0, len(inputs))
	for _, input := range inputs {
		if !geo.IsValidCoordinate(input.Latitude, input.Longitude) {
			return nil, errors.WithStack(domain.ErrInvalidPoint)
		}
		if input.Timestamp.IsZero() {
			return nil, errors.WithStack(domain.ErrInvalidPoint)
		}
		if input.ExploreRadius < minExploreRadiusMeters || input.ExploreRadius > maxExploreRadiusMeters {
			return nil, errors.WithStack(domain.ErrInvalidPoint)
		}
		if input.Accuracy != nil && (*input.Accuracy < 0 || *input.Accuracy > maxAccuracyMeters) {
			return nil, errors.WithStack(domain.ErrInvalidPoint)
		}
		points = append(points, model.NewPoint(
			tracks.NextID(),
			track.ID(),
			accountID,
			input.Latitude,
			input.Longitude,
			input.Timestamp.UTC(),
			input.Accuracy,
			input.ExploreRadius,
			time.Now().UTC(),
		))
	}
	return points, nil
}

func validateTrack(track model.Track) error {
	if track.StartedAt().IsZero() {
		return errors.WithStack(domain.ErrInvalidTrack)
	}
	switch track.Status() {
	case model.StatusActive, model.StatusCompleted:
	default:
		return errors.WithStack(domain.ErrInvalidTrack)
	}
	return nil
}
