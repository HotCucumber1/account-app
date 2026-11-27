package events

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
)

type handler struct {
	logger *slog.Logger
}

func NewHandler(logger *slog.Logger) event.Handler {
	return &handler{
		logger: logger,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	h.logger.ErrorContext(ctx, "unsupported event", slog.String("type", envelope.Type()))
	return fmt.Errorf("unsupported event type %q", envelope.Type())
}
