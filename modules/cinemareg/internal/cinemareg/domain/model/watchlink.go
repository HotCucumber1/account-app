package model

import (
	"time"
	"uuid"

	"cinemareg/internal/cinemareg/domain"
)

type LinkKind string

const (
	LinkKindStreaming LinkKind = "streaming"
	LinkKindDownload  LinkKind = "download"
	LinkKindTrailer   LinkKind = "trailer"
	LinkKindOther     LinkKind = "other"
)

func ParseLinkKind(value string) (LinkKind, error) {
	switch LinkKind(value) {
	case LinkKindStreaming, LinkKindDownload, LinkKindTrailer, LinkKindOther:
		return LinkKind(value), nil
	default:
		return "", domain.ErrInvalidWatchLink
	}
}

type WatchLink struct {
	id        uuid.UUID
	movieID   uuid.UUID
	accountID uuid.UUID
	url       string
	kind      LinkKind
	label     string
	isPrimary bool
	createdAt time.Time
}

func NewWatchLink(
	id, movieID, accountID uuid.UUID,
	url string,
	kind LinkKind,
	label string,
	isPrimary bool,
	createdAt time.Time,
) WatchLink {
	return WatchLink{
		id:        id,
		movieID:   movieID,
		accountID: accountID,
		url:       url,
		kind:      kind,
		label:     label,
		isPrimary: isPrimary,
		createdAt: createdAt,
	}
}

func (l *WatchLink) ID() uuid.UUID {
	return l.id
}

func (l *WatchLink) MovieID() uuid.UUID {
	return l.movieID
}

func (l *WatchLink) AccountID() uuid.UUID {
	return l.accountID
}

func (l *WatchLink) URL() string {
	return l.url
}

func (l *WatchLink) Kind() LinkKind {
	return l.kind
}

func (l *WatchLink) Label() string {
	return l.label
}

func (l *WatchLink) IsPrimary() bool {
	return l.isPrimary
}

func (l *WatchLink) CreatedAt() time.Time {
	return l.createdAt
}

func (l *WatchLink) SetURL(url string) {
	l.url = url
}

func (l *WatchLink) SetKind(kind LinkKind) {
	l.kind = kind
}

func (l *WatchLink) SetLabel(label string) {
	l.label = label
}

func (l *WatchLink) SetPrimary(isPrimary bool) {
	l.isPrimary = isPrimary
}
