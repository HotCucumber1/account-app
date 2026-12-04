package mysql

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"

	"explorer/internal/explorer/domain/repo"
	"explorer/internal/explorer/infra/mysql/repository"
)

func NewRepositoryProvider(client mysql.ClientContext) *RepositoryProvider {
	return &RepositoryProvider{
		client: client,
	}
}

type RepositoryProvider struct {
	client mysql.ClientContext
}

func (p *RepositoryProvider) Track(ctx context.Context) repo.TrackRepository {
	return repository.NewTrackRepository(ctx, p.client)
}
