package service

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"group/internal/group/app"
	"group/internal/group/domain"
	"group/internal/group/domain/model"
	domainservice "group/internal/group/domain/service"
)

const groupName = "Billing"

type memoryUnitOfWork struct{}

func (memoryUnitOfWork) Execute(ctx context.Context, action func(ctx context.Context) error) error {
	return action(ctx)
}

type memoryGroups map[uuid.UUID]model.Group

func (r memoryGroups) NextID() uuid.UUID { return uuid.NewV7() }

func (r memoryGroups) Store(_ context.Context, group model.Group) error {
	r[group.ID()] = group
	return nil
}

func (r memoryGroups) FindByID(_ context.Context, id uuid.UUID) (model.Group, error) {
	group, ok := r[id]
	if !ok {
		return model.Group{}, domain.ErrGroupNotFound
	}
	return group, nil
}

func (r memoryGroups) ExistsByName(_ context.Context, name string) (bool, error) {
	for _, group := range r {
		if group.Name() == name {
			return true, nil
		}
	}
	return false, nil
}

func (r memoryGroups) Delete(_ context.Context, id uuid.UUID) error {
	delete(r, id)
	return nil
}

type membership struct {
	groupID, accountID uuid.UUID
}

type memoryMemberships map[membership]struct{}

func (r memoryMemberships) Add(_ context.Context, groupID, accountID uuid.UUID) (bool, error) {
	key := membership{groupID, accountID}
	if _, ok := r[key]; ok {
		return false, nil
	}
	r[key] = struct{}{}
	return true, nil
}

func (r memoryMemberships) Remove(_ context.Context, groupID, accountID uuid.UUID) (bool, error) {
	key := membership{groupID, accountID}
	_, ok := r[key]
	delete(r, key)
	return ok, nil
}

func (r memoryMemberships) RemoveAll(_ context.Context, groupID uuid.UUID) error {
	for key := range r {
		if key.groupID == groupID {
			delete(r, key)
		}
	}
	return nil
}

type knownAccounts map[uuid.UUID]bool

func (a knownAccounts) AssertExists(_ context.Context, accountID uuid.UUID) error {
	if !a[accountID] {
		return app.ErrAccountNotFound
	}
	return nil
}

type memoryDispatcher struct {
	events []model.Event
}

func (d *memoryDispatcher) Dispatch(_ context.Context, event model.Event) error {
	d.events = append(d.events, event)
	return nil
}

func (d *memoryDispatcher) last() model.Event {
	return d.events[len(d.events)-1]
}

type moduleShareFixture struct {
	service     *GroupMemberService
	groups      memoryGroups
	memberships memoryMemberships
	dispatcher  *memoryDispatcher
	account     uuid.UUID
}

func newModuleShareFixture() *moduleShareFixture {
	f := &moduleShareFixture{
		groups:      memoryGroups{},
		memberships: memoryMemberships{},
		dispatcher:  &memoryDispatcher{},
		account:     uuid.NewV7(),
	}
	groupService := NewGroupService(
		memoryUnitOfWork{},
		knownAccounts{f.account: true},
		domainservice.NewGroupService(f.groups, f.memberships, f.dispatcher),
	)
	f.service = NewGroupMemberService(memoryUnitOfWork{}, groupService, f.dispatcher)
	return f
}

func TestModuleShareCreatesGroupWithMembers(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	input := app.ShareGroupInput{GroupID: uuid.NewV7(), Name: groupName, AccountIDs: []uuid.UUID{f.account}, RoleID: uuid.NewV7()}

	// Act
	err := f.service.CreateGroup(t.Context(), input)
	// Assert
	require.NoError(t, err)
	require.Contains(t, f.groups, input.GroupID)
	require.Contains(t, f.memberships, membership{input.GroupID, f.account})
	require.Equal(t, model.ModuleShareGroupCreated{GroupID: input.GroupID, RoleID: input.RoleID, AccountIDs: input.AccountIDs}, f.dispatcher.last())
}

func TestModuleShareRejectsUnknownAccount(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	input := app.ShareGroupInput{GroupID: uuid.NewV7(), Name: groupName, AccountIDs: []uuid.UUID{f.account, uuid.NewV7()}, RoleID: uuid.NewV7()}

	// Act
	err := f.service.CreateGroup(t.Context(), input)
	// Assert
	require.NoError(t, err)
	require.Empty(t, f.memberships)
	failed, ok := f.dispatcher.last().(model.ModuleShareGroupFailed)
	require.True(t, ok)
	require.Equal(t, input.GroupID, failed.GroupID)
	require.Contains(t, failed.Reason, "account not found")
}

func TestModuleShareCompensationDeletesGroup(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	input := app.ShareGroupInput{GroupID: uuid.NewV7(), Name: groupName, AccountIDs: []uuid.UUID{f.account}, RoleID: uuid.NewV7()}
	require.NoError(t, f.service.CreateGroup(t.Context(), input))

	for range 2 {
		// Act: компенсация идемпотентна.
		err := f.service.DeleteGroup(t.Context(), input.GroupID)
		// Assert
		require.NoError(t, err)
		require.Empty(t, f.groups)
		require.Empty(t, f.memberships)
	}
	require.Equal(t, model.GroupDeleted{GroupID: input.GroupID}, f.dispatcher.last())
}
