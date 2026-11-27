package service

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

type membershipFixture struct {
	service     *GroupMembershipService
	assignments memoryAssignments
	sources     memorySources
}

func newMembershipFixture() *membershipFixture {
	f := &membershipFixture{
		assignments: memoryAssignments{},
		sources:     memorySources{},
	}
	f.service = NewGroupMembershipService(memoryUnitOfWork{}, f.assignments, f.sources)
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
	f := newModuleShareFixture()
	group := model.Subject{Type: model.SubjectGroup, ID: uuid.NewV7()}
	user := model.Subject{Type: model.SubjectUser, ID: uuid.NewV7()}
	access := domainservice.NewAccessService(f.roles, nil, f.assignments, f.sources, f.dispatcher)
	require.NoError(t, access.Grant(t.Context(), group, f.roleID))
	require.NoError(t, access.Grant(t.Context(), user, f.roleID))
	require.NoError(t, f.service.GrantToGroup(t.Context(), group.ID, f.roleID, []uuid.UUID{user.ID}))

	// Act: прямой грант отзывают.
	err := access.Revoke(t.Context(), user, f.roleID)
	// Assert: право осталось через группу.
	require.NoError(t, err)
	require.True(t, f.sources[sourceKey{user.ID, f.roleID, group.ID}])
	require.False(t, f.sources[sourceKey{user.ID, f.roleID, model.DirectSourceGroupID}])

	// Act: группу удаляют.
	require.NoError(t, f.service.RevokeGroup(t.Context(), group.ID))
	// Assert: производная выдача тоже ушла.
	require.Empty(t, f.sources)
}
