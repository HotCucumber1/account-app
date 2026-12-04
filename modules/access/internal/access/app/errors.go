package app

import "github.com/pkg/errors"

var (
	ErrGroupNotFound   = errors.New("group not found")
	ErrAccountNotFound = errors.New("account not found")
)
