package query

import (
	"context"
	"uuid"

	"group/internal/group/app"
)

type GroupQueryService interface {
	ListGroups(ctx context.Context) ([]app.GroupData, error)
	GetGroup(ctx context.Context, id uuid.UUID) (app.GroupDetails, error)
	GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
	GetAccountGroups(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error)
	CheckMembership(ctx context.Context, groupID, accountID uuid.UUID) (bool, error)
}
