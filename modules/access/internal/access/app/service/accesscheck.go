package service

import (
	"context"
	"uuid"

	appquery "access/internal/access/app/query"
	"access/internal/access/domain/model"
)

type AccessChecker struct {
	query appquery.AccessQueryService
}

func NewAccessChecker(query appquery.AccessQueryService) *AccessChecker {
	return &AccessChecker{
		query: query,
	}
}

func (c *AccessChecker) CheckAccess(
	ctx context.Context,
	accountID uuid.UUID,
	resource, action string,
) (bool, error) {
	user := model.Subject{Type: model.SubjectUser, ID: accountID}
	return c.query.HasPermission(ctx, user, resource, action)
}
