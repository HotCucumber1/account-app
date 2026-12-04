package integration_tests

import (
	"net/http"
	"testing"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/distributed-programming-2026/lib/common/testenv"

	accessevents "access/api/events"
	groupevents "group/api/events"
	groupinternalapi "group/api/server/internalapi"
	"group/api/server/publicapi"
)

func TestGroupMembership(t *testing.T) {
	client := publicClient(t)
	accountID := createAccount(t)
	groupID := createGroup(t, "Group "+uuid.New().String())

	added, err := client.AddGroupMemberWithResponse(t.Context(), publicapi.GroupID(groupID), &publicapi.AddGroupMemberParams{XAccountID: adminParams()},
		publicapi.AddGroupMemberJSONRequestBody{AccountId: openapitypes.UUID(uuid.MustParse(accountID))})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, added.StatusCode(), string(added.Body))
	testenv.RequireEvent(t, env.App("group"), func(e *groupevents.MemberAdded) bool {
		return e.GroupID == groupID.String() && e.AccountID == accountID
	})

	groups, err := groupClient(t).GetAccountGroups(t.Context(), &groupinternalapi.GetAccountGroupsRequest{AccountID: accountID})
	require.NoError(t, err)
	require.Equal(t, []string{groupID.String()}, groups.GroupIDs)
	membership, err := groupClient(t).CheckMembership(t.Context(), &groupinternalapi.CheckMembershipRequest{GroupID: groupID.String(), AccountID: accountID})
	require.NoError(t, err)
	require.True(t, membership.IsMember)

	unknown, err := client.AddGroupMemberWithResponse(t.Context(), publicapi.GroupID(groupID), &publicapi.AddGroupMemberParams{XAccountID: adminParams()},
		publicapi.AddGroupMemberJSONRequestBody{AccountId: openapitypes.UUID(uuid.NewV7())})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, unknown.StatusCode())

	removed, err := client.RemoveGroupMemberWithResponse(t.Context(), publicapi.GroupID(groupID), openapitypes.UUID(uuid.MustParse(accountID)),
		&publicapi.RemoveGroupMemberParams{XAccountID: adminParams()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, removed.StatusCode())

	deleted, err := client.DeleteGroupWithResponse(t.Context(), publicapi.GroupID(groupID), &publicapi.DeleteGroupParams{XAccountID: adminParams()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, deleted.StatusCode())
	_, err = groupClient(t).GetGroupMembers(t.Context(), &groupinternalapi.GetGroupMembersRequest{GroupID: groupID.String()})
	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestDuplicateGroupName(t *testing.T) {
	name := "Group " + uuid.New().String()
	createGroup(t, name)

	response, err := publicClient(t).CreateGroupWithResponse(t.Context(), &publicapi.CreateGroupParams{XAccountID: adminParams()},
		publicapi.CreateGroupJSONRequestBody{Name: name})
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, response.StatusCode())
}

func TestMemberRolesGrantFailedCompensatesMembership(t *testing.T) {
	app := env.App("group")
	accountID := createAccount(t)
	groupID := createGroup(t, "Group "+uuid.New().String())

	added, err := publicClient(t).AddGroupMemberWithResponse(t.Context(), publicapi.GroupID(groupID), &publicapi.AddGroupMemberParams{XAccountID: adminParams()},
		publicapi.AddGroupMemberJSONRequestBody{AccountId: openapitypes.UUID(uuid.MustParse(accountID))})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, added.StatusCode())

	publishAccessEvent(t, &accessevents.MemberRolesGrantFailed{
		GroupID:   groupID.String(),
		AccountID: accountID,
		Reason:    "account not found",
	})
	testenv.RequireEvent(t, app, func(e *groupevents.MemberRemoved) bool {
		return e.GroupID == groupID.String() && e.AccountID == accountID
	})

	membership, err := groupClient(t).CheckMembership(t.Context(), &groupinternalapi.CheckMembershipRequest{
		GroupID:   groupID.String(),
		AccountID: accountID,
	})
	require.NoError(t, err)
	require.False(t, membership.IsMember)
}
