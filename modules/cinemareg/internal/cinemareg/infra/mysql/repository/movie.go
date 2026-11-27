package repository

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
	"cinemareg/internal/cinemareg/domain/repo"
)

func NewMovieRepository(ctx context.Context, client mysql.ClientContext) repo.MovieRepository {
	return &movieRepository{
		ctx:    ctx,
		client: client,
	}
}

type movieRepository struct {
	ctx    context.Context
	client mysql.ClientContext
}

func (r *movieRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *movieRepository) Store(movie model.Movie) error {
	genres, err := marshalGenres(movie.Genres())
	if err != nil {
		return err
	}
	_, err = r.client.ExecContext(r.ctx, "movie.store", `
INSERT INTO movie (
    id, account_id, title, orig_title, year, genres, director, description,
    poster_url, external_id, status, rating, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    title = VALUES(title),
    orig_title = VALUES(orig_title),
    year = VALUES(year),
    genres = VALUES(genres),
    director = VALUES(director),
    description = VALUES(description),
    poster_url = VALUES(poster_url),
    external_id = VALUES(external_id),
    status = VALUES(status),
    rating = VALUES(rating),
    updated_at = VALUES(updated_at)
`,
		dbuuid.From(movie.ID()),
		dbuuid.From(movie.AccountID()),
		movie.Title(),
		movie.OriginalTitle(),
		nullableYear(movie.Year()),
		genres,
		movie.Director(),
		movie.Description(),
		movie.PosterURL(),
		nullableExternalID(movie.ExternalID()),
		string(movie.Status()),
		nullableRating(movie.Rating()),
		movie.CreatedAt(),
		movie.UpdatedAt(),
	)
	if err != nil && sqlutil.IsDuplicate(err) {
		return errors.WithStack(domain.ErrMovieAlreadyExists)
	}
	return errors.WithStack(err)
}

func (r *movieRepository) FindByID(id uuid.UUID) (model.Movie, error) {
	var row movieRow
	err := r.client.GetContext(r.ctx, "movie.find-by-id", &row, `
SELECT id, account_id, title, orig_title, year, genres, director, description,
       poster_url, external_id, status, rating, created_at, updated_at
FROM movie WHERE id = ? FOR UPDATE
`, dbuuid.From(id))
	if err != nil {
		return model.Movie{}, errors.WithStack(
			sqlutil.NotFound(err, domain.ErrMovieNotFound),
		)
	}
	return row.movie()
}

func (r *movieRepository) Delete(id uuid.UUID) error {
	_, err := r.client.ExecContext(r.ctx, "movie.delete", `DELETE FROM movie WHERE id = ?`, dbuuid.From(id))
	return errors.WithStack(err)
}

type movieRow struct {
	ID          dbuuid.UUID `db:"id"`
	AccountID   dbuuid.UUID `db:"account_id"`
	Title       string      `db:"title"`
	OrigTitle   string      `db:"orig_title"`
	Year        *int        `db:"year"`
	Genres      []byte      `db:"genres"`
	Director    string      `db:"director"`
	Description string      `db:"description"`
	PosterURL   string      `db:"poster_url"`
	ExternalID  *string     `db:"external_id"`
	Status      string      `db:"status"`
	Rating      *int        `db:"rating"`
	CreatedAt   time.Time   `db:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at"`
}

func (r movieRow) movie() (model.Movie, error) {
	status, err := model.ParseStatus(r.Status)
	if err != nil {
		return model.Movie{}, err
	}
	rating := 0
	if r.Rating != nil {
		rating = *r.Rating
	}
	genres, err := unmarshalGenres(r.Genres)
	if err != nil {
		return model.Movie{}, err
	}
	externalID := ""
	if r.ExternalID != nil {
		externalID = *r.ExternalID
	}
	year := 0
	if r.Year != nil {
		year = *r.Year
	}
	return model.NewMovie(
		r.ID.UUID(),
		r.AccountID.UUID(),
		r.Title, r.OrigTitle, year, genres,
		r.Director, r.Description, r.PosterURL, externalID,
		status, rating,
		r.CreatedAt, r.UpdatedAt,
	), nil
}

func marshalGenres(genres []string) (any, error) {
	if len(genres) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(genres)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return string(raw), nil
}

func unmarshalGenres(raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var genres []string
	err := json.Unmarshal(raw, &genres)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return genres, nil
}

func nullableExternalID(externalID string) any {
	if externalID == "" {
		return nil
	}
	return externalID
}

func nullableYear(year int) any {
	if year == 0 {
		return nil
	}
	return year
}

func nullableRating(rating int) any {
	if rating == 0 {
		return nil
	}
	return rating
}
