package service

import (
	"context"
	"uuid"

	"github.com/pkg/errors"

	"access/internal/access/app"
	"access/internal/access/app/provider"
	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
	domainservice "access/internal/access/domain/service"
)

type GroupMembershipService struct {
	unitOfWork  UnitOfWork
	assignments repo.AssignmentRepository
	sources     repo.SourceRepository
	accounts    provider.AccountProvider
	access      *domainservice.AccessService
	dispatcher  domainservice.EventDispatcher
}

func NewGroupMembershipService(
	unitOfWork UnitOfWork,
	assignmentsRepo repo.AssignmentRepository,
	sourcesRepo repo.SourceRepository,
	accounts provider.AccountProvider,
	access *domainservice.AccessService,
	dispatcher domainservice.EventDispatcher,
) *GroupMembershipService {
	return &GroupMembershipService{
		unitOfWork:  unitOfWork,
		assignments: assignmentsRepo,
		sources:     sourcesRepo,
		accounts:    accounts,
		access:      access,
		dispatcher:  dispatcher,
	}
}

func (s *GroupMembershipService) GrantMemberRoles(ctx context.Context, groupID, accountID uuid.UUID) error {
	err := s.accounts.AssertExists(ctx, accountID)
	if errors.Is(err, app.ErrAccountNotFound) {
		return s.dispatchGrantFailed(ctx, groupID, accountID, err.Error())
	}
	if err != nil {
		return err
	}
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		group := model.Subject{
			Type: model.SubjectGroup,
			ID:   groupID,
		}
		roleIDs, err := s.assignments.RoleIDs(ctx, group)
		if err != nil {
			return err
		}
		sources := make([]model.Source, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			sources = append(sources, model.Source{AccountID: accountID, RoleID: roleID, GroupID: groupID})
		}
		if _, err := s.sources.Store(ctx, sources); err != nil {
			return err
		}
		return s.dispatcher.Dispatch(ctx, model.MemberRolesGranted{
			GroupID:   groupID,
			AccountID: accountID,
			RoleIDs:   roleIDs,
		})
	})
}

func (s *GroupMembershipService) RevokeMemberRoles(ctx context.Context, groupID, accountID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		roleIDs, err := s.sources.RemoveByGroupAndAccount(ctx, groupID, accountID)
		if err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		return s.dispatcher.Dispatch(ctx, model.MemberRolesRevoked{
			GroupID:   groupID,
			AccountID: accountID,
			RoleIDs:   roleIDs,
		})
	})
}

func (s *GroupMembershipService) RevokeGroupRoles(ctx context.Context, groupID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.access.RevokeAll(ctx, model.Subject{Type: model.SubjectGroup, ID: groupID})
	})
}

func (s *GroupMembershipService) dispatchGrantFailed(ctx context.Context, groupID, accountID uuid.UUID, reason string) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.dispatcher.Dispatch(ctx, model.MemberRolesGrantFailed{
			GroupID:   groupID,
			AccountID: accountID,
			Reason:    reason,
		})
	})
}
