package app

import (
	"context"

	"google.golang.org/protobuf/proto"

	appregevents "appreg/api/events"
	"appreg/internal/appreg/domain"
)

type EventDispatcher interface {
	Dispatch(ctx context.Context, message proto.Message) error
}

type Service struct {
	registry   *domain.Registry
	dispatcher EventDispatcher
}

func NewService(registry *domain.Registry, dispatcher EventDispatcher) *Service {
	return &Service{
		registry:   registry,
		dispatcher: dispatcher,
	}
}

func (s *Service) PublishSnapshot(ctx context.Context) error {
	products := s.registry.List()
	snapshot := &appregevents.ProductsSynced{
		Products: make([]*appregevents.Product, 0, len(products)),
	}
	for _, product := range products {
		snapshot.Products = append(snapshot.Products, toEvent(product))
	}
	return s.dispatcher.Dispatch(ctx, snapshot)
}

func toEvent(product domain.Product) *appregevents.Product {
	return &appregevents.Product{
		ID:          product.ID(),
		Name:        product.Name(),
		Description: product.Description(),
		Icon:        product.Icon(),
		Entrypoint:  product.Entrypoint(),
		Resource:    product.Resource(),
		Actions:     product.Actions(),
	}
}
