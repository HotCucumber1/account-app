package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990103(client mysql.ClientContext) migrator.Migration {
	return &version1793990103{
		client: client,
	}
}

type version1793990103 struct {
	client mysql.ClientContext
}

func (v *version1793990103) Version() int64 {
	return 1793990103
}

func (v *version1793990103) Description() string {
	return "Create role_assignment table"
}

func (v *version1793990103) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-role-assignment-table", `
		CREATE TABLE role_assignment (
		    subject_type VARCHAR(50) CHARACTER SET ascii NOT NULL,
		    subject_id BINARY(16) NOT NULL,
		    role_id BINARY(16) NOT NULL,
		    created_at DATETIME NOT NULL,
		    PRIMARY KEY (subject_type, subject_id, role_id),
		    KEY ix_role_assignment_role (role_id),
		    CONSTRAINT fk_role_assignment_role FOREIGN KEY (role_id) REFERENCES role (id)
		)
		    ENGINE=InnoDB
	`)
	return errors.WithStack(err)
}
