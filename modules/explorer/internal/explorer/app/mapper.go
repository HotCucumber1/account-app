package app

import (
	"explorer/internal/explorer/domain/model"
)

func toTrackData(track model.Track) TrackData {
	return TrackData{
		ID:             track.ID(),
		AccountID:      track.AccountID(),
		Status:         string(track.Status()),
		StartedAt:      track.StartedAt(),
		EndedAt:        track.EndedAt(),
		DistanceMeters: track.DistanceMeters(),
		PointCount:     track.PointCount(),
		CreatedAt:      track.CreatedAt(),
		UpdatedAt:      track.UpdatedAt(),
	}
}
