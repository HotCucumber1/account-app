package migrations

import (
	"context"

	"github.com/distributed-programming-2026/go-sdk/pkg/migrator"
	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"
)

func Version1795796141(client mysql.ClientContext) migrator.Migration {
	return &version1795796141{
		client: client,
	}
}

type version1795796141 struct {
	client mysql.ClientContext
}

func (v *version1795796141) Version() int64 {
	return 1795796141
}

func (v *version1795796141) Description() string {
	return "Create movie, note and watch_link tables"
}

func (v *version1795796141) Up(ctx context.Context) error {
	_, err := v.client.ExecContext(ctx, "create-movie-table", `
CREATE TABLE movie
(
    id          BINARY(16)                                      NOT NULL,
    account_id  BINARY(16)                                      NOT NULL,
    title       VARCHAR(255)                                    NOT NULL,
    orig_title  VARCHAR(255)                                    NULL,
    year        SMALLINT UNSIGNED                               NULL,
    genres      JSON                                            NULL,
    director    VARCHAR(255)                                    NULL,
    description TEXT                                            NULL,
    poster_url  VARCHAR(1024)                                   NULL,
    external_id VARCHAR(128)                                    NULL,
    status      ENUM ('planned','watching','watched','dropped') NOT NULL DEFAULT 'planned',
    rating      TINYINT UNSIGNED                                NULL,
    created_at  TIMESTAMP                                       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP                                       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_movie_account_external (account_id, external_id),
    KEY ix_movie_account_status (account_id, status),
    FULLTEXT KEY ft_movie_search (title, description)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	if err != nil {
		return errors.WithStack(err)
	}

	_, err = v.client.ExecContext(ctx, "create-note-table", `
CREATE TABLE note
(
    id         BINARY(16) NOT NULL,
    movie_id   BINARY(16) NOT NULL,
    account_id BINARY(16) NOT NULL,
    body       TEXT       NOT NULL,
    created_at TIMESTAMP  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP  NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY ix_note_movie (movie_id),
    FULLTEXT KEY ft_note_search (body)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	if err != nil {
		return errors.WithStack(err)
	}

	_, err = v.client.ExecContext(ctx, "create-watch-link-table", `
CREATE TABLE watch_link
(
    id         BINARY(16)                                      NOT NULL,
    movie_id   BINARY(16)                                      NOT NULL,
    account_id BINARY(16)                                      NOT NULL,
    url        VARCHAR(2048)                                   NOT NULL,
    kind       ENUM ('streaming','download','trailer','other') NOT NULL DEFAULT 'streaming',
    label      VARCHAR(255)                                    NULL,
    is_primary TINYINT(1)                                      NOT NULL DEFAULT 0,
    created_at TIMESTAMP                                       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY ix_watch_link_movie (movie_id)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE = utf8mb4_unicode_ci
`)
	return errors.WithStack(err)
}
