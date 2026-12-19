package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type OutboxRelayMetrics struct {
	batches  *prometheus.CounterVec
	duration prometheus.Histogram
}

func NewOutboxRelayMetrics(registry *prometheus.Registry, service string) *OutboxRelayMetrics {
	constLabels := prometheus.Labels{serviceLabel: service}
	relay := &OutboxRelayMetrics{
		batches: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace:   namespace,
			Name:        "outbox_relay_batches_total",
			Help:        "Outbox relay batches processed",
			ConstLabels: constLabels,
		}, []string{"outcome"}),
		duration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace:   namespace,
			Name:        "outbox_relay_batch_duration_seconds",
			Help:        "Outbox relay batch processing duration",
			Buckets:     []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			ConstLabels: constLabels,
		}),
	}
	registry.MustRegister(relay.batches, relay.duration)
	return relay
}

func (m *OutboxRelayMetrics) ObserveBatch(err error, duration time.Duration) {
	outcome := outcomeSuccess
	if err != nil {
		outcome = outcomeError
	}
	m.batches.WithLabelValues(outcome).Inc()
	m.duration.Observe(duration.Seconds())
}
