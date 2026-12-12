package metrics

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
)

func (m *Metrics) HTTPMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	logger = logger.With(logging.Target("http"))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch request.URL.Path {
			case "/healthz", "/metrics":
				next.ServeHTTP(writer, request)
				return
			}

			started := time.Now()
			wrapped := middleware.NewWrapResponseWriter(writer, request.ProtoMajor)
			next.ServeHTTP(wrapped, request)

			route := chi.RouteContext(request.Context()).RoutePattern()
			if route == "" {
				route = "unmatched"
			}
			status := wrapped.Status()
			outcome := outcomeForStatus(status)
			duration := time.Since(started)

			m.httpRequests.WithLabelValues(request.Method, route, outcome).Inc()
			m.httpRequestDuration.WithLabelValues(request.Method, route).Observe(duration.Seconds())

			attrs := []any{
				slog.String("method", request.Method),
				slog.String("route", route),
				slog.Int("status", status),
				logging.Duration(duration),
				logging.DurationNs(duration),
				slog.String("outcome", outcome),
			}
			if outcome == outcomeServerError {
				logger.ErrorContext(request.Context(), "http request failed", attrs...)
				return
			}
			logger.InfoContext(request.Context(), "http request completed", attrs...)
		})
	}
}

func outcomeForStatus(status int) string {
	switch {
	case status >= 500:
		return outcomeServerError
	case status >= 400:
		return outcomeClientError
	default:
		return outcomeSuccess
	}
}
