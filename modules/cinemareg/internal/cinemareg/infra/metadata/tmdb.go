package metadata

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"

	tmdbapi "cinemareg/api/metadata"
	appservice "cinemareg/internal/cinemareg/app"
)

const (
	posterBaseURL    = "https://image.tmdb.org/t/p/w500"
	externalIDPrefix = "tmdb:"
)

var apiKeyPattern = regexp.MustCompile(`api_key=[^&]*`)

func NewTMDBProvider(conf Config, client *http.Client, logger Logger) appservice.MetadataProvider {
	if conf.APIKey == "" || conf.BaseURL == "" {
		return nil
	}
	api, err := tmdbapi.NewClientWithResponses(conf.BaseURL,
		tmdbapi.WithHTTPClient(client),
		tmdbapi.WithRequestEditorFn(apiKeyEditor(conf.APIKey)),
	)
	if err != nil {
		logger.WarnContext(context.Background(), "tmdb client init failed", "error", err)
		return nil
	}
	return &tmdbProvider{
		conf:      conf,
		api:       api,
		cache:     newCache(conf.CacheTTL),
		rateLimit: newRateLimiter(conf.RatePerSecond),
		logger:    logger,
	}
}

func apiKeyEditor(apiKey string) tmdbapi.RequestEditorFn {
	return func(_ context.Context, request *http.Request) error {
		query := request.URL.Query()
		query.Set("api_key", apiKey)
		request.URL.RawQuery = query.Encode()
		return nil
	}
}

type Config struct {
	APIKey        string
	BaseURL       string
	Timeout       time.Duration
	CacheTTL      time.Duration
	RatePerSecond int
}

type Logger interface {
	WarnContext(ctx context.Context, msg string, args ...any)
}

type tmdbProvider struct {
	conf      Config
	api       *tmdbapi.ClientWithResponses
	cache     *cache
	rateLimit *rateLimiter
	logger    Logger
}

func (p *tmdbProvider) Suggest(ctx context.Context, query string, limit int) ([]appservice.Suggestion, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []appservice.Suggestion{}, nil
	}
	cacheKey := "search:" + query
	if cached, ok := p.cache.get(cacheKey); ok {
		return limitSuggestions(cached, limit), nil
	}

	err := p.rateLimit.wait(ctx)
	if err != nil {
		return nil, err
	}
	response, err := p.api.SearchMovieWithResponse(ctx, &tmdbapi.SearchMovieParams{Query: query})
	if err != nil {
		p.warn(ctx, "tmdb search failed", "error", sanitizeError(err))
		return nil, errors.WithStack(err)
	}
	if response.JSON200 == nil {
		p.warn(ctx, "tmdb search rejected", "status", response.StatusCode())
		return nil, fmt.Errorf("tmdb search failed with status %d", response.StatusCode())
	}

	suggestions := make([]appservice.Suggestion, 0, len(response.JSON200.Results))
	for _, result := range response.JSON200.Results {
		suggestions = append(suggestions, appservice.Suggestion{
			ExternalID:    externalIDPrefix + strconv.Itoa(result.Id),
			Title:         result.Title,
			OriginalTitle: derefString(result.OriginalTitle),
			Year:          parseYear(derefString(result.ReleaseDate)),
			Genres:        genreNamesByIDs(result.GenreIds),
			Description:   derefString(result.Overview),
			PosterURL:     posterURL(derefString(result.PosterPath)),
		})
	}
	p.cache.set(cacheKey, suggestions)
	return limitSuggestions(suggestions, limit), nil
}

func (p *tmdbProvider) Find(ctx context.Context, externalID string) (appservice.Suggestion, bool, error) {
	if !strings.HasPrefix(externalID, externalIDPrefix) {
		return appservice.Suggestion{}, false, nil
	}
	movieID, err := strconv.Atoi(strings.TrimPrefix(externalID, externalIDPrefix))
	if err != nil || movieID <= 0 {
		return appservice.Suggestion{}, false, nil
	}
	cacheKey := "movie:" + strconv.Itoa(movieID)
	if cached, ok := p.cache.get(cacheKey); ok && len(cached) > 0 {
		return cached[0], true, nil
	}

	err = p.rateLimit.wait(ctx)
	if err != nil {
		return appservice.Suggestion{}, false, err
	}
	response, err := p.api.GetMovieWithResponse(ctx, movieID, nil)
	if err != nil {
		p.warn(ctx, "tmdb movie lookup failed", "movie_id", movieID, "error", sanitizeError(err))
		return appservice.Suggestion{}, false, errors.WithStack(err)
	}
	if response.JSON200 == nil {
		if response.StatusCode() == http.StatusNotFound {
			return appservice.Suggestion{}, false, nil
		}
		p.warn(ctx, "tmdb movie lookup rejected", "movie_id", movieID, "status", response.StatusCode())
		return appservice.Suggestion{}, false, fmt.Errorf("tmdb movie %d lookup failed with status %d", movieID, response.StatusCode())
	}

	details := response.JSON200
	genres := make([]string, 0, len(derefGenres(details.Genres)))
	for _, genre := range derefGenres(details.Genres) {
		genres = append(genres, genre.Name)
	}
	suggestion := appservice.Suggestion{
		ExternalID:    externalIDPrefix + strconv.Itoa(details.Id),
		Title:         details.Title,
		OriginalTitle: derefString(details.OriginalTitle),
		Year:          parseYear(derefString(details.ReleaseDate)),
		Genres:        genres,
		Description:   derefString(details.Overview),
		PosterURL:     posterURL(derefString(details.PosterPath)),
	}
	p.cache.set(cacheKey, []appservice.Suggestion{suggestion})
	return suggestion, true, nil
}

func genreNamesByIDs(ids *[]int) []string {
	if ids == nil {
		return nil
	}
	names := make([]string, 0, len(*ids))
	for _, id := range *ids {
		if name, ok := tmdbGenres[id]; ok {
			names = append(names, name)
		}
	}
	return names
}

var tmdbGenres = map[int]string{
	28:    "боевик",
	12:    "приключения",
	16:    "мультфильм",
	35:    "комедия",
	80:    "криминал",
	99:    "документальный",
	18:    "драма",
	10751: "семейный",
	14:    "фэнтези",
	36:    "история",
	27:    "ужасы",
	10402: "музыка",
	9648:  "детектив",
	10749: "романтика",
	878:   "фантастика",
	10770: "телевизионный фильм",
	53:    "триллер",
	10752: "военный",
	37:    "вестерн",
}

func derefGenres(genres *[]tmdbapi.Genre) []tmdbapi.Genre {
	if genres == nil {
		return nil
	}
	return *genres
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func parseYear(releaseDate string) int {
	if len(releaseDate) < 4 {
		return 0
	}
	year, err := strconv.Atoi(releaseDate[:4])
	if err != nil {
		return 0
	}
	return year
}

func posterURL(posterPath string) string {
	if posterPath == "" {
		return ""
	}
	return posterBaseURL + posterPath
}

func sanitizeError(err error) string {
	return apiKeyPattern.ReplaceAllString(err.Error(), "api_key=REDACTED")
}

func (p *tmdbProvider) warn(ctx context.Context, msg string, args ...any) {
	p.logger.WarnContext(ctx, msg, args...)
}

func limitSuggestions(suggestions []appservice.Suggestion, limit int) []appservice.Suggestion {
	if limit <= 0 || limit >= len(suggestions) {
		return suggestions
	}
	return suggestions[:limit]
}
