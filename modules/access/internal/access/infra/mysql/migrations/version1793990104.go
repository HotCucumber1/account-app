package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990104(client mysql.ClientContext) migrator.Migration {
	return &version1793990104{
		client: client,
	}
}

type version1793990104 struct {
	client mysql.ClientContext
}

func (v *version1793990104) Version() int64 {
	return 1793990104
}

func (v *version1793990104) Description() string {
	return "Seed platform.admin role with access.* permission"
}

func (v *version1793990104) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "seed-platform-admin-role", `
		INSERT INTO role (id, name, description)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000001'), 'platform.admin', 'Platform administrator')
		ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description)
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	_, err = v.client.ExecContext(ctx, "seed-access-all-permission", `
		INSERT INTO permission (id, resource, action)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000002'), 'access', '*')
		ON DUPLICATE KEY UPDATE resource = VALUES(resource), action = VALUES(action)
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	_, err = v.client.ExecContext(ctx, "seed-platform-admin-permission", `
		INSERT IGNORE INTO role_permission (role_id, permission_id)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000001'), UUID_TO_BIN('00000000-0000-7000-8000-000000000002'))
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}
