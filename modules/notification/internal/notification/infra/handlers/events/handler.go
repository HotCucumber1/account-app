package events

import (
	"context"
	"fmt"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"

	accessevents "access/api/events"
	accountevents "account/api/events"
	groupevents "group/api/events"
	"notification/internal/notification/app"
	"notification/internal/notification/infra/account"
	"notification/internal/notification/infra/templates"
)

const (
	accountCreated = "AccountCreated"
	roleGranted    = "RoleGranted"
	memberAdded    = "MemberAdded"
)

func Subscriptions() map[string]string {
	return map[string]string{
		accountCreated: "account",
		roleGranted:    "access",
		memberAdded:    "group",
	}
}

type handler struct {
	service  *app.Service
	accounts account.Provider
}

func NewHandler(service *app.Service, accounts account.Provider) event.Handler {
	return &handler{
		service:  service,
		accounts: accounts,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	switch envelope.Type() {
	case accountCreated:
		var message accountevents.AccountCreated
		if err := envelope.UnmarshalPayload(&message); err != nil {
			return err
		}
		return h.send(ctx, templates.Welcome, message.Email, templates.Data{
			"Email": message.Email,
			"Name":  message.Name,
		})
	case roleGranted:
		var message accessevents.RoleGranted
		if err := envelope.UnmarshalPayload(&message); err != nil {
			return err
		}
		if message.SubjectType != "user" {
			return nil
		}
		email, err := h.getAccountEmail(ctx, message.SubjectID)
		if err != nil {
			return err
		}
		return h.send(ctx, templates.RoleGranted, email, templates.Data{
			"RoleID": message.RoleID,
		})
	case memberAdded:
		var message groupevents.MemberAdded
		if err := envelope.UnmarshalPayload(&message); err != nil {
			return err
		}
		email, err := h.getAccountEmail(ctx, message.AccountID)
		if err != nil {
			return err
		}
		return h.send(ctx, templates.GroupMemberAdded, email, templates.Data{
			"GroupID": message.GroupID,
		})
	default:
		return fmt.Errorf("unsupported event type %q", envelope.Type())
	}
}

func (h *handler) getAccountEmail(ctx context.Context, accountID string) (string, error) {
	id, err := uuid.Parse(accountID)
	if err != nil {
		return "", err
	}
	return h.accounts.GetEmail(ctx, id)
}

func (h *handler) send(ctx context.Context, kind templates.Kind, recipient string, data templates.Data) error {
	subject, body, err := templates.Render(kind, data)
	if err != nil {
		return err
	}
	_, _, err = h.service.Send(ctx, recipient, subject, body)
	return err
}
