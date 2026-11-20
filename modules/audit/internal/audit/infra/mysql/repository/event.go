package repository

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	"github.com/distributed-programming-2026/lib/common/uowx"

	"audit/internal/audit/app"
)

func NewEventRepository(unitOfWork uow.UnitOfWork) app.EventRepository {
	return &eventRepository{
		unitOfWork: unitOfWork,
	}
}

type eventRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *eventRepository) Store(ctx context.Context, event app.Event) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "event.store", `
			INSERT INTO audit_event
			    (id, event_type, producer, occurred_at, correlation_id, payload)
			VALUES
			    (?, ?, ?, ?, ?, ?)
		`,
			event.ID.String(),
			event.Type,
			event.Producer,
			event.OccurredAt,
			event.CorrelationID,
			string(event.Payload))
		return err
	})
}
