package integration_tests

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	internalapi "cinemareg/api/server/internalapi"
	"cinemareg/api/server/publicapi"
)

func grpcClient(t *testing.T) internalapi.CinemaregServiceClient {
	t.Helper()
	conn, err := grpcx.Dial(env.App("cinemareg").GRPCAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return internalapi.NewCinemaregServiceClient(conn)
}

func statusPointer(value publicapi.WatchStatus) *publicapi.WatchStatus {
	return &value
}

func genrePointer(value string) *string {
	return &value
}

func sortPointer(value publicapi.ListMoviesParamsSort) *publicapi.ListMoviesParamsSort {
	return &value
}

func orderPointer(value publicapi.ListMoviesParamsOrder) *publicapi.ListMoviesParamsOrder {
	return &value
}

func intPointer(value int) *int {
	return &value
}

func boolPointer(value bool) *bool {
	return &value
}

func grpcCode(err error) codes.Code {
	return status.Code(err)
}

var _ = grpc.WaitForReady
