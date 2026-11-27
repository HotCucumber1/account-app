package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"

	"cinemareg/internal/cinemareg/domain"
	"cinemareg/internal/cinemareg/domain/model"
	"cinemareg/internal/cinemareg/domain/repo"
)

func NewWatchLinkRepository(ctx context.Context, client mysql.ClientContext) repo.WatchLinkRepository {
	return &watchLinkRepository{
		ctx:    ctx,
		client: client,
	}
}

type watchLinkRepository struct {
	ctx    context.Context
	client mysql.ClientContext
}

func (r *watchLinkRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *watchLinkRepository) Store(link model.WatchLink) error {
	_, err := r.client.ExecContext(r.ctx, "watch-link.store", `
INSERT INTO watch_link (id, movie_id, account_id, url, kind, label, is_primary, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    url = VALUES(url),
    kind = VALUES(kind),
    label = VALUES(label),
    is_primary = VALUES(is_primary)
`,
		dbuuid.From(link.ID()),
		dbuuid.From(link.MovieID()),
		dbuuid.From(link.AccountID()),
		link.URL(),
		string(link.Kind()),
		link.Label(),
		link.IsPrimary(),
		link.CreatedAt(),
	)
	return errors.WithStack(err)
}

func (r *watchLinkRepository) FindByID(movieID, id uuid.UUID) (model.WatchLink, error) {
	var row watchLinkRow
	err := r.client.GetContext(r.ctx, "watch-link.find-by-id", &row, `
SELECT id, movie_id, account_id, url, kind, label, is_primary, created_at
FROM watch_link WHERE movie_id = ? AND id = ? FOR UPDATE
`, dbuuid.From(movieID), dbuuid.From(id))
	if err != nil {
		return model.WatchLink{}, errors.WithStack(
			sqlutil.NotFound(err, domain.ErrWatchLinkNotFound),
		)
	}
	return model.NewWatchLink(
		row.ID.UUID(), row.MovieID.UUID(), row.AccountID.UUID(),
		row.URL, model.LinkKind(row.Kind), row.Label, row.IsPrimary, row.CreatedAt,
	), nil
}

func (r *watchLinkRepository) Delete(movieID, id uuid.UUID) error {
	_, err := r.client.ExecContext(r.ctx, "watch-link.delete", `DELETE FROM watch_link WHERE movie_id = ? AND id = ?`,
		dbuuid.From(movieID), dbuuid.From(id))
	return errors.WithStack(err)
}

func (r *watchLinkRepository) ClearPrimary(movieID uuid.UUID) error {
	_, err := r.client.ExecContext(r.ctx, "watch-link.clear-primary",
		`UPDATE watch_link SET is_primary = 0 WHERE movie_id = ? AND is_primary = 1`, dbuuid.From(movieID))
	return errors.WithStack(err)
}

type watchLinkRow struct {
	ID        dbuuid.UUID `db:"id"`
	MovieID   dbuuid.UUID `db:"movie_id"`
	AccountID dbuuid.UUID `db:"account_id"`
	URL       string      `db:"url"`
	Kind      string      `db:"kind"`
	Label     string      `db:"label"`
	IsPrimary bool        `db:"is_primary"`
	CreatedAt time.Time   `db:"created_at"`
}
