package service

import (
	"context"
	"uuid"

	"access/internal/access/app"
	"access/internal/access/app/provider"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

type AccessService struct {
	unitOfWork UnitOfWork
	groups     provider.GroupProvider
	service    *domainservice.AccessService
}

func NewAccessService(
	unitOfWork UnitOfWork,
	groups provider.GroupProvider,
	service *domainservice.AccessService,
) *AccessService {
	return &AccessService{
		unitOfWork: unitOfWork,
		groups:     groups,
		service:    service,
	}
}

func (s *AccessService) CreateRole(ctx context.Context, name, description string) (app.RoleData, error) {
	var role model.Role
	err := s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		var err error
		role, err = s.service.CreateRole(ctx, name, description)
		return err
	})
	if err != nil {
		return app.RoleData{}, err
	}
	return app.RoleData{
		ID:          role.ID(),
		Name:        role.Name(),
		Description: role.Description(),
		Permissions: []app.PermissionData{},
	}, nil
}

func (s *AccessService) CreatePermission(ctx context.Context, resource, action string) (app.PermissionData, error) {
	var permission model.Permission
	err := s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		var err error
		permission, err = s.service.CreatePermission(ctx, resource, action)
		return err
	})
	if err != nil {
		return app.PermissionData{}, err
	}
	return app.PermissionData{ID: permission.ID(), Resource: permission.Resource(), Action: permission.Action()}, nil
}

func (s *AccessService) AttachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.AttachPermission(ctx, roleID, permissionID)
	})
}

func (s *AccessService) DetachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.DetachPermission(ctx, roleID, permissionID)
	})
}

// TODO по свитч кейсу вызывать

func (s *AccessService) GrantRole(ctx context.Context, input app.AssignmentInput) error {
	if input.Subject.Type != model.SubjectGroup {
		return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
			return s.service.Grant(ctx, input.Subject, input.RoleID)
		})
	}
	memberIDs, err := s.groups.MemberIDs(ctx, input.Subject.ID)
	if err != nil {
		return err
	}
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.GrantToGroup(ctx, input.Subject, input.RoleID, memberIDs)
	})
}

func (s *AccessService) RevokeRole(ctx context.Context, input app.AssignmentInput) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.Revoke(ctx, input.Subject, input.RoleID)
	})
}
