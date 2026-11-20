package integration_tests

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestAnyEventIsAudited(t *testing.T) {
	p := newPublisher(t)

	payload := &wrapperspb.StringValue{Value: "integration-test"}
	messageSent, err := event.New(t.Context(), "notification", "MessageSent", payload)
	require.NoError(t, err)
	p.publish(t, messageSent)

	record := waitAudited(t, messageSent)
	require.Equal(t, messageSent.ID(), record["id"])
	require.Equal(t, "MessageSent", record["event_type"])
	require.Equal(t, "notification", record["producer"])
	require.Equal(t, messageSent.CorrelationID(), record["correlation_id"])
	raw, err := proto.Marshal(payload)
	require.NoError(t, err)
	stored := record["payload"].(map[string]any)
	require.Equal(t, "type.googleapis.com/google.protobuf.StringValue", stored["type_url"])
	require.Equal(t, base64.StdEncoding.EncodeToString(raw), stored["value"])
}

func TestDuplicateDeliveryIsNotStoredTwice(t *testing.T) {
	p := newPublisher(t)

	roleGranted, err := event.New(t.Context(), "access", "RoleGranted", &wrapperspb.StringValue{Value: "integration-test"})
	require.NoError(t, err)
	p.publish(t, roleGranted)
	waitAudited(t, roleGranted)

	p.publish(t, roleGranted)
	// Ждём второй приём того же события (logging-мидлварь логирует каждую
	// доставку, в том числе подавленную inbox'ом), затем проверяем,
	// что запись всё ещё одна.
	require.Eventually(t, func() bool {
		return testEnv.logs.count("event handling completed", "event_id", roleGranted.ID()) >= 2
	}, 30*time.Second, 20*time.Millisecond)

	client := testEnv.connector.TransactionalClient()
	var count int
	err = client.GetContext(t.Context(), "test.audit_event.count", &count,
		"SELECT COUNT(*) FROM audit_event WHERE id = ?", roleGranted.ID(),
	)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}
