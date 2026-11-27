package events

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/pkg/errors"

	accessevents "access/api/events"
	"group/internal/group/app"
	appservice "group/internal/group/app/service"
)

const (
	moduleShareRequested = "ModuleShareRequested"
	moduleShareFailed    = "ModuleShareFailed"
)

func AccessEventTypes() []string {
	return []string{moduleShareRequested, moduleShareFailed}
}

type handler struct {
	moduleShare *appservice.GroupMemberService
}

func NewHandler(moduleShare *appservice.GroupMemberService) event.Handler {
	return &handler{
		moduleShare: moduleShare,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
	case moduleShareRequested:
		var message accessevents.ModuleShareRequested
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		ids, err := parseUUIDs(append([]string{message.GroupID, message.RoleID}, message.AccountIDs...)...)
		if err != nil {
			return err
		}
		return h.moduleShare.CreateGroup(ctx, app.ShareGroupInput{
			GroupID:    ids[0],
			Name:       message.GroupName,
			AccountIDs: ids[2:],
			RoleID:     ids[1],
		})
	case moduleShareFailed:
		var message accessevents.ModuleShareFailed
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		groupID, err := uuid.Parse(message.GroupID)
		if err != nil {
			return errors.WithStack(err)
		}
		return h.moduleShare.DeleteGroup(ctx, groupID)
	default:
		return errors.Errorf("unsupported event type %q", envelope.Type())
	}
}

func parseUUIDs(values ...string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, errors.Wrapf(err, "invalid UUID %q", value)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
