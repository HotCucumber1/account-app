package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	appservice "cinemareg/internal/cinemareg/app"
)

func newTestProvider(t *testing.T, handler http.Handler, configure func(*Config)) (appservice.MetadataProvider, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	conf := Config{
		APIKey:        "test-key",
		BaseURL:       server.URL,
		Timeout:       time.Second,
		CacheTTL:      time.Minute,
		RatePerSecond: 1000,
	}
	if configure != nil {
		configure(&conf)
	}
	return NewTMDBProvider(conf, server.Client(), nopLogger{}), server
}

type nopLogger struct{}

func (nopLogger) WarnContext(_ context.Context, _ string, _ ...any) {}

func TestProviderDisabledWithoutAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("provider must not be called")
	}))
	defer server.Close()
	provider := NewTMDBProvider(Config{BaseURL: server.URL}, server.Client(), nopLogger{})
	require.Nil(t, provider)
}

func TestSuggestParsesResults(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/search/movie", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, "test-key", r.URL.Query().Get("api_key"))
		require.Equal(t, "матрица", r.URL.Query().Get("query"))
		_, err := w.Write([]byte(`{"results":[{"id":603,"title":"Матрица","original_title":"The Matrix","release_date":"1999-03-31","genre_ids":[28,878],"overview":"Симуляция","poster_path":"/p.jpg"}]}`))
		require.NoError(t, err)
	})
	provider, _ := newTestProvider(t, handler, nil)

	suggestions, err := provider.Suggest(t.Context(), "матрица", 5)
	require.NoError(t, err)
	require.Len(t, suggestions, 1)
	require.Equal(t, "tmdb:603", suggestions[0].ExternalID)
	require.Equal(t, "Матрица", suggestions[0].Title)
	require.Equal(t, "The Matrix", suggestions[0].OriginalTitle)
	require.Equal(t, 1999, suggestions[0].Year)
	require.Equal(t, []string{"боевик", "фантастика"}, suggestions[0].Genres)
	require.Equal(t, posterBaseURL+"/p.jpg", suggestions[0].PosterURL)
}

func TestSuggestUsesCache(t *testing.T) {
	var requests atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"results":[]}`))
		require.NoError(t, err)
	})
	provider, _ := newTestProvider(t, handler, nil)

	for range 3 {
		suggestions, err := provider.Suggest(t.Context(), "матрица", 5)
		require.NoError(t, err)
		require.Empty(t, suggestions)
	}
	require.Equal(t, int64(1), requests.Load())
}

func TestFindMovie(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, "/movie/603", r.URL.Path)
		_, err := w.Write([]byte(`{"id":603,"title":"Матрица","original_title":"The Matrix","release_date":"1999-03-31","genres":[{"id":878,"name":"фантастика"}],"overview":"Симуляция","poster_path":"/p.jpg"}`))
		require.NoError(t, err)
	})
	provider, _ := newTestProvider(t, handler, nil)

	suggestion, found, err := provider.Find(t.Context(), "tmdb:603")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "Матрица", suggestion.Title)
	require.Equal(t, []string{"фантастика"}, suggestion.Genres)

	_, found, err = provider.Find(t.Context(), "other:1")
	require.NoError(t, err)
	require.False(t, found)
}

func TestProviderErrorIsReported(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	provider, _ := newTestProvider(t, handler, nil)

	_, err := provider.Suggest(t.Context(), "матрица", 5)
	require.Error(t, err)

	_, found, err := provider.Find(t.Context(), "tmdb:603")
	require.Error(t, err)
	require.False(t, found)
}
