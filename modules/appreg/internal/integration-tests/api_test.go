package integration_tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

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
