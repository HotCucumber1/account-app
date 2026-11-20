package internalapi

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	accessinternalapi "access/api/server/internalapi"
	"access/internal/access/app"
	appquery "access/internal/access/app/query"
	appservice "access/internal/access/app/service"
	"access/internal/access/domain"
	"access/internal/access/domain/model"
)

func ErrorCodes() []grpcx.ErrorCode {
	return []grpcx.ErrorCode{
		{Err: domain.ErrRoleNotFound, Code: codes.NotFound},
		{Err: domain.ErrAssignmentNotFound, Code: codes.NotFound},
		{Err: app.ErrGroupNotFound, Code: codes.NotFound},
		{Err: domain.ErrInvalidSubject, Code: codes.InvalidArgument},
	}
}

func NewHandler(
	service *appservice.AccessService,
	checker *appservice.AccessChecker,
	queryService appquery.AccessQueryService,
) accessinternalapi.AccessServiceServer {
	return &handler{
		service:      service,
		checker:      checker,
		queryService: queryService,
	}
}

type handler struct {
	service      *appservice.AccessService
	checker      *appservice.AccessChecker
	queryService appquery.AccessQueryService
	accessinternalapi.UnimplementedAccessServiceServer
}

func (h handler) CheckAccess(ctx context.Context, req *accessinternalapi.CheckAccessRequest) (*accessinternalapi.CheckAccessResponse, error) {
	accountID, err := grpcx.ParseUUID("AccountID", req.AccountID)
	if err != nil {
		return nil, err
	}
	if req.Resource == "" || req.Action == "" {
		return nil, status.Error(codes.InvalidArgument, "Resource and Action are required")
	}
	allowed, err := h.checker.CheckAccess(ctx, accountID, req.Resource, req.Action)
	if err != nil {
		return nil, err
	}
	return &accessinternalapi.CheckAccessResponse{Allowed: allowed}, nil
}

func (h handler) GrantRole(ctx context.Context, req *accessinternalapi.RoleAssignment) (*accessinternalapi.RoleAssignmentResponse, error) {
	input, err := toAssignmentInput(req)
	if err != nil {
		return nil, err
	}
	return &accessinternalapi.RoleAssignmentResponse{}, h.service.GrantRole(ctx, input)
}

func (h handler) RevokeRole(ctx context.Context, req *accessinternalapi.RoleAssignment) (*accessinternalapi.RoleAssignmentResponse, error) {
	input, err := toAssignmentInput(req)
	if err != nil {
		return nil, err
	}
	return &accessinternalapi.RoleAssignmentResponse{}, h.service.RevokeRole(ctx, input)
}

func (h handler) ListRoles(ctx context.Context, _ *accessinternalapi.ListRolesRequest) (*accessinternalapi.ListRolesResponse, error) {
	roles, err := h.queryService.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	return toRolesResponse(roles), nil
}

func (h handler) ListSubjectRoles(ctx context.Context, req *accessinternalapi.ListSubjectRolesRequest) (*accessinternalapi.ListRolesResponse, error) {
	subject, err := toSubject(req.SubjectType, req.SubjectID)
	if err != nil {
		return nil, err
	}
	roles, err := h.queryService.ListSubjectRoles(ctx, subject)
	if err != nil {
		return nil, err
	}
	return toRolesResponse(roles), nil
}

func toAssignmentInput(req *accessinternalapi.RoleAssignment) (app.AssignmentInput, error) {
	subject, err := toSubject(req.SubjectType, req.SubjectID)
	if err != nil {
		return app.AssignmentInput{}, err
	}
	roleID, err := grpcx.ParseUUID("RoleID", req.RoleID)
	if err != nil {
		return app.AssignmentInput{}, err
	}
	return app.AssignmentInput{Subject: subject, RoleID: roleID}, nil
}

func toSubject(subjectType accessinternalapi.SubjectType, value string) (model.Subject, error) {
	id, err := grpcx.ParseUUID("SubjectID", value)
	if err != nil {
		return model.Subject{}, err
	}
	switch subjectType {
	case accessinternalapi.SubjectType_SUBJECT_TYPE_USER:
		return model.NewSubject(model.SubjectUser, id)
	case accessinternalapi.SubjectType_SUBJECT_TYPE_GROUP:
		return model.NewSubject(model.SubjectGroup, id)
	default:
		return model.Subject{}, status.Error(codes.InvalidArgument, "SubjectType is required")
	}
}

func toRolesResponse(roles []app.RoleData) *accessinternalapi.ListRolesResponse {
	response := &accessinternalapi.ListRolesResponse{Roles: make([]*accessinternalapi.Role, 0, len(roles))}
	for _, role := range roles {
		permissions := make([]*accessinternalapi.Permission, 0, len(role.Permissions))
		for _, permission := range role.Permissions {
			permissions = append(permissions, &accessinternalapi.Permission{
				ID:       permission.ID.String(),
				Resource: permission.Resource,
				Action:   permission.Action,
			})
		}
		response.Roles = append(response.Roles, &accessinternalapi.Role{
			ID:          role.ID.String(),
			Name:        role.Name,
			Description: role.Description,
			Permissions: permissions,
		})
	}
	return response
}
