package repository

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"access/internal/access/domain"
	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
)

func NewRoleRepository(unitOfWork uow.UnitOfWork) repo.RoleRepository {
	return &roleRepository{
		unitOfWork: unitOfWork,
	}
}

type roleRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *roleRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *roleRepository) Store(ctx context.Context, role model.Role) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "role.store", `
INSERT INTO role (id, name, description) VALUES (?, ?, ?)
`, dbuuid.From(role.ID()), role.Name(), role.Description())
		if sqlutil.IsDuplicateKey(err, "uq_role_name") {
			return errors.WithStack(domain.ErrRoleAlreadyExists)
		}
		return errors.WithStack(err)
	})
}

func (r *roleRepository) FindByID(ctx context.Context, id uuid.UUID) (model.Role, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (model.Role, error) {
		var row struct {
			ID          dbuuid.UUID `db:"id"`
			Name        string      `db:"name"`
			Description string      `db:"description"`
		}
		err := client.GetContext(ctx, "role.find-by-id", &row, `
SELECT id, name, description FROM role WHERE id = ? FOR SHARE
`, dbuuid.From(id))
		if err != nil {
			return model.Role{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrRoleNotFound))
		}
		return model.NewRole(row.ID.UUID(), row.Name, row.Description), nil
	})
}

func (r *roleRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var count int
		err := client.GetContext(ctx, "role.exists-by-name", &count, `SELECT COUNT(*) FROM role WHERE name = ?`, name)
		return count > 0, errors.WithStack(err)
	})
}

func (r *roleRepository) AttachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "role.attach-permission", `
INSERT IGNORE INTO role_permission (role_id, permission_id) VALUES (?, ?)
`, dbuuid.From(roleID), dbuuid.From(permissionID))
		return errors.WithStack(err)
	})
}

func (r *roleRepository) DetachPermission(ctx context.Context, roleID, permissionID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "role.detach-permission", `
DELETE FROM role_permission WHERE role_id = ? AND permission_id = ?
`, dbuuid.From(roleID), dbuuid.From(permissionID))
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}
