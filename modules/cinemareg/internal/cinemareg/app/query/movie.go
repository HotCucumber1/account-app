package query

import (
	"context"
	"time"
	"uuid"

	"cinemareg/internal/cinemareg/app"
)

type MovieQueryService interface {
	GetMovie(ctx context.Context, accountID, movieID uuid.UUID) (app.MovieDetails, error)
	ListMovies(ctx context.Context, filter app.MovieFilter) (app.MovieList, error)
	GetStats(ctx context.Context, accountID uuid.UUID, since *time.Time) (app.CatalogStats, error)
}
