package service

import (
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"explorer/internal/explorer/domain"
	"explorer/internal/explorer/domain/geo"
	"explorer/internal/explorer/domain/model"
	"explorer/internal/explorer/domain/repo"
)

type fakeTrackRepository struct {
	mu     sync.Mutex
	tracks map[uuid.UUID]model.Track
	points map[uuid.UUID][]model.Point
	cells  []model.Cell
}

func newFakeTrackRepository() *fakeTrackRepository {
	return &fakeTrackRepository{
		tracks: make(map[uuid.UUID]model.Track),
		points: make(map[uuid.UUID][]model.Point),
	}
}

func (r *fakeTrackRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *fakeTrackRepository) Store(track model.Track) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tracks[track.ID()] = track
	return nil
}

func (r *fakeTrackRepository) FindByID(id uuid.UUID) (model.Track, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	track, found := r.tracks[id]
	if !found {
		return model.Track{}, errors.WithStack(domain.ErrTrackNotFound)
	}
	return track, nil
}

func (r *fakeTrackRepository) FindLastPoint(trackID uuid.UUID) (model.Point, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	points := r.points[trackID]
	if len(points) == 0 {
		return model.Point{}, errors.WithStack(domain.ErrPointNotFound)
	}
	return points[len(points)-1], nil
}

func (r *fakeTrackRepository) StorePoints(points []model.Point) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, point := range points {
		r.points[point.TrackID()] = append(r.points[point.TrackID()], point)
	}
	return nil
}

func (r *fakeTrackRepository) StoreCells(cells []model.Cell) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	created := 0
	for _, cell := range cells {
		duplicate := false
		for _, existing := range r.cells {
			if existing.AccountID == cell.AccountID && existing.Row == cell.Row && existing.Column == cell.Column {
				duplicate = true
				break
			}
		}
		if !duplicate {
			r.cells = append(r.cells, cell)
			created++
		}
	}
	return created, nil
}

func (r *fakeTrackRepository) storedPoints(trackID uuid.UUID) []model.Point {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]model.Point(nil), r.points[trackID]...)
}

type fakeDispatcher struct {
	mu     sync.Mutex
	events []model.Event
}

func (d *fakeDispatcher) Dispatch(_ context.Context, event model.Event) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, event)
	return nil
}

func (d *fakeDispatcher) dispatched() []model.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]model.Event(nil), d.events...)
}

func newTestService() (*TrackService, *fakeTrackRepository, *fakeDispatcher) {
	repository := newFakeTrackRepository()
	dispatcher := &fakeDispatcher{}
	return NewTrackService(geo.NewDefaultGrid(), repository, dispatcher), repository, dispatcher
}

func TestCreateTrack(t *testing.T) {
	service, repository, dispatcher := newTestService()
	accountID := uuid.NewV7()
	startedAt := time.Now().UTC().Add(-time.Minute)

	track, err := service.Create(context.Background(), accountID, startedAt)
	require.NoError(t, err)
	require.Equal(t, model.StatusActive, track.Status())
	require.Equal(t, startedAt, track.StartedAt())
	require.Equal(t, 0, track.PointCount())
	require.Zero(t, track.DistanceMeters())

	stored, err := repository.FindByID(track.ID())
	require.NoError(t, err)
	require.Equal(t, track.ID(), stored.ID())

	events := dispatcher.dispatched()
	require.Len(t, events, 1)
	created, ok := events[0].(model.TrackCreated)
	require.True(t, ok)
	require.Equal(t, track.ID(), created.TrackID)
	require.Equal(t, accountID, created.AccountID)
}

func TestAppendPointsComputesDistanceAndCells(t *testing.T) {
	service, repository, dispatcher := newTestService()
	accountID := uuid.NewV7()
	track, err := service.Create(context.Background(), accountID, time.Now().UTC())
	require.NoError(t, err)

	// Two points about 5.56 m apart (one cell step in latitude).
	accuracy := 5.0
	result, updated, err := service.AppendPoints(context.Background(), accountID, track.ID(), []PointInput{
		{
			Latitude:      55.752220,
			Longitude:     37.615560,
			Timestamp:     time.Now().UTC(),
			Accuracy:      &accuracy,
			ExploreRadius: 20,
		},
		{
			Latitude:      55.752270,
			Longitude:     37.615560,
			Timestamp:     time.Now().UTC().Add(time.Second),
			ExploreRadius: 20,
		},
	})
	require.NoError(t, err)
	require.Equal(t, 2, result.Recorded)
	require.Greater(t, result.CellsExplored, 0)

	require.InDelta(t, 5.56, updated.DistanceMeters(), 0.05)
	require.Equal(t, 2, updated.PointCount())

	points := repository.storedPoints(track.ID())
	require.Len(t, points, 2)

	// The same batch again does not create new cells.
	repeatResult, repeatUpdated, err := service.AppendPoints(context.Background(), accountID, track.ID(), []PointInput{
		{
			Latitude:      55.752270,
			Longitude:     37.615560,
			Timestamp:     time.Now().UTC().Add(2 * time.Second),
			ExploreRadius: 20,
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, repeatResult.Recorded)
	require.Zero(t, repeatResult.CellsExplored)
	require.InDelta(t, 0, repeatUpdated.DistanceMeters()-updated.DistanceMeters(), 0.001)

	events := dispatcher.dispatched()
	names := make([]string, 0, len(events))
	for _, event := range events {
		names = append(names, event.EventName())
	}
	require.Contains(t, names, "PointsRecorded")
	require.Contains(t, names, "CellsExplored")
}

func TestAppendPointsValidation(t *testing.T) {
	service, _, _ := newTestService()
	accountID := uuid.NewV7()
	track, err := service.Create(context.Background(), accountID, time.Now().UTC())
	require.NoError(t, err)

	cases := []struct {
		name  string
		input PointInput
	}{
		{"latitude out of range", PointInput{Latitude: 91, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 20}},
		{"longitude out of range", PointInput{Latitude: 0, Longitude: -181, Timestamp: time.Now(), ExploreRadius: 20}},
		{"zero timestamp", PointInput{Latitude: 0, Longitude: 0, ExploreRadius: 20}},
		{"zero radius", PointInput{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 0}},
		{"huge radius", PointInput{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 1001}},
		{"negative accuracy", PointInput{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 20, Accuracy: ptrFloat(-1)}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, _, err := service.AppendPoints(context.Background(), accountID, track.ID(), []PointInput{testCase.input})
			require.ErrorIs(t, err, domain.ErrInvalidPoint)
		})
	}

	_, _, err = service.AppendPoints(context.Background(), accountID, track.ID(), nil)
	require.ErrorIs(t, err, domain.ErrInvalidPoint)

	other := uuid.NewV7()
	_, _, err = service.AppendPoints(context.Background(), other, track.ID(), []PointInput{
		{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 20},
	})
	require.ErrorIs(t, err, domain.ErrTrackNotFound)
}

func TestCompleteTrack(t *testing.T) {
	service, _, dispatcher := newTestService()
	accountID := uuid.NewV7()
	startedAt := time.Now().UTC().Add(-time.Hour)
	track, err := service.Create(context.Background(), accountID, startedAt)
	require.NoError(t, err)

	endedAt := time.Now().UTC()
	completed, err := service.Complete(context.Background(), accountID, track.ID(), endedAt)
	require.NoError(t, err)
	require.Equal(t, model.StatusCompleted, completed.Status())
	require.NotNil(t, completed.EndedAt())
	require.Equal(t, endedAt, *completed.EndedAt())

	events := dispatcher.dispatched()
	require.Len(t, events, 2)
	completedEvent, ok := events[1].(model.TrackCompleted)
	require.True(t, ok)
	require.Equal(t, track.ID(), completedEvent.TrackID)

	// Completing twice is rejected.
	_, err = service.Complete(context.Background(), accountID, track.ID(), endedAt.Add(time.Minute))
	require.ErrorIs(t, err, domain.ErrInvalidTrack)

	// EndedAt before StartedAt is rejected.
	other, err := service.Create(context.Background(), accountID, startedAt)
	require.NoError(t, err)
	_, err = service.Complete(context.Background(), accountID, other.ID(), startedAt.Add(-time.Minute))
	require.ErrorIs(t, err, domain.ErrInvalidTrack)

	// Foreign accounts cannot complete the track.
	foreign, err := service.Create(context.Background(), accountID, startedAt)
	require.NoError(t, err)
	_, err = service.Complete(context.Background(), uuid.NewV7(), foreign.ID(), endedAt)
	require.ErrorIs(t, err, domain.ErrTrackNotFound)
}

func TestAppendPointsToCompletedTrack(t *testing.T) {
	service, _, _ := newTestService()
	accountID := uuid.NewV7()
	track, err := service.Create(context.Background(), accountID, time.Now().UTC())
	require.NoError(t, err)
	_, err = service.Complete(context.Background(), accountID, track.ID(), time.Now().UTC())
	require.NoError(t, err)

	_, _, err = service.AppendPoints(context.Background(), accountID, track.ID(), []PointInput{
		{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 20},
	})
	require.ErrorIs(t, err, domain.ErrInvalidTrack)
}

func TestAppendPointsUnknownTrack(t *testing.T) {
	service, _, _ := newTestService()
	_, _, err := service.AppendPoints(context.Background(), uuid.NewV7(), uuid.NewV7(), []PointInput{
		{Latitude: 0, Longitude: 0, Timestamp: time.Now(), ExploreRadius: 20},
	})
	require.ErrorIs(t, err, domain.ErrTrackNotFound)
}

func ptrFloat(value float64) *float64 {
	return &value
}

var _ repo.TrackRepository = (*fakeTrackRepository)(nil)

func TestCompleteTrackClampsStorageRounding(t *testing.T) {
	service, _, _ := newTestService()
	accountID := uuid.NewV7()
	track, err := service.Create(context.Background(), accountID, time.Now().UTC())
	require.NoError(t, err)

	// A complete request landing within the storage tolerance of the start
	// timestamp is accepted and clamped to the start.
	endedAt := track.StartedAt().Add(300 * time.Millisecond)
	completed, err := service.Complete(context.Background(), accountID, track.ID(), endedAt)
	require.NoError(t, err)
	require.NotNil(t, completed.EndedAt())
	require.Equal(t, endedAt, *completed.EndedAt())

	// A timestamp before the start but within the tolerance is clamped.
	other, err := service.Create(context.Background(), accountID, track.StartedAt())
	require.NoError(t, err)
	early := track.StartedAt().Add(-300 * time.Millisecond)
	completed, err = service.Complete(context.Background(), accountID, other.ID(), early)
	require.NoError(t, err)
	require.Equal(t, track.StartedAt(), *completed.EndedAt())
}
