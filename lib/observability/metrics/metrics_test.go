package metrics

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
)

func newTestMetrics() *Metrics {
	return New("test")
}

func TestHTTPMiddlewareObservesRequests(t *testing.T) {
	m := newTestMetrics()
	router := chi.NewRouter()
	router.Use(m.HTTPMiddleware(slog.New(slog.DiscardHandler)))
	router.Get("/api/v1/things", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	router.Get("/api/v1/broken", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
	})

	response := doRequest(router, http.MethodGet, "/api/v1/things")
	require.Equal(t, http.StatusOK, response.Code)
	response = doRequest(router, http.MethodGet, "/api/v1/broken")
	require.Equal(t, http.StatusInternalServerError, response.Code)

	samples := findCounter(t, m.registry, "app_http_requests_total")
	require.Equal(t, 1.0, sampleByLabels(t, samples, "method", "GET", "route", "/api/v1/things", "outcome", "success").GetCounter().GetValue())
	require.Equal(t, 1.0, sampleByLabels(t, samples, "method", "GET", "route", "/api/v1/broken", "outcome", "server_error").GetCounter().GetValue())
}

func TestHTTPMiddlewareSkipsHealthAndMetrics(t *testing.T) {
	m := newTestMetrics()
	router := chi.NewRouter()
	router.Use(m.HTTPMiddleware(slog.New(slog.DiscardHandler)))
	router.Get("/healthz", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})

	response := doRequest(router, http.MethodGet, "/healthz")
	require.Equal(t, http.StatusNoContent, response.Code)
	require.Empty(t, findCounter(t, m.registry, "app_http_requests_total"))
}

func TestRegisterEndpointServesMetrics(t *testing.T) {
	m := newTestMetrics()
	router := chi.NewRouter()
	router.Use(m.HTTPMiddleware(slog.New(slog.DiscardHandler)))
	router.Get("/api/v1/things", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	doRequest(router, http.MethodGet, "/api/v1/things")

	register := m.RegisterEndpoint()
	require.NotNil(t, register)
	require.NoError(t, register(router))

	response := doRequest(router, http.MethodGet, "/metrics")
	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Body.String(), "app_http_requests_total")
}

func TestOutcomeForStatus(t *testing.T) {
	require.Equal(t, outcomeSuccess, outcomeForStatus(200))
	require.Equal(t, outcomeSuccess, outcomeForStatus(302))
	require.Equal(t, outcomeClientError, outcomeForStatus(400))
	require.Equal(t, outcomeClientError, outcomeForStatus(499))
	require.Equal(t, outcomeServerError, outcomeForStatus(500))
}

func doRequest(router chi.Router, method, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, http.NoBody)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func findCounter(t *testing.T, registry *prometheus.Registry, name string) []*dto.Metric {
	t.Helper()
	families, err := registry.Gather()
	require.NoError(t, err)
	metrics := make([]*dto.Metric, 0)
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		metrics = append(metrics, family.GetMetric()...)
	}
	return metrics
}

func sampleByLabels(t *testing.T, metrics []*dto.Metric, keysAndValues ...string) *dto.Metric {
	t.Helper()
	require.NotEmpty(t, metrics, "no metric samples found")
	for _, metric := range metrics {
		if matchesLabels(metric, keysAndValues...) {
			return metric
		}
	}
	t.Fatalf("no sample with labels %v", keysAndValues)
	return nil
}

func matchesLabels(metric *dto.Metric, keysAndValues ...string) bool {
	for index := 0; index+1 < len(keysAndValues); index += 2 {
		found := false
		for _, label := range metric.GetLabel() {
			if label.GetName() == keysAndValues[index] && label.GetValue() == keysAndValues[index+1] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
