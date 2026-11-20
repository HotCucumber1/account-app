package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990102(client mysql.ClientContext) migrator.Migration {
	return &version1793990102{
		client: client,
	}
}

type version1793990102 struct {
	client mysql.ClientContext
}

func (v *version1793990102) Version() int64 {
	return 1793990102
}

func (v *version1793990102) Description() string {
	return "Create permission and role_permission tables"
}

func (v *version1793990102) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-permission-table", `
		CREATE TABLE permission (
		    id BINARY(16) NOT NULL,
		    resource VARCHAR(255) NOT NULL,
		    action VARCHAR(255) NOT NULL,
		    PRIMARY KEY (id),
		    UNIQUE KEY uq_permission_resource_action (resource, action)
		)
		    ENGINE=InnoDB
		    CHARACTER SET=utf8mb4
		    COLLATE=utf8mb4_unicode_ci
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	_, err = v.client.ExecContext(ctx, "create-role-permission-table", `
		CREATE TABLE role_permission (
		    role_id BINARY(16) NOT NULL,
		    permission_id BINARY(16) NOT NULL,
		    PRIMARY KEY (role_id, permission_id),
		    KEY ix_role_permission_permission (permission_id),
		    CONSTRAINT fk_role_permission_role FOREIGN KEY (role_id) REFERENCES role (id),
		    CONSTRAINT fk_role_permission_permission FOREIGN KEY (permission_id) REFERENCES permission (id)
		)
		    ENGINE=InnoDB
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}
