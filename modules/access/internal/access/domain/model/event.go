package model

import "uuid"

type Event interface {
	EventName() string
}

type RoleGranted struct {
	Subject Subject
	RoleID  uuid.UUID
}

func (RoleGranted) EventName() string {
	return "RoleGranted"
}

type RoleRevoked struct {
	Subject Subject
	RoleID  uuid.UUID
}

func (RoleRevoked) EventName() string {
	return "RoleRevoked"
}

type MemberRolesGranted struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
	RoleIDs   []uuid.UUID
}

func (MemberRolesGranted) EventName() string {
	return "MemberRolesGranted"
}

type MemberRolesRevoked struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
	RoleIDs   []uuid.UUID
}

func (MemberRolesRevoked) EventName() string {
	return "MemberRolesRevoked"
}

type MemberRolesGrantFailed struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
	Reason    string
}

func (MemberRolesGrantFailed) EventName() string {
	return "MemberRolesGrantFailed"
}
