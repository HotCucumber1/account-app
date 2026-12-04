package group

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
	groupinternalapi "group/api/server/internalapi"
)

var errorCodes = []grpcx.ErrorCode{
	{Err: app.ErrGroupNotFound, Code: codes.NotFound},
}

func NewClient(conn grpc.ClientConnInterface, timeout time.Duration) provider.GroupProvider {
	return &client{
		client:  groupinternalapi.NewGroupServiceClient(conn),
		timeout: timeout,
	}
}

type client struct {
	client  groupinternalapi.GroupServiceClient
	timeout time.Duration
}

func (c *client) MemberIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, err := c.client.GetGroupMembers(ctx, &groupinternalapi.GetGroupMembersRequest{GroupID: groupID.String()})
	err = grpcx.MapError(err, errorCodes...)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	memberIDs := make([]uuid.UUID, 0, len(response.AccountIDs))
	for _, accountID := range response.AccountIDs {
		id, err := uuid.Parse(accountID)
		if err != nil {
			return nil, errors.Wrapf(err, "invalid member UUID %q", accountID)
		}
		memberIDs = append(memberIDs, id)
	}
	return memberIDs, nil
}
