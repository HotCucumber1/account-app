package query

import (
	"context"

	"access/internal/access/app"
	"access/internal/access/domain/model"
)

// TODO лучше убрать QueryService

type AccessQueryService interface {
	ListRoles(ctx context.Context) ([]app.RoleData, error)
	ListPermissions(ctx context.Context) ([]app.PermissionData, error)
	ListSubjectRoles(ctx context.Context, subject model.Subject) ([]app.RoleData, error)
	HasPermission(ctx context.Context, subject model.Subject, resource, action string) (bool, error)
}
