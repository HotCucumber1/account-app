package e2e

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/distributed-programming-2026/lib/common/testenv"
	gatewayapi "github.com/distributed-programming-2026/lib/gateway/interceptor"

	accessevents "access/api/events"
	accessinternalapi "access/api/server/internalapi"
	"access/api/server/publicapi"
	groupevents "group/api/events"
	groupinternalapi "group/api/server/internalapi"
)

func TestModuleShareChoreography(t *testing.T) {
	roleID, resource := createModuleRole(t, "billing"+uuid.New().String()[:8])
	member, outsider := createAccount(t), createAccount(t)

	groupID := startModuleShare(t, roleID, member)
	testenv.RequireEvent(t, env.App(moduleID), func(e *accessevents.RoleGranted) bool {
		return e.SubjectID == groupID && e.RoleID == roleID.String()
	})

	members, err := groupClient(t).GetGroupMembers(t.Context(), &groupinternalapi.GetGroupMembersRequest{GroupID: groupID})
	require.NoError(t, err)
	require.Equal(t, []string{member}, members.AccountIDs)
	roles, err := publicClient(t).ListSubjectRolesWithResponse(t.Context(), publicapi.Group, publicapi.SubjectID(uuid.MustParse(groupID)),
		&publicapi.ListSubjectRolesParams{XAccountID: admin()})
	require.NoError(t, err)
	require.NotNil(t, roles.JSON200, string(roles.Body))
	require.Len(t, *roles.JSON200, 1)

	require.True(t, checkAccess(t, member, resource, actionAccess))
	require.False(t, checkAccess(t, outsider, resource, actionAccess))
	require.Equal(t, http.StatusOK, intercept(t, member, resource))
	require.Equal(t, http.StatusForbidden, intercept(t, outsider, resource))

	_, err = accessClient(t).RevokeRole(t.Context(), &accessinternalapi.RoleAssignment{
		SubjectType: accessinternalapi.SubjectType_SUBJECT_TYPE_GROUP,
		SubjectID:   groupID,
		RoleID:      roleID.String(),
	})
	require.NoError(t, err)
	require.False(t, checkAccess(t, member, resource, actionAccess))
}

func TestModuleShareCompensationDeletesGroup(t *testing.T) {
	roleID, resource := createModuleRole(t, "crm"+uuid.New().String()[:8])
	member := createAccount(t)
	groupID := startModuleShare(t, roleID, member)
	testenv.RequireEvent(t, env.App(moduleID), func(e *accessevents.RoleGranted) bool {
		return e.SubjectID == groupID
	})

	missingRole := uuid.NewV7().String()
	publishGroupEvent(t, &groupevents.ModuleShareGroupCreated{GroupID: groupID, RoleID: missingRole})
	_, failed := testenv.RequireEvent(t, env.App(moduleID), func(e *accessevents.ModuleShareFailed) bool {
		return e.GroupID == groupID && e.RoleID == missingRole
	})
	require.Contains(t, failed.Reason, "role not found")

	testenv.Eventually(t, func() bool {
		_, err := groupClient(t).GetGroupMembers(t.Context(), &groupinternalapi.GetGroupMembersRequest{GroupID: groupID})
		return status.Code(err) == codes.NotFound
	}, "group was not deleted by compensation")
	testenv.RequireEvent(t, env.App(moduleID), func(e *accessevents.RoleRevoked) bool {
		return e.SubjectID == groupID && e.RoleID == roleID.String()
	})
	require.False(t, checkAccess(t, member, resource, actionAccess))
}

func TestModuleShareRejectsUnknownRole(t *testing.T) {
	response, err := publicClient(t).StartModuleShareWithResponse(t.Context(), &publicapi.StartModuleShareParams{XAccountID: admin()},
		publicapi.StartModuleShareJSONRequestBody{GroupName: "Share", AccountIds: []publicapi.AccountID{admin()}, RoleId: admin()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, response.StatusCode())
}

func TestSeededPlatformAdmin(t *testing.T) {
	require.True(t, checkAccess(t, seededAdmin, "access", "admin"))
	// Админ платформы пускают в любые ресурсы модулей.
	require.True(t, checkAccess(t, seededAdmin, "module.cinemareg", actionAccess))
	require.False(t, checkAccess(t, uuid.NewV7().String(), "access", "admin"))
	require.Equal(t, http.StatusUnauthorized, intercept(t, "", moduleID))
}

func intercept(t *testing.T, accountID, resource string) int {
	t.Helper()
	var headers []*gatewayapi.Header
	if accountID != "" {
		headers = append(headers, &gatewayapi.Header{Key: "X-Account-ID", Value: accountID})
	}
	response, err := interceptorClient(t).Intercept(t.Context(), &gatewayapi.InterceptRequest{
		Context: &gatewayapi.ProcessingContext{
			Request:    &gatewayapi.HttpRequest{Method: http.MethodGet, Path: "/"},
			Parameters: map[string]string{"resource": resource, "action": actionAccess},
		},
		Event: &gatewayapi.InterceptRequest_RequestHeaders{RequestHeaders: &gatewayapi.HttpHeaders{Headers: headers}},
	})
	require.NoError(t, err)
	if response.GetContinueResponse() != nil {
		return http.StatusOK
	}
	return int(response.GetImmediateResponse().GetStatusCode())
}
