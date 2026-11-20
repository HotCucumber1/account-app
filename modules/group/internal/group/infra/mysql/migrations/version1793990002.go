package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990002(client mysql.ClientContext) migrator.Migration {
	return &version1793990002{
		client: client,
	}
}

type version1793990002 struct {
	client mysql.ClientContext
}

func (v *version1793990002) Version() int64 {
	return 1793990002
}

func (v *version1793990002) Description() string {
	return "Create group_membership table"
}

func (v *version1793990002) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-group-membership-table", `
		CREATE TABLE group_membership (
		    group_id BINARY(16) NOT NULL,
		    account_id BINARY(16) NOT NULL,
		    created_at DATETIME NOT NULL,
		    PRIMARY KEY (group_id, account_id),
		    KEY ix_group_membership_account (account_id)
		)
		    ENGINE=InnoDB
	`)
	return errors.WithStack(err)
}
