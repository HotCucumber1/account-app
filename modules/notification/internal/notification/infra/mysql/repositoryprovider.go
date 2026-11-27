package mysql

import (
	"context"
	"notification/internal/notification/app/model"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"

	"notification/internal/notification/infra/mysql/repository"
)

func NewRepositoryProvider(client mysql.ClientContext) *RepositoryProvider {
	return &RepositoryProvider{
		client: client,
	}
}

type RepositoryProvider struct {
	client mysql.ClientContext
}

func (p *RepositoryProvider) NotificationRepo(ctx context.Context) model.Repository {
	return repository.NewNotificationRepository(ctx, p.client)
}
