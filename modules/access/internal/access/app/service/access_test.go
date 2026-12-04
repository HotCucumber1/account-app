package service

import (
	"context"
	"testing"
	"uuid"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"access/internal/access/app"
	"access/internal/access/domain/model"
	domainservice "access/internal/access/domain/service"
)

type memoryGroupProvider struct {
	members  map[uuid.UUID][]uuid.UUID
	failure  error
	requests int
}

func (p *memoryGroupProvider) MemberIDs(_ context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	p.requests++
	if p.failure != nil {
		return nil, p.failure
	}
	return p.members[groupID], nil
}

type accessFixture struct {
	service  *AccessService
	domain   *domainservice.AccessService
	roleID   uuid.UUID
	roles    memoryRoles
	accounts *memoryAccounts
	groups   *memoryGroupProvider
	sources  memorySources
}

func newAccessFixture() *accessFixture {
	f := &accessFixture{
		roleID:   uuid.NewV7(),
		roles:    memoryRoles{},
		accounts: &memoryAccounts{known: map[uuid.UUID]bool{}},
		groups:   &memoryGroupProvider{members: map[uuid.UUID][]uuid.UUID{}},
		sources:  memorySources{},
	}
	f.roles[f.roleID] = model.NewRole(f.roleID, "module.billing.user", "")
	f.domain = domainservice.NewAccessService(f.roles, nil, memoryAssignments{}, f.sources, &memoryDispatcher{})
	f.service = NewAccessService(memoryUnitOfWork{}, f.groups, f.domain)
	return f
}

func TestGrantRoleToGroupProjectsToExistingMembers(t *testing.T) {
	// Arrange: в группе уже есть участники.
	f := newAccessFixture()
	groupID := uuid.NewV7()
	member1, member2 := uuid.NewV7(), uuid.NewV7()
	f.groups.members[groupID] = []uuid.UUID{member1, member2}

	// Act
	err := f.service.GrantRole(t.Context(), app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectGroup, ID: groupID},
		RoleID:  f.roleID,
	})
	// Assert: роль проецирована всем существующим участникам.
	require.NoError(t, err)
	require.True(t, f.sources[sourceKey{member1, f.roleID, groupID}])
	require.True(t, f.sources[sourceKey{member2, f.roleID, groupID}])
}

func TestGrantRoleToGroupIsIdempotent(t *testing.T) {
	// Arrange
	f := newAccessFixture()
	groupID := uuid.NewV7()
	member := uuid.NewV7()
	f.groups.members[groupID] = []uuid.UUID{member}
	input := app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectGroup, ID: groupID},
		RoleID:  f.roleID,
	}

	// Act
	require.NoError(t, f.service.GrantRole(t.Context(), input))
	require.NoError(t, f.service.GrantRole(t.Context(), input))
	// Assert: источник один, повторных событий нет.
	require.Len(t, f.sources, 1)
}

func TestGrantRoleToUnknownGroupFails(t *testing.T) {
	// Arrange
	f := newAccessFixture()
	groupID := uuid.NewV7()
	f.groups.failure = errors.WithStack(app.ErrGroupNotFound)

	// Act
	err := f.service.GrantRole(t.Context(), app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectGroup, ID: groupID},
		RoleID:  f.roleID,
	})
	// Assert
	require.ErrorIs(t, err, app.ErrGroupNotFound)
}

func TestGrantRoleToUserDoesNotQueryGroup(t *testing.T) {
	// Arrange
	f := newAccessFixture()
	userID := uuid.NewV7()
	f.accounts.known[userID] = true

	// Act
	err := f.service.GrantRole(t.Context(), app.AssignmentInput{
		Subject: model.Subject{Type: model.SubjectUser, ID: userID},
		RoleID:  f.roleID,
	})
	// Assert: к group не обращаемся, прямой источник создан.
	require.NoError(t, err)
	require.Zero(t, f.groups.requests)
	require.True(t, f.sources[sourceKey{userID, f.roleID, model.DirectSourceGroupID}])
}
