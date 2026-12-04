package model

import "uuid"

type Event interface {
	EventName() string
}

type MovieAdded struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	Title     string
	Status    Status
}

func (MovieAdded) EventName() string {
	return "MovieAdded"
}

type MovieUpdated struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	Status    Status
}

func (MovieUpdated) EventName() string {
	return "MovieUpdated"
}

type MovieRated struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	Rating    int
}

func (MovieRated) EventName() string {
	return "MovieRated"
}

type MovieRemoved struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
}

func (MovieRemoved) EventName() string {
	return "MovieRemoved"
}

type NoteAdded struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	NoteID    uuid.UUID
}

func (NoteAdded) EventName() string {
	return "NoteAdded"
}

type NoteUpdated struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	NoteID    uuid.UUID
}

func (NoteUpdated) EventName() string {
	return "NoteUpdated"
}

type NoteRemoved struct {
	MovieID   uuid.UUID
	AccountID uuid.UUID
	NoteID    uuid.UUID
}

func (NoteRemoved) EventName() string {
	return "NoteRemoved"
}

type WatchLinkAdded struct {
	MovieID     uuid.UUID
	AccountID   uuid.UUID
	WatchLinkID uuid.UUID
	URL         string
}

func (WatchLinkAdded) EventName() string {
	return "WatchLinkAdded"
}

type WatchLinkRemoved struct {
	MovieID     uuid.UUID
	AccountID   uuid.UUID
	WatchLinkID uuid.UUID
}

func (WatchLinkRemoved) EventName() string {
	return "WatchLinkRemoved"
}

type MovieSummary struct {
	Title         string
	OriginalTitle string
	Year          int
	Genres        []string
	Description   string
	PosterURL     string
}

type MovieRecipient struct {
	AccountID uuid.UUID
	Email     string
}

type MovieRecommended struct {
	MovieID    uuid.UUID
	AccountID  uuid.UUID
	OwnerName  string
	Movie      MovieSummary
	Recipients []MovieRecipient
}

func (MovieRecommended) EventName() string {
	return "MovieRecommended"
}
