package query

import (
	"context"

	"appreg/internal/appreg/domain"
)

type ProductQueryService interface {
	ListProducts(ctx context.Context) []domain.Product
	GetProduct(ctx context.Context, id string) (domain.Product, error)
}

func NewProductQueryService(registry *domain.Registry) ProductQueryService {
	return &registryQueryService{
		registry: registry,
	}
}

type registryQueryService struct {
	registry *domain.Registry
}

func (s *registryQueryService) ListProducts(_ context.Context) []domain.Product {
	return s.registry.List()
}

func (s *registryQueryService) GetProduct(_ context.Context, id string) (domain.Product, error) {
	return s.registry.FindByID(id)
}
