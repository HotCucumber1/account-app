package repo

import (
	"context"
	"uuid"

	"access/internal/access/domain/model"
)

type SourceRepository interface {
	Store(ctx context.Context, sources []model.Source) (bool, error)
	Remove(ctx context.Context, accountID, roleID, groupID uuid.UUID) (bool, error)
	RemoveByGroupAndAccount(ctx context.Context, groupID, accountID uuid.UUID) ([]uuid.UUID, error)
	RemoveByGroupAndRole(ctx context.Context, groupID, roleID uuid.UUID) error
	RemoveByGroup(ctx context.Context, groupID uuid.UUID) error
	RoleIDs(ctx context.Context, accountID uuid.UUID) ([]uuid.UUID, error)
}
