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
	Query     string
	MinRating int
	Sort      string
	Order     string
	Limit     int
	Offset    int
}

type AddNoteInput struct {
	AccountID uuid.UUID
	MovieID   uuid.UUID
	Body      string
}

type UpdateNoteInput struct {
	AccountID uuid.UUID
	MovieID   uuid.UUID
	NoteID    uuid.UUID
	Body      string
}

type AddWatchLinkInput struct {
	AccountID uuid.UUID
	MovieID   uuid.UUID
	URL       string
	Kind      string
	Label     string
	IsPrimary bool
}

type UpdateWatchLinkInput struct {
	AccountID uuid.UUID
	MovieID   uuid.UUID
	LinkID    uuid.UUID
	URL       *string
	Kind      string
	Label     *string
	IsPrimary *bool
}

type SuggestionData struct {
	ExternalID    string
	Title         string
	OriginalTitle string
	Year          int
	Genres        []string
	Director      string
	Description   string
	PosterURL     string
}

type CatalogStats struct {
	Total              int
	Planned            int
	Watching           int
	Watched            int
	Dropped            int
	AverageRating      *float64
	AverageRatingSince *float64
}

type MovieList struct {
	Items []MovieData
	Total int
}

type RecommendMovieInput struct {
	AccountID           uuid.UUID
	MovieID             uuid.UUID
	RecipientAccountIDs []uuid.UUID
}
