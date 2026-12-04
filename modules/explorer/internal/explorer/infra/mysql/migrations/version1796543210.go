package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1796543210(client mysql.ClientContext) migrator.Migration {
	return &version1796543210{
		client: client,
	}
}

type version1796543210 struct {
	client mysql.ClientContext
}

func (v version1796543210) Version() int64 {
	return 1796543210
}

func (v version1796543210) Description() string {
	return "Create track, track_point and explored_cell tables"
}

func (v version1796543210) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-track-table", `
CREATE TABLE track
(
    id              BINARY(16)                         NOT NULL,
    account_id      BINARY(16)                         NOT NULL,
    status          ENUM ('active','completed')        NOT NULL DEFAULT 'active',
    started_at      TIMESTAMP                          NOT NULL,
    ended_at        TIMESTAMP                          NULL,
    distance_meters DOUBLE                             NOT NULL DEFAULT 0,
    point_count     INT                                NOT NULL DEFAULT 0,
    created_at      TIMESTAMP                          NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP                          NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY ix_track_account_status (account_id, status),
    KEY ix_track_account_started (account_id, started_at)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	if err != nil {
		return errors.WithStack(err)
	}

	_, err = v.client.ExecContext(ctx, "create-track-point-table", `
CREATE TABLE track_point
(
    id              BINARY(16)  NOT NULL,
    track_id        BINARY(16)  NOT NULL,
    account_id      BINARY(16)  NOT NULL,
    latitude        DOUBLE      NOT NULL,
    longitude       DOUBLE      NOT NULL,
    timestamp       TIMESTAMP   NOT NULL,
    accuracy_meters DOUBLE      NULL,
    explore_radius  DOUBLE      NOT NULL,
    created_at      TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY ix_track_point_track_timestamp (track_id, timestamp),
    KEY ix_track_point_account (account_id)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	if err != nil {
		return errors.WithStack(err)
	}

	_, err = v.client.ExecContext(ctx, "create-explored-cell-table", `
CREATE TABLE explored_cell
(
    account_id        BINARY(16) NOT NULL,
    cell_row          INT        NOT NULL,
    cell_col          INT        NOT NULL,
    first_visited_at  TIMESTAMP  NOT NULL,
    area_m2           DOUBLE     NOT NULL,
    PRIMARY KEY (account_id, cell_row, cell_col),
    KEY ix_explored_cell_account_visited (account_id, first_visited_at)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	return errors.WithStack(err)
}
