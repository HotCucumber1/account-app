package repo

import (
	"context"
	"uuid"

	"access/internal/access/domain/model"
)

type RoleRepository interface {
	NextID() uuid.UUID
	Store(ctx context.Context, role model.Role) error
	FindByID(ctx context.Context, id uuid.UUID) (model.Role, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	AttachPermission(ctx context.Context, roleID, permissionID uuid.UUID) error
	DetachPermission(ctx context.Context, roleID, permissionID uuid.UUID) (bool, error)
}

type PermissionRepository interface {
	NextID() uuid.UUID
	Store(ctx context.Context, permission model.Permission) error
	FindByID(ctx context.Context, id uuid.UUID) (model.Permission, error)
	Exists(ctx context.Context, resource, action string) (bool, error)
}

type AssignmentRepository interface {
	Add(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error)
	Remove(ctx context.Context, subject model.Subject, roleID uuid.UUID) (bool, error)
	RoleIDs(ctx context.Context, subject model.Subject) ([]uuid.UUID, error)
}
