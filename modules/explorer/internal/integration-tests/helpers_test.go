package integration_tests

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	internalapi "explorer/api/server/internalapi"
	"explorer/api/server/publicapi"
)

type logBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *logBuffer) Accept(log testcontainers.Log) {
	_, _ = b.Write(log.Content)
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

func (b *logBuffer) count(message, key, value string) int {
	var count int
	for _, line := range strings.Split(b.String(), "\n") {
		var record map[string]any
		err := json.Unmarshal([]byte(line), &record)
		if err == nil && record["msg"] == message && (key == "" || record[key] == value) {
			count++
		}
	}
	return count
}

func publicClient(t *testing.T) *publicapi.ClientWithResponses {
	t.Helper()
	client, err := publicapi.NewClientWithResponses("http://" + testEnv.conf.HTTP.Address)
	require.NoError(t, err)
	return client
}

func grpcClient(t *testing.T) internalapi.ExplorerServiceClient {
	t.Helper()
	conn, err := grpcx.Dial(testEnv.conf.GRPC.Address)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return internalapi.NewExplorerServiceClient(conn)
}

func statusPointer(value publicapi.TrackStatus) *publicapi.TrackStatus {
	return &value
}

func intPointer(value int) *int {
	return &value
}

func grpcCode(err error) codes.Code {
	return status.Code(err)
}

func createTrack(t *testing.T, client *publicapi.ClientWithResponses, account publicapi.AccountID) publicapi.Track {
	t.Helper()
	response, err := client.CreateTrackWithResponse(t.Context(), &publicapi.CreateTrackParams{XAccountID: account},
		publicapi.CreateTrackJSONRequestBody{})
	require.NoError(t, err)
	require.Equal(t, 201, response.StatusCode(), string(response.Body))
	return *response.JSON201
}

func recordPoints(t *testing.T, client *publicapi.ClientWithResponses, account publicapi.AccountID, trackID publicapi.TrackID,
	points ...publicapi.TrackPoint) publicapi.PointsRecordedResult {
	t.Helper()
	response, err := client.RecordPointsWithResponse(t.Context(), trackID, &publicapi.RecordPointsParams{XAccountID: account},
		publicapi.RecordPointsJSONRequestBody{Points: points})
	require.NoError(t, err)
	require.Equal(t, 200, response.StatusCode(), string(response.Body))
	return *response.JSON200
}

func waitForEventLog(t *testing.T, message, key, value string, count int) {
	t.Helper()
	require.Eventually(t, func() bool {
		return testEnv.logs.count(message, key, value) >= count
	}, 30*time.Second, 20*time.Millisecond)
}

// requireEvent polls the outbox until an event of the expected type matching
// the predicate appears and returns its envelope together with the payload.
func requireEvent[M proto.Message](t *testing.T, typeName string, matches func(payload M) bool) (envelope event.Envelope, payload M) {
	t.Helper()

	messageType := reflect.TypeOf((*M)(nil)).Elem().Elem()
	require.Eventually(t, func() bool {
		var rows []struct {
			Payload []byte `db:"payload"`
		}
		err := testEnv.connector.TransactionalClient().SelectContext(t.Context(), "test.outbox",
			&rows, "SELECT payload FROM event_outbox ORDER BY id")
		if err != nil {
			return false
		}
		for _, row := range rows {
			candidate, err := event.Unmarshal(row.Payload)
			if err != nil {
				continue
			}
			if candidate.Type() != typeName {
				continue
			}
			decoded, ok := reflect.New(messageType).Interface().(M)
			if !ok {
				return false
			}
			if err := candidate.UnmarshalPayload(decoded); err != nil {
				continue
			}
			if matches(decoded) {
				envelope, payload = candidate, decoded
				return true
			}
		}
		return false
	}, 30*time.Second, 20*time.Millisecond)
	return envelope, payload
}
