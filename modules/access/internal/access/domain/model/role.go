package model

import "uuid"

var (
	PlatformAdminRoleID = uuid.MustParse("00000000-0000-7000-8000-000000000001")
	AccessAllPermission = uuid.MustParse("00000000-0000-7000-8000-000000000002")
	AllAccessPermission = uuid.MustParse("00000000-0000-7000-8000-000000000004")
)

const (
	WildcardResource = "*"
	WildcardAction   = "*"
)

type Role struct {
	id          uuid.UUID
	name        string
	description string
}

func NewRole(id uuid.UUID, name, description string) Role {
	return Role{
		id:          id,
		name:        name,
		description: description,
	}
}

func (r *Role) ID() uuid.UUID {
	return r.id
}

func (r *Role) Name() string {
	return r.name
}

func (r *Role) Description() string {
	return r.description
}

type Permission struct {
	id       uuid.UUID
	resource string
	action   string
}

func NewPermission(id uuid.UUID, resource, action string) Permission {
	return Permission{
		id:       id,
		resource: resource,
		action:   action,
	}
}

func (p *Permission) ID() uuid.UUID {
	return p.id
}

func (p *Permission) Resource() string {
	return p.resource
}

func (p *Permission) Action() string {
	return p.action
}
