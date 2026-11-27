package service

import (
	"context"
	"uuid"

	"access/internal/access/domain/model"
	"access/internal/access/domain/repo"
)

type GroupMembershipService struct {
	unitOfWork  UnitOfWork
	assignments repo.AssignmentRepository
	sources     repo.SourceRepository
}

func NewGroupMembershipService(
	unitOfWork UnitOfWork,
	assignments repo.AssignmentRepository,
	sources repo.SourceRepository,
) *GroupMembershipService {
	return &GroupMembershipService{
		unitOfWork:  unitOfWork,
		assignments: assignments,
		sources:     sources,
	}
}

func (s *GroupMembershipService) GrantMemberRoles(ctx context.Context, groupID, accountID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		group := model.Subject{
			Type: model.SubjectGroup,
			ID:   groupID,
		}
		roleIDs, err := s.assignments.RoleIDs(ctx, group)
		if err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			if _, err := s.sources.Store(ctx, accountID, roleID, groupID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *GroupMembershipService) RevokeMemberRoles(ctx context.Context, groupID, accountID uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.sources.RemoveByGroupAndAccount(ctx, groupID, accountID)
	})
}
