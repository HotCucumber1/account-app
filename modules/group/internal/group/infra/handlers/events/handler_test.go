package events

import (
	"context"
	"testing"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/stretchr/testify/require"

	accessevents "access/api/events"
	"group/internal/group/app"
	appservice "group/internal/group/app/service"
	"group/internal/group/domain"
	"group/internal/group/domain/model"
	domainservice "group/internal/group/domain/service"
)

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

func (d *memoryDispatcher) Dispatch(_ context.Context, domainEvent model.Event) error {
	d.events = append(d.events, domainEvent)
	return nil
}

type fixture struct {
	handler     event.Handler
	groups      memoryGroups
	memberships memoryMemberships
	dispatcher  *memoryDispatcher
	accountID   uuid.UUID
}

func newFixture() *fixture {
	f := &fixture{
		groups:      memoryGroups{},
		memberships: memoryMemberships{},
		dispatcher:  &memoryDispatcher{},
		accountID:   uuid.NewV7(),
	}
	groupService := appservice.NewGroupService(
		unitOfWork{},
		knownAccounts{f.accountID: true},
		domainservice.NewGroupService(f.groups, f.memberships, f.dispatcher),
	)
	f.handler = NewHandler(groupService)
	return f
}

type unitOfWork struct{}

func (unitOfWork) Execute(ctx context.Context, action func(ctx context.Context) error) error {
	return action(ctx)
}

func TestCompensationRemovesMember(t *testing.T) {
	// Arrange
	f := newFixture()
	group, err := domainservice.NewGroupService(f.groups, f.memberships, f.dispatcher).Create(t.Context(), "Billing")
	require.NoError(t, err)
	require.NoError(t, domainservice.NewGroupService(f.groups, f.memberships, f.dispatcher).AddMembers(t.Context(), group.ID(), []uuid.UUID{f.accountID}))
	message := &accessevents.MemberRolesGrantFailed{
		GroupID:   group.ID().String(),
		AccountID: f.accountID.String(),
		Reason:    "account not found",
	}
	envelope, err := event.New(t.Context(), "access", "MemberRolesGrantFailed", message)
	require.NoError(t, err)

	// Act
	err = f.handler.Handle(t.Context(), envelope)
	// Assert: участник исключён, событие MemberRemoved опубликовано.
	require.NoError(t, err)
	require.NotContains(t, f.memberships, membership{group.ID(), f.accountID})
	require.Equal(t, model.MemberRemoved{GroupID: group.ID(), AccountID: f.accountID}, f.dispatcher.events[len(f.dispatcher.events)-1])
}

func TestCompensationIsIdempotent(t *testing.T) {
	// Arrange
	f := newFixture()
	group, err := domainservice.NewGroupService(f.groups, f.memberships, f.dispatcher).Create(t.Context(), "Billing")
	require.NoError(t, err)
	message := &accessevents.MemberRolesGrantFailed{
		GroupID:   group.ID().String(),
		AccountID: f.accountID.String(),
		Reason:    "account not found",
	}
	envelope, err := event.New(t.Context(), "access", "MemberRolesGrantFailed", message)
	require.NoError(t, err)

	// Act
	err = f.handler.Handle(t.Context(), envelope)
	// Assert: участника в группе нет — компенсация считается выполненной.
	require.NoError(t, err)
}
