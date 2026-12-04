package event

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	groupevents "group/api/events"
	"group/internal/group/domain/model"
	domainservice "group/internal/group/domain/service"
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
	case model.GroupCreated:
		return &groupevents.GroupCreated{GroupID: e.GroupID.String(), Name: e.Name}, nil
	case model.GroupDeleted:
		return &groupevents.GroupDeleted{GroupID: e.GroupID.String()}, nil
	case model.MemberAdded:
		return &groupevents.MemberAdded{GroupID: e.GroupID.String(), AccountID: e.AccountID.String()}, nil
	case model.MemberRemoved:
		return &groupevents.MemberRemoved{GroupID: e.GroupID.String(), AccountID: e.AccountID.String()}, nil
	default:
		return nil, errors.Errorf("unsupported domain event %s", domainEvent.EventName())
	}
}
