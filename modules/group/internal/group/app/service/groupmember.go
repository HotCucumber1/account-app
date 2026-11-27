package service

import (
	"context"
	"uuid"

	"github.com/pkg/errors"

	"group/internal/group/app"
	"group/internal/group/domain"
	"group/internal/group/domain/model"
	domainservice "group/internal/group/domain/service"
)

type GroupMemberService struct {
	unitOfWork UnitOfWork
	groups     *GroupService
	dispatcher domainservice.EventDispatcher
}

func NewGroupMemberService(unitOfWork UnitOfWork, groups *GroupService, dispatcher domainservice.EventDispatcher) *GroupMemberService {
	return &GroupMemberService{
		unitOfWork: unitOfWork,
		groups:     groups,
		dispatcher: dispatcher,
	}
}

func (s *GroupMemberService) CreateGroup(ctx context.Context, input app.ShareGroupInput) error {
	err := s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		err := s.groups.CreateGroupWithID(ctx, input.GroupID, input.Name)
		if err != nil {
			return err
		}
		err = s.groups.AddMembers(ctx, input.GroupID, input.AccountIDs)
		if err != nil {
			return err
		}
		return s.dispatcher.Dispatch(ctx, model.ModuleShareGroupCreated{
			GroupID:    input.GroupID,
			RoleID:     input.RoleID,
			AccountIDs: input.AccountIDs,
		})
	})
	if err == nil || !isLogicError(err) {
		return err
	}
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.dispatcher.Dispatch(ctx, model.ModuleShareGroupFailed{
			GroupID: input.GroupID,
			RoleID:  input.RoleID,
			Reason:  err.Error(),
		})
	})
}

func (s *GroupMemberService) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	err := s.groups.DeleteGroup(ctx, groupID)
	if errors.Is(err, domain.ErrGroupNotFound) {
		return nil
	}
	return err
}

func isLogicError(err error) bool {
	for _, businessErr := range []error{
		domain.ErrGroupAlreadyExists,
		domain.ErrInvalidGroup,
		domain.ErrGroupNotFound,
		app.ErrAccountNotFound,
	} {
		if errors.Is(err, businessErr) {
			return true
		}
	}
	return false
}
