package service

import (
	"context"
)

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

type MetadataProvider interface {
	Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error)
	Find(ctx context.Context, externalID string) (Suggestion, bool, error)
}
