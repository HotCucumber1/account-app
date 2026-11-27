package e2e

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/distributed-programming-2026/lib/common/testenv"

	accessinternalapi "access/api/server/internalapi"
	groupevents "group/api/events"
)

func TestGroupMembershipProjectsRolesToMembers(t *testing.T) {
	roleID, resource := createModuleRole(t, "docs"+uuid.New().String()[:8])
	member, outsider := createAccount(t), createAccount(t)

	group1 := createGroup(t, "Group 1 "+uuid.New().String()[:8])
	group2 := createGroup(t, "Group 2 "+uuid.New().String()[:8])
	grantRoleToGroup(t, group1, roleID.String())
	grantRoleToGroup(t, group2, roleID.String())

	addGroupMember(t, group1, member)
	addGroupMember(t, group2, member)

	testenv.Eventually(t, func() bool {
		return checkAccess(t, member, resource, actionAccess)
	}, "member should get group roles after joining groups")
	require.False(t, checkAccess(t, outsider, resource, actionAccess))

	// Юзера удалили из группы 2: право остаётся, т.к. оно есть и в группе 1.
	removeGroupMember(t, group2, member)
	requireRemovedMemberHandled(t, group2, member)
	require.True(t, checkAccess(t, member, resource, actionAccess),
		"role should survive removal from one of two groups granting it")

	// Юзера удалили из группы 1: право исчезает.
	removeGroupMember(t, group1, member)
	requireRemovedMemberHandled(t, group1, member)
	require.False(t, checkAccess(t, member, resource, actionAccess),
		"role should be revoked after leaving all groups granting it")
}

func TestDirectGrantSurvivesGroupMembershipChanges(t *testing.T) {
	roleID, resource := createModuleRole(t, "wiki"+uuid.New().String()[:8])
	member := createAccount(t)

	group := createGroup(t, "Group "+uuid.New().String()[:8])
	grantRoleToGroup(t, group, roleID.String())
	addGroupMember(t, group, member)
	testenv.Eventually(t, func() bool {
		return checkAccess(t, member, resource, actionAccess)
	}, "member should get group role")

	_, err := accessClient(t).GrantRole(t.Context(), &accessinternalapi.RoleAssignment{
		SubjectType: accessinternalapi.SubjectType_SUBJECT_TYPE_USER,
		SubjectID:   member,
		RoleID:      roleID.String(),
	})
	require.NoError(t, err)
	require.True(t, checkAccess(t, member, resource, actionAccess))

	removeGroupMember(t, group, member)
	requireRemovedMemberHandled(t, group, member)
	require.True(t, checkAccess(t, member, resource, actionAccess),
		"direct grant should survive removal from group")

	_, err = accessClient(t).RevokeRole(t.Context(), &accessinternalapi.RoleAssignment{
		SubjectType: accessinternalapi.SubjectType_SUBJECT_TYPE_USER,
		SubjectID:   member,
		RoleID:      roleID.String(),
	})
	require.NoError(t, err)
	require.False(t, checkAccess(t, member, resource, actionAccess),
		"direct grant revocation should remove the role")
}

func requireRemovedMemberHandled(t *testing.T, groupID, accountID string) {
	t.Helper()
	envelope, _ := testenv.RequireEvent(t, env.App("group"), func(e *groupevents.MemberRemoved) bool {
		return e.GroupID == groupID && e.AccountID == accountID
	})
	env.App(moduleID).RequireHandled(t, envelope.ID())
}
