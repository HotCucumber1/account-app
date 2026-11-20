package domain

import (
	"github.com/pkg/errors"
)

var (
	ErrRoleNotFound            = errors.New("role not found")
	ErrRoleAlreadyExists       = errors.New("role with this name already exists")
	ErrInvalidRole             = errors.New("invalid role data")
	ErrPermissionNotFound      = errors.New("permission not found")
	ErrPermissionAlreadyExists = errors.New("permission already exists")
	ErrInvalidPermission       = errors.New("invalid permission data")
	ErrInvalidSubject          = errors.New("invalid subject")
	ErrAssignmentNotFound      = errors.New("role is not assigned to the subject")
	ErrInvalidModuleShare      = errors.New("invalid module share data")
)
