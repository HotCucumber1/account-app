package query

import (
	"context"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/mysql"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"
	"github.com/pkg/errors"

	"github.com/distributed-programming-2026/lib/common/dbuuid"
	"github.com/distributed-programming-2026/lib/common/sqlutil"
	"github.com/distributed-programming-2026/lib/common/uowx"

	"access/internal/access/app"
	appquery "access/internal/access/app/query"
	"access/internal/access/domain/model"
)

func NewAccessQueryService(unitOfWork uow.UnitOfWork) appquery.AccessQueryService {
	return &accessQueryService{
		unitOfWork: unitOfWork,
	}
}

type accessQueryService struct {
	unitOfWork uow.UnitOfWork
}

type roleRow struct {
	ID          dbuuid.UUID `db:"id"`
	Name        string      `db:"name"`
	Description string      `db:"description"`
}

type rolePermissionRow struct {
	RoleID   dbuuid.UUID `db:"role_id"`
	ID       dbuuid.UUID `db:"id"`
	Resource string      `db:"resource"`
	Action   string      `db:"action"`
}

func (s *accessQueryService) ListRoles(ctx context.Context) ([]app.RoleData, error) {
	return s.roles(ctx, "role.list", `SELECT id, name, description FROM role ORDER BY name`)
}

func (s *accessQueryService) ListSubjectRoles(ctx context.Context, subject model.Subject) ([]app.RoleData, error) {
	if subject.Type == model.SubjectUser {
		return s.roles(ctx, "role.list-by-account", `
			SELECT 
			    r.id, 
			    r.name,
			    r.description 
			FROM 
			    role r
				INNER JOIN role_assignment_source ras ON ras.role_id = r.id
			WHERE 
			    ras.account_id = ?
			ORDER BY r.name
		`, dbuuid.From(subject.ID))
	}
	return s.roles(ctx, "role.list-by-subject", `
			SELECT 
			    r.id,
			    r.name, 
			    r.description 
			FROM
			    role r
				INNER JOIN role_assignment ra ON ra.role_id = r.id
			WHERE 
			    ra.subject_type = ? AND ra.subject_id = ?
			ORDER BY r.name
		`,
		string(subject.Type),
		dbuuid.From(subject.ID),
	)
}

func (s *accessQueryService) ListPermissions(ctx context.Context) ([]app.PermissionData, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) ([]app.PermissionData, error) {
		var rows []rolePermissionRow
		err := client.SelectContext(ctx, "permission.list", &rows,
			`SELECT id, resource, action FROM permission ORDER BY resource, action`)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		permissions := make([]app.PermissionData, 0, len(rows))
		for _, row := range rows {
			permissions = append(permissions, toPermissionData(row))
		}
		return permissions, nil
	})
}

func (s *accessQueryService) HasPermission(ctx context.Context, subject model.Subject, resource, action string) (bool, error) {
	if subject.Type == model.SubjectUser {
		return s.hasUserPermission(ctx, subject.ID, resource, action)
	}
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var allowed bool
		err := client.GetContext(ctx, "access.has-group-permission", &allowed, `
			SELECT EXISTS(
    			SELECT 1 FROM role_assignment ra
    			INNER JOIN role_permission rp ON rp.role_id = ra.role_id
    			INNER JOIN permission p ON p.id = rp.permission_id
    			WHERE p.resource IN (?, ?) AND p.action IN (?, ?)
       			  AND ra.subject_type = ? AND ra.subject_id = ?
			)`,
			resource, model.WildcardResource, action, model.WildcardAction,
			string(subject.Type), dbuuid.From(subject.ID),
		)
		return allowed, errors.WithStack(err)
	})
}

func (s *accessQueryService) hasUserPermission(ctx context.Context, accountID uuid.UUID, resource, action string) (bool, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) (bool, error) {
		var allowed bool
		err := client.GetContext(ctx, "access.has-user-permission", &allowed, `
			SELECT EXISTS(
    			SELECT 1 FROM role_assignment_source ras
    			INNER JOIN role_permission rp ON rp.role_id = ras.role_id
    			INNER JOIN permission p ON p.id = rp.permission_id
    			WHERE p.resource IN (?, ?) AND p.action IN (?, ?)
       			  AND ras.account_id = ?
			)`,
			resource,
			model.WildcardResource,
			action,
			model.WildcardAction,
			dbuuid.From(accountID),
		)
		return allowed, errors.WithStack(err)
	})
}

func (s *accessQueryService) roles(ctx context.Context, queryID, query string, args ...any) ([]app.RoleData, error) {
	return uowx.Query(ctx, s.unitOfWork, func(client mysql.ClientContext) ([]app.RoleData, error) {
		var rows []roleRow
		err := client.SelectContext(ctx, queryID, &rows, query, args...)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		if len(rows) == 0 {
			return []app.RoleData{}, nil
		}
		roleIDs := make([]any, 0, len(rows))
		for _, row := range rows {
			roleIDs = append(roleIDs, row.ID)
		}
		var permissionRows []rolePermissionRow
		err = client.SelectContext(ctx, queryID+".permissions", &permissionRows, `
			SELECT rp.role_id, p.id, p.resource, p.action FROM role_permission rp
			JOIN permission p ON p.id = rp.permission_id
			WHERE rp.role_id IN (`+sqlutil.Placeholders(len(roleIDs))+`)
			ORDER BY p.resource, p.action
		`, roleIDs...)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		permissions := make(map[uuid.UUID][]app.PermissionData, len(rows))
		for _, row := range permissionRows {
			permissions[row.RoleID.UUID()] = append(permissions[row.RoleID.UUID()], toPermissionData(row))
		}
		roles := make([]app.RoleData, 0, len(rows))
		for _, row := range rows {
			rolePermissions := permissions[row.ID.UUID()]
			if rolePermissions == nil {
				rolePermissions = []app.PermissionData{}
			}
			roles = append(roles, app.RoleData{
				ID:          row.ID.UUID(),
				Name:        row.Name,
				Description: row.Description,
				Permissions: rolePermissions,
			})
		}
		return roles, nil
	})
}

func toPermissionData(row rolePermissionRow) app.PermissionData {
	return app.PermissionData{
		ID:       row.ID.UUID(),
		Resource: row.Resource,
		Action:   row.Action,
	}
}
