package events

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/pkg/errors"

	appservice "access/internal/access/app/service"
	groupevents "group/api/events"
)

const (
	moduleShareGroupCreated = "ModuleShareGroupCreated"
	groupDeleted            = "GroupDeleted"
)

func GroupEventTypes() []string {
	return []string{moduleShareGroupCreated, groupDeleted}
}

type handler struct {
	moduleShare *appservice.ModuleShareService
}

func NewHandler(moduleShare *appservice.ModuleShareService) event.Handler {
	return &handler{
		moduleShare: moduleShare,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
	case moduleShareGroupCreated:
		var message groupevents.ModuleShareGroupCreated
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		groupID, err := uuid.Parse(message.GroupID)
		if err != nil {
			return errors.WithStack(err)
		}
		roleID, err := uuid.Parse(message.RoleID)
		if err != nil {
			return errors.WithStack(err)
		}
		return h.moduleShare.GrantToGroup(ctx, groupID, roleID)
	case groupDeleted:
		var message groupevents.GroupDeleted
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		groupID, err := uuid.Parse(message.GroupID)
		if err != nil {
			return errors.WithStack(err)
		}
		return h.moduleShare.RevokeGroup(ctx, groupID)
	default:
		return errors.Errorf("unsupported event type %q", envelope.Type())
	}
}
