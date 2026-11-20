package integration_tests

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
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"github.com/distributed-programming-2026/lib/common/grpcx"
	domainevent "github.com/distributed-programming-2026/lib/event"

	accountinternalapi "account/api/server/internalapi"
	groupinternalapi "group/api/server/internalapi"
	"group/api/server/publicapi"
)

func dial(t *testing.T, module string) *grpc.ClientConn {
	t.Helper()
	conn, err := grpcx.Dial(env.App(module).GRPCAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func groupClient(t *testing.T) groupinternalapi.GroupServiceClient {
	t.Helper()
	return groupinternalapi.NewGroupServiceClient(dial(t, "group"))
}

func publicClient(t *testing.T) *publicapi.ClientWithResponses {
	t.Helper()
	client, err := publicapi.NewClientWithResponses("http://" + env.App("group").HTTPAddress)
	require.NoError(t, err)
	return client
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

func adminParams() publicapi.AccountID {
	return publicapi.AccountID(uuid.NewV7())
}

func createGroup(t *testing.T, name string) uuid.UUID {
	t.Helper()
	response, err := publicClient(t).CreateGroupWithResponse(t.Context(), &publicapi.CreateGroupParams{XAccountID: adminParams()},
		publicapi.CreateGroupJSONRequestBody{Name: name})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	return uuid.UUID(response.JSON201.Id)
}

func publishAccessEvent(t *testing.T, message proto.Message) {
	t.Helper()
	connection := amqp.NewConnection("access", amqp.ConnectionConfig{
		URL:            env.AMQPURL(),
		ConnectTimeout: time.Second,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer func() {
		require.NoError(t, connection.Stop())
	}()
	dispatcher, err := eventamqp.NewDispatcher(connection.Producer(domainevent.DomainExchange(), nil, nil))
	require.NoError(t, err)
	require.NoError(t, connection.Start())

	envelope, err := event.New(context.Background(), "access", string(message.ProtoReflect().Descriptor().Name()), message)
	require.NoError(t, err)
	require.NoError(t, dispatcher.Dispatch(t.Context(), envelope))
}
