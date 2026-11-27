package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
)

func Version1795203789(client mysql.ClientContext) migrator.Migration {
	return &version1795203789{client: client}
}

type version1795203789 struct {
	client mysql.ClientContext
}

func (v version1795203789) Version() int64 {
	return 1795203789
}

func (v version1795203789) Description() string {
	return "Create notification table"
}

func (v version1795203789) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-notification-table", `
CREATE TABLE IF NOT EXISTS notification (
    id CHAR(36) CHARACTER SET ascii NOT NULL PRIMARY KEY,
    recipient VARCHAR(320) NOT NULL,
    subject VARCHAR(255) NOT NULL,
    body LONGTEXT NOT NULL,
    status VARCHAR(16) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    sent_at DATETIME(3) NULL,
    failure LONGTEXT NOT NULL,
    INDEX idx_notification_status (status)
) ENGINE=InnoDB CHARACTER SET=utf8mb4 COLLATE=utf8mb4_unicode_ci
`)
	return err
}
