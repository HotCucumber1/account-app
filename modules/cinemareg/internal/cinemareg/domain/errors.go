package domain

import (
	"github.com/pkg/errors"
)

var (
	ErrMovieNotFound      = errors.New("movie not found")
	ErrMovieAlreadyExists = errors.New("movie already exists in the catalog")
	ErrInvalidMovie       = errors.New("invalid movie data")
	ErrNoteNotFound       = errors.New("note not found")
	ErrInvalidNote        = errors.New("invalid note data")
	ErrWatchLinkNotFound  = errors.New("watch link not found")
	ErrInvalidWatchLink   = errors.New("invalid watch link data")
	ErrInvalidRequest     = errors.New("invalid request")
)
