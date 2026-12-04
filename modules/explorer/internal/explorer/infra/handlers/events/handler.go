package events

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"

	explorerevents "explorer/api/events"
)

type handler struct {
	logger *slog.Logger
}

func NewHandler(logger *slog.Logger) event.Handler {
	return &handler{
		logger: logger,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
	case "TrackCreated":
		var payload explorerevents.TrackCreated
		if err := envelope.UnmarshalPayload(&payload); err != nil {
			return err
		}
		h.logger.InfoContext(ctx, "track created",
			slog.String("track_id", payload.TrackID),
			slog.String("account_id", payload.AccountID),
		)
	case "TrackCompleted":
		var payload explorerevents.TrackCompleted
		if err := envelope.UnmarshalPayload(&payload); err != nil {
			return err
		}
		h.logger.InfoContext(ctx, "track completed",
			slog.String("track_id", payload.TrackID),
			slog.String("account_id", payload.AccountID),
			slog.Float64("distance_meters", payload.DistanceMeters),
			slog.Int("point_count", int(payload.PointCount)),
		)
	case "PointsRecorded":
		var payload explorerevents.PointsRecorded
		if err := envelope.UnmarshalPayload(&payload); err != nil {
			return err
		}
		h.logger.InfoContext(ctx, "points recorded",
			slog.String("track_id", payload.TrackID),
			slog.Int("count", int(payload.Count)),
		)
	case "CellsExplored":
		var payload explorerevents.CellsExplored
		if err := envelope.UnmarshalPayload(&payload); err != nil {
			return err
		}
		h.logger.InfoContext(ctx, "cells explored",
			slog.String("account_id", payload.AccountID),
			slog.Int("count", int(payload.Count)),
		)
	default:
		return fmt.Errorf("unsupported event type %q", envelope.Type())
	}
	return nil
}
