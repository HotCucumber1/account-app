package service

import (
	"context"

	"explorer/internal/explorer/domain/model"
)

type EventDispatcher interface {
	Dispatch(ctx context.Context, event model.Event) error
}
