package query

import (
	"context"
	"uuid"

	"explorer/internal/explorer/app"
)

type ExplorerQueryService interface {
	GetTrack(ctx context.Context, accountID, trackID uuid.UUID) (app.TrackData, error)
	ListTracks(ctx context.Context, filter app.TrackFilter) (app.TrackList, error)
	ListPoints(ctx context.Context, filter app.PointFilter) (app.PointList, error)
	GetMyStats(ctx context.Context, accountID uuid.UUID) (app.ExplorerStats, error)
	GetOverviewStats(ctx context.Context) (app.OverviewStats, error)
	GetLeaderboard(ctx context.Context, filter app.LeaderboardFilter) (app.Leaderboard, error)
}
