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
	groupDeleted  = "GroupDeleted"
	memberAdded   = "MemberAdded"
	memberRemoved = "MemberRemoved"
)

func GroupEventTypes() []string {
	return []string{groupDeleted, memberAdded, memberRemoved}
}

type handler struct {
	membership *appservice.GroupMembershipService
}

func NewHandler(membership *appservice.GroupMembershipService) event.Handler {
	return &handler{
		membership: membership,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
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
		return h.membership.RevokeGroupRoles(ctx, groupID)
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
