package integration_tests

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	domainevent "github.com/distributed-programming-2026/lib/event"

	appregevents "appreg/api/events"
	internalapi "appreg/api/server/internalapi"
	publicapi "appreg/api/server/publicapi"
)

const testAccountID = "00000000-0000-0000-0000-000000000001"

var testSlidesActions = []string{"view", "edit"}

func accountHeader(_ context.Context, request *http.Request) error {
	request.Header.Set("X-Account-ID", testAccountID)
	return nil
}

func accountUUID() types.UUID {
	return uuid.MustParse(testAccountID)
}

func newPublicClient(t *testing.T) *publicapi.ClientWithResponses {
	t.Helper()
	client, err := publicapi.NewClientWithResponses("http://"+testEnv.conf.HTTP.Address, publicapi.WithRequestEditorFn(accountHeader))
	require.NoError(t, err)
	return client
}

func TestProductsAPI(t *testing.T) {
	client := newPublicClient(t)

	response, err := client.ListProductsWithResponse(t.Context(), &publicapi.ListProductsParams{XAccountID: accountUUID()})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode())
	require.NotNil(t, response.JSON200)
	require.Len(t, *response.JSON200, 2)
	require.Equal(t, "Cinema", (*response.JSON200)[0].Name)
	require.Equal(t, "Slides", (*response.JSON200)[1].Name)

	slides := (*response.JSON200)[1]
	require.Equal(t, "slides", slides.Id)
	require.Equal(t, "Презентации", slides.Description)
	require.Equal(t, "slides", *slides.Icon)
	require.Equal(t, "/slides/", *slides.Entrypoint)
	require.Equal(t, "slides", slides.Resource)
	require.NotNil(t, slides.Actions)
	require.Equal(t, testSlidesActions, *slides.Actions)

	single, err := client.GetProductWithResponse(t.Context(), "slides", &publicapi.GetProductParams{XAccountID: accountUUID()})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, single.StatusCode())
	require.NotNil(t, single.JSON200)
	require.Equal(t, "Slides", single.JSON200.Name)

	missing, err := client.GetProductWithResponse(t.Context(), "missing", &publicapi.GetProductParams{XAccountID: accountUUID()})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, missing.StatusCode())
}

func TestProductsGRPCAPI(t *testing.T) {
	connection, err := grpc.NewClient(testEnv.conf.GRPC.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer connection.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	client := internalapi.NewAppRegServiceClient(connection)

	list, err := client.ListProducts(ctx, &internalapi.ListProductsRequest{}, grpc.WaitForReady(true))
	require.NoError(t, err)
	require.Len(t, list.Products, 2)
	require.Equal(t, "Cinema", list.Products[0].Name)
	require.Equal(t, "Slides", list.Products[1].Name)

	product, err := client.GetProduct(ctx, &internalapi.GetProductRequest{ProductID: "slides"})
	require.NoError(t, err)
	require.Equal(t, "Slides", product.Name)
	require.Equal(t, "slides", product.Resource)
	require.Equal(t, testSlidesActions, product.Actions)

	_, err = client.GetProduct(ctx, &internalapi.GetProductRequest{ProductID: "missing"})
	require.Error(t, err)
	require.Equal(t, codes.NotFound, status.Code(err))
}

func TestProductsSyncedEvent(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(testLogWriter{}, nil))

	collector := &syncedCollector{}
	handler, err := eventamqp.NewHandler(event.ChainHandler(collector, event.HandlerLogging(logger)))
	require.NoError(t, err)

	connection := amqp.NewConnection(moduleID+"-test-consumer", amqp.ConnectionConfig{
		URL:            testEnv.conf.AMQP.URL,
		ConnectTimeout: time.Second,
	}, logger)
	defer func() {
		require.NoError(t, connection.Stop())
	}()

	consumerCtx, cancel := context.WithCancel(t.Context())
	consumer := connection.Consumer(
		consumerCtx,
		handler,
		domainevent.DomainExchange(),
		&amqp.QueueConfig{Name: moduleID + ".sync.test", Durable: false},
		&amqp.BindConfig{
			QueueName:    moduleID + ".sync.test",
			ExchangeName: domainevent.DomainExchange().Name,
			RoutingKeys:  []string{moduleID + ".ProductsSynced"},
		},
		&amqp.QoSConfig{PrefetchCount: 10},
	)
	defer func() {
		cancel()
		closeCtx, closeCancel := context.WithTimeout(context.Background(), time.Second)
		defer closeCancel()
		require.NoError(t, consumer.Close(closeCtx))
	}()

	err = connection.Start()
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return collector.count() > 0
	}, 30*time.Second, 50*time.Millisecond)

	snapshot := collector.snapshot()
	require.Equal(t, moduleID, snapshot.Producer())
	require.Equal(t, "ProductsSynced", snapshot.Type())
	require.NotEmpty(t, snapshot.ID())
	require.NotEmpty(t, snapshot.CorrelationID())

	var payload appregevents.ProductsSynced
	err = snapshot.UnmarshalPayload(&payload)
	require.NoError(t, err)
	require.Len(t, payload.Products, 2)
	require.Equal(t, "cinema", payload.Products[0].ID)
	require.Equal(t, "Cinema", payload.Products[0].Name)
	require.Equal(t, "slides", payload.Products[1].ID)
	require.Equal(t, testSlidesActions, payload.Products[1].Actions)
}

type syncedCollector struct {
	mu        sync.Mutex
	envelopes []event.Envelope
}

func (c *syncedCollector) Handle(_ context.Context, envelope event.Envelope) error {
	if envelope.Type() != "ProductsSynced" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.envelopes = append(c.envelopes, envelope)
	return nil
}

func (c *syncedCollector) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.envelopes)
}

func (c *syncedCollector) snapshot() event.Envelope {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.envelopes[0]
}

func TestInvalidHTTPRequests(t *testing.T) {
	client := &http.Client{Timeout: time.Second}

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
		"http://"+testEnv.conf.HTTP.Address+"/api/public/v1/products", http.NoBody)
	require.NoError(t, err)
	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusBadRequest, response.StatusCode)

	request, err = http.NewRequestWithContext(t.Context(), http.MethodGet,
		"http://"+testEnv.conf.HTTP.Address+"/api/public/v1/products", http.NoBody)
	require.NoError(t, err)
	request.Header.Set("X-Account-ID", "not-a-uuid")
	response, err = client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusBadRequest, response.StatusCode)
}

type testLogWriter struct{}

func (w testLogWriter) Write(p []byte) (int, error) {
	return len(p), nil
}
