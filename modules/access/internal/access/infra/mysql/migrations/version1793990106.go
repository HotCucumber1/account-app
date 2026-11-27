package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990106(client mysql.ClientContext) migrator.Migration {
	return &version1793990106{
		client: client,
	}
}

type version1793990106 struct {
	client mysql.ClientContext
}

func (v *version1793990106) Version() int64 {
	return 1793990106
}

func (v *version1793990106) Description() string {
	return "Create role_assignment_source table and backfill direct user assignments"
}

func (v *version1793990106) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-role-assignment-source-table", `
		CREATE TABLE role_assignment_source (
		    account_id BINARY(16) NOT NULL,
		    role_id BINARY(16) NOT NULL,
		    group_id BINARY(16) NOT NULL,
		    created_at DATETIME NOT NULL,
		    PRIMARY KEY (account_id, role_id, group_id),
		    KEY ix_role_assignment_source_group (group_id, role_id),
		    CONSTRAINT fk_role_assignment_source_role FOREIGN KEY (role_id) REFERENCES role (id)
		)
		    ENGINE=InnoDB
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	_, err = v.client.ExecContext(ctx, "backfill-direct-role-assignment-sources", `
		INSERT IGNORE INTO role_assignment_source (account_id, role_id, group_id, created_at)
		SELECT subject_id, role_id, UNHEX(REPEAT('0', 32)), created_at
		FROM role_assignment
		WHERE subject_type = 'user'
	`)
	return errors.WithStack(err)
}
