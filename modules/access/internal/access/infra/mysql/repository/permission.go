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

func NewPermissionRepository(unitOfWork uow.UnitOfWork) repo.PermissionRepository {
	return &permissionRepository{
		unitOfWork: unitOfWork,
	}
}

type permissionRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *permissionRepository) NextID() uuid.UUID {
	return uuid.NewV7()
}

func (r *permissionRepository) Store(ctx context.Context, permission model.Permission) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "permission.store", `
INSERT INTO permission (id, resource, action) VALUES (?, ?, ?)
`, dbuuid.From(permission.ID()), permission.Resource(), permission.Action())
		if sqlutil.IsDuplicateKey(err, "uq_permission_resource_action") {
			return errors.WithStack(domain.ErrPermissionAlreadyExists)
		}
		return errors.WithStack(err)
	})
}

func (r *permissionRepository) FindByID(ctx context.Context, id uuid.UUID) (model.Permission, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (model.Permission, error) {
		var row struct {
			ID       dbuuid.UUID `db:"id"`
			Resource string      `db:"resource"`
			Action   string      `db:"action"`
		}
		err := client.GetContext(ctx, "permission.find-by-id", &row, `
SELECT id, resource, action FROM permission WHERE id = ?
`, dbuuid.From(id))
		if err != nil {
			return model.Permission{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrPermissionNotFound))
		}
		return model.NewPermission(row.ID.UUID(), row.Resource, row.Action), nil
	})
}

func (r *permissionRepository) Exists(ctx context.Context, resource, action string) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var count int
		err := client.GetContext(ctx, "permission.exists", &count,
			`SELECT COUNT(*) FROM permission WHERE resource = ? AND action = ?`, resource, action)
		return count > 0, errors.WithStack(err)
	})
}
