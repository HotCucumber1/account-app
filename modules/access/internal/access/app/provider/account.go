package provider

import (
	"context"
	"uuid"
)

type AccountProvider interface {
	AssertExists(ctx context.Context, accountID uuid.UUID) error
}

type GroupProvider interface {
	MemberIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
}
