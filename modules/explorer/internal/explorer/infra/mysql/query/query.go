package query

import (
	"context"
	"database/sql"
	"strings"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"explorer/internal/explorer/app"
	appquery "explorer/internal/explorer/app/query"
	"explorer/internal/explorer/domain"
	"explorer/internal/explorer/domain/model"
)

const (
	orderASC  = "ASC"
	orderDESC = "DESC"

	defaultTrackLimit = 20
	maxTrackLimit     = 100

	defaultPointLimit = 100
	maxPointLimit     = 1000

	defaultLeaderboardLimit = 10
	maxLeaderboardLimit     = 100
)

const selectTrack = `
SELECT id, account_id, status, started_at, ended_at, distance_meters, point_count, created_at, updated_at
FROM track `

const selectPoint = `
SELECT id, track_id, account_id, latitude, longitude, timestamp, accuracy_meters, explore_radius, created_at
FROM track_point `

func NewExplorerQueryService(unitOfWork uow.UnitOfWork) appquery.ExplorerQueryService {
	return &explorerQueryService{
		unitOfWork: unitOfWork,
	}
}

type explorerQueryService struct {
	unitOfWork uow.UnitOfWork
}

func (s *explorerQueryService) GetTrack(ctx context.Context, accountID, trackID uuid.UUID) (app.TrackData, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.TrackData, error) {
		var row trackRow
		err := client.GetContext(ctx, "track.get", &row, selectTrack+`WHERE id = ? AND account_id = ?`,
			dbuuid.From(trackID), dbuuid.From(accountID))
		if err != nil {
			return app.TrackData{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrTrackNotFound))
		}
		track, err := row.track()
		if err != nil {
			return app.TrackData{}, err
		}
		return track, nil
	})
}

func (s *explorerQueryService) ListTracks(ctx context.Context, filter app.TrackFilter) (app.TrackList, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.TrackList, error) {
		conditions := []string{"account_id = ?"}
		args := []any{dbuuid.From(filter.AccountID)}
		if filter.Status != "" {
			conditions = append(conditions, "status = ?")
			args = append(args, filter.Status)
		}
		where := "WHERE " + strings.Join(conditions, " AND ")

		limit := filter.Limit
		if limit <= 0 {
			limit = defaultTrackLimit
		}
		if limit > maxTrackLimit {
			limit = maxTrackLimit
		}
		offset := filter.Offset
		if offset < 0 {
			offset = 0
		}

		var total int
		err := client.GetContext(ctx, "track.count", &total, `SELECT COUNT(*) FROM track `+where, args...)
		if err != nil {
			return app.TrackList{}, errors.WithStack(err)
		}

		var rows []trackRow
		err = client.SelectContext(ctx, "track.list", &rows,
			selectTrack+where+` ORDER BY started_at `+orderDESC+` LIMIT ? OFFSET ?`,
			append(args, limit, offset)...)
		if err != nil {
			return app.TrackList{}, errors.WithStack(err)
		}
		items := make([]app.TrackData, 0, len(rows))
		for _, row := range rows {
			track, err := row.track()
			if err != nil {
				return app.TrackList{}, err
			}
			items = append(items, track)
		}
		return app.TrackList{Items: items, Total: total}, nil
	})
}

func (s *explorerQueryService) ListPoints(ctx context.Context, filter app.PointFilter) (app.PointList, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.PointList, error) {
		conditions := []string{"account_id = ?", "track_id = ?"}
		args := []any{dbuuid.From(filter.AccountID), dbuuid.From(filter.TrackID)}
		if filter.After != nil {
			conditions = append(conditions, "timestamp > ?")
			args = append(args, *filter.After)
		}
		where := "WHERE " + strings.Join(conditions, " AND ")

		limit := filter.Limit
		if limit <= 0 {
			limit = defaultPointLimit
		}
		if limit > maxPointLimit {
			limit = maxPointLimit
		}

		var rows []pointRow
		err := client.SelectContext(ctx, "track-point.list", &rows,
			selectPoint+where+` ORDER BY timestamp `+orderASC+`, created_at `+orderASC+` LIMIT ?`,
			append(args, limit)...)
		if err != nil {
			return app.PointList{}, errors.WithStack(err)
		}
		items := make([]app.PointData, 0, len(rows))
		for _, row := range rows {
			items = append(items, row.pointData())
		}
		return app.PointList{Items: items}, nil
	})
}

func (s *explorerQueryService) GetMyStats(ctx context.Context, accountID uuid.UUID) (app.ExplorerStats, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.ExplorerStats, error) {
		stats := app.ExplorerStats{}
		var rows []struct {
			Status   string  `db:"status"`
			Count    int     `db:"count"`
			Distance float64 `db:"distance"`
		}
		err := client.SelectContext(ctx, "track.stats-by-status", &rows,
			`SELECT status, COUNT(*) AS count, COALESCE(SUM(distance_meters), 0) AS distance FROM track WHERE account_id = ? GROUP BY status`,
			dbuuid.From(accountID))
		if err != nil {
			return app.ExplorerStats{}, errors.WithStack(err)
		}
		for _, row := range rows {
			stats.TrackCount += row.Count
			stats.TotalDistanceMeters += row.Distance
			if row.Status == string(model.StatusCompleted) {
				stats.CompletedTrackCount = row.Count
			}
		}

		var cells struct {
			Count int     `db:"count"`
			Area  float64 `db:"area"`
		}
		err = client.GetContext(ctx, "explored-cell.account-stats", &cells,
			`SELECT COUNT(*) AS count, COALESCE(SUM(area_m2), 0) AS area FROM explored_cell WHERE account_id = ?`,
			dbuuid.From(accountID))
		if err != nil {
			return app.ExplorerStats{}, errors.WithStack(err)
		}
		stats.ExploredCellCount = cells.Count
		stats.TotalAreaSquareMeters = cells.Area
		return stats, nil
	})
}

func (s *explorerQueryService) GetOverviewStats(ctx context.Context) (app.OverviewStats, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.OverviewStats, error) {
		stats := app.OverviewStats{}
		var trackTotals struct {
			TrackCount    int     `db:"track_count"`
			TotalDistance float64 `db:"total_distance"`
			UserCount     int     `db:"user_count"`
		}
		err := client.GetContext(ctx, "track.overview", &trackTotals, `
SELECT COUNT(*) AS track_count,
       COALESCE(SUM(distance_meters), 0) AS total_distance,
       COUNT(DISTINCT account_id) AS user_count
FROM track`)
		if err != nil {
			return app.OverviewStats{}, errors.WithStack(err)
		}
		stats.TrackCount = trackTotals.TrackCount
		stats.TotalDistanceMeters = trackTotals.TotalDistance
		stats.UserCount = trackTotals.UserCount

		var cellTotals struct {
			Count int     `db:"count"`
			Area  float64 `db:"area"`
		}
		err = client.GetContext(ctx, "explored-cell.overview", &cellTotals,
			`SELECT COUNT(*) AS count, COALESCE(SUM(area_m2), 0) AS area FROM explored_cell`)
		if err != nil {
			return app.OverviewStats{}, errors.WithStack(err)
		}
		stats.ExploredCellCount = cellTotals.Count
		stats.TotalAreaSquareMeters = cellTotals.Area
		return stats, nil
	})
}

func (s *explorerQueryService) GetLeaderboard(ctx context.Context, filter app.LeaderboardFilter) (app.Leaderboard, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.Leaderboard, error) {
		limit := filter.Limit
		if limit <= 0 {
			limit = defaultLeaderboardLimit
		}
		if limit > maxLeaderboardLimit {
			limit = maxLeaderboardLimit
		}
		var rows []leaderboardRow
		err := client.SelectContext(ctx, "explored-cell.leaderboard", &rows, `
SELECT cell.account_id,
       COALESCE(track.track_count, 0) AS track_count,
       COALESCE(track.total_distance, 0) AS total_distance,
       cell.cell_count AS explored_cell_count,
       cell.total_area AS total_area
FROM (
    SELECT account_id, COUNT(*) AS cell_count, SUM(area_m2) AS total_area
    FROM explored_cell GROUP BY account_id
) AS cell
LEFT JOIN (
    SELECT account_id, COUNT(*) AS track_count, SUM(distance_meters) AS total_distance
    FROM track GROUP BY account_id
) AS track ON track.account_id = cell.account_id
ORDER BY cell.total_area DESC, cell.cell_count DESC
LIMIT ?`, limit)
		if err != nil {
			return app.Leaderboard{}, errors.WithStack(err)
		}
		items := make([]app.LeaderboardEntry, 0, len(rows))
		for index, row := range rows {
			items = append(items, app.LeaderboardEntry{
				Rank:                  index + 1,
				AccountID:             row.AccountID.UUID(),
				TrackCount:            row.TrackCount,
				TotalDistanceMeters:   row.TotalDistance,
				ExploredCellCount:     row.CellCount,
				TotalAreaSquareMeters: row.TotalArea,
			})
		}
		return app.Leaderboard{Items: items}, nil
	})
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

func (r trackRow) track() (app.TrackData, error) {
	status, err := model.ParseStatus(r.Status)
	if err != nil {
		return app.TrackData{}, errors.Wrap(err, "stored track status is invalid")
	}
	var endedAt *time.Time
	if r.EndedAt.Valid {
		endedAt = &r.EndedAt.Time
	}
	return app.TrackData{
		ID:             r.ID.UUID(),
		AccountID:      r.AccountID.UUID(),
		Status:         string(status),
		StartedAt:      r.StartedAt,
		EndedAt:        endedAt,
		DistanceMeters: r.DistanceMeters,
		PointCount:     r.PointCount,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}, nil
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

func (r pointRow) pointData() app.PointData {
	var accuracy *float64
	if r.AccuracyMeters.Valid {
		accuracy = &r.AccuracyMeters.Float64
	}
	return app.PointData{
		ID:            r.ID.UUID(),
		TrackID:       r.TrackID.UUID(),
		Latitude:      r.Latitude,
		Longitude:     r.Longitude,
		Timestamp:     r.Timestamp,
		Accuracy:      accuracy,
		ExploreRadius: r.ExploreRadius,
		CreatedAt:     r.CreatedAt,
	}
}

type leaderboardRow struct {
	AccountID     dbuuid.UUID `db:"account_id"`
	TrackCount    int         `db:"track_count"`
	TotalDistance float64     `db:"total_distance"`
	CellCount     int         `db:"explored_cell_count"`
	TotalArea     float64     `db:"total_area"`
}
