package repository

import (
	"context"
	"strings"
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

func NewSourceRepository(unitOfWork uow.UnitOfWork) repo.SourceRepository {
	return &sourceRepository{
		unitOfWork: unitOfWork,
	}
}

type sourceRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *sourceRepository) Store(ctx context.Context, sources []model.Source) (bool, error) {
	if len(sources) == 0 {
		return false, nil
	}
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		const rowPlaceholder = "(?, ?, ?, ?)"
		placeholders := make([]string, len(sources))
		args := make([]any, 0, len(sources)*4)
		now := time.Now().UTC()
		for i, source := range sources {
			placeholders[i] = rowPlaceholder
			args = append(args,
				dbuuid.From(source.AccountID),
				dbuuid.From(source.RoleID),
				dbuuid.From(source.GroupID),
				now,
			)
		}
		query := `INSERT IGNORE INTO role_assignment_source (account_id, role_id, group_id, created_at) VALUES ` +
			strings.Join(placeholders, ", ")
		result, err := client.ExecContext(ctx, "source.add", query, args...)
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected > 0, errors.WithStack(err)
	})
}

func (r *sourceRepository) Remove(ctx context.Context, accountID, roleID, groupID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "source.remove", `
			DELETE FROM role_assignment_source 
			WHERE account_id = ? AND role_id = ? AND group_id = ?
		`, dbuuid.From(accountID), dbuuid.From(roleID), dbuuid.From(groupID))
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}

func (r *sourceRepository) RemoveByGroupAndAccount(ctx context.Context, groupID, accountID uuid.UUID) ([]uuid.UUID, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) ([]uuid.UUID, error) {
		var rows []dbuuid.UUID
		err := client.SelectContext(ctx, "source.role-ids-by-group-and-account", &rows, `
			SELECT role_id FROM role_assignment_source WHERE group_id = ? AND account_id = ? FOR UPDATE
		`, dbuuid.From(groupID), dbuuid.From(accountID))
		if err != nil {
			return nil, errors.WithStack(err)
		}
		roleIDs := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			roleIDs = append(roleIDs, row.UUID())
		}
		if len(roleIDs) == 0 {
			return roleIDs, nil
		}
		_, err = client.ExecContext(ctx, "source.remove-by-group-and-account", `
			DELETE FROM role_assignment_source WHERE group_id = ? AND account_id = ?
		`, dbuuid.From(groupID), dbuuid.From(accountID))
		if err != nil {
			return nil, errors.WithStack(err)
		}
		return roleIDs, nil
	})
}

func (r *sourceRepository) RemoveByGroupAndRole(ctx context.Context, groupID, roleID uuid.UUID) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "source.remove-by-group-and-role", `
			DELETE FROM role_assignment_source WHERE group_id = ? AND role_id = ?
		`, dbuuid.From(groupID), dbuuid.From(roleID))
		return errors.WithStack(err)
	})
}

func (r *sourceRepository) RemoveByGroup(ctx context.Context, groupID uuid.UUID) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "source.remove-by-group", `
			DELETE FROM role_assignment_source WHERE group_id = ?
		`, dbuuid.From(groupID))
		return errors.WithStack(err)
	})
}

func (r *sourceRepository) RoleIDs(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) ([]uuid.UUID, error) {
		var rows []dbuuid.UUID
		err := client.SelectContext(ctx, "source.role-ids", &rows, `
			SELECT DISTINCT role_id FROM role_assignment_source WHERE account_id = ? FOR UPDATE
		`, dbuuid.From(accountID))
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
