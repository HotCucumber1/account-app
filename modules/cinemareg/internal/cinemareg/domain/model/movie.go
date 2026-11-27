package model

import (
	"time"
	"uuid"

	"cinemareg/internal/cinemareg/domain"
)

type Status string

const (
	StatusPlanned  Status = "planned"
	StatusWatching Status = "watching"
	StatusWatched  Status = "watched"
	StatusDropped  Status = "dropped"
)

func ParseStatus(value string) (Status, error) {
	switch Status(value) {
	case StatusPlanned, StatusWatching, StatusWatched, StatusDropped:
		return Status(value), nil
	default:
		return "", domain.ErrInvalidMovie
	}
}

type Movie struct {
	id          uuid.UUID
	accountID   uuid.UUID
	title       string
	origTitle   string
	year        int
	genres      []string
	director    string
	description string
	posterURL   string
	externalID  string
	status      Status
	rating      int
	createdAt   time.Time
	updatedAt   time.Time
}

func NewMovie(
	id, accountID uuid.UUID,
	title, origTitle string,
	year int,
	genres []string,
	director, description, posterURL, externalID string,
	status Status,
	rating int,
	createdAt, updatedAt time.Time,
) Movie {
	return Movie{
		id:          id,
		accountID:   accountID,
		title:       title,
		origTitle:   origTitle,
		year:        year,
		genres:      genres,
		director:    director,
		description: description,
		posterURL:   posterURL,
		externalID:  externalID,
		status:      status,
		rating:      rating,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (m *Movie) ID() uuid.UUID {
	return m.id
}

func (m *Movie) AccountID() uuid.UUID {
	return m.accountID
}

func (m *Movie) Title() string {
	return m.title
}

func (m *Movie) OriginalTitle() string {
	return m.origTitle
}

func (m *Movie) Year() int {
	return m.year
}

func (m *Movie) Genres() []string {
	return m.genres
}

func (m *Movie) Director() string {
	return m.director
}

func (m *Movie) Description() string {
	return m.description
}

func (m *Movie) PosterURL() string {
	return m.posterURL
}

func (m *Movie) ExternalID() string {
	return m.externalID
}

func (m *Movie) Status() Status {
	return m.status
}

func (m *Movie) Rating() int {
	return m.rating
}

func (m *Movie) CreatedAt() time.Time {
	return m.createdAt
}

func (m *Movie) UpdatedAt() time.Time {
	return m.updatedAt
}

func (m *Movie) SetTitle(title string) {
	m.title = title
}

func (m *Movie) SetOriginalTitle(origTitle string) {
	m.origTitle = origTitle
}

func (m *Movie) SetYear(year int) {
	m.year = year
}

func (m *Movie) SetGenres(genres []string) {
	m.genres = genres
}

func (m *Movie) SetDirector(director string) {
	m.director = director
}

func (m *Movie) SetDescription(description string) {
	m.description = description
}

func (m *Movie) SetPosterURL(posterURL string) {
	m.posterURL = posterURL
}

func (m *Movie) SetExternalID(externalID string) {
	m.externalID = externalID
}

func (m *Movie) SetStatus(status Status) {
	m.status = status
}

func (m *Movie) SetRating(rating int) {
	m.rating = rating
}
