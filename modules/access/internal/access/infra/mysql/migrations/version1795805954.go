package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
)

func Version1795805954(client mysql.ClientContext) migrator.Migration {
	return &version1795805954{
		client: client,
	}
}

type version1795805954 struct {
	client mysql.ClientContext
}

func (v *version1795805954) Version() int64 {
	return 1795805954
}

func (v *version1795805954) Description() string {
	return "Seed all-access permission for platform.admin"
}

func (v *version1795805954) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "seed-all-access-permission", `
		INSERT INTO permission (id, resource, action)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000004'), '*', '*')
		ON DUPLICATE KEY UPDATE resource = VALUES(resource), action = VALUES(action)
	`)
	if err != nil {
		return err
	}
	_, err = v.client.ExecContext(ctx, "seed-platform-admin-all-access", `
		INSERT IGNORE INTO role_permission (role_id, permission_id)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000001'), UUID_TO_BIN('00000000-0000-7000-8000-000000000004'))
	`)
	return err
}
