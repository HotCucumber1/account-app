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

func (h *handler) SuggestMovies(ctx context.Context, req publicapi.SuggestMoviesRequestObject) (publicapi.SuggestMoviesResponseObject, error) {
	limit := 5
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	suggestions, err := h.service.SuggestMovies(ctx, req.Params.Q, limit)
	if err != nil {
		return nil, err
	}
	items := make([]publicapi.Suggestion, 0, len(suggestions))
	for _, suggestion := range suggestions {
		items = append(items, publicapi.Suggestion{
			ExternalId:    suggestion.ExternalID,
			Title:         suggestion.Title,
			OriginalTitle: stringPointer(suggestion.OriginalTitle),
			Year:          intPointer(suggestion.Year),
			Genres:        genresPointer(suggestion.Genres),
			Director:      stringPointer(suggestion.Director),
			Description:   stringPointer(suggestion.Description),
			PosterUrl:     stringPointer(suggestion.PosterURL),
		})
	}
	return publicapi.SuggestMovies200JSONResponse{Items: items}, nil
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
		Query:     valueOrEmpty(req.Params.Q),
		MinRating: valueOrZero(req.Params.MinRating),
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
	if req.Body.Rating != nil {
		movie, err = h.service.RateMovie(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.MovieId), *req.Body.Rating)
		switch {
		case errors.Is(err, domain.ErrMovieNotFound):
			return publicapi.UpdateMovie404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
		case errors.Is(err, domain.ErrInvalidMovie):
			return publicapi.UpdateMovie400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
		case err != nil:
			return nil, err
		}
	}
	return publicapi.UpdateMovie200JSONResponse{MovieJSONResponse: toMovieResponse(movie)}, nil
}

func (h *handler) AddNote(ctx context.Context, req publicapi.AddNoteRequestObject) (publicapi.AddNoteResponseObject, error) {
	note, err := h.service.AddNote(ctx, app.AddNoteInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		MovieID:   uuid.UUID(req.MovieId),
		Body:      req.Body.Body,
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.AddNote404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidNote):
		return publicapi.AddNote400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.AddNote201JSONResponse{NoteJSONResponse: toNoteResponse(note)}, nil
}

func (h *handler) UpdateNote(ctx context.Context, req publicapi.UpdateNoteRequestObject) (publicapi.UpdateNoteResponseObject, error) {
	note, err := h.service.UpdateNote(ctx, app.UpdateNoteInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		MovieID:   uuid.UUID(req.MovieId),
		NoteID:    uuid.UUID(req.NoteId),
		Body:      req.Body.Body,
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.UpdateNote404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrNoteNotFound):
		return publicapi.UpdateNote404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("note_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidNote):
		return publicapi.UpdateNote400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.UpdateNote200JSONResponse{NoteJSONResponse: toNoteResponse(note)}, nil
}

func (h *handler) DeleteNote(ctx context.Context, req publicapi.DeleteNoteRequestObject) (publicapi.DeleteNoteResponseObject, error) {
	err := h.service.RemoveNote(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.MovieId), uuid.UUID(req.NoteId))
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.DeleteNote404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrNoteNotFound):
		return publicapi.DeleteNote404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("note_not_found", err))}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.DeleteNote204Response{}, nil
}

func (h *handler) AddWatchLink(ctx context.Context, req publicapi.AddWatchLinkRequestObject) (publicapi.AddWatchLinkResponseObject, error) {
	kind := ""
	if req.Body.Kind != nil {
		kind = string(*req.Body.Kind)
	}
	isPrimary := false
	if req.Body.IsPrimary != nil {
		isPrimary = *req.Body.IsPrimary
	}
	link, err := h.service.AddWatchLink(ctx, app.AddWatchLinkInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		MovieID:   uuid.UUID(req.MovieId),
		URL:       req.Body.Url,
		Kind:      kind,
		Label:     valueOrEmpty(req.Body.Label),
		IsPrimary: isPrimary,
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.AddWatchLink404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidWatchLink):
		return publicapi.AddWatchLink400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.AddWatchLink201JSONResponse{WatchLinkJSONResponse: toWatchLinkResponse(link)}, nil
}

func (h *handler) UpdateWatchLink(ctx context.Context, req publicapi.UpdateWatchLinkRequestObject) (publicapi.UpdateWatchLinkResponseObject, error) {
	kind := ""
	if req.Body.Kind != nil {
		kind = string(*req.Body.Kind)
	}
	link, err := h.service.UpdateWatchLink(ctx, app.UpdateWatchLinkInput{
		AccountID: uuid.UUID(req.Params.XAccountID),
		MovieID:   uuid.UUID(req.MovieId),
		LinkID:    uuid.UUID(req.LinkId),
		URL:       req.Body.Url,
		Kind:      kind,
		Label:     req.Body.Label,
		IsPrimary: req.Body.IsPrimary,
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.UpdateWatchLink404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrWatchLinkNotFound):
		return publicapi.UpdateWatchLink404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("watch_link_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidWatchLink):
		return publicapi.UpdateWatchLink400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.UpdateWatchLink200JSONResponse{WatchLinkJSONResponse: toWatchLinkResponse(link)}, nil
}

func (h *handler) DeleteWatchLink(ctx context.Context, req publicapi.DeleteWatchLinkRequestObject) (publicapi.DeleteWatchLinkResponseObject, error) {
	err := h.service.RemoveWatchLink(ctx, uuid.UUID(req.Params.XAccountID), uuid.UUID(req.MovieId), uuid.UUID(req.LinkId))
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.DeleteWatchLink404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrWatchLinkNotFound):
		return publicapi.DeleteWatchLink404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("watch_link_not_found", err))}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.DeleteWatchLink204Response{}, nil
}

func (h *handler) GetCatalogStats(ctx context.Context, req publicapi.GetCatalogStatsRequestObject) (publicapi.GetCatalogStatsResponseObject, error) {
	stats, err := h.queryService.GetStats(ctx, uuid.UUID(req.Params.XAccountID), req.Params.Since)
	if err != nil {
		return nil, err
	}
	response := publicapi.GetCatalogStats200JSONResponse{
		Total:              stats.Total,
		AverageRating:      stats.AverageRating,
		AverageRatingSince: stats.AverageRatingSince,
	}
	response.ByStatus.Planned = stats.Planned
	response.ByStatus.Watching = stats.Watching
	response.ByStatus.Watched = stats.Watched
	response.ByStatus.Dropped = stats.Dropped
	return response, nil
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

func (h *handler) RecommendMovie(ctx context.Context, req publicapi.RecommendMovieRequestObject) (publicapi.RecommendMovieResponseObject, error) {
	recipients := make([]uuid.UUID, 0, len(req.Body.AccountIds))
	for _, recipient := range req.Body.AccountIds {
		recipients = append(recipients, uuid.UUID(recipient))
	}
	err := h.service.RecommendMovie(ctx, app.RecommendMovieInput{
		AccountID:           uuid.UUID(req.Params.XAccountID),
		MovieID:             uuid.UUID(req.MovieId),
		RecipientAccountIDs: recipients,
	})
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return publicapi.RecommendMovie404JSONResponse{NotFoundJSONResponse: publicapi.NotFoundJSONResponse(errorResponse("movie_not_found", err))}, nil
	case errors.Is(err, domain.ErrInvalidMovie):
		return publicapi.RecommendMovie400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.RecommendMovie202Response{}, nil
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

func toNoteResponse(note app.NoteData) publicapi.NoteJSONResponse {
	return publicapi.NoteJSONResponse{
		Id:        openapitypes.UUID(note.ID),
		MovieId:   openapitypes.UUID(note.MovieID),
		Body:      note.Body,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}
}

func toWatchLinkResponse(link app.WatchLinkData) publicapi.WatchLinkJSONResponse {
	return publicapi.WatchLinkJSONResponse{
		Id:        openapitypes.UUID(link.ID),
		MovieId:   openapitypes.UUID(link.MovieID),
		Url:       link.URL,
		Kind:      publicapi.WatchLinkKind(link.Kind),
		Label:     stringPointer(link.Label),
		IsPrimary: link.IsPrimary,
		CreatedAt: link.CreatedAt,
	}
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
