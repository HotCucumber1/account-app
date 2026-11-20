package app

import (
	"uuid"

	"access/internal/access/domain/model"
)

type PermissionData struct {
	ID       uuid.UUID
	Resource string
	Action   string
}

type RoleData struct {
	ID          uuid.UUID
	Name        string
	Description string
	Permissions []PermissionData
}

type AssignmentInput struct {
	Subject model.Subject
	RoleID  uuid.UUID
}

type StartModuleShareInput struct {
	GroupName  string
	AccountIDs []uuid.UUID
	RoleID     uuid.UUID
}
