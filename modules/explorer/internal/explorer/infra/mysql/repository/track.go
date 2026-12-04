package repository

import (
	"context"
	"database/sql"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"

	"explorer/internal/explorer/domain"
	"explorer/internal/explorer/domain/model"
	"explorer/internal/explorer/domain/repo"
)

func NewTrackRepository(ctx context.Context, client mysql.ClientContext) repo.TrackRepository {
	return &trackRepository{
		ctx:    ctx,
		client: client,
	}
}

type trackRepository struct {
	ctx    context.Context
	client mysql.ClientContext
}

func (r *trackRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *trackRepository) Store(track model.Track) error {
	_, err := r.client.ExecContext(r.ctx, "track.store", `
INSERT INTO track (
    id, account_id, status, started_at, ended_at, distance_meters, point_count, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    status = VALUES(status),
    started_at = VALUES(started_at),
    ended_at = VALUES(ended_at),
    distance_meters = VALUES(distance_meters),
    point_count = VALUES(point_count),
    updated_at = VALUES(updated_at)
`,
		dbuuid.From(track.ID()),
		dbuuid.From(track.AccountID()),
		string(track.Status()),
		track.StartedAt(),
		nullableTime(track.EndedAt()),
		track.DistanceMeters(),
		track.PointCount(),
		track.CreatedAt(),
		track.UpdatedAt(),
	)
	return errors.WithStack(err)
}

func (r *trackRepository) FindByID(id uuid.UUID) (model.Track, error) {
	var row trackRow
	err := r.client.GetContext(r.ctx, "track.find-by-id", &row, `
SELECT id, account_id, status, started_at, ended_at, distance_meters, point_count, created_at, updated_at
FROM track WHERE id = ? FOR UPDATE
`, dbuuid.From(id))
	if err != nil {
		return model.Track{}, errors.WithStack(
			sqlutil.NotFound(err, domain.ErrTrackNotFound),
		)
	}
	track, err := row.track()
	if err != nil {
		return model.Track{}, err
	}
	return track, nil
}

func (r *trackRepository) FindLastPoint(trackID uuid.UUID) (model.Point, error) {
	var row pointRow
	err := r.client.GetContext(r.ctx, "track-point.last", &row, `
SELECT id, track_id, account_id, latitude, longitude, timestamp, accuracy_meters, explore_radius, created_at
FROM track_point WHERE track_id = ? ORDER BY timestamp DESC, created_at DESC LIMIT 1
`, dbuuid.From(trackID))
	if err != nil {
		return model.Point{}, errors.WithStack(
			sqlutil.NotFound(err, domain.ErrPointNotFound),
		)
	}
	return row.point(), nil
}

func (r *trackRepository) StorePoints(points []model.Point) error {
	for _, point := range points {
		_, err := r.client.ExecContext(r.ctx, "track-point.store", `
INSERT INTO track_point (
    id, track_id, account_id, latitude, longitude, timestamp, accuracy_meters, explore_radius, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`,
			dbuuid.From(point.ID()),
			dbuuid.From(point.TrackID()),
			dbuuid.From(point.AccountID()),
			point.Latitude(),
			point.Longitude(),
			point.Timestamp(),
			nullableFloat(point.Accuracy()),
			point.ExploreRadius(),
			point.CreatedAt(),
		)
		if err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

func (r *trackRepository) StoreCells(cells []model.Cell) (int, error) {
	created := 0
	for _, cell := range cells {
		result, err := r.client.ExecContext(r.ctx, "explored-cell.store", `
INSERT INTO explored_cell (account_id, cell_row, cell_col, first_visited_at, area_m2)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE first_visited_at = LEAST(first_visited_at, VALUES(first_visited_at))
`,
			dbuuid.From(cell.AccountID),
			cell.Row,
			cell.Column,
			cell.FirstVisitedAt,
			cell.AreaSquareMeters,
		)
		if err != nil {
			return created, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return created, errors.WithStack(err)
		}
		created += int(affected)
	}
	return created, nil
}

type trackRow struct {
	ID             dbuuid.UUID  `db:"id"`
	AccountID      dbuuid.UUID  `db:"account_id"`
	Status         string       `db:"status"`
	StartedAt      time.Time    `db:"started_at"`
	EndedAt        sql.NullTime `db:"ended_at"`
	DistanceMeters float64      `db:"distance_meters"`
	PointCount     int          `db:"point_count"`
	CreatedAt      time.Time    `db:"created_at"`
	UpdatedAt      time.Time    `db:"updated_at"`
}

func (r trackRow) track() (model.Track, error) {
	var endedAt *time.Time
	if r.EndedAt.Valid {
		endedAt = &r.EndedAt.Time
	}
	status, err := model.ParseStatus(r.Status)
	if err != nil {
		return model.Track{}, errors.Wrap(err, "stored track status is invalid")
	}
	return model.NewTrackFromStorage(
		r.ID.UUID(),
		r.AccountID.UUID(),
		status,
		r.StartedAt,
		endedAt,
		r.DistanceMeters,
		r.PointCount,
		r.CreatedAt,
		r.UpdatedAt,
	), nil
}

type pointRow struct {
	ID             dbuuid.UUID     `db:"id"`
	TrackID        dbuuid.UUID     `db:"track_id"`
	AccountID      dbuuid.UUID     `db:"account_id"`
	Latitude       float64         `db:"latitude"`
	Longitude      float64         `db:"longitude"`
	Timestamp      time.Time       `db:"timestamp"`
	AccuracyMeters sql.NullFloat64 `db:"accuracy_meters"`
	ExploreRadius  float64         `db:"explore_radius"`
	CreatedAt      time.Time       `db:"created_at"`
}

func (r pointRow) point() model.Point {
	var accuracy *float64
	if r.AccuracyMeters.Valid {
		accuracy = &r.AccuracyMeters.Float64
	}
	return model.NewPoint(
		r.ID.UUID(),
		r.TrackID.UUID(),
		r.AccountID.UUID(),
		r.Latitude,
		r.Longitude,
		r.Timestamp,
		accuracy,
		r.ExploreRadius,
		r.CreatedAt,
	)
}

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}
