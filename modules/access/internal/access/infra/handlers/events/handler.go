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
	memberAdded             = "MemberAdded"
	memberRemoved           = "MemberRemoved"
)

func GroupEventTypes() []string {
	return []string{moduleShareGroupCreated, groupDeleted, memberAdded, memberRemoved}
}

type handler struct {
	moduleShare *appservice.ModuleShareService
	membership  *appservice.GroupMembershipService
}

func NewHandler(
	moduleShare *appservice.ModuleShareService,
	membership *appservice.GroupMembershipService,
) event.Handler {
	return &handler{
		moduleShare: moduleShare,
		membership:  membership,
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
		accountIDs, err := parseUUIDs(message.AccountIDs...)
		if err != nil {
			return err
		}
		return h.moduleShare.GrantToGroup(ctx, groupID, roleID, accountIDs)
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
	case memberAdded:
		var message groupevents.MemberAdded
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		ids, err := parseUUIDs(message.GroupID, message.AccountID)
		if err != nil {
			return err
		}
		return h.membership.GrantMemberRoles(ctx, ids[0], ids[1])
	case memberRemoved:
		var message groupevents.MemberRemoved
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		ids, err := parseUUIDs(message.GroupID, message.AccountID)
		if err != nil {
			return err
		}
		return h.membership.RevokeMemberRoles(ctx, ids[0], ids[1])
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
