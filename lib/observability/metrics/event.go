package metrics

import (
	"context"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
)

func (m *Metrics) DispatcherMiddleware() event.DispatcherMiddleware {
	return func(next event.Dispatcher) event.Dispatcher {
		return event.DispatcherFunc(func(ctx context.Context, envelope event.Envelope) error {
			started := time.Now()
			err := next.Dispatch(ctx, envelope)
			duration := time.Since(started)

			outcome := outcomeSuccess
			if err != nil {
				outcome = outcomeError
			}
			m.eventDispatchTotal.WithLabelValues(envelope.Type(), envelope.Producer(), outcome).Inc()
			m.eventDispatchLatency.WithLabelValues(envelope.Type()).Observe(duration.Seconds())
			return err
		})
	}
}

func (m *Metrics) HandlerMiddleware() event.HandlerMiddleware {
	return func(next event.Handler) event.Handler {
		return event.HandlerFunc(func(ctx context.Context, envelope event.Envelope) error {
			started := time.Now()
			err := next.Handle(ctx, envelope)
			duration := time.Since(started)

			outcome := outcomeSuccess
			if err != nil {
				outcome = outcomeError
			}
			m.eventHandleTotal.WithLabelValues(envelope.Type(), envelope.Producer(), outcome).Inc()
			m.eventHandleLatency.WithLabelValues(envelope.Type()).Observe(duration.Seconds())
			return err
		})
	}
}
