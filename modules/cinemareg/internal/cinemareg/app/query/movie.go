package query

import (
	"context"
	"uuid"

	"cinemareg/internal/cinemareg/app"
)

type MovieQueryService interface {
	GetMovie(ctx context.Context, accountID, movieID uuid.UUID) (app.MovieDetails, error)
	ListMovies(ctx context.Context, filter app.MovieFilter) (app.MovieList, error)
}
