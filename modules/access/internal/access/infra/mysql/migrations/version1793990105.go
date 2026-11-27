package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1793990105(client mysql.ClientContext) migrator.Migration {
	return &version1793990105{
		client: client,
	}
}

type version1793990105 struct {
	client mysql.ClientContext
}

func (v *version1793990105) Version() int64 {
	return 1793990105
}

func (v *version1793990105) Description() string {
	return "Seed product.view permission"
}

func (v *version1793990105) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "seed-product-view-permission", `
		INSERT INTO permission (id, resource, action)
		VALUES (UUID_TO_BIN('00000000-0000-7000-8000-000000000003'), 'product', 'view')
		ON DUPLICATE KEY UPDATE resource = VALUES(resource), action = VALUES(action)
	`)
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}
