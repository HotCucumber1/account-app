package query

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
)

const (
	orderASC  = "ASC"
	orderDESC = "DESC"
)

const selectMovie = `
SELECT id, account_id, title, orig_title, year, genres, director, description,
       poster_url, external_id, status, rating, created_at, updated_at
FROM movie `

func NewMovieQueryService(unitOfWork uow.UnitOfWork) appquery.MovieQueryService {
	return &movieQueryService{
		unitOfWork: unitOfWork,
	}
}

type movieQueryService struct {
	unitOfWork uow.UnitOfWork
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

func (s *movieQueryService) GetMovie(ctx context.Context, accountID, movieID uuid.UUID) (app.MovieDetails, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.MovieDetails, error) {
		var row movieRow
		err := client.GetContext(ctx, "movie.get", &row, selectMovie+`WHERE id = ? AND account_id = ?`,
			dbuuid.From(movieID), dbuuid.From(accountID))
		if err != nil {
			return app.MovieDetails{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrMovieNotFound))
		}
		movie, err := row.movieData()
		if err != nil {
			return app.MovieDetails{}, err
		}
		return app.MovieDetails{
			MovieData: movie,
			Notes:     []app.NoteData{},
			Links:     []app.WatchLinkData{},
		}, nil
	})
}

func (s *movieQueryService) ListMovies(ctx context.Context, filter app.MovieFilter) (app.MovieList, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.MovieList, error) {
		conditions := []string{"account_id = ?"}
		args := []any{dbuuid.From(filter.AccountID)}
		if filter.Status != "" {
			conditions = append(conditions, "status = ?")
			args = append(args, filter.Status)
		}
		if filter.Genre != "" {
			conditions = append(conditions, "JSON_CONTAINS(genres, JSON_QUOTE(?))")
			args = append(args, filter.Genre)
		}
		where := "WHERE " + strings.Join(conditions, " AND ")

		var total int
		err := client.GetContext(ctx, "movie.count", &total, `SELECT COUNT(*) FROM movie `+where, args...)
		if err != nil {
			return app.MovieList{}, errors.WithStack(err)
		}

		order, err := orderClause(filter)
		if err != nil {
			return app.MovieList{}, err
		}

		var rows []movieRow
		err = client.SelectContext(ctx, "movie.list", &rows,
			selectMovie+where+order+` LIMIT ? OFFSET ?`,
			append(args, filter.Limit, filter.Offset)...)
		if err != nil {
			return app.MovieList{}, errors.WithStack(err)
		}
		items := make([]app.MovieData, 0, len(rows))
		for _, row := range rows {
			movie, err := row.movieData()
			if err != nil {
				return app.MovieList{}, err
			}
			items = append(items, movie)
		}
		return app.MovieList{Items: items, Total: total}, nil
	})
}

func orderClause(filter app.MovieFilter) (string, error) {
	var column, direction string
	switch filter.Sort {
	case "", "added_at":
		column, direction = "created_at", orderDESC
	case "title":
		column, direction = "title", "ASC"
	case "rating":
		column, direction = "COALESCE(rating, 0)", orderDESC
	default:
		return "", errors.WithStack(domain.ErrInvalidRequest)
	}
	switch filter.Order {
	case "":
	case "asc":
		direction = "ASC"
	case "desc":
		direction = "DESC"
	default:
		return "", errors.WithStack(domain.ErrInvalidRequest)
	}
	return " ORDER BY " + column + " " + direction, nil
}

func (r movieRow) movieData() (app.MovieData, error) {
	status, err := model.ParseStatus(r.Status)
	if err != nil {
		return app.MovieData{}, err
	}
	rating := 0
	if r.Rating != nil {
		rating = *r.Rating
	}
	year := 0
	if r.Year != nil {
		year = *r.Year
	}
	genres, err := unmarshalGenres(r.Genres)
	if err != nil {
		return app.MovieData{}, err
	}
	externalID := ""
	if r.ExternalID != nil {
		externalID = *r.ExternalID
	}
	return app.MovieData{
		ID:            r.ID.UUID(),
		AccountID:     r.AccountID.UUID(),
		Title:         r.Title,
		OriginalTitle: r.OrigTitle,
		Year:          year,
		Genres:        genres,
		Director:      r.Director,
		Description:   r.Description,
		PosterURL:     r.PosterURL,
		ExternalID:    externalID,
		Status:        string(status),
		Rating:        rating,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}, nil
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
