package app

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	appregevents "appreg/api/events"
	"appreg/internal/appreg/domain"
)

const testAction = "view"

type dispatcherStub struct {
	messages []proto.Message
}

func (d *dispatcherStub) Dispatch(_ context.Context, message proto.Message) error {
	d.messages = append(d.messages, message)
	return nil
}

func newTestService(t *testing.T, dispatcher *dispatcherStub) *Service {
	t.Helper()
	slides, err := domain.NewProduct("slides", "Slides", "описание", "slides", "/slides/", "slides", []string{testAction})
	require.NoError(t, err)
	cinema, err := domain.NewProduct("cinema", "Cinema", "описание", "cinema", "/cinema/", "cinema", []string{testAction})
	require.NoError(t, err)
	registry, err := domain.NewRegistry([]domain.Product{slides, cinema})
	require.NoError(t, err)
	return NewService(registry, dispatcher)
}

func TestServicePublishesSnapshot(t *testing.T) {
	dispatcher := &dispatcherStub{}
	svc := newTestService(t, dispatcher)

	err := svc.PublishSnapshot(context.Background())
	require.NoError(t, err)
	require.Len(t, dispatcher.messages, 1)

	snapshot, ok := dispatcher.messages[0].(*appregevents.ProductsSynced)
	require.True(t, ok)
	require.Len(t, snapshot.Products, 2)
	require.Equal(t, "cinema", snapshot.Products[0].ID)
	require.Equal(t, "Cinema", snapshot.Products[0].Name)
	require.Equal(t, "cinema", snapshot.Products[0].Resource)
	require.Equal(t, []string{testAction}, snapshot.Products[0].Actions)
	require.Equal(t, "slides", snapshot.Products[1].ID)
}
