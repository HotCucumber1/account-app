package app

import (
	"time"
	"uuid"
)

type AddMovieInput struct {
	AccountID     uuid.UUID
	Title         string
	OriginalTitle string
	Year          int
	Genres        []string
	Director      string
	Description   string
	PosterURL     string
	ExternalID    string
	Status        string
}

type UpdateMovieInput struct {
	MovieID       uuid.UUID
	AccountID     uuid.UUID
	Title         *string
	OriginalTitle *string
	Year          *int
	Genres        []string
	Director      *string
	Description   *string
	PosterURL     *string
	Status        string
}

type MovieData struct {
	ID            uuid.UUID
	AccountID     uuid.UUID
	Title         string
	OriginalTitle string
	Year          int
	Genres        []string
	Director      string
	Description   string
	PosterURL     string
	ExternalID    string
	Status        string
	Rating        int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type NoteData struct {
	ID        uuid.UUID
	MovieID   uuid.UUID
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type WatchLinkData struct {
	ID        uuid.UUID
	MovieID   uuid.UUID
	URL       string
	Kind      string
	Label     string
	IsPrimary bool
	CreatedAt time.Time
}

type MovieDetails struct {
	MovieData
	Notes []NoteData
	Links []WatchLinkData
}

type MovieFilter struct {
	AccountID uuid.UUID
	Status    string
	Genre     string
	Sort      string
	Order     string
	Limit     int
	Offset    int
}

type MovieList struct {
	Items []MovieData
	Total int
}
