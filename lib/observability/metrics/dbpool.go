package metrics

import (
	"database/sql"

	"github.com/prometheus/client_golang/prometheus"
)

type DBPoolCollector struct {
	db *sql.DB

	maxConnections *prometheus.Desc
	open           *prometheus.Desc
	inUse          *prometheus.Desc
	idle           *prometheus.Desc
	waitsTotal     *prometheus.Desc
	waitDuration   *prometheus.Desc
}

func NewDBPoolCollector(service string, db *sql.DB) *DBPoolCollector {
	constLabels := prometheus.Labels{serviceLabel: service}
	return &DBPoolCollector{
		db: db,
		maxConnections: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "max_connections"),
			"Maximum number of open database connections", nil, constLabels,
		),
		open: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "open_connections"),
			"Currently open database connections", nil, constLabels,
		),
		inUse: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "in_use_connections"),
			"Currently in use database connections", nil, constLabels,
		),
		idle: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "idle_connections"),
			"Currently idle database connections", nil, constLabels,
		),
		waitsTotal: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "waits_total"),
			"Total number of waits for a free connection", nil, constLabels,
		),
		waitDuration: prometheus.NewDesc(
			prometheus.BuildFQName(namespace, dbPoolSubsystem, "wait_duration_seconds_total"),
			"Total time blocked waiting for a free connection", nil, constLabels,
		),
	}
}

func (c *DBPoolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.maxConnections
	ch <- c.open
	ch <- c.inUse
	ch <- c.idle
	ch <- c.waitsTotal
	ch <- c.waitDuration
}

func (c *DBPoolCollector) Collect(ch chan<- prometheus.Metric) {
	stats := c.db.Stats()
	ch <- prometheus.MustNewConstMetric(c.maxConnections, prometheus.GaugeValue, float64(stats.MaxOpenConnections))
	ch <- prometheus.MustNewConstMetric(c.open, prometheus.GaugeValue, float64(stats.OpenConnections))
	ch <- prometheus.MustNewConstMetric(c.inUse, prometheus.GaugeValue, float64(stats.InUse))
	ch <- prometheus.MustNewConstMetric(c.idle, prometheus.GaugeValue, float64(stats.Idle))
	ch <- prometheus.MustNewConstMetric(c.waitsTotal, prometheus.CounterValue, float64(stats.WaitCount))
	ch <- prometheus.MustNewConstMetric(c.waitDuration, prometheus.CounterValue, stats.WaitDuration.Seconds())
}
