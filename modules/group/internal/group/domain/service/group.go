package service

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/pkg/errors"

	"group/internal/group/domain"
	"group/internal/group/domain/model"
	"group/internal/group/domain/repo"
)

const maxNameLength = 255

type GroupService struct {
	groups      repo.GroupRepository
	memberships repo.MembershipRepository
	dispatcher  EventDispatcher
}

func NewGroupService(
	groups repo.GroupRepository,
	memberships repo.MembershipRepository,
	dispatcher EventDispatcher,
) *GroupService {
	return &GroupService{
		groups:      groups,
		memberships: memberships,
		dispatcher:  dispatcher,
	}
}

func (s *GroupService) Create(ctx context.Context, name string) (model.Group, error) {
	return s.CreateWithID(ctx, s.groups.NextID(), name)
}

func (s *GroupService) CreateWithID(ctx context.Context, id uuid.UUID, name string) (model.Group, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxNameLength {
		return model.Group{}, errors.WithStack(domain.ErrInvalidGroup)
	}

	existing, conflict, err := s.findConflict(ctx, id, name)
	if err != nil || conflict {
		return existing, err
	}

	group := model.NewGroup(id, name, time.Now().UTC())
	err = s.groups.Store(ctx, group)
	if err != nil {
		return model.Group{}, err
	}
	err = s.dispatcher.Dispatch(ctx, model.GroupCreated{
		GroupID: group.ID(),
		Name:    group.Name(),
	})
	if err != nil {
		return model.Group{}, err
	}
	return group, nil
}

func (s *GroupService) findConflict(ctx context.Context, id uuid.UUID, name string) (model.Group, bool, error) {
	existing, err := s.groups.FindByID(ctx, id)
	switch {
	case err == nil && existing.Name() == name:
		return existing, true, nil
	case err == nil:
		return model.Group{}, true, errors.WithStack(domain.ErrGroupAlreadyExists)
	case !errors.Is(err, domain.ErrGroupNotFound):
		return model.Group{}, true, err
	}

	exists, err := s.groups.ExistsByName(ctx, name)
	if err != nil {
		return model.Group{}, true, err
	}
	if exists {
		return model.Group{}, true, errors.WithStack(domain.ErrGroupAlreadyExists)
	}
	return model.Group{}, false, nil
}

func (s *GroupService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.groups.FindByID(ctx, id)
	if err != nil {
		return err
	}
	err = s.memberships.RemoveAll(ctx, id)
	if err != nil {
		return err
	}
	err = s.groups.Delete(ctx, id)
	if err != nil {
		return err
	}
	return s.dispatcher.Dispatch(ctx, model.GroupDeleted{GroupID: id})
}

func (s *GroupService) AddMembers(ctx context.Context, groupID uuid.UUID, accountIDs []uuid.UUID) error {
	_, err := s.groups.FindByID(ctx, groupID)
	if err != nil {
		return err
	}
	for _, accountID := range accountIDs {
		added, err2 := s.memberships.Add(ctx, groupID, accountID)
		if err2 != nil {
			return err2
		}
		if !added {
			continue
		}
		err2 = s.dispatcher.Dispatch(ctx, model.MemberAdded{GroupID: groupID, AccountID: accountID})
		if err2 != nil {
			return err2
		}
	}
	return nil
}

func (s *GroupService) RemoveMember(ctx context.Context, groupID, accountID uuid.UUID) error {
	_, err := s.groups.FindByID(ctx, groupID)
	if err != nil {
		return err
	}
	removed, err := s.memberships.Remove(ctx, groupID, accountID)
	if err != nil {
		return err
	}
	if !removed {
		return errors.WithStack(domain.ErrMemberNotFound)
	}
	return s.dispatcher.Dispatch(ctx, model.MemberRemoved{GroupID: groupID, AccountID: accountID})
}
