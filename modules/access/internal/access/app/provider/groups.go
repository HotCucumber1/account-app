package provider

import (
	"context"
	"uuid"
)

type GroupProvider interface {
	GetAccountGroups(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error)
	CheckGroupExists(ctx context.Context, groupID uuid.UUID) error
}
