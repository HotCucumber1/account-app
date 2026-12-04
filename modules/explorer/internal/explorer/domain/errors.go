package domain

import "github.com/pkg/errors"

var (
	ErrTrackNotFound  = errors.New("track not found")
	ErrPointNotFound  = errors.New("track point not found")
	ErrInvalidTrack   = errors.New("invalid track data")
	ErrInvalidPoint   = errors.New("invalid point data")
	ErrInvalidRequest = errors.New("invalid request")
)
