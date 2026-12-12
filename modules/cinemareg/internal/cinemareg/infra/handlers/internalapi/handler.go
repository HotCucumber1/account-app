package internalapi

import (
	"context"
	"log/slog"
	"math"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"github.com/distributed-programming-2026/lib/common/grpcx"
	"github.com/pkg/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	cinemareginternalapi "cinemareg/api/server/internalapi"
	"cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	"cinemareg/internal/cinemareg/domain"
)

func ErrorCodes() []grpcx.ErrorCode {
	return []grpcx.ErrorCode{
		{Err: domain.ErrMovieNotFound, Code: codes.NotFound},
	}
}

func NewHandler(queryService appquery.MovieQueryService, logger *slog.Logger) cinemareginternalapi.CinemaregServiceServer {
	return &handler{
		queryService: queryService,
		logger:       logger,
	}
}

type handler struct {
	queryService appquery.MovieQueryService
	logger       *slog.Logger
	cinemareginternalapi.UnimplementedCinemaregServiceServer
}

func (h handler) GetMovie(ctx context.Context, req *cinemareginternalapi.GetMovieRequest) (*cinemareginternalapi.MovieInfo, error) {
	movieID, err := uuid.Parse(req.MovieID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "movie id must be a uuid")
	}
	accountID, err := uuid.Parse(req.AccountID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "account id must be a uuid")
	}
	movie, err := h.queryService.GetMovie(ctx, accountID, movieID)
	switch {
	case errors.Is(err, domain.ErrMovieNotFound):
		return nil, status.Error(codes.NotFound, "movie not found")
	case err != nil:
		h.logger.ErrorContext(ctx, "get movie failed", logging.Error(err))
		return nil, status.Error(codes.Internal, "get movie failed")
	}
	return toMovieInfo(movie), nil
}

func toProtoYear(year int) int32 {
	if year <= 0 || year > math.MaxInt32 {
		return 0
	}
	return int32(year)
}

func toProtoRating(rating int) int32 {
	if rating <= 0 || rating > math.MaxInt32 {
		return 0
	}
	return int32(rating)
}

func toMovieInfo(movie app.MovieDetails) *cinemareginternalapi.MovieInfo {
	info := &cinemareginternalapi.MovieInfo{
		ID:            movie.ID.String(),
		AccountID:     movie.AccountID.String(),
		Title:         movie.Title,
		OriginalTitle: movie.OriginalTitle,
		Genres:        movie.Genres,
		Director:      movie.Director,
		Description:   movie.Description,
		PosterURL:     movie.PosterURL,
		ExternalID:    movie.ExternalID,
		Status:        movie.Status,
		Rating:        toProtoRating(movie.Rating),
		CreatedAt:     timestamppb.New(movie.CreatedAt),
		UpdatedAt:     timestamppb.New(movie.UpdatedAt),
	}
	info.Year = toProtoYear(movie.Year)
	return info
}
