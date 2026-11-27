package public

import (
	"context"
	"errors"
	"notification/internal/notification/app/model"
	"uuid"

	publicapi "notification/api/server/publicapi"
	"notification/internal/notification/app"
)

func NewHandler(service *app.Service) publicapi.StrictServerInterface {
	return &handler{
		service: service,
	}
}

type handler struct {
	service *app.Service
}

func (h handler) SendNotification(ctx context.Context, req publicapi.SendNotificationRequestObject) (publicapi.SendNotificationResponseObject, error) {
	id, status, err := h.service.Send(ctx, req.Body.Recipient, req.Body.Subject, req.Body.Body)
	if err != nil {
		return nil, err
	}

	return publicapi.SendNotification200JSONResponse{
		NotificationID: id.String(),
		Status:         string(status),
		Recipient:      req.Body.Recipient,
		Subject:        req.Body.Subject,
	}, nil
}

func (h handler) GetNotificationStatus(ctx context.Context, req publicapi.GetNotificationStatusRequestObject) (publicapi.GetNotificationStatusResponseObject, error) {
	id, err := uuid.Parse(req.NotificationId)
	if err != nil {
		return publicapi.GetNotificationStatus404Response{}, nil
	}

	notification, err := h.service.Status(ctx, id)
	if err != nil {
		if errors.Is(err, model.ErrNotificationNotFound) {
			return publicapi.GetNotificationStatus404Response{}, nil
		}
		return nil, err
	}

	return publicapi.GetNotificationStatus200JSONResponse{
		NotificationID: notification.ID.String(),
		Status:         string(notification.Status),
		Recipient:      notification.Recipient,
		Subject:        notification.Subject,
	}, nil
}
