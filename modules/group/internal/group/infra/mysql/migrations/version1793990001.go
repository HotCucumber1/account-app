package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990001(client mysql.ClientContext) migrator.Migration {
	return &version1793990001{
		client: client,
	}
}

type version1793990001 struct {
	client mysql.ClientContext
}

func (v *version1793990001) Version() int64 {
	return 1793990001
}

func (v *version1793990001) Description() string {
	return "Create user_group table"
}

func (v *version1793990001) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-user-group-table", `
		CREATE TABLE user_group (
		    id BINARY(16) NOT NULL,
		    name VARCHAR(255) NOT NULL,
		    created_at DATETIME NOT NULL,
		    PRIMARY KEY (id),
		    UNIQUE KEY uq_user_group_name (name)
		)
		    ENGINE=InnoDB
		    CHARACTER SET=utf8mb4
		    COLLATE=utf8mb4_unicode_ci
	`)
	return errors.WithStack(err)
}
