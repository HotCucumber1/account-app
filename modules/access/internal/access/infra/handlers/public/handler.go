package public

import (
	"context"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/pkg/errors"

	"access/api/server/publicapi"
	"access/internal/access/app"
	appquery "access/internal/access/app/query"
	appservice "access/internal/access/app/service"
	"access/internal/access/domain"
	"access/internal/access/domain/model"
)

func NewHandler(
	service *appservice.AccessService,
	moduleShare *appservice.ModuleShareService,
	queryService appquery.AccessQueryService,
) publicapi.StrictServerInterface {
	return &handler{
		service:      service,
		moduleShare:  moduleShare,
		queryService: queryService,
	}
}

type handler struct {
	service      *appservice.AccessService
	moduleShare  *appservice.ModuleShareService
	queryService appquery.AccessQueryService
}

func (h *handler) ListRoles(ctx context.Context, _ publicapi.ListRolesRequestObject) (publicapi.ListRolesResponseObject, error) {
	roles, err := h.queryService.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	return publicapi.ListRoles200JSONResponse(toRoles(roles)), nil
}

func (h *handler) CreateRole(ctx context.Context, req publicapi.CreateRoleRequestObject) (publicapi.CreateRoleResponseObject, error) {
	var description string
	if req.Body.Description != nil {
		description = *req.Body.Description
	}
	role, err := h.service.CreateRole(ctx, req.Body.Name, description)
	switch {
	case errors.Is(err, domain.ErrInvalidRole):
		return publicapi.CreateRole400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case errors.Is(err, domain.ErrRoleAlreadyExists):
		return publicapi.CreateRole409JSONResponse(errorResponse("role_already_exists", err)), nil
	case err != nil:
		return nil, err
	}
	return publicapi.CreateRole201JSONResponse{RoleJSONResponse: publicapi.RoleJSONResponse(toRole(role))}, nil
}

func (h *handler) AttachPermission(ctx context.Context, req publicapi.AttachPermissionRequestObject) (publicapi.AttachPermissionResponseObject, error) {
	err := h.service.AttachPermission(ctx, uuid.UUID(req.RoleID), uuid.UUID(req.PermissionID))
	if errors.Is(err, domain.ErrRoleNotFound) || errors.Is(err, domain.ErrPermissionNotFound) {
		return publicapi.AttachPermission404JSONResponse{ErrorJSONResponse: errorResponse("not_found", err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.AttachPermission204Response{}, nil
}

func (h *handler) DetachPermission(ctx context.Context, req publicapi.DetachPermissionRequestObject) (publicapi.DetachPermissionResponseObject, error) {
	err := h.service.DetachPermission(ctx, uuid.UUID(req.RoleID), uuid.UUID(req.PermissionID))
	if errors.Is(err, domain.ErrPermissionNotFound) {
		return publicapi.DetachPermission404JSONResponse{ErrorJSONResponse: errorResponse("not_found", err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.DetachPermission204Response{}, nil
}

func (h *handler) ListPermissions(ctx context.Context, _ publicapi.ListPermissionsRequestObject) (publicapi.ListPermissionsResponseObject, error) {
	permissions, err := h.queryService.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	response := make(publicapi.ListPermissions200JSONResponse, 0, len(permissions))
	for _, permission := range permissions {
		response = append(response, toPermission(permission))
	}
	return response, nil
}

func (h *handler) CreatePermission(ctx context.Context, req publicapi.CreatePermissionRequestObject) (publicapi.CreatePermissionResponseObject, error) {
	permission, err := h.service.CreatePermission(ctx, req.Body.Resource, req.Body.Action)
	switch {
	case errors.Is(err, domain.ErrInvalidPermission):
		return publicapi.CreatePermission400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case errors.Is(err, domain.ErrPermissionAlreadyExists):
		return publicapi.CreatePermission409JSONResponse(errorResponse("permission_already_exists", err)), nil
	case err != nil:
		return nil, err
	}
	return publicapi.CreatePermission201JSONResponse(toPermission(permission)), nil
}

func (h *handler) ListSubjectRoles(ctx context.Context, req publicapi.ListSubjectRolesRequestObject) (publicapi.ListSubjectRolesResponseObject, error) {
	subject := model.Subject{Type: model.SubjectType(req.SubjectType), ID: uuid.UUID(req.SubjectID)}
	roles, err := h.queryService.ListSubjectRoles(ctx, subject)
	if err != nil {
		return nil, err
	}
	return publicapi.ListSubjectRoles200JSONResponse(toRoles(roles)), nil
}

func (h *handler) GrantRole(ctx context.Context, req publicapi.GrantRoleRequestObject) (publicapi.GrantRoleResponseObject, error) {
	err := h.service.GrantRole(ctx, app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectType(req.SubjectType), ID: uuid.UUID(req.SubjectID)},
		RoleID:  uuid.UUID(req.RoleID),
	})
	if errors.Is(err, domain.ErrRoleNotFound) || errors.Is(err, app.ErrGroupNotFound) {
		return publicapi.GrantRole404JSONResponse{ErrorJSONResponse: errorResponse("not_found", err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.GrantRole204Response{}, nil
}

func (h *handler) RevokeRole(ctx context.Context, req publicapi.RevokeRoleRequestObject) (publicapi.RevokeRoleResponseObject, error) {
	err := h.service.RevokeRole(ctx, app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectType(req.SubjectType), ID: uuid.UUID(req.SubjectID)},
		RoleID:  uuid.UUID(req.RoleID),
	})
	if errors.Is(err, domain.ErrAssignmentNotFound) {
		return publicapi.RevokeRole404JSONResponse{ErrorJSONResponse: errorResponse("not_found", err)}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.RevokeRole204Response{}, nil
}

func (h *handler) StartModuleShare(ctx context.Context, req publicapi.StartModuleShareRequestObject) (publicapi.StartModuleShareResponseObject, error) {
	accountIDs := make([]uuid.UUID, 0, len(req.Body.AccountIds))
	for _, id := range req.Body.AccountIds {
		accountIDs = append(accountIDs, uuid.UUID(id))
	}
	groupID, err := h.moduleShare.GrantModuleAccess(ctx, app.StartModuleShareInput{
		GroupName:  req.Body.GroupName,
		AccountIDs: accountIDs,
		RoleID:     uuid.UUID(req.Body.RoleId),
	})
	switch {
	case errors.Is(err, domain.ErrInvalidModuleShare):
		return publicapi.StartModuleShare400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case errors.Is(err, domain.ErrRoleNotFound):
		return publicapi.StartModuleShare404JSONResponse(errorResponse("role_not_found", err)), nil
	case err != nil:
		return nil, err
	}
	return publicapi.StartModuleShare202JSONResponse{GroupId: openapitypes.UUID(groupID)}, nil
}

func toRoles(roles []app.RoleData) []publicapi.Role {
	response := make([]publicapi.Role, 0, len(roles))
	for _, role := range roles {
		response = append(response, toRole(role))
	}
	return response
}

func toRole(role app.RoleData) publicapi.Role {
	permissions := make([]publicapi.Permission, 0, len(role.Permissions))
	for _, permission := range role.Permissions {
		permissions = append(permissions, toPermission(permission))
	}
	return publicapi.Role{
		Id:          openapitypes.UUID(role.ID),
		Name:        role.Name,
		Description: role.Description,
		Permissions: permissions,
	}
}

func toPermission(permission app.PermissionData) publicapi.Permission {
	return publicapi.Permission{
		Id:       openapitypes.UUID(permission.ID),
		Resource: permission.Resource,
		Action:   permission.Action,
	}
}

func errorResponse(code string, err error) publicapi.ErrorJSONResponse {
	return publicapi.ErrorJSONResponse{
		Code:    code,
		Message: errors.Cause(err).Error(),
	}
}
