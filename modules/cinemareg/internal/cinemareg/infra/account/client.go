package account

import (
	"context"
	"time"
	"uuid"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	accountinternalapi "account/api/server/internalapi"
)

var ErrAccountNotFound = errors.New("account not found")

type Info struct {
	Email string
	Name  string
}

type Provider interface {
	GetInfo(ctx context.Context, accountID uuid.UUID) (Info, error)
}

var errorCodes = []grpcx.ErrorCode{
	{Err: ErrAccountNotFound, Code: codes.NotFound},
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) Provider {
	return &client{
		client:  accountinternalapi.NewAccountServiceClient(conn),
		timeout: timeout,
	}
}

type client struct {
	client  accountinternalapi.AccountServiceClient
	timeout time.Duration
}

func (c *client) GetInfo(ctx context.Context, accountID uuid.UUID) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	info, err := c.client.GetAccountInfo(ctx, &accountinternalapi.GetAccountInfoRequest{
		AccountID: accountID.String(),
	}, grpc.WaitForReady(true))
	if err != nil {
		return Info{}, errors.WithStack(grpcx.MapError(err, errorCodes...))
	}
	return Info{Email: info.Email, Name: info.Name}, nil
}
