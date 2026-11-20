package service

import (
	"context"
	"uuid"

	"access/internal/access/app/provider"
	appquery "access/internal/access/app/query"
	"access/internal/access/domain/model"
)

type AccessChecker struct {
	query  appquery.AccessQueryService
	groups provider.GroupProvider
}

func NewAccessChecker(
	query appquery.AccessQueryService,
	groups provider.GroupProvider,
) *AccessChecker {
	return &AccessChecker{
		query:  query,
		groups: groups,
	}
}

func (c *AccessChecker) CheckAccess(
	ctx context.Context,
	accountID uuid.UUID,
	resource, action string,
) (bool, error) {
	user := model.Subject{Type: model.SubjectUser, ID: accountID}
	allowed, err := c.query.HasPermission(ctx, []model.Subject{user}, resource, action)
	if err != nil || allowed {
		return allowed, err
	}
	groupIDs, err := c.groups.GetAccountGroups(ctx, accountID)
	if err != nil || len(groupIDs) == 0 {
		return false, err
	}
	subjects := make([]model.Subject, 0, len(groupIDs))
	for _, groupID := range groupIDs {
		subjects = append(subjects, model.Subject{Type: model.SubjectGroup, ID: groupID})
	}
	return c.query.HasPermission(ctx, subjects, resource, action)
}
