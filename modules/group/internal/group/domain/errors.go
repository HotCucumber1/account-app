package domain

import (
	"github.com/pkg/errors"
)

var (
	ErrGroupNotFound      = errors.New("group not found")
	ErrGroupAlreadyExists = errors.New("group with this name already exists")
	ErrInvalidGroup       = errors.New("invalid group data")
	ErrMemberNotFound     = errors.New("account is not a member of the group")
)
