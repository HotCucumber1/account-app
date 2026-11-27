package app

import (
	"context"
	"notification/internal/notification/app/model"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	"notification/internal/notification/infra/mysql"
)

type Mailer interface {
	Send(ctx context.Context, recipient, subject, body string) error
}

type Service struct {
	unit   uow.UnitOfWorkWithRepositoryProvider[*mysql.RepositoryProvider]
	mailer Mailer
}

func NewService(
	unit uow.UnitOfWorkWithRepositoryProvider[*mysql.RepositoryProvider],
	mailer Mailer,
) *Service {
	return &Service{
		unit:   unit,
		mailer: mailer,
	}
}

func (s *Service) Send(ctx context.Context, recipient, subject, body string) (uuid.UUID, model.Status, error) {
	notification, err := s.store(ctx, model.Notification{
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
	})
	if err != nil {
		return uuid.Nil(), "", err
	}

	sendErr := s.mailer.Send(ctx, recipient, subject, body)
	if sendErr != nil {
		notification.Status = model.StatusFailed
		notification.Failure = sendErr.Error()
	} else {
		notification.Status = model.StatusSent
		notification.SentAt = toPtr(time.Now())
	}

	notification, err = s.store(ctx, notification)
	if err != nil {
		return uuid.Nil(), "", err
	}
	return notification.ID, notification.Status, nil
}

func (s *Service) Status(ctx context.Context, id uuid.UUID) (model.Notification, error) {
	var notification model.Notification
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *mysql.RepositoryProvider) error {
		var err error
		notification, err = provider.NotificationRepo(ctx).Find(id)
		return err
	})
	if err != nil {
		return model.Notification{}, err
	}
	return notification, nil
}

func (s *Service) store(ctx context.Context, notification model.Notification) (model.Notification, error) {
	err := s.unit.ExecuteWithRepositoryProvider(ctx, func(provider *mysql.RepositoryProvider) error {
		repo := provider.NotificationRepo(ctx)
		if notification.ID == uuid.Nil() {
			nextID, err := repo.NextID()
			if err != nil {
				return err
			}
			notification.ID = nextID
		}
		if notification.Status == "" {
			notification.Status = model.StatusQueued
		}
		if notification.CreatedAt.IsZero() {
			notification.CreatedAt = time.Now()
		}
		return repo.Store(notification)
	})
	if err != nil {
		return model.Notification{}, err
	}
	return notification, nil
}

func toPtr(value time.Time) *time.Time {
	return &value
}
