package event

import (
	"context"
	"uuid"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	accessevents "access/api/events"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

func NewDispatcher(factory *DispatcherFactory) domainservice.EventDispatcher {
	return &eventDispatcher{
		factory: factory,
	}
}

type eventDispatcher struct {
	factory *DispatcherFactory
}

func (d *eventDispatcher) Dispatch(ctx context.Context, domainEvent model.Event) error {
	message, err := toMessage(domainEvent)
	if err != nil {
		return err
	}
	dispatcher := d.factory.NewDispatcher(ctx)
	return errors.WithStack(dispatcher.Dispatch(message))
}

func toMessage(domainEvent model.Event) (proto.Message, error) {
	switch e := domainEvent.(type) {
	case model.RoleGranted:
		return &accessevents.RoleGranted{
			SubjectType: string(e.Subject.Type),
			SubjectID:   e.Subject.ID.String(),
			RoleID:      e.RoleID.String(),
		}, nil
	case model.RoleRevoked:
		return &accessevents.RoleRevoked{
			SubjectType: string(e.Subject.Type),
			SubjectID:   e.Subject.ID.String(),
			RoleID:      e.RoleID.String(),
		}, nil
	case model.ModuleShareRequested:
		return &accessevents.ModuleShareRequested{
			GroupID:    e.GroupID.String(),
			GroupName:  e.GroupName,
			AccountIDs: toStrings(e.AccountIDs),
			RoleID:     e.RoleID.String(),
		}, nil
	case model.ModuleShareFailed:
		return &accessevents.ModuleShareFailed{GroupID: e.GroupID.String(), RoleID: e.RoleID.String(), Reason: e.Reason}, nil
	default:
		return nil, errors.Errorf("unsupported domain event %s", domainEvent.EventName())
	}
}

func toStrings(ids []uuid.UUID) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		result = append(result, id.String())
	}
	return result
}
