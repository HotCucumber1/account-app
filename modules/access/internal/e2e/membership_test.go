package e2e

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/distributed-programming-2026/lib/common/testenv"
	domainevent "github.com/distributed-programming-2026/lib/event"
	gatewayapi "github.com/distributed-programming-2026/lib/gateway/interceptor"

	accessevents "access/api/events"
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

	// узера удалили из группы 2: право остаётся, т.к. оно есть и в группе 1.
	removeGroupMember(t, group2, member)
	requireRemovedMemberHandled(t, group2, member)
	require.True(t, checkAccess(t, member, resource, actionAccess),
		"role should survive removal from one of two groups granting it")

	// узера удалили из группы 1: право исчезает.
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

func TestGroupRolePropagatesToExistingMembers(t *testing.T) {
	roleID, resource := createModuleRole(t, "vault"+uuid.New().String()[:8])
	member := createAccount(t)

	group := createGroup(t, "Group "+uuid.New().String()[:8])
	addGroupMember(t, group, member)
	require.False(t, checkAccess(t, member, resource, actionAccess),
		"member should have no access before the role is granted to the group")

	// Роль выдаётся группе, когда участники уже в ней.
	grantRoleToGroup(t, group, roleID.String())
	testenv.Eventually(t, func() bool {
		return checkAccess(t, member, resource, actionAccess)
	}, "existing member should get the role granted to the group afterwards")

	// Отзыв роли у группы снимает её и у участников.
	_, err := accessClient(t).RevokeRole(t.Context(), &accessinternalapi.RoleAssignment{
		SubjectType: accessinternalapi.SubjectType_SUBJECT_TYPE_GROUP,
		SubjectID:   group,
		RoleID:      roleID.String(),
	})
	require.NoError(t, err)
	require.False(t, checkAccess(t, member, resource, actionAccess),
		"revoking the group role should revoke it from members")
}

func TestSagaCompensatesUnknownAccount(t *testing.T) {
	publishGroupEvent(t, &groupevents.MemberAdded{
		GroupID:   uuid.NewV7().String(),
		AccountID: uuid.NewV7().String(),
	})
	testenv.RequireEvent(t, env.App(moduleID), func(e *accessevents.MemberRolesGrantFailed) bool {
		return strings.Contains(e.Reason, "account not found")
	})
}

func TestSeededPlatformAdmin(t *testing.T) {
	require.True(t, checkAccess(t, seededAdmin, "access", "admin"))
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

func publishGroupEvent(t *testing.T, message proto.Message) {
	t.Helper()
	connection := amqp.NewConnection("group", amqp.ConnectionConfig{
		URL:            env.AMQPURL(),
		ConnectTimeout: time.Second,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer func() {
		require.NoError(t, connection.Stop())
	}()
	dispatcher, err := eventamqp.NewDispatcher(connection.Producer(domainevent.DomainExchange(), nil, nil))
	require.NoError(t, err)
	require.NoError(t, connection.Start())

	envelope, err := event.New(context.Background(), "group", string(message.ProtoReflect().Descriptor().Name()), message)
	require.NoError(t, err)
	require.NoError(t, dispatcher.Dispatch(t.Context(), envelope))
}

func requireRemovedMemberHandled(t *testing.T, groupID, accountID string) {
	t.Helper()
	envelope, _ := testenv.RequireEvent(t, env.App("group"), func(e *groupevents.MemberRemoved) bool {
		return e.GroupID == groupID && e.AccountID == accountID
	})
	env.App(moduleID).RequireHandled(t, envelope.ID())
}
