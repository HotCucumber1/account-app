package mysql

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"

	"cinemareg/internal/cinemareg/domain/repo"
	"cinemareg/internal/cinemareg/infra/mysql/repository"
)

func NewRepositoryProvider(client mysql.ClientContext) *RepositoryProvider {
	return &RepositoryProvider{
		client: client,
	}
}

type RepositoryProvider struct {
	client mysql.ClientContext
}

func (p *RepositoryProvider) Movie(ctx context.Context) repo.MovieRepository {
	return repository.NewMovieRepository(ctx, p.client)
}

func (p *RepositoryProvider) Note(ctx context.Context) repo.NoteRepository {
	return repository.NewNoteRepository(ctx, p.client)
}

func (p *RepositoryProvider) WatchLink(ctx context.Context) repo.WatchLinkRepository {
	return repository.NewWatchLinkRepository(ctx, p.client)
}
