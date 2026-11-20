package public

import (
	"context"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"github.com/pkg/errors"

	"group/api/server/publicapi"
	"group/internal/group/app"
	appquery "group/internal/group/app/query"
	appservice "group/internal/group/app/service"
	"group/internal/group/domain"
)

func NewHandler(service *appservice.GroupService, queryService appquery.GroupQueryService) publicapi.StrictServerInterface {
	return &handler{
		service:      service,
		queryService: queryService,
	}
}

type handler struct {
	service      *appservice.GroupService
	queryService appquery.GroupQueryService
}

func (h *handler) ListGroups(ctx context.Context, _ publicapi.ListGroupsRequestObject) (publicapi.ListGroupsResponseObject, error) {
	groups, err := h.queryService.ListGroups(ctx)
	if err != nil {
		return nil, err
	}
	response := make(publicapi.ListGroups200JSONResponse, 0, len(groups))
	for _, group := range groups {
		response = append(response, toGroup(group))
	}
	return response, nil
}

func (h *handler) CreateGroup(ctx context.Context, req publicapi.CreateGroupRequestObject) (publicapi.CreateGroupResponseObject, error) {
	group, err := h.service.CreateGroup(ctx, req.Body.Name)
	switch {
	case errors.Is(err, domain.ErrInvalidGroup):
		return publicapi.CreateGroup400JSONResponse{ErrorJSONResponse: errorResponse("invalid_request", err)}, nil
	case errors.Is(err, domain.ErrGroupAlreadyExists):
		return publicapi.CreateGroup409JSONResponse(errorResponse("group_already_exists", err)), nil
	case err != nil:
		return nil, err
	}
	return publicapi.CreateGroup201JSONResponse{GroupJSONResponse: publicapi.GroupJSONResponse(toGroup(group))}, nil
}

func (h *handler) GetGroup(ctx context.Context, req publicapi.GetGroupRequestObject) (publicapi.GetGroupResponseObject, error) {
	group, err := h.queryService.GetGroup(ctx, uuid.UUID(req.GroupID))
	if errors.Is(err, domain.ErrGroupNotFound) {
		return publicapi.GetGroup404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	members := make([]openapitypes.UUID, 0, len(group.MemberIDs))
	for _, id := range group.MemberIDs {
		members = append(members, openapitypes.UUID(id))
	}
	return publicapi.GetGroup200JSONResponse{GroupDetailsJSONResponse: publicapi.GroupDetailsJSONResponse{
		Id:        openapitypes.UUID(group.ID),
		Name:      group.Name,
		CreatedAt: group.CreatedAt,
		MemberIds: members,
	}}, nil
}

func (h *handler) DeleteGroup(ctx context.Context, req publicapi.DeleteGroupRequestObject) (publicapi.DeleteGroupResponseObject, error) {
	err := h.service.DeleteGroup(ctx, uuid.UUID(req.GroupID))
	if errors.Is(err, domain.ErrGroupNotFound) {
		return publicapi.DeleteGroup404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.DeleteGroup204Response{}, nil
}

func (h *handler) AddGroupMember(ctx context.Context, req publicapi.AddGroupMemberRequestObject) (publicapi.AddGroupMemberResponseObject, error) {
	err := h.service.AddMembers(ctx, uuid.UUID(req.GroupID), []uuid.UUID{uuid.UUID(req.Body.AccountId)})
	switch {
	case errors.Is(err, domain.ErrGroupNotFound):
		return publicapi.AddGroupMember404JSONResponse(errorResponse("group_not_found", err)), nil
	case errors.Is(err, app.ErrAccountNotFound):
		return publicapi.AddGroupMember400JSONResponse{ErrorJSONResponse: errorResponse("account_not_found", err)}, nil
	case err != nil:
		return nil, err
	}
	return publicapi.AddGroupMember204Response{}, nil
}

func (h *handler) RemoveGroupMember(ctx context.Context, req publicapi.RemoveGroupMemberRequestObject) (publicapi.RemoveGroupMemberResponseObject, error) {
	err := h.service.RemoveMember(ctx, app.MemberInput{GroupID: uuid.UUID(req.GroupID), AccountID: uuid.UUID(req.MemberID)})
	if errors.Is(err, domain.ErrGroupNotFound) || errors.Is(err, domain.ErrMemberNotFound) {
		return publicapi.RemoveGroupMember404Response{}, nil
	}
	if err != nil {
		return nil, err
	}
	return publicapi.RemoveGroupMember204Response{}, nil
}

func toGroup(group app.GroupData) publicapi.Group {
	return publicapi.Group{
		Id:        openapitypes.UUID(group.ID),
		Name:      group.Name,
		CreatedAt: group.CreatedAt,
	}
}

func errorResponse(code string, err error) publicapi.ErrorJSONResponse {
	return publicapi.ErrorJSONResponse{
		Code:    code,
		Message: errors.Cause(err).Error(),
	}
}
