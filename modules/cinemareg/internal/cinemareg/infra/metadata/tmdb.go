package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"

	domainservice "cinemareg/internal/cinemareg/domain/service"
)

const (
	posterBaseURL    = "https://image.tmdb.org/t/p/w500"
	externalIDPrefix = "tmdb:"
)

func NewTMDBProvider(conf Config, client *http.Client, logger Logger) domainservice.MetadataProvider {
	if conf.APIKey == "" || conf.BaseURL == "" {
		return nil
	}
	return &tmdbProvider{
		conf:      conf,
		client:    client,
		cache:     newCache(conf.CacheTTL),
		rateLimit: newRateLimiter(conf.RatePerSecond),
		logger:    logger,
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
	client    *http.Client
	cache     *cache
	rateLimit *rateLimiter
	logger    Logger
}

type searchResponse struct {
	Results []searchResult `json:"results"`
}

type searchResult struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	ReleaseDate   string `json:"release_date"`
	GenreIDs      []int  `json:"genre_ids"`
	Overview      string `json:"overview"`
	PosterPath    string `json:"poster_path"`
}

type movieResponse struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	ReleaseDate   string `json:"release_date"`
	Genres        []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	Overview   string `json:"overview"`
	PosterPath string `json:"poster_path"`
}

func (p *tmdbProvider) Suggest(ctx context.Context, query string, limit int) ([]domainservice.Suggestion, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []domainservice.Suggestion{}, nil
	}
	cacheKey := "search:" + query
	if cached, ok := p.cache.get(cacheKey); ok {
		return limitSuggestions(cached, limit), nil
	}
	endpoint := fmt.Sprintf("%s/search/movie?api_key=%s&query=%s", p.conf.BaseURL, url.QueryEscape(p.conf.APIKey), url.QueryEscape(query))
	var response searchResponse
	err := p.get(ctx, endpoint, &response)
	if err != nil {
		return nil, err
	}
	suggestions := make([]domainservice.Suggestion, 0, len(response.Results))
	for _, result := range response.Results {
		suggestions = append(suggestions, domainservice.Suggestion{
			ExternalID:    externalIDPrefix + strconv.Itoa(result.ID),
			Title:         result.Title,
			OriginalTitle: result.OriginalTitle,
			Year:          parseYear(result.ReleaseDate),
			Genres:        genreNames(result.GenreIDs),
			Description:   result.Overview,
			PosterURL:     posterURL(result.PosterPath),
		})
	}
	p.cache.set(cacheKey, suggestions)
	return limitSuggestions(suggestions, limit), nil
}

func (p *tmdbProvider) Find(ctx context.Context, externalID string) (domainservice.Suggestion, bool, error) {
	if !strings.HasPrefix(externalID, externalIDPrefix) {
		return domainservice.Suggestion{}, false, nil
	}
	movieID := strings.TrimPrefix(externalID, externalIDPrefix)
	if movieID == "" {
		return domainservice.Suggestion{}, false, nil
	}
	cacheKey := "movie:" + movieID
	if cached, ok := p.cache.get(cacheKey); ok && len(cached) > 0 {
		return cached[0], true, nil
	}
	endpoint := fmt.Sprintf("%s/movie/%s?api_key=%s", p.conf.BaseURL, url.PathEscape(movieID), url.QueryEscape(p.conf.APIKey))
	var response movieResponse
	err := p.get(ctx, endpoint, &response)
	if err != nil {
		return domainservice.Suggestion{}, false, err
	}
	genres := make([]string, 0, len(response.Genres))
	for _, genre := range response.Genres {
		genres = append(genres, genre.Name)
	}
	suggestion := domainservice.Suggestion{
		ExternalID:    externalIDPrefix + strconv.Itoa(response.ID),
		Title:         response.Title,
		OriginalTitle: response.OriginalTitle,
		Year:          parseYear(response.ReleaseDate),
		Genres:        genres,
		Description:   response.Overview,
		PosterURL:     posterURL(response.PosterPath),
	}
	p.cache.set(cacheKey, []domainservice.Suggestion{suggestion})
	return suggestion, true, nil
}

func (p *tmdbProvider) get(ctx context.Context, endpoint string, target any) error {
	err := p.rateLimit.wait(ctx)
	if err != nil {
		p.warn(ctx, "tmdb rate limit wait failed", "error", err)
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		p.warn(ctx, "tmdb request build failed", "url", requestURL(endpoint), "error", err)
		return errors.WithStack(err)
	}
	response, err := p.client.Do(request)
	if err != nil {
		p.warn(ctx, "tmdb request failed", "url", requestURL(endpoint), "error", err)
		return errors.WithStack(err)
	}
	defer func() {
		_ = response.Body.Close()
	}()
	if response.StatusCode != http.StatusOK {
		p.warn(ctx, "tmdb request rejected", "url", requestURL(endpoint), "status", response.StatusCode)
		return errors.Errorf("tmdb request %s failed with status %d", requestURL(endpoint), response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		p.warn(ctx, "tmdb response read failed", "url", requestURL(endpoint), "error", err)
		return errors.WithStack(err)
	}
	err = json.Unmarshal(body, target)
	if err != nil {
		p.warn(ctx, "tmdb response decode failed", "url", requestURL(endpoint), "error", err)
		return errors.WithStack(err)
	}
	return nil
}

func requestURL(endpoint string) string {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "(unparsable)"
	}
	parsed.RawQuery = ""
	return parsed.String()
}

func (p *tmdbProvider) warn(ctx context.Context, msg string, args ...any) {
	p.logger.WarnContext(ctx, msg, args...)
}

func limitSuggestions(suggestions []domainservice.Suggestion, limit int) []domainservice.Suggestion {
	if limit <= 0 || limit >= len(suggestions) {
		return suggestions
	}
	return suggestions[:limit]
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

func genreNames(genreIDs []int) []string {
	names := make([]string, 0, len(genreIDs))
	for _, genreID := range genreIDs {
		if name, ok := tmdbGenres[genreID]; ok {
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
