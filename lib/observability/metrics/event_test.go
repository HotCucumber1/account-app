package metrics

import (
	"context"
	"errors"
	"testing"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestDispatcherMiddlewareObservesDispatch(t *testing.T) {
	m := newTestMetrics()

	dispatcher := m.DispatcherMiddleware()(event.DispatcherFunc(func(_ context.Context, _ event.Envelope) error {
		return nil
	}))
	err := dispatcher.Dispatch(context.Background(), newEnvelope(t, "UserRegistered"))
	require.NoError(t, err)

	failing := m.DispatcherMiddleware()(event.DispatcherFunc(func(_ context.Context, _ event.Envelope) error {
		return errors.New("boom")
	}))
	err = failing.Dispatch(context.Background(), newEnvelope(t, "UserRegistered"))
	require.Error(t, err)

	samples := findCounter(t, m.registry, "app_event_dispatch_total")
	require.Equal(t, 1.0, sampleByLabels(t, samples, "event_type", "UserRegistered", "producer", "test-producer", "outcome", "success").GetCounter().GetValue())
	require.Equal(t, 1.0, sampleByLabels(t, samples, "event_type", "UserRegistered", "producer", "test-producer", "outcome", "error").GetCounter().GetValue())
}

func TestHandlerMiddlewareObservesHandling(t *testing.T) {
	m := newTestMetrics()

	handler := m.HandlerMiddleware()(event.HandlerFunc(func(_ context.Context, _ event.Envelope) error {
		return nil
	}))
	err := handler.Handle(context.Background(), newEnvelope(t, "MemberAdded"))
	require.NoError(t, err)

	samples := findCounter(t, m.registry, "app_event_handle_total")
	require.Equal(t, 1.0, sampleByLabels(t, samples, "event_type", "MemberAdded", "producer", "test-producer", "outcome", "success").GetCounter().GetValue())
	require.Equal(t, uint64(1), histogramCount(t, m.registry, "app_event_handle_duration_seconds"))
}

func histogramCount(t *testing.T, registry *prometheus.Registry, name string) uint64 {
	t.Helper()
	families, err := registry.Gather()
	require.NoError(t, err)
	for _, family := range families {
		if family.GetName() != name {
			continue
		}
		require.Len(t, family.GetMetric(), 1)
		return family.GetMetric()[0].GetHistogram().GetSampleCount()
	}
	t.Fatalf("histogram %q not found", name)
	return 0
}

func newEnvelope(t *testing.T, eventType string) event.Envelope {
	t.Helper()
	envelope, err := event.New(context.Background(), "test-producer", eventType, wrapperspb.String("payload"))
	require.NoError(t, err)
	return envelope
}
