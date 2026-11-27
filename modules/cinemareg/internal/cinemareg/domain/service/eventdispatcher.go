package service

import (
	"context"

	"cinemareg/internal/cinemareg/domain/model"
)

type EventDispatcher interface {
	Dispatch(ctx context.Context, event model.Event) error
}
