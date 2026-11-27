package e2e

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"google.golang.org/protobuf/proto"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	domainevent "github.com/distributed-programming-2026/lib/event"
	gatewayapi "github.com/distributed-programming-2026/lib/gateway/interceptor"

	accessinternalapi "access/api/server/internalapi"
	"access/api/server/publicapi"
	accountinternalapi "account/api/server/internalapi"
	groupinternalapi "group/api/server/internalapi"
	grouppublicapi "group/api/server/publicapi"
)

func dial(t *testing.T, module string) *grpc.ClientConn {
	t.Helper()
	conn, err := grpcx.Dial(env.App(module).GRPCAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func accessClient(t *testing.T) accessinternalapi.AccessServiceClient {
	t.Helper()
	return accessinternalapi.NewAccessServiceClient(dial(t, moduleID))
}

func groupClient(t *testing.T) groupinternalapi.GroupServiceClient {
	t.Helper()
	return groupinternalapi.NewGroupServiceClient(dial(t, "group"))
}

func interceptorClient(t *testing.T) gatewayapi.InterceptorClient {
	t.Helper()
	return gatewayapi.NewInterceptorClient(dial(t, moduleID))
}

func publicClient(t *testing.T) *publicapi.ClientWithResponses {
	t.Helper()
	client, err := publicapi.NewClientWithResponses("http://" + env.App(moduleID).HTTPAddress)
	require.NoError(t, err)
	return client
}

func admin() publicapi.AccountID {
	return publicapi.AccountID(uuid.MustParse(seededAdmin))
}

func createAccount(t *testing.T) string {
	t.Helper()
	response, err := accountinternalapi.NewAccountServiceClient(dial(t, "account")).CreateAccount(t.Context(), &accountinternalapi.CreateAccountRequest{
		Email: "user-" + uuid.New().String() + "@example.com",
		Name:  "Member",
	}, grpc.WaitForReady(true))
	require.NoError(t, err)
	return response.AccountID
}

func createModuleRole(t *testing.T, module string) (roleID openapitypes.UUID, resource string) {
	t.Helper()
	client := publicClient(t)
	resource = "module." + module
	permission, err := client.CreatePermissionWithResponse(t.Context(), &publicapi.CreatePermissionParams{XAccountID: admin()},
		publicapi.CreatePermissionJSONRequestBody{Resource: resource, Action: actionAccess})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, permission.StatusCode(), string(permission.Body))

	role, err := client.CreateRoleWithResponse(t.Context(), &publicapi.CreateRoleParams{XAccountID: admin()},
		publicapi.CreateRoleJSONRequestBody{Name: resource + ".user"})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, role.StatusCode(), string(role.Body))

	attached, err := client.AttachPermissionWithResponse(t.Context(), role.JSON201.Id, permission.JSON201.Id,
		&publicapi.AttachPermissionParams{XAccountID: admin()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, attached.StatusCode(), string(attached.Body))
	return role.JSON201.Id, resource
}

func startModuleShare(t *testing.T, roleID openapitypes.UUID, accountIDs ...string) string {
	t.Helper()
	ids := make([]openapitypes.UUID, 0, len(accountIDs))
	for _, id := range accountIDs {
		ids = append(ids, openapitypes.UUID(uuid.MustParse(id)))
	}
	response, err := publicClient(t).StartModuleShareWithResponse(t.Context(), &publicapi.StartModuleShareParams{XAccountID: admin()},
		publicapi.StartModuleShareJSONRequestBody{GroupName: "Share " + uuid.New().String(), AccountIds: ids, RoleId: roleID})
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, response.StatusCode(), string(response.Body))
	return response.JSON202.GroupId.String()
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

func checkAccess(t *testing.T, accountID, resource, action string) bool {
	t.Helper()
	response, err := accessClient(t).CheckAccess(t.Context(), &accessinternalapi.CheckAccessRequest{
		AccountID: accountID,
		Resource:  resource,
		Action:    action,
	}, grpc.WaitForReady(true))
	require.NoError(t, err)
	return response.Allowed
}

func groupPublicClient(t *testing.T) *grouppublicapi.ClientWithResponses {
	t.Helper()
	client, err := grouppublicapi.NewClientWithResponses("http://" + env.App("group").HTTPAddress)
	require.NoError(t, err)
	return client
}

func createGroup(t *testing.T, name string) string {
	t.Helper()
	response, err := groupPublicClient(t).CreateGroupWithResponse(t.Context(),
		&grouppublicapi.CreateGroupParams{XAccountID: admin()},
		grouppublicapi.CreateGroupJSONRequestBody{Name: name},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	return response.JSON201.Id.String()
}

func grantRoleToGroup(t *testing.T, groupID, roleID string) {
	t.Helper()
	_, err := accessClient(t).GrantRole(t.Context(), &accessinternalapi.RoleAssignment{
		SubjectType: accessinternalapi.SubjectType_SUBJECT_TYPE_GROUP,
		SubjectID:   groupID,
		RoleID:      roleID,
	}, grpc.WaitForReady(true))
	require.NoError(t, err)
}

func addGroupMember(t *testing.T, groupID, accountID string) {
	t.Helper()
	gid, err := uuid.Parse(groupID)
	require.NoError(t, err)
	aid, err := uuid.Parse(accountID)
	require.NoError(t, err)
	response, err := groupPublicClient(t).AddGroupMemberWithResponse(t.Context(),
		grouppublicapi.GroupID(gid),
		&grouppublicapi.AddGroupMemberParams{XAccountID: admin()},
		grouppublicapi.AddGroupMemberJSONRequestBody{AccountId: openapitypes.UUID(aid)},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
}

func removeGroupMember(t *testing.T, groupID, accountID string) {
	t.Helper()
	gid, err := uuid.Parse(groupID)
	require.NoError(t, err)
	aid, err := uuid.Parse(accountID)
	require.NoError(t, err)
	response, err := groupPublicClient(t).RemoveGroupMemberWithResponse(t.Context(),
		grouppublicapi.GroupID(gid),
		openapitypes.UUID(aid),
		&grouppublicapi.RemoveGroupMemberParams{XAccountID: admin()},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
}
