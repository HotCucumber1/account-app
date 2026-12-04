package public

import (
	"context"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/pkg/errors"

	"explorer/api/server/publicapi"
	"explorer/internal/explorer/app"
	appquery "explorer/internal/explorer/app/query"
	"explorer/internal/explorer/domain"
	"explorer/internal/explorer/domain/model"
)

const maxBatchPoints = 1000

func NewHandler(
	service *app.Service,
	queryService appquery.ExplorerQueryService,
) publicapi.StrictServerInterface {
	return &handler{
		service:      service,
		queryService: queryService,
	}
}

type handler struct {
	service      *app.Service
	queryService appquery.ExplorerQueryService
}

func (h *handler) CreateTrack(ctx context.Context, req publicapi.CreateTrackRequestObject) (publicapi.CreateTrackResponseObject, error) {
	track, err := h.service.CreateTrack(ctx, app.CreateTrackInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		StartedAt: req.Body.StartedAt,
	})
	switch {
	case errors.Is(err, domain.ErrInvalidTrack):
		return publicapi.CreateTrack400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.CreateTrack201JSONResponse{TrackJSONResponse: toTrackResponse(track)}, nil
}

func (h *handler) ListTracks(ctx context.Context, req publicapi.ListTracksRequestObject) (publicapi.ListTracksResponseObject, error) {
	status := statusOrEmpty(req.Params.Status)
	if status != "" {
		if _, err := model.ParseStatus(status); err != nil {
			return publicapi.ListTracks400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
		}
	}
	list, err := h.queryService.ListTracks(ctx, app.TrackFilter{
		AccountID: uuid.UUID(req.Params.XAccountID),
		Status:    status,
		Limit:     valueOrZero(req.Params.Limit),
		Offset:    valueOrZero(req.Params.Offset),
	})
	switch {
	case errors.Is(err, domain.ErrInvalidRequest):
		return publicapi.ListTracks400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.ListTracks200JSONResponse{
		Items: toTrackResponses(list.Items),
		Total: list.Total,
	}, nil
}

func (h *handler) GetTrack(ctx context.Context, req publicapi.GetTrackRequestObject) (publicapi.GetTrackResponseObject, error) {
	track, err := h.queryService.GetTrack(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.TrackId))
	switch {
	case errors.Is(err, domain.ErrTrackNotFound):
		return publicapi.GetTrack404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("track_not_found", err))}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.GetTrack200JSONResponse{TrackJSONResponse: toTrackResponse(track)}, nil
}

func (h *handler) CompleteTrack(ctx context.Context, req publicapi.CompleteTrackRequestObject) (publicapi.CompleteTrackResponseObject, error) {
	track, err := h.service.CompleteTrack(ctx, app.CompleteTrackInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		TrackID:   uuid.UUID(req.TrackId),
		EndedAt:   req.Body.EndedAt,
	})
	switch {
	case errors.Is(err, domain.ErrTrackNotFound):
		return publicapi.CompleteTrack404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("track_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidTrack):
		return publicapi.CompleteTrack400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.CompleteTrack200JSONResponse{TrackJSONResponse: toTrackResponse(track)}, nil
}

func (h *handler) RecordPoints(ctx context.Context, req publicapi.RecordPointsRequestObject) (publicapi.RecordPointsResponseObject, error) {
	if len(req.Body.Points) == 0 || len(req.Body.Points) > maxBatchPoints {
		return publicapi.RecordPoints400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", domain.ErrInvalidPoint)}, nil
	}
	inputs := make([]app.PointInput, 0, len(req.Body.Points))
	for _, point := range req.Body.Points {
		inputs = append(inputs, app.PointInput{
			Latitude:      point.Latitude,
			Longitude:     point.Longitude,
			Timestamp:     point.Timestamp,
			Accuracy:      point.Accuracy,
			ExploreRadius: point.ExploreRadius,
		})
	}
	result, err := h.service.RecordPoints(ctx, app.RecordPointsInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		TrackID:   uuid.UUID(req.TrackId),
		Points:    inputs,
	})
	switch {
	case errors.Is(err, domain.ErrTrackNotFound):
		return publicapi.RecordPoints404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("track_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidTrack), errors.Is(err, domain.ErrInvalidPoint):
		return publicapi.RecordPoints400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.RecordPoints200JSONResponse{
		Recorded:      result.Recorded,
		CellsExplored: result.CellsExplored,
	}, nil
}

func (h *handler) ListPoints(ctx context.Context, req publicapi.ListPointsRequestObject) (publicapi.ListPointsResponseObject, error) {
	list, err := h.queryService.ListPoints(ctx, app.PointFilter{
		AccountID: uuid.UUID(req.Params.XAccountID),
		TrackID:   uuid.UUID(req.TrackId),
		After:     req.Params.After,
		Limit:     valueOrZero(req.Params.Limit),
	})
	switch {
	case errors.Is(err, domain.ErrTrackNotFound):
		return publicapi.ListPoints404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("track_not_found", err))}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.ListPoints200JSONResponse{
		Items: toPointResponses(list.Items),
	}, nil
}

func (h *handler) GetMyStats(ctx context.Context, req publicapi.GetMyStatsRequestObject) (publicapi.GetMyStatsResponseObject, error) {
	stats, err := h.queryService.GetMyStats(ctx, uuid.UUID(req.Params.XAccountID))
	if err != nil {
		return nil, err
	}
	return publicapi.GetMyStats200JSONResponse{
		TrackCount:            stats.TrackCount,
		CompletedTrackCount:   stats.CompletedTrackCount,
		TotalDistanceMeters:   stats.TotalDistanceMeters,
		ExploredCellCount:     stats.ExploredCellCount,
		TotalAreaSquareMeters: stats.TotalAreaSquareMeters,
	}, nil
}

func (h *handler) GetOverviewStats(ctx context.Context, _ publicapi.GetOverviewStatsRequestObject) (publicapi.GetOverviewStatsResponseObject, error) {
	stats, err := h.queryService.GetOverviewStats(ctx)
	if err != nil {
		return nil, err
	}
	return publicapi.GetOverviewStats200JSONResponse{
		UserCount:             stats.UserCount,
		TrackCount:            stats.TrackCount,
		TotalDistanceMeters:   stats.TotalDistanceMeters,
		ExploredCellCount:     stats.ExploredCellCount,
		TotalAreaSquareMeters: stats.TotalAreaSquareMeters,
	}, nil
}

func (h *handler) GetLeaderboard(ctx context.Context, req publicapi.GetLeaderboardRequestObject) (publicapi.GetLeaderboardResponseObject, error) {
	leaderboard, err := h.queryService.GetLeaderboard(ctx, app.LeaderboardFilter{
		Limit: valueOrZero(req.Params.Limit),
	})
	if err != nil {
		return nil, err
	}
	items := make([]publicapi.LeaderboardEntry, 0, len(leaderboard.Items))
	for _, entry := range leaderboard.Items {
		items = append(items, publicapi.LeaderboardEntry{
			Rank:                  entry.Rank,
			AccountId:             openapitypes.UUID(entry.AccountID),
			TrackCount:            entry.TrackCount,
			TotalDistanceMeters:   entry.TotalDistanceMeters,
			ExploredCellCount:     entry.ExploredCellCount,
			TotalAreaSquareMeters: entry.TotalAreaSquareMeters,
		})
	}
	return publicapi.GetLeaderboard200JSONResponse{Items: items}, nil
}

func toTrackResponse(track app.TrackData) publicapi.TrackJSONResponse {
	return publicapi.TrackJSONResponse{
		Id:             openapitypes.UUID(track.ID),
		AccountId:      openapitypes.UUID(track.AccountID),
		Status:         publicapi.TrackStatus(track.Status),
		StartedAt:      track.StartedAt,
		EndedAt:        track.EndedAt,
		DistanceMeters: track.DistanceMeters,
		PointCount:     track.PointCount,
		CreatedAt:      track.CreatedAt,
		UpdatedAt:      track.UpdatedAt,
	}
}

func toTrackResponses(tracks []app.TrackData) []publicapi.Track {
	response := make([]publicapi.Track, 0, len(tracks))
	for _, track := range tracks {
		response = append(response, publicapi.Track(toTrackResponse(track)))
	}
	return response
}

func toPointResponse(point app.PointData) publicapi.Point {
	return publicapi.Point{
		Id:            openapitypes.UUID(point.ID),
		TrackId:       openapitypes.UUID(point.TrackID),
		Latitude:      point.Latitude,
		Longitude:     point.Longitude,
		Timestamp:     point.Timestamp,
		Accuracy:      point.Accuracy,
		ExploreRadius: point.ExploreRadius,
		CreatedAt:     point.CreatedAt,
	}
}

func toPointResponses(points []app.PointData) []publicapi.Point {
	response := make([]publicapi.Point, 0, len(points))
	for _, point := range points {
		response = append(response, toPointResponse(point))
	}
	return response
}

func valueOrZero(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func statusOrEmpty(value *publicapi.TrackStatus) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func errorResponse(code string, err error) publicapi.ErrorJSONResponse {
	return publicapi.ErrorJSONResponse{
		Code:    code,
		Message: errors.Cause(err).Error(),
	}
}
