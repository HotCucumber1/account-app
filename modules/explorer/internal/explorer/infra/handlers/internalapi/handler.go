package internalapi

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"github.com/distributed-programming-2026/lib/common/grpcx"
	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	explorerinternalapi "explorer/api/server/internalapi"
	"explorer/internal/explorer/app"
	appquery "explorer/internal/explorer/app/query"
	"explorer/internal/explorer/domain"
)

func ErrorCodes() []grpcx.ErrorCode {
	return []grpcx.ErrorCode{
		{Err: domain.ErrTrackNotFound, Code: codes.NotFound},
		{Err: domain.ErrPointNotFound, Code: codes.NotFound},
		{Err: domain.ErrInvalidTrack, Code: codes.InvalidArgument},
		{Err: domain.ErrInvalidPoint, Code: codes.InvalidArgument},
		{Err: domain.ErrInvalidRequest, Code: codes.InvalidArgument},
	}
}

func NewHandler(queryService appquery.ExplorerQueryService, logger *slog.Logger) explorerinternalapi.ExplorerServiceServer {
	return &handler{
		queryService: queryService,
		logger:       logger,
	}
}

type handler struct {
	queryService appquery.ExplorerQueryService
	logger       *slog.Logger
	explorerinternalapi.UnimplementedExplorerServiceServer
}

func (h handler) GetTrack(ctx context.Context, req *explorerinternalapi.GetTrackRequest) (*explorerinternalapi.TrackInfo, error) {
	accountID, err := parseUUID(req.AccountID)
	if err != nil {
		return nil, err
	}
	trackID, err := parseUUID(req.TrackID)
	if err != nil {
		return nil, err
	}
	track, err := h.queryService.GetTrack(ctx, accountID, trackID)
	if errors.Is(err, domain.ErrTrackNotFound) {
		return nil, status.Error(codes.NotFound, "track not found")
	}
	if err != nil {
		h.logger.ErrorContext(ctx, "get track failed", logging.Error(err))
		return nil, status.Error(codes.Internal, "get track failed")
	}
	return toTrackInfo(track), nil
}

func (h handler) ListTracks(ctx context.Context, req *explorerinternalapi.ListTracksRequest) (*explorerinternalapi.TrackList, error) {
	accountID, err := parseUUID(req.AccountID)
	if err != nil {
		return nil, err
	}
	limit := int(req.Limit)   //nolint:gosec
	offset := int(req.Offset) //nolint:gosec
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	list, err := h.queryService.ListTracks(ctx, app.TrackFilter{
		AccountID: accountID,
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		h.logger.ErrorContext(ctx, "list tracks failed", logging.Error(err))
		return nil, status.Error(codes.Internal, "list tracks failed")
	}
	items := make([]*explorerinternalapi.TrackInfo, 0, len(list.Items))
	for _, track := range list.Items {
		items = append(items, toTrackInfo(track))
	}
	return &explorerinternalapi.TrackList{
		Items: items,
		Total: int32(list.Total), //nolint:gosec
	}, nil
}

func toTrackInfo(track app.TrackData) *explorerinternalapi.TrackInfo {
	info := &explorerinternalapi.TrackInfo{
		ID:             track.ID.String(),
		AccountID:      track.AccountID.String(),
		Status:         track.Status,
		StartedAt:      timestamppb.New(track.StartedAt),
		DistanceMeters: track.DistanceMeters,
		PointCount:     int32(track.PointCount), //nolint:gosec
		CreatedAt:      timestamppb.New(track.CreatedAt),
		UpdatedAt:      timestamppb.New(track.UpdatedAt),
	}
	if track.EndedAt != nil {
		info.EndedAt = timestamppb.New(*track.EndedAt)
	}
	return info
}

func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil(), status.Error(codes.InvalidArgument, "invalid identifier")
	}
	return id, nil
}
