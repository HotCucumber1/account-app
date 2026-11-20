package service

import (
	"context"
	"uuid"

	"github.com/pkg/errors"

	"group/internal/group/app"
	"group/internal/group/app/provider"
	"group/internal/group/domain/model"
	domainservice "group/internal/group/domain/service"
)

type GroupService struct {
	unitOfWork UnitOfWork
	accounts   provider.AccountProvider
	service    *domainservice.GroupService
}

func NewGroupService(unitOfWork UnitOfWork, accounts provider.AccountProvider, service *domainservice.GroupService) *GroupService {
	return &GroupService{
		unitOfWork: unitOfWork,
		accounts:   accounts,
		service:    service,
	}
}

func (s *GroupService) CreateGroup(ctx context.Context, name string) (app.GroupData, error) {
	var group model.Group
	err := s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		var err error
		group, err = s.service.Create(ctx, name)
		return err
	})
	if err != nil {
		return app.GroupData{}, err
	}
	return toGroupData(group), nil
}

func (s *GroupService) CreateGroupWithID(ctx context.Context, id uuid.UUID, name string) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		_, err := s.service.CreateWithID(ctx, id, name)
		return err
	})
}

func (s *GroupService) DeleteGroup(ctx context.Context, id uuid.UUID) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.Delete(ctx, id)
	})
}

func (s *GroupService) AddMembers(ctx context.Context, groupID uuid.UUID, accountIDs []uuid.UUID) error {
	for _, accountID := range accountIDs {
		err := s.accounts.AssertExists(ctx, accountID)
		if err != nil {
			return errors.Wrapf(err, "account %s", accountID)
		}
	}
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.AddMembers(ctx, groupID, accountIDs)
	})
}

func (s *GroupService) RemoveMember(ctx context.Context, input app.MemberInput) error {
	return s.unitOfWork.Execute(ctx, func(ctx context.Context) error {
		return s.service.RemoveMember(ctx, input.GroupID, input.AccountID)
	})
}

func toGroupData(group model.Group) app.GroupData {
	return app.GroupData{
		ID:        group.ID(),
		Name:      group.Name(),
		CreatedAt: group.CreatedAt(),
	}
}
