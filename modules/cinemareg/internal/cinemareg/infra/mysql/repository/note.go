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

func NewNoteRepository(ctx context.Context, client mysql.ClientContext) repo.NoteRepository {
	return &noteRepository{
		ctx:    ctx,
		client: client,
	}
}

type noteRepository struct {
	ctx    context.Context
	client mysql.ClientContext
}

func (r *noteRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *noteRepository) Store(note model.Note) error {
	_, err := r.client.ExecContext(r.ctx, "note.store", `
INSERT INTO note (id, movie_id, account_id, body, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE body = VALUES(body), updated_at = VALUES(updated_at)
`,
		dbuuid.From(note.ID()),
		dbuuid.From(note.MovieID()),
		dbuuid.From(note.AccountID()),
		note.Body(),
		note.CreatedAt(),
		note.UpdatedAt(),
	)
	return errors.WithStack(err)
}

func (r *noteRepository) FindByID(movieID, id uuid.UUID) (model.Note, error) {
	var row noteRow
	err := r.client.GetContext(r.ctx, "note.find-by-id", &row, `
SELECT id, movie_id, account_id, body, created_at, updated_at
FROM note WHERE movie_id = ? AND id = ? FOR UPDATE
`, dbuuid.From(movieID), dbuuid.From(id))
	if err != nil {
		return model.Note{}, errors.WithStack(
			sqlutil.NotFound(err, domain.ErrNoteNotFound),
		)
	}
	return model.NewNote(row.ID.UUID(), row.MovieID.UUID(), row.AccountID.UUID(), row.Body, row.CreatedAt, row.UpdatedAt), nil
}

func (r *noteRepository) Delete(movieID, id uuid.UUID) error {
	_, err := r.client.ExecContext(r.ctx, "note.delete", `DELETE FROM note WHERE movie_id = ? AND id = ?`,
		dbuuid.From(movieID), dbuuid.From(id))
	return errors.WithStack(err)
}

type noteRow struct {
	ID        dbuuid.UUID `db:"id"`
	MovieID   dbuuid.UUID `db:"movie_id"`
	AccountID dbuuid.UUID `db:"account_id"`
	Body      string      `db:"body"`
	CreatedAt time.Time   `db:"created_at"`
	UpdatedAt time.Time   `db:"updated_at"`
}
