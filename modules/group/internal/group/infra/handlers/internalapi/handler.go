package internalapi

import (
	"context"
	"uuid"

	"google.golang.org/grpc/codes"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	groupinternalapi "group/api/server/internalapi"
	appquery "group/internal/group/app/query"
	"group/internal/group/domain"
)

func ErrorCodes() []grpcx.ErrorCode {
	return []grpcx.ErrorCode{
		{Err: domain.ErrGroupNotFound, Code: codes.NotFound},
	}
}

func NewHandler(queryService appquery.GroupQueryService) groupinternalapi.GroupServiceServer {
	return &handler{
		queryService: queryService,
	}
}

type handler struct {
	queryService appquery.GroupQueryService
	groupinternalapi.UnimplementedGroupServiceServer
}

func (h handler) GetAccountGroups(ctx context.Context, req *groupinternalapi.GetAccountGroupsRequest) (*groupinternalapi.GetAccountGroupsResponse, error) {
	accountID, err := grpcx.ParseUUID("AccountID", req.AccountID)
	if err != nil {
		return nil, err
	}
	groups, err := h.queryService.GetAccountGroups(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return &groupinternalapi.GetAccountGroupsResponse{GroupIDs: toStrings(groups)}, nil
}

func (h handler) GetGroupMembers(ctx context.Context, req *groupinternalapi.GetGroupMembersRequest) (*groupinternalapi.GetGroupMembersResponse, error) {
	groupID, err := grpcx.ParseUUID("GroupID", req.GroupID)
	if err != nil {
		return nil, err
	}
	members, err := h.queryService.GetGroupMembers(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return &groupinternalapi.GetGroupMembersResponse{AccountIDs: toStrings(members)}, nil
}

func (h handler) CheckMembership(ctx context.Context, req *groupinternalapi.CheckMembershipRequest) (*groupinternalapi.CheckMembershipResponse, error) {
	groupID, err := grpcx.ParseUUID("GroupID", req.GroupID)
	if err != nil {
		return nil, err
	}
	accountID, err := grpcx.ParseUUID("AccountID", req.AccountID)
	if err != nil {
		return nil, err
	}
	isMember, err := h.queryService.CheckMembership(ctx, groupID, accountID)
	if err != nil {
		return nil, err
	}
	return &groupinternalapi.CheckMembershipResponse{IsMember: isMember}, nil
}

func toStrings(ids []uuid.UUID) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		result = append(result, id.String())
	}
	return result
}
