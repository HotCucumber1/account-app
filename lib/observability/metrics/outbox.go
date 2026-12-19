package metrics

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
)

type OutboxWatcher struct {
	db       *sql.DB
	interval time.Duration
	logger   *slog.Logger

	pending   prometheus.Gauge
	oldestAge prometheus.Gauge
}

func NewOutboxWatcher(registry *prometheus.Registry, db *sql.DB, interval time.Duration, logger *slog.Logger, service string) *OutboxWatcher {
	constLabels := prometheus.Labels{serviceLabel: service}
	watcher := &OutboxWatcher{
		db:       db,
		interval: interval,
		logger:   logger.With(logging.Target("outbox.watcher")),
		pending: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace:   namespace,
			Name:        "outbox_pending_events",
			Help:        "Number of unpublished outbox events",
			ConstLabels: constLabels,
		}),
		oldestAge: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace:   namespace,
			Name:        "outbox_oldest_pending_age_seconds",
			Help:        "Age of the oldest unpublished outbox event",
			ConstLabels: constLabels,
		}),
	}
	registry.MustRegister(watcher.pending, watcher.oldestAge)
	return watcher
}

func (w *OutboxWatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.observe(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.observe(ctx)
		}
	}
}

func (w *OutboxWatcher) observe(ctx context.Context) {
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var count int64
	var oldest sql.NullTime
	err := w.db.QueryRowContext(queryCtx,
		"SELECT COUNT(*), MIN(created_at) FROM event_outbox WHERE published_at IS NULL",
	).Scan(&count, &oldest)
	if err != nil {
		if ctx.Err() == nil {
			w.logger.Warn("outbox pending query failed", logging.Error(err))
		}
		return
	}

	w.pending.Set(float64(count))
	if oldest.Valid {
		w.oldestAge.Set(time.Since(oldest.Time).Seconds())
		return
	}
	w.oldestAge.Set(0)
}
