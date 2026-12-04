package account

import (
	"context"
	"time"
	"uuid"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	"access/internal/access/app"
	"access/internal/access/app/provider"
	accountinternalapi "account/api/server/internalapi"
)

var errorCodes = []grpcx.ErrorCode{
	{Err: app.ErrAccountNotFound, Code: codes.NotFound},
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) provider.AccountProvider {
	return &client{
		client:  accountinternalapi.NewAccountServiceClient(conn),
		timeout: timeout,
	}
}

type client struct {
	client  accountinternalapi.AccountServiceClient
	timeout time.Duration
}

func (c *client) AssertExists(ctx context.Context, accountID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.client.GetAccountInfo(ctx, &accountinternalapi.GetAccountInfoRequest{AccountID: accountID.String()})
	return errors.WithStack(grpcx.MapError(err, errorCodes...))
}
