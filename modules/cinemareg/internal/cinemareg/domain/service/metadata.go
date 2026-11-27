package service

import (
	"context"
)

// Suggestion is a movie metadata candidate from an external metadata source.
type Suggestion struct {
	ExternalID    string
	Title         string
	OriginalTitle string
	Year          int
	Genres        []string
	Director      string
	Description   string
	PosterURL     string
}

// MetadataProvider abstracts an external movie metadata source. Implementations live in infra;
// the domain only depends on this interface. A nil provider or a failing provider must never
// break catalog operations (FR-22, FR-24).
type MetadataProvider interface {
	Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error)
	Find(ctx context.Context, externalID string) (Suggestion, bool, error)
}
