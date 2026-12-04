package model

import (
	"uuid"

	"github.com/pkg/errors"

	"access/internal/access/domain"
)

type SubjectType string

const (
	SubjectUser  SubjectType = "user"
	SubjectGroup SubjectType = "group"
)

var DirectSourceGroupID = uuid.UUID{}

type Source struct {
	AccountID uuid.UUID
	RoleID    uuid.UUID
	GroupID   uuid.UUID
}

type Subject struct {
	Type SubjectType
	ID   uuid.UUID
}

func NewSubject(subjectType SubjectType, id uuid.UUID) (Subject, error) {
	if subjectType != SubjectUser && subjectType != SubjectGroup || id == uuid.Nil() {
		return Subject{}, errors.WithStack(domain.ErrInvalidSubject)
	}
	return Subject{Type: subjectType, ID: id}, nil
}
