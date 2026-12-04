package events

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/pkg/errors"

	accessevents "access/api/events"
	"group/internal/group/app"
	appservice "group/internal/group/app/service"
	"group/internal/group/domain"
)

const memberRolesGrantFailed = "MemberRolesGrantFailed"

func AccessEventTypes() []string {
	return []string{memberRolesGrantFailed}
}

type handler struct {
	groups *appservice.GroupService
}

func NewHandler(groups *appservice.GroupService) event.Handler {
	return &handler{
		groups: groups,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
	case memberRolesGrantFailed:
		var message accessevents.MemberRolesGrantFailed
		err := envelope.UnmarshalPayload(&message)
		if err != nil {
			return err
		}
		ids, err := parseUUIDs(message.GroupID, message.AccountID)
		if err != nil {
			return err
		}
		return h.compensate(ctx, ids[0], ids[1])
	default:
		return errors.Errorf("unsupported event type %q", envelope.Type())
	}
}

func (h *handler) compensate(ctx context.Context, groupID, accountID uuid.UUID) error {
	err := h.groups.RemoveMember(ctx, app.MemberInput{GroupID: groupID, AccountID: accountID})
	if errors.Is(err, domain.ErrGroupNotFound) || errors.Is(err, domain.ErrMemberNotFound) {
		return nil
	}
	return err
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
