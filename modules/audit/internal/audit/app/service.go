package app

import (
	"context"
	"errors"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
)

var ErrInvalidEvent = errors.New("audit event is invalid")

type Service struct {
	unit uow.UnitOfWork
	repo EventRepository
}

func NewService(unit uow.UnitOfWork, repo EventRepository) *Service {
	return &Service{
		unit: unit,
		repo: repo,
	}
}

// TODO а че с актором

func (s *Service) Append(ctx context.Context, event Event) error {
	if event.ID == uuid.Nil() ||
		event.Type == "" ||
		event.Producer == "" ||
		event.OccurredAt.IsZero() ||
		event.CorrelationID == "" ||
		len(event.Payload) == 0 {
		return ErrInvalidEvent
	}
	return s.unit.ExecuteWithClientContext(ctx, func(mysql.ClientContext) error {
		return s.repo.Store(ctx, event)
	})
}
