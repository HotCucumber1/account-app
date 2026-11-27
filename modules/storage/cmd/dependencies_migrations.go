package main

import (
	"context"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/event/inbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/event/outbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"

	"storage/internal/storage/infra/mysql/migrations"
)

func migrateDatabase(ctx context.Context, logger *slog.Logger, client mysql.TransactionalClient) error {
	runner, err := migrator.New(client, logger)
	if err != nil {
		return err
	}

	targets := []struct {
		name       string
		migrations []migrator.Migration
	}{
		{
			name:       "event-outbox",
			migrations: outbox.Migrations(client),
		},
		{
			name:       "event-inbox",
			migrations: inbox.Migrations(client),
		},
	}

	if moduleMigrations := migrations.Database(client); len(moduleMigrations) > 0 {
		targets = append([]struct {
			name       string
			migrations []migrator.Migration
		}{{
			name:       appID,
			migrations: moduleMigrations,
		}}, targets...)
	}

	for _, target := range targets {
		err = runner.Migrate(ctx, target.name, target.migrations...)
		if err != nil {
			return err
		}
	}
	return nil
}
