package model

import "uuid"

type Event interface {
	EventName() string
}

type GroupCreated struct {
	GroupID uuid.UUID
	Name    string
}

func (GroupCreated) EventName() string {
	return "GroupCreated"
}

type GroupDeleted struct {
	GroupID uuid.UUID
}

func (GroupDeleted) EventName() string {
	return "GroupDeleted"
}

type MemberAdded struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
}

func (MemberAdded) EventName() string {
	return "MemberAdded"
}

type MemberRemoved struct {
	GroupID   uuid.UUID
	AccountID uuid.UUID
}

func (MemberRemoved) EventName() string {
	return "MemberRemoved"
}
