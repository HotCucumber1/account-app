package main

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/distributed-programming-2026/lib/observability/metrics"
)

type observability struct {
	metrics *metrics.Metrics
	relay   *metrics.OutboxRelayMetrics
	checks  *prometheus.CounterVec
}

func newObservability(service string) *observability {
	m := metrics.New(service)
	return &observability{
		metrics: m,
		relay:   metrics.NewOutboxRelayMetrics(m.Registry(), service),
		checks:  m.NewCounterVec("access_checks_total", "Access checks performed", "result"),
	}
}
