package internalapi

import (
	"context"
	"errors"
	"log/slog"
	"notification/internal/notification/app/model"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationinternalapi "notification/api/server/internalapi"
	"notification/internal/notification/app"
)

func NewHandler(svc *app.Service, logger *slog.Logger) notificationinternalapi.NotificationServiceServer {
	return &handler{
		svc:    svc,
		logger: logger,
	}
}

type handler struct {
	svc    *app.Service
	logger *slog.Logger
	notificationinternalapi.UnimplementedNotificationServiceServer
}

func (h handler) Send(ctx context.Context, req *notificationinternalapi.SendRequest) (*notificationinternalapi.SendResponse, error) {
	if req.Recipient == "" || req.Subject == "" {
		return nil, status.Error(codes.InvalidArgument, "recipient and subject must not be empty")
	}

	id, result, err := h.svc.Send(ctx, req.Recipient, req.Subject, req.Body)
	if err != nil {
		h.logger.ErrorContext(ctx, "send failed", logging.Error(err))
		return nil, status.Error(codes.Internal, "send failed")
	}

	return &notificationinternalapi.SendResponse{
		NotificationID: id.String(),
		Status:         string(result),
	}, nil
}

func (h handler) GetStatus(ctx context.Context, req *notificationinternalapi.GetStatusRequest) (*notificationinternalapi.GetStatusResponse, error) {
	id, err := uuid.Parse(req.NotificationID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "notification_id must be a UUID")
	}

	notification, err := h.svc.Status(ctx, id)
	if err != nil {
		if notFound(err) {
			return nil, status.Error(codes.NotFound, "notification not found")
		}
		h.logger.ErrorContext(ctx, "get status failed", logging.Error(err))
		return nil, status.Error(codes.Internal, "get status failed")
	}

	return &notificationinternalapi.GetStatusResponse{
		Status:    string(notification.Status),
		Recipient: notification.Recipient,
		Subject:   notification.Subject,
	}, nil
}

func notFound(err error) bool {
	return errors.Is(err, model.ErrNotificationNotFound)
}
