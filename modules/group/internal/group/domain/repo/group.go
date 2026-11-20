package repo

import (
	"context"
	"uuid"

	"group/internal/group/domain/model"
)

type GroupRepository interface {
	NextID() uuid.UUID
	Store(ctx context.Context, group model.Group) error
	FindByID(ctx context.Context, id uuid.UUID) (model.Group, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type MembershipRepository interface {
	Add(ctx context.Context, groupID, accountID uuid.UUID) (bool, error)
	Remove(ctx context.Context, groupID, accountID uuid.UUID) (bool, error)
	RemoveAll(ctx context.Context, groupID uuid.UUID) error
}
