package service

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"access/internal/access/app"
	"access/internal/access/domain"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

const groupName = "Billing"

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

func (s memorySources) Store(_ context.Context, accountID, roleID, groupID uuid.UUID) (bool, error) {
	key := sourceKey{accountID, roleID, groupID}
	if s[key] {
		return false, nil
	}
	s[key] = true
	return true, nil
}

func (s memorySources) Remove(_ context.Context, accountID, roleID, groupID uuid.UUID) (bool, error) {
	key := sourceKey{accountID, roleID, groupID}
	if !s[key] {
		return false, nil
	}
	delete(s, key)
	return true, nil
}

func (s memorySources) RemoveByGroupAndAccount(_ context.Context, groupID, accountID uuid.UUID) error {
	for key := range s {
		if key.group == groupID && key.account == accountID {
			delete(s, key)
		}
	}
	return nil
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

type moduleShareFixture struct {
	service     *ModuleShareService
	roles       memoryRoles
	assignments memoryAssignments
	sources     memorySources
	dispatcher  *memoryDispatcher
	roleID      uuid.UUID
}

func newModuleShareFixture() *moduleShareFixture {
	f := &moduleShareFixture{
		roles:       memoryRoles{},
		assignments: memoryAssignments{},
		sources:     memorySources{},
		dispatcher:  &memoryDispatcher{},
		roleID:      uuid.NewV7(),
	}
	f.roles[f.roleID] = model.NewRole(f.roleID, "module.billing.user", "")
	f.service = NewModuleShareService(
		memoryUnitOfWork{},
		f.roles,
		f.sources,
		domainservice.NewAccessService(f.roles, nil, f.assignments, f.sources, f.dispatcher),
		f.dispatcher,
	)
	return f
}

func TestModuleShareRequest(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	account := uuid.NewV7()

	// Act
	groupID, err := f.service.GrantModuleAccess(t.Context(), app.StartModuleShareInput{
		GroupName:  " " + groupName + " ",
		AccountIDs: []uuid.UUID{account, account},
		RoleID:     f.roleID,
	})
	// Assert
	require.NoError(t, err)
	require.Equal(t, model.ModuleShareRequested{
		GroupID:    groupID,
		GroupName:  groupName,
		AccountIDs: []uuid.UUID{account},
		RoleID:     f.roleID,
	}, f.dispatcher.last())

	// Act
	_, err = f.service.GrantModuleAccess(t.Context(), app.StartModuleShareInput{GroupName: groupName, RoleID: f.roleID})
	// Assert
	require.ErrorIs(t, err, domain.ErrInvalidModuleShare)

	// Act
	_, err = f.service.GrantModuleAccess(t.Context(), app.StartModuleShareInput{GroupName: groupName, AccountIDs: []uuid.UUID{account}, RoleID: uuid.NewV7()})
	// Assert
	require.ErrorIs(t, err, domain.ErrRoleNotFound)
	require.Len(t, f.dispatcher.events, 1)
}

func TestModuleShareGrantsRoleToCreatedGroup(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	group := model.Subject{Type: model.SubjectGroup, ID: uuid.NewV7()}
	member := uuid.NewV7()

	// Act
	err := f.service.GrantToGroup(t.Context(), group.ID, f.roleID, []uuid.UUID{member})
	// Assert
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{f.roleID}, f.assignments[group])
	require.Equal(t, model.RoleGranted{Subject: group, RoleID: f.roleID}, f.dispatcher.last())
	require.True(t, f.sources[sourceKey{member, f.roleID, group.ID}])

	// Act: группу удалили - её роли снимаются вместе с производными выдачами.
	err = f.service.RevokeGroup(t.Context(), group.ID)
	// Assert
	require.NoError(t, err)
	require.Empty(t, f.assignments[group])
	require.Empty(t, f.sources)
	require.Equal(t, model.RoleRevoked{Subject: group, RoleID: f.roleID}, f.dispatcher.last())
}

func TestModuleShareFailsWhenRoleDisappears(t *testing.T) {
	// Arrange
	f := newModuleShareFixture()
	groupID, roleID := uuid.NewV7(), uuid.NewV7()

	// Act
	err := f.service.GrantToGroup(t.Context(), groupID, roleID, nil)
	// Assert
	require.NoError(t, err)
	require.Empty(t, f.assignments)
	failed, ok := f.dispatcher.last().(model.ModuleShareFailed)
	require.True(t, ok)
	require.Equal(t, groupID, failed.GroupID)
	require.Contains(t, failed.Reason, "role not found")
}
