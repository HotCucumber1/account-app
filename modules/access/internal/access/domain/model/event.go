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

type ModuleShareRequested struct {
	GroupID    uuid.UUID
	GroupName  string
	AccountIDs []uuid.UUID
	RoleID     uuid.UUID
}

func (ModuleShareRequested) EventName() string {
	return "ModuleShareRequested"
}

type ModuleShareFailed struct {
	GroupID uuid.UUID
	RoleID  uuid.UUID
	Reason  string
}

func (ModuleShareFailed) EventName() string {
	return "ModuleShareFailed"
}
