package public

import (
	"context"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/pkg/errors"

	"cinemareg/api/server/publicapi"
	"cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	"cinemareg/internal/cinemareg/domain"
)

func NewHandler(
	service *app.Service,
	queryService appquery.MovieQueryService,
) publicapi.StrictServerInterface {
	return &handler{
		service:      service,
		queryService: queryService,
	}
}

type handler struct {
	service      *app.Service
	queryService appquery.MovieQueryService
}

func (h *handler) AddMovie(ctx context.Context, req publicapi.AddMovieRequestObject) (publicapi.AddMovieResponseObject, error) {
	movie, err := h.service.AddMovie(ctx, app.AddMovieInput{
		AccountID:     uuid.UUID(req.Params.XAccountID),
		Title:         req.Body.Title,
		OriginalTitle: valueOrEmpty(req.Body.OriginalTitle),
		Year:          valueOrZero(req.Body.Year),
		Genres:        valueOrEmptySlice(req.Body.Genres),
		Director:      valueOrEmpty(req.Body.Director),
		Description:   valueOrEmpty(req.Body.Description),
		PosterURL:     valueOrEmpty(req.Body.PosterUrl),
		ExternalID:    valueOrEmpty(req.Body.ExternalId),
		Status:        statusOrEmpty(req.Body.Status),
	})
	switch {
	case errors.Is(err, domain.ErrInvalidMovie):
		return publicapi.AddMovie400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case errors.Is(err, domain.ErrMovieAlreadyExists):
		return publicapi.AddMovie409JSONResponse(errorResponse("movie_already_exists", err)), nil
	case err != nil:
		return nil, err
	}
	return publicapi.AddMovie201JSONResponse{MovieJSONResponse: toMovieResponse(movie)}, nil
}

func (h *handler) ListMovies(ctx context.Context, req publicapi.ListMoviesRequestObject) (publicapi.ListMoviesResponseObject, error) {
	list, err := h.queryService.ListMovies(ctx, app.MovieFilter{
		AccountID: uuid.UUID(req.Params.XAccountID),
		Status:    statusOrEmpty(req.Params.Status),
		Genre:     valueOrEmpty(req.Params.Genre),
		Sort:      sortOrEmpty(req.Params.Sort),
		Order:     orderOrEmpty(req.Params.Order),
		Limit:     valueOrZero(req.Params.Limit),
		Offset:    valueOrZero(req.Params.Offset),
	})
	switch {
	case errors.Is(err, domain.ErrInvalidRequest):
		return publicapi.ListMovies400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.ListMovies200JSONResponse{
		Items: toMovieResponses(list.Items),
		Total: list.Total,
	}, nil
}

func (h *handler) GetMovie(ctx context.Context, req publicapi.GetMovieRequestObject) (publicapi.GetMovieResponseObject, error) {
	movie, err := h.queryService.GetMovie(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.MovieId))
	if errors.Is(err, domain.ErrMovieNotFound) {
		return publicapi.GetMovie404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.GetMovie200JSONResponse{MovieJSONResponse: toMovieDetailsResponse(movie)}, nil
}

func (h *handler) UpdateMovie(ctx context.Context, req publicapi.UpdateMovieRequestObject) (publicapi.UpdateMovieResponseObject, error) {
	movie, err := h.service.UpdateMovie(ctx, app.UpdateMovieInput{
		MovieID:       uuid.UUID(req.MovieId),
		AccountID:     uuid.UUID(req.Params.XAccountID),
		Title:         req.Body.Title,
		OriginalTitle: req.Body.OriginalTitle,
		Year:          req.Body.Year,
		Genres:        valueOrEmptySlice(req.Body.Genres),
		Director:      req.Body.Director,
		Description:   req.Body.Description,
		PosterURL:     req.Body.PosterUrl,
		Status:        statusOrEmpty(req.Body.Status),
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.UpdateMovie404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidMovie):
		return publicapi.UpdateMovie400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.UpdateMovie200JSONResponse{MovieJSONResponse: toMovieResponse(movie)}, nil
}

func (h *handler) DeleteMovie(ctx context.Context, req publicapi.DeleteMovieRequestObject) (publicapi.DeleteMovieResponseObject, error) {
	err := h.service.RemoveMovie(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.MovieId))
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.DeleteMovie404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.DeleteMovie204Response{}, nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func valueOrZero(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func valueOrEmptySlice(value *[]string) []string {
	if value == nil {
		return nil
	}
	return *value
}

func sortOrEmpty(value *publicapi.ListMoviesParamsSort) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func orderOrEmpty(value *publicapi.ListMoviesParamsOrder) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func statusOrEmpty(value *publicapi.WatchStatus) string {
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

func toMovieResponse(movie app.MovieData) publicapi.MovieJSONResponse {
	return publicapi.MovieJSONResponse{
		Id:            openapitypes.UUID(movie.ID),
		AccountId:     openapitypes.UUID(movie.AccountID),
		Title:         movie.Title,
		OriginalTitle: stringPointer(movie.OriginalTitle),
		Year:          intPointer(movie.Year),
		Genres:        genresPointer(movie.Genres),
		Director:      stringPointer(movie.Director),
		Description:   stringPointer(movie.Description),
		PosterUrl:     stringPointer(movie.PosterURL),
		ExternalId:    stringPointer(movie.ExternalID),
		Status:        publicapi.WatchStatus(movie.Status),
		Rating:        ratingPointer(movie.Rating),
		Notes:         []publicapi.Note{},
		Links:         []publicapi.WatchLink{},
		CreatedAt:     movie.CreatedAt,
		UpdatedAt:     movie.UpdatedAt,
	}
}

func toMovieDetailsResponse(movie app.MovieDetails) publicapi.MovieJSONResponse {
	response := toMovieResponse(movie.MovieData)
	notes := make([]publicapi.Note, 0, len(movie.Notes))
	for _, note := range movie.Notes {
		notes = append(notes, publicapi.Note{
			Id:        openapitypes.UUID(note.ID),
			MovieId:   openapitypes.UUID(note.MovieID),
			Body:      note.Body,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		})
	}
	links := make([]publicapi.WatchLink, 0, len(movie.Links))
	for _, link := range movie.Links {
		links = append(links, publicapi.WatchLink{
			Id:        openapitypes.UUID(link.ID),
			MovieId:   openapitypes.UUID(link.MovieID),
			Url:       link.URL,
			Kind:      publicapi.WatchLinkKind(link.Kind),
			Label:     stringPointer(link.Label),
			IsPrimary: link.IsPrimary,
			CreatedAt: link.CreatedAt,
		})
	}
	response.Notes = notes
	response.Links = links
	return response
}

func toMovieResponses(movies []app.MovieData) []publicapi.Movie {
	response := make([]publicapi.Movie, 0, len(movies))
	for _, movie := range movies {
		response = append(response, publicapi.Movie(toMovieResponse(movie)))
	}
	return response
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func intPointer(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}

func ratingPointer(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}

func genresPointer(genres []string) *[]string {
	if len(genres) == 0 {
		return nil
	}
	return &genres
}
