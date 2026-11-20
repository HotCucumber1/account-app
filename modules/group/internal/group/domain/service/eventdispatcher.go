package service

import (
	"context"

	"group/internal/group/domain/model"
)

type EventDispatcher interface {
	Dispatch(ctx context.Context, event model.Event) error
}
