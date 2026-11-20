package integration_tests

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	domainevent "github.com/distributed-programming-2026/lib/event"
)

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type logBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *logBuffer) Accept(log testcontainers.Log) {
	_, _ = b.Write(log.Content)
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

func (b *logBuffer) count(message, key, value string) int {
	var count int
	for _, line := range strings.Split(b.String(), "\n") {
		var record map[string]any
		err := json.Unmarshal([]byte(line), &record)
		if err == nil && record["msg"] == message && (key == "" || record[key] == value) {
			count++
		}
	}
	return count
}

type publisher struct {
	connection amqp.Connection
	dispatcher event.Dispatcher
}

func newPublisher(t *testing.T) *publisher {
	t.Helper()
	connection := amqp.NewConnection(moduleID, amqp.ConnectionConfig{
		URL:            testEnv.conf.AMQP.URL,
		ConnectTimeout: time.Second,
	}, newDiscardLogger())
	dispatcher, err := eventamqp.NewDispatcher(connection.Producer(domainevent.DomainExchange(), nil, nil))
	require.NoError(t, err)
	require.NoError(t, connection.Start())
	t.Cleanup(func() {
		require.NoError(t, connection.Stop())
	})
	return &publisher{
		connection: connection,
		dispatcher: dispatcher,
	}
}

func (p *publisher) publish(t *testing.T, envelope event.Envelope) {
	t.Helper()
	require.NoError(t, p.dispatcher.Dispatch(t.Context(), envelope))
}

func waitAudited(t *testing.T, envelope event.Envelope) map[string]any {
	t.Helper()
	require.Eventually(t, func() bool {
		return testEnv.logs.count("event handling completed", "event_id", envelope.ID()) >= 1
	}, 30*time.Second, 20*time.Millisecond)

	client := testEnv.connector.TransactionalClient()
	var rows []struct {
		ID            string `db:"id"`
		EventType     string `db:"event_type"`
		Producer      string `db:"producer"`
		CorrelationID string `db:"correlation_id"`
		Payload       []byte `db:"payload"`
	}
	require.Eventually(t, func() bool {
		err := client.SelectContext(t.Context(), "test.audit_event", &rows,
			"SELECT id, event_type, producer, correlation_id, payload FROM audit_event WHERE id = ?",
			envelope.ID(),
		)
		return err == nil && len(rows) == 1
	}, 10*time.Second, 20*time.Millisecond)

	row := rows[0]
	var payload map[string]any
	require.NoError(t, json.Unmarshal(row.Payload, &payload))
	return map[string]any{
		"id":             row.ID,
		"event_type":     row.EventType,
		"producer":       row.Producer,
		"correlation_id": row.CorrelationID,
		"payload":        payload,
	}
}
