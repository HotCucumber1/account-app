package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
)

func Version1794641854(client mysql.ClientContext) migrator.Migration {
	return &version1794641854{client: client}
}

type version1794641854 struct {
	client mysql.ClientContext
}

func (v version1794641854) Version() int64 {
	return 1794641854
}

func (v version1794641854) Description() string {
	return "Create audit_event table"
}

func (v version1794641854) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-audit-event-table", `
CREATE TABLE IF NOT EXISTS audit_event (
    id CHAR(36) CHARACTER SET ascii NOT NULL PRIMARY KEY,
    event_type VARCHAR(128) NOT NULL,
    producer VARCHAR(64) NOT NULL,
    occurred_at DATETIME(3) NOT NULL,
    correlation_id VARCHAR(255) NOT NULL,
    payload JSON NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    INDEX idx_audit_event_type (event_type),
    INDEX idx_audit_event_occurred_at (occurred_at),
    INDEX idx_audit_event_correlation (correlation_id)
) ENGINE=InnoDB CHARACTER SET=utf8mb4 COLLATE=utf8mb4_unicode_ci
`)
	return err
}
