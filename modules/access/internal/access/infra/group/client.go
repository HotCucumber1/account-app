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

func (c *client) GetAccountGroups(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, err := c.client.GetAccountGroups(ctx, &groupinternalapi.GetAccountGroupsRequest{AccountID: accountID.String()})
	if err != nil {
		return nil, errors.WithStack(grpcx.MapError(err, errorCodes...))
	}
	groupIDs := make([]uuid.UUID, 0, len(response.GroupIDs))
	for _, value := range response.GroupIDs {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, errors.WithStack(err)
		}
		groupIDs = append(groupIDs, id)
	}
	return groupIDs, nil
}

func (c *client) CheckGroupExists(ctx context.Context, groupID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.client.GetGroupMembers(ctx, &groupinternalapi.GetGroupMembersRequest{GroupID: groupID.String()})
	return errors.WithStack(grpcx.MapError(err, errorCodes...))
}
