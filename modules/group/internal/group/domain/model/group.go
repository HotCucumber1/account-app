package model

import (
	"time"
	"uuid"
)

type Group struct {
	id        uuid.UUID
	name      string
	createdAt time.Time
}

func NewGroup(id uuid.UUID, name string, createdAt time.Time) Group {
	return Group{
		id:        id,
		name:      name,
		createdAt: createdAt,
	}
}

func (g *Group) ID() uuid.UUID {
	return g.id
}

func (g *Group) Name() string {
	return g.name
}

func (g *Group) CreatedAt() time.Time {
	return g.createdAt
}
