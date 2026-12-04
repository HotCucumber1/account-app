package service

import (
	"context"
	"testing"
	"uuid"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"access/internal/access/app"
	"access/internal/access/domain"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

type memoryUnitOfWork struct{}

func (memoryUnitOfWork) Execute(ctx context.Context, action func(ctx context.Context) error) error {
	return action(ctx)
}

type memoryRoles map[uuid.UUID]model.Role

func (r memoryRoles) NextID() uuid.UUID { return uuid.NewV7() }

func (r memoryRoles) Store(_ context.Context, role model.Role) error {
	r[role.ID()] = role
	return nil
}

func (r memoryRoles) FindByID(_ context.Context, id uuid.UUID) (model.Role, error) {
	role, ok := r[id]
	if !ok {
		return model.Role{}, domain.ErrRoleNotFound
	}
	return role, nil
}

func (r memoryRoles) ExistsByName(context.Context, string) (bool, error) { return false, nil }

func (r memoryRoles) AttachPermission(context.Context, uuid.UUID, uuid.UUID) error { return nil }

func (r memoryRoles) DetachPermission(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return true, nil
}

type memoryAssignments map[model.Subject][]uuid.UUID

func (r memoryAssignments) Add(_ context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	for _, id := range r[subject] {
		if id == roleID {
			return false, nil
		}
	}
	r[subject] = append(r[subject], roleID)
	return true, nil
}

func (r memoryAssignments) Remove(_ context.Context, subject model.Subject, roleID uuid.UUID) (bool, error) {
	for i, id := range r[subject] {
		if id == roleID {
			r[subject] = append(r[subject][:i], r[subject][i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (r memoryAssignments) RoleIDs(_ context.Context, subject model.Subject) ([]uuid.UUID, error) {
	return append([]uuid.UUID(nil), r[subject]...), nil
}

type sourceKey struct {
	account uuid.UUID
	role    uuid.UUID
	group   uuid.UUID
}

type memorySources map[sourceKey]bool

func (s memorySources) Store(_ context.Context, sources []model.Source) (bool, error) {
	inserted := false
	for _, source := range sources {
		key := sourceKey{source.AccountID, source.RoleID, source.GroupID}
		if !s[key] {
			s[key] = true
			inserted = true
		}
	}
	return inserted, nil
}

func (s memorySources) Remove(_ context.Context, accountID, roleID, groupID uuid.UUID) (bool, error) {
	key := sourceKey{accountID, roleID, groupID}
	if !s[key] {
		return false, nil
	}
	delete(s, key)
	return true, nil
}

func (s memorySources) RemoveByGroupAndAccount(_ context.Context, groupID, accountID uuid.UUID) ([]uuid.UUID, error) {
	removed := make([]uuid.UUID, 0)
	for key := range s {
		if key.group == groupID && key.account == accountID {
			delete(s, key)
			removed = append(removed, key.role)
		}
	}
	return removed, nil
}

func (s memorySources) RemoveByGroupAndRole(_ context.Context, groupID, roleID uuid.UUID) error {
	for key := range s {
		if key.group == groupID && key.role == roleID {
			delete(s, key)
		}
	}
	return nil
}

func (s memorySources) RemoveByGroup(_ context.Context, groupID uuid.UUID) error {
	for key := range s {
		if key.group == groupID {
			delete(s, key)
		}
	}
	return nil
}

func (s memorySources) RoleIDs(_ context.Context, accountID uuid.UUID) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]bool)
	roleIDs := make([]uuid.UUID, 0)
	for key := range s {
		if key.account == accountID && !seen[key.role] {
			seen[key.role] = true
			roleIDs = append(roleIDs, key.role)
		}
	}
	return roleIDs, nil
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

type memoryAccounts struct {
	known   map[uuid.UUID]bool
	failure error
}

func (a *memoryAccounts) AssertExists(_ context.Context, accountID uuid.UUID) error {
	if a.failure != nil {
		return a.failure
	}
	if !a.known[accountID] {
		return errors.WithStack(app.ErrAccountNotFound)
	}
	return nil
}

type membershipFixture struct {
	service     *GroupMembershipService
	access      *domainservice.AccessService
	roles       memoryRoles
	assignments memoryAssignments
	sources     memorySources
	accounts    *memoryAccounts
	dispatcher  *memoryDispatcher
	roleID      uuid.UUID
}

func newMembershipFixture() *membershipFixture {
	f := &membershipFixture{
		roles:       memoryRoles{},
		assignments: memoryAssignments{},
		sources:     memorySources{},
		accounts:    &memoryAccounts{known: map[uuid.UUID]bool{}},
		dispatcher:  &memoryDispatcher{},
		roleID:      uuid.NewV7(),
	}
	f.roles[f.roleID] = model.NewRole(f.roleID, "module.billing.user", "")
	f.access = domainservice.NewAccessService(f.roles, nil, f.assignments, f.sources, f.dispatcher)
	f.service = NewGroupMembershipService(memoryUnitOfWork{}, f.assignments, f.sources, f.accounts, f.access, f.dispatcher)
	return f
}

func (f *membershipFixture) grantRoleToGroup(t *testing.T, groupID, roleID uuid.UUID) {
	t.Helper()
	added, err := f.assignments.Add(t.Context(), model.Subject{Type: model.SubjectGroup, ID: groupID}, roleID)
	require.NoError(t, err)
	require.True(t, added)
}

func TestMemberAddedGrantsGroupRoles(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID := uuid.NewV7(), uuid.NewV7()
	roleA, roleB := uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, groupID, roleA)
	f.grantRoleToGroup(t, groupID, roleB)
	f.accounts.known[accountID] = true

	// Act
	err := f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	// Assert
	require.NoError(t, err)
	require.True(t, f.sources[sourceKey{accountID, roleA, groupID}])
	require.True(t, f.sources[sourceKey{accountID, roleB, groupID}])
}

func TestMemberAddedIsIdempotent(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID, roleID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, groupID, roleID)
	f.accounts.known[accountID] = true

	// Act
	err := f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	require.NoError(t, err)
	err = f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	// Assert
	require.NoError(t, err)
	require.Len(t, f.sources, 1)
}

func TestMemberRemovedKeepsRolesFromOtherGroups(t *testing.T) {
	// Arrange: юзер в группах 1 и 2, обе дают право B, группа 1 даёт ещё и A.
	f := newMembershipFixture()
	group1, group2, accountID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	roleA, roleB := uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, group1, roleA)
	f.grantRoleToGroup(t, group1, roleB)
	f.grantRoleToGroup(t, group2, roleB)
	f.accounts.known[accountID] = true

	require.NoError(t, f.service.GrantMemberRoles(t.Context(), group1, accountID))
	require.NoError(t, f.service.GrantMemberRoles(t.Context(), group2, accountID))

	// Act: юзера удалили из группы 2.
	err := f.service.RevokeMemberRoles(t.Context(), group2, accountID)
	// Assert: право B осталось (даётся группой 1), право A не тронуто.
	require.NoError(t, err)
	require.True(t, f.sources[sourceKey{accountID, roleB, group1}])
	require.True(t, f.sources[sourceKey{accountID, roleA, group1}])
	require.False(t, f.sources[sourceKey{accountID, roleB, group2}])

	// Act: юзера удалили из группы 1.
	err = f.service.RevokeMemberRoles(t.Context(), group1, accountID)
	// Assert: производных выдач не осталось.
	require.NoError(t, err)
	require.Empty(t, f.sources)
}

func TestMemberRemovedWithoutSources(t *testing.T) {
	// Arrange
	f := newMembershipFixture()

	// Act
	err := f.service.RevokeMemberRoles(t.Context(), uuid.NewV7(), uuid.NewV7())
	// Assert
	require.NoError(t, err)
}

func TestAccessServiceKeepsGroupDerivedRoleOnDirectRevoke(t *testing.T) {
	// Arrange: юзер получил право напрямую и через группу.
	f := newMembershipFixture()
	group := model.Subject{Type: model.SubjectGroup, ID: uuid.NewV7()}
	user := model.Subject{Type: model.SubjectUser, ID: uuid.NewV7()}
	f.accounts.known[user.ID] = true
	require.NoError(t, f.access.Grant(t.Context(), group, f.roleID))
	require.NoError(t, f.access.Grant(t.Context(), user, f.roleID))
	require.NoError(t, f.service.GrantMemberRoles(t.Context(), group.ID, user.ID))

	// Act: прямой грант отзывают.
	err := f.access.Revoke(t.Context(), user, f.roleID)
	// Assert: право осталось через группу.
	require.NoError(t, err)
	require.True(t, f.sources[sourceKey{user.ID, f.roleID, group.ID}])
	require.False(t, f.sources[sourceKey{user.ID, f.roleID, model.DirectSourceGroupID}])

	// Act: группу удаляют.
	require.NoError(t, f.service.RevokeGroupRoles(t.Context(), group.ID))
	// Assert: производная выдача тоже ушла.
	require.Empty(t, f.sources)
}

func TestMemberRolesGrantedEventDispatched(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID := uuid.NewV7(), uuid.NewV7()
	roleA, roleB := uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, groupID, roleA)
	f.grantRoleToGroup(t, groupID, roleB)
	f.accounts.known[accountID] = true

	// Act
	err := f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	// Assert
	require.NoError(t, err)
	require.Equal(t, model.MemberRolesGranted{
		GroupID:   groupID,
		AccountID: accountID,
		RoleIDs:   []uuid.UUID{roleA, roleB},
	}, f.dispatcher.last())
}

func TestGrantMemberRolesCompensatesUnknownAccount(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID := uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, groupID, f.roleID)

	// Act
	err := f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	// Assert: компенсация опубликована, источники не созданы.
	require.NoError(t, err)
	require.Equal(t, model.MemberRolesGrantFailed{
		GroupID:   groupID,
		AccountID: accountID,
		Reason:    "account not found",
	}, f.dispatcher.last())
	require.Empty(t, f.sources)
}

func TestGrantMemberRolesRetriesTechnicalFailure(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID := uuid.NewV7(), uuid.NewV7()
	f.accounts.known[accountID] = true
	f.accounts.failure = errors.New("grpc unavailable")

	// Act
	err := f.service.GrantMemberRoles(t.Context(), groupID, accountID)
	// Assert: техническая ошибка не компенсируется, сообщение подтвердят позже.
	require.Error(t, err)
	require.Empty(t, f.dispatcher.events)
}

func TestMemberRolesRevokedEventDispatched(t *testing.T) {
	// Arrange
	f := newMembershipFixture()
	groupID, accountID := uuid.NewV7(), uuid.NewV7()
	f.grantRoleToGroup(t, groupID, f.roleID)
	f.accounts.known[accountID] = true
	require.NoError(t, f.service.GrantMemberRoles(t.Context(), groupID, accountID))

	// Act
	err := f.service.RevokeMemberRoles(t.Context(), groupID, accountID)
	// Assert
	require.NoError(t, err)
	require.Equal(t, model.MemberRolesRevoked{
		GroupID:   groupID,
		AccountID: accountID,
		RoleIDs:   []uuid.UUID{f.roleID},
	}, f.dispatcher.last())
}
