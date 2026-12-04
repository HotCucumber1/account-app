package service

import (
	"context"
	"strings"
	"uuid"

	"github.com/pkg/errors"

	"access/internal/access/domain"
	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
)

const maxNameLength = 255

type EventDispatcher interface {
	Dispatch(ctx context.Context, event model.Event) error
}

type AccessService struct {
	rolesRepo       repo.RoleRepository
	permissionsRepo repo.PermissionRepository
	assignmentsRepo repo.AssignmentRepository
	sourcesRepo     repo.SourceRepository
	dispatcher      EventDispatcher
}

func NewAccessService(
	roles repo.RoleRepository,
	permissions repo.PermissionRepository,
	assignments repo.AssignmentRepository,
	sources repo.SourceRepository,
	dispatcher EventDispatcher,
) *AccessService {
	return &AccessService{
		rolesRepo:       roles,
		permissionsRepo: permissions,
		assignmentsRepo: assignments,
		sourcesRepo:     sources,
		dispatcher:      dispatcher,
	}
}

func (s *AccessService) CreateRole(ctx context.Context, name, description string) (model.Role, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if !validName(name) || len(description) > maxNameLength {
		return model.Role{}, errors.WithStack(domain.ErrInvalidRole)
	}
	exists, err := s.rolesRepo.ExistsByName(ctx, name)
	if err != nil {
		return model.Role{}, err
	}
	if exists {
		return model.Role{}, errors.WithStack(domain.ErrRoleAlreadyExists)
	}
	role := model.NewRole(s.rolesRepo.NextID(), name, description)
	return role, s.rolesRepo.Store(ctx, role)
}

func (s *AccessService) CreatePermission(ctx context.Context, resource, action string) (model.Permission, error) {
	resource = strings.TrimSpace(resource)
	action = strings.TrimSpace(action)
	if !validName(resource) || !validName(action) {
		return model.Permission{}, errors.WithStack(domain.ErrInvalidPermission)
	}
	exists, err := s.permissionsRepo.Exists(ctx, resource, action)
	if err != nil {
		return model.Permission{}, err
	}
	if exists {
		return model.Permission{}, errors.WithStack(domain.ErrPermissionAlreadyExists)
	}
	permission := model.NewPermission(s.permissionsRepo.NextID(), resource, action)
	err = s.permissionsRepo.Store(ctx, permission)
	return permission, err
}

func (s *AccessService) AttachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_, err := s.rolesRepo.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	_, err = s.permissionsRepo.FindByID(ctx, permissionID)
	if err != nil {
		return err
	}
	return s.rolesRepo.AttachPermission(ctx, roleID, permissionID)
}

func (s *AccessService) DetachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	detached, err := s.rolesRepo.DetachPermission(ctx, roleID, permissionID)
	if err != nil {
		return err
	}
	if !detached {
		return errors.WithStack(domain.ErrPermissionNotFound)
	}
	return nil
}

func (s *AccessService) Grant(ctx context.Context, subject model.Subject, roleID uuid.UUID) error {
	_, err := s.rolesRepo.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	added, err := s.addAssignment(ctx, subject, roleID)
	if err != nil || !added {
		return err
	}
	return s.dispatcher.Dispatch(ctx, model.RoleGranted{Subject: subject, RoleID: roleID})
}

func (s *AccessService) GrantToGroup(ctx context.Context, subject model.Subject, roleID uuid.UUID, accountIDs []uuid.UUID) error {
	_, err := s.rolesRepo.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	added, err := s.assignmentsRepo.Add(ctx, subject, roleID)
	if err != nil {
		return err
	}
	sources := make([]model.Source, 0, len(accountIDs))
	for _, accountID := range accountIDs {
		sources = append(sources, model.Source{AccountID: accountID, RoleID: roleID, GroupID: subject.ID})
	}
	if _, err := s.sourcesRepo.Store(ctx, sources); err != nil {
		return err
	}
	if !added {
		return nil
	}
	return s.dispatcher.Dispatch(ctx, model.RoleGranted{Subject: subject, RoleID: roleID})
}

func (s *AccessService) Revoke(ctx context.Context, subject model.Subject, roleID uuid.UUID) error {
	removed, err := s.removeAssignment(ctx, subject, roleID)
	if err != nil {
		return err
	}
	if !removed {
		return errors.WithStack(domain.ErrAssignmentNotFound)
	}
	return s.dispatcher.Dispatch(ctx, model.RoleRevoked{Subject: subject, RoleID: roleID})
}

func (s *AccessService) RevokeAll(ctx context.Context, subject model.Subject) error {
	roleIDs, err := s.subjectRoleIDs(ctx, subject)
	if err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		err = s.Revoke(ctx, subject, roleID)
		if err != nil && !errors.Is(err, domain.ErrAssignmentNotFound) {
			return err
		}
	}
	if subject.Type == model.SubjectGroup {
		return s.sourcesRepo.RemoveByGroup(ctx, subject.ID)
	}
	return nil
}

func (s *AccessService) addAssignment(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	if subject.Type == model.SubjectUser {
		return s.sourcesRepo.Store(ctx, []model.Source{{
			AccountID: subject.ID,
			RoleID:    roleID,
			GroupID:   model.DirectSourceGroupID,
		}})
	}
	return s.assignmentsRepo.Add(ctx, subject, roleID)
}

func (s *AccessService) removeAssignment(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	if subject.Type == model.SubjectUser {
		return s.sourcesRepo.Remove(ctx, subject.ID, roleID, model.DirectSourceGroupID)
	}
	if err := s.sourcesRepo.RemoveByGroupAndRole(ctx, subject.ID, roleID); err != nil {
		return false, err
	}
	return s.assignmentsRepo.Remove(ctx, subject, roleID)
}

func (s *AccessService) subjectRoleIDs(ctx context.Context, subject model.Subject) ([]uuid.UUID, error) {
	if subject.Type == model.SubjectUser {
		return s.sourcesRepo.RoleIDs(ctx, subject.ID)
	}
	return s.assignmentsRepo.RoleIDs(ctx, subject)
}

func validName(value string) bool {
	return value != "" && len(value) <= maxNameLength
}
