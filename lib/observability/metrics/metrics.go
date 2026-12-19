package metrics

import (
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	runtimehttp "github.com/distributed-programming-2026/lib/runtime/http"
)

const (
	namespace = "app"

	dbPoolSubsystem = "db_pool"

	outcomeSuccess     = "success"
	outcomeClientError = "client_error"
	outcomeServerError = "server_error"
	outcomeError       = "error"

	serviceLabel = "service"
)

// TODO succes rate
// сделать так, чтобы не было графиков no data
// алертики

type Metrics struct {
	registry *prometheus.Registry
	service  string

	httpRequests         *prometheus.CounterVec
	httpRequestDuration  *prometheus.HistogramVec
	grpcRequests         *prometheus.CounterVec
	grpcRequestDuration  *prometheus.HistogramVec
	eventDispatchTotal   *prometheus.CounterVec
	eventDispatchLatency *prometheus.HistogramVec
	eventHandleTotal     *prometheus.CounterVec
	eventHandleLatency   *prometheus.HistogramVec
}

func New(service string) *Metrics {
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	m := &Metrics{registry: registry, service: service}

	m.httpRequests = m.newCounterVec("http_requests_total", "HTTP requests processed", "method", "route", "outcome")
	m.httpRequestDuration = m.newHistogramVec(
		"http_request_duration_seconds", "HTTP request duration",
		[]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		"method", "route",
	)

	m.grpcRequests = m.newCounterVec("grpc_requests_total", "gRPC requests processed", "rpc", "code", "outcome")
	m.grpcRequestDuration = m.newHistogramVec(
		"grpc_request_duration_seconds", "gRPC request duration",
		[]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		"rpc",
	)

	m.eventDispatchTotal = m.newCounterVec("event_dispatch_total", "Events dispatched", "event_type", "producer", "outcome")
	m.eventDispatchLatency = m.newHistogramVec(
		"event_dispatch_duration_seconds", "Event dispatch duration",
		[]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		"event_type",
	)

	m.eventHandleTotal = m.newCounterVec("event_handle_total", "Events handled", "event_type", "producer", "outcome")
	m.eventHandleLatency = m.newHistogramVec(
		"event_handle_duration_seconds", "Event handling duration",
		[]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		"event_type",
	)

	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

func (m *Metrics) MustRegister(toRegister ...prometheus.Collector) {
	m.registry.MustRegister(toRegister...)
}

func (m *Metrics) NewCounterVec(name, help string, labels ...string) *prometheus.CounterVec {
	return m.newCounterVec(name, help, labels...)
}

func (m *Metrics) newCounterVec(name, help string, labels ...string) *prometheus.CounterVec {
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace:   namespace,
		Name:        name,
		Help:        help,
		ConstLabels: prometheus.Labels{serviceLabel: m.service},
	}, labels)
	m.registry.MustRegister(counter)
	return counter
}

func (m *Metrics) newHistogramVec(name, help string, buckets []float64, labels ...string) *prometheus.HistogramVec {
	histogram := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace:   namespace,
		Name:        name,
		Help:        help,
		Buckets:     buckets,
		ConstLabels: prometheus.Labels{serviceLabel: m.service},
	}, labels)
	m.registry.MustRegister(histogram)
	return histogram
}

func (m *Metrics) RegisterEndpoint() runtimehttp.RegisterFunc {
	handler := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
	return func(router chi.Router) error {
		router.Get("/metrics", handler.ServeHTTP)
		return nil
	}
}
