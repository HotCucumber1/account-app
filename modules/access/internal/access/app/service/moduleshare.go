package service

import (
	"context"
	"strings"
	"uuid"

	"github.com/pkg/errors"

	"access/internal/access/app"
	"access/internal/access/domain"
	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
	domainservice "access/internal/access/domain/service"
)

const maxGroupNameLength = 255

type ModuleShareService struct {
	unitOfWork UnitOfWork
	roles      repo.RoleRepository
	sources    repo.SourceRepository
	access     *domainservice.AccessService
	dispatcher domainservice.EventDispatcher
}

func NewModuleShareService(
	unitOfWork UnitOfWork,
	roles repo.RoleRepository,
	sources repo.SourceRepository,
	access *domainservice.AccessService,
	dispatcher domainservice.EventDispatcher,
) *ModuleShareService {
	return &ModuleShareService{
		unitOfWork: unitOfWork,
		roles:      roles,
		sources:    sources,
		access:     access,
		dispatcher: dispatcher,
	}
}

func (s *ModuleShareService) GrantModuleAccess(ctx context.Context, input app.StartModuleShareInput) (uuid.UUID, error) {
	groupName := strings.TrimSpace(input.GroupName)
	accountIDs := unique(input.AccountIDs)
	if groupName == "" || len(groupName) > maxGroupNameLength || len(accountIDs) == 0 {
		return uuid.Nil(), errors.WithStack(domain.ErrInvalidModuleShare)
	}

	groupID := uuid.NewV7()
	err := s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		_, err := s.roles.FindByID(ctx, input.RoleID)
		if err != nil {
			return err
		}
		return s.dispatcher.Dispatch(ctx, model.ModuleShareRequested{
			GroupID:    groupID,
			GroupName:  groupName,
			AccountIDs: accountIDs,
			RoleID:     input.RoleID,
		})
	})
	if err != nil {
		return uuid.Nil(), err
	}
	return groupID, nil
}

func (s *ModuleShareService) GrantToGroup(ctx context.Context, groupID, roleID uuid.UUID, accountIDs []uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		err := s.access.Grant(ctx, model.Subject{Type: model.SubjectGroup, ID: groupID}, roleID)
		if errors.Is(err, domain.ErrRoleNotFound) {
			return s.dispatcher.Dispatch(ctx, model.ModuleShareFailed{
				GroupID: groupID,
				RoleID:  roleID,
				Reason:  err.Error(),
			})
		}
		if err != nil {
			return err
		}
		for _, accountID := range accountIDs {
			if _, err := s.sources.Store(ctx, accountID, roleID, groupID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *ModuleShareService) RevokeGroup(ctx context.Context, groupID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.access.RevokeAll(ctx, model.Subject{Type: model.SubjectGroup, ID: groupID})
	})
}

func unique(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	result := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok || id == uuid.Nil() {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
