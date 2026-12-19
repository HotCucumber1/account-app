package metrics

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestDBPoolCollectorExposesStats(t *testing.T) {
	db, err := sql.Open("mysql", "test:pass@tcp(127.0.0.1:1)/none")
	require.NoError(t, err)
	defer db.Close()

	registry := prometheus.NewRegistry()
	registry.MustRegister(NewDBPoolCollector("account", db))

	families, err := registry.Gather()
	require.NoError(t, err)

	values := make(map[string]float64)
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			switch family.GetName() {
			case "app_db_pool_waits_total":
				values[family.GetName()] = metric.GetCounter().GetValue()
			default:
				values[family.GetName()] = metric.GetGauge().GetValue()
			}
		}
	}
	require.Equal(t, 0.0, values["app_db_pool_open_connections"])
	require.Equal(t, 0.0, values["app_db_pool_in_use_connections"])
	require.Equal(t, 0.0, values["app_db_pool_waits_total"])
}
