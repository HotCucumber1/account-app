package query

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

	"group/internal/group/app"
	appquery "group/internal/group/app/query"
	"group/internal/group/domain"
)

const selectGroup = `SELECT id, name, created_at FROM user_group `

func NewGroupQueryService(unitOfWork uow.UnitOfWork) appquery.GroupQueryService {
	return &groupQueryService{
		unitOfWork: unitOfWork,
	}
}

type groupQueryService struct {
	unitOfWork uow.UnitOfWork
}

type groupRow struct {
	ID        dbuuid.UUID `db:"id"`
	Name      string      `db:"name"`
	CreatedAt time.Time   `db:"created_at"`
}

func (s *groupQueryService) ListGroups(ctx context.Context) ([]app.GroupData, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) ([]app.GroupData, error) {
		var rows []groupRow
		err := client.SelectContext(ctx, "group.list", &rows, selectGroup+`ORDER BY name`)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		groups := make([]app.GroupData, 0, len(rows))
		for _, row := range rows {
			groups = append(groups, toGroupData(row))
		}
		return groups, nil
	})
}

func (s *groupQueryService) GetGroup(ctx context.Context, id uuid.UUID) (app.GroupDetails, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (app.GroupDetails, error) {
		var row groupRow
		err := client.GetContext(ctx, "group.get", &row, selectGroup+`WHERE id = ?`, dbuuid.From(id))
		if err != nil {
			return app.GroupDetails{}, errors.WithStack(sqlutil.NotFound(err, domain.ErrGroupNotFound))
		}
		members, err := selectIDs(ctx, client, "group.members",
			`SELECT account_id FROM group_membership WHERE group_id = ? ORDER BY created_at, account_id`, id)
		if err != nil {
			return app.GroupDetails{}, err
		}
		return app.GroupDetails{GroupData: toGroupData(row), MemberIDs: members}, nil
	})
}

func (s *groupQueryService) GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	group, err := s.GetGroup(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return group.MemberIDs, nil
}

func (s *groupQueryService) GetAccountGroups(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) ([]uuid.UUID, error) {
		return selectIDs(ctx, client, "group.account-groups",
			`SELECT group_id FROM group_membership WHERE account_id = ? ORDER BY group_id`, accountID)
	})
}

func (s *groupQueryService) CheckMembership(ctx context.Context, groupID, accountID uuid.UUID) (bool, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var count int
		err := client.GetContext(ctx, "group.check-membership", &count,
			`SELECT COUNT(*) FROM group_membership WHERE group_id = ? AND account_id = ?`,
			dbuuid.From(groupID), dbuuid.From(accountID))
		return count > 0, errors.WithStack(err)
	})
}

func selectIDs(ctx context.Context, client mysql.ClientContext, queryID, query string, id uuid.UUID) ([]uuid.UUID, error) {
	var rows []dbuuid.UUID
	err := client.SelectContext(ctx, queryID, &rows, query, dbuuid.From(id))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.UUID())
	}
	return ids, nil
}

func toGroupData(row groupRow) app.GroupData {
	return app.GroupData{
		ID:        row.ID.UUID(),
		Name:      row.Name,
		CreatedAt: row.CreatedAt,
	}
}
