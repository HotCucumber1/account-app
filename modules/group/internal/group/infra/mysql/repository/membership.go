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

	"group/internal/group/domain/repo"
)

func NewMembershipRepository(unitOfWork uow.UnitOfWork) repo.MembershipRepository {
	return &membershipRepository{
		unitOfWork: unitOfWork,
	}
}

type membershipRepository struct {
	unitOfWork uow.UnitOfWork
}

func (r *membershipRepository) Add(ctx context.Context, groupID, accountID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "membership.add", `
INSERT IGNORE INTO group_membership (group_id, account_id, created_at) VALUES (?, ?, ?)
`, dbuuid.From(groupID), dbuuid.From(accountID), time.Now().UTC())
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}

func (r *membershipRepository) Remove(ctx context.Context, groupID, accountID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, r.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		result, err := client.ExecContext(ctx, "membership.remove", `
DELETE FROM group_membership WHERE group_id = ? AND account_id = ?
`, dbuuid.From(groupID), dbuuid.From(accountID))
		if err != nil {
			return false, errors.WithStack(err)
		}
		affected, err := result.RowsAffected()
		return affected == 1, errors.WithStack(err)
	})
}

func (r *membershipRepository) RemoveAll(ctx context.Context, groupID uuid.UUID) error {
	return uowx.Exec(ctx, r.unitOfWork, func(client mysql.ClientContext) error {
		_, err := client.ExecContext(ctx, "membership.remove-all", `DELETE FROM group_membership WHERE group_id = ?`, dbuuid.From(groupID))
		return errors.WithStack(err)
	})
}
