package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990101(client mysql.ClientContext) migrator.Migration {
	return &version1793990101{
		client: client,
	}
}

type version1793990101 struct {
	client mysql.ClientContext
}

func (v *version1793990101) Version() int64 {
	return 1793990101
}

func (v *version1793990101) Description() string {
	return "Create role table"
}

func (v *version1793990101) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-role-table", `
		CREATE TABLE role (
		    id BINARY(16) NOT NULL,
		    name VARCHAR(255) NOT NULL,
		    description VARCHAR(255) NOT NULL DEFAULT '',
		    PRIMARY KEY (id),
		    UNIQUE KEY uq_role_name (name)
		)
		    ENGINE=InnoDB
		    CHARACTER SET=utf8mb4
		    COLLATE=utf8mb4_unicode_ci
	`)
	return errors.WithStack(err)
}
