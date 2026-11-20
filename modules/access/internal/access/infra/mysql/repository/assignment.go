package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
)

func NewAssignmentRepository(unitOfWork uow.UnitOfWork) repo.AssignmentRepository {
	return &assignmentRepository{
		unitOfWork: unitOfWork,
	}
}

type assignmentRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *assignmentRepository) Add(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "assignment.add", `
			INSERT IGNORE INTO role_assignment (subject_type, subject_id, role_id, created_at) VALUES (?, ?, ?, ?)
			`,
			string(subject.Type),
			dbuuid.From(subject.ID),
			dbuuid.From(roleID),
			time.Now().UTC(),
		)
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}

func (r *assignmentRepository) Remove(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "assignment.remove", `
DELETE FROM role_assignment WHERE subject_type = ? AND subject_id = ? AND role_id = ?
`, string(subject.Type), dbuuid.From(subject.ID), dbuuid.From(roleID))
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}

func (r *assignmentRepository) RoleIDs(ctx context.Context, subject model.Subject) ([]uuid.UUID, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) ([]uuid.UUID, error) {
		var rows []dbuuid.UUID
		err := client.SelectContext(ctx, "assignment.role-ids", &rows, `
SELECT role_id FROM role_assignment WHERE subject_type = ? AND subject_id = ? FOR UPDATE
`, string(subject.Type), dbuuid.From(subject.ID))
		if err != nil {
			return nil, errors.WithStack(err)
		}
		roleIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			roleIDs = append(roleIDs, row.UUID())
		}
		return roleIDs, nil
	})
}
