package model

import (
	"time"
	"uuid"
)

type Note struct {
	id        uuid.UUID
	movieID   uuid.UUID
	accountID uuid.UUID
	body      string
	createdAt time.Time
	updatedAt time.Time
}

func NewNote(id, movieID, accountID uuid.UUID, body string, createdAt, updatedAt time.Time) Note {
	return Note{
		id:        id,
		movieID:   movieID,
		accountID: accountID,
		body:      body,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (n *Note) ID() uuid.UUID {
	return n.id
}

func (n *Note) MovieID() uuid.UUID {
	return n.movieID
}

func (n *Note) AccountID() uuid.UUID {
	return n.accountID
}

func (n *Note) Body() string {
	return n.body
}

func (n *Note) CreatedAt() time.Time {
	return n.createdAt
}

func (n *Note) UpdatedAt() time.Time {
	return n.updatedAt
}

func (n *Note) SetBody(body string) {
	n.body = body
}
