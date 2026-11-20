package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"group/internal/group/domain"
	"group/internal/group/domain/model"
	"group/internal/group/domain/repo"
)

func NewGroupRepository(unitOfWork uow.UnitOfWork) repo.GroupRepository {
	return &groupRepository{
		unitOfWork: unitOfWork,
	}
}

type groupRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *groupRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *groupRepository) Store(ctx context.Context, group model.Group) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "group.store", `
INSERT INTO user_group (id, name, created_at) VALUES (?, ?, ?)
`, dbuuid.From(group.ID()), group.Name(), group.CreatedAt())
		if sqlutil.IsDuplicateKey(err, "uq_user_group_name") {
			return errors.WithStack(domain.ErrGroupAlreadyExists)
		}
		return errors.WithStack(err)
	})
}

func (r *groupRepository) FindByID(ctx context.Context, id uuid.UUID) (model.Group, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (model.Group, error) {
		var row struct {
			ID        dbuuid.UUID `db:"id"`
			Name      string      `db:"name"`
			CreatedAt time.Time   `db:"created_at"`
		}
		err := client.GetContext(ctx, "group.find-by-id", &row, `
SELECT id, name, created_at FROM user_group WHERE id = ? FOR UPDATE
`, dbuuid.From(id))
		if err != nil {
			return model.Group{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrGroupNotFound))
		}
		return model.NewGroup(row.ID.UUID(), row.Name, row.CreatedAt), nil
	})
}

func (r *groupRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var count int
		err := client.GetContext(ctx, "group.exists-by-name", &count, `SELECT COUNT(*) FROM user_group WHERE name = ?`, name)
		return count > 0, errors.WithStack(err)
	})
}

func (r *groupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "group.delete", `DELETE FROM user_group WHERE id = ?`, dbuuid.From(id))
		return errors.WithStack(err)
	})
}
