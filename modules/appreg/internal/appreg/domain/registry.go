package domain

import (
	"fmt"
	"sort"
)

type Registry struct {
	products []Product
	byID     map[string]int
}

func NewRegistry(products []Product) (*Registry, error) {
	seenIDs := make(map[string]struct{}, len(products))
	seenResources := make(map[string]struct{}, len(products))
	for _, product := range products {
		if err := product.validateUniqueness(seenIDs, seenResources); err != nil {
			return nil, err
		}
		seenIDs[product.id] = struct{}{}
		seenResources[product.resource] = struct{}{}
	}

	sorted := append([]Product(nil), products...)
	sort.Slice(sorted, func(first, second int) bool {
		return sorted[first].name < sorted[second].name
	})

	byID := make(map[string]int, len(sorted))
	for index, product := range sorted {
		byID[product.id] = index
	}

	return &Registry{
		products: sorted,
		byID:     byID,
	}, nil
}

func (r *Registry) List() []Product {
	return append([]Product(nil), r.products...)
}

func (r *Registry) FindByID(id string) (Product, error) {
	index, exists := r.byID[id]
	if !exists {
		return Product{}, fmt.Errorf("%w: %q", ErrProductNotFound, id)
	}
	return r.products[index], nil
}

func (p Product) validateUniqueness(seenIDs, seenResources map[string]struct{}) error {
	if _, exists := seenIDs[p.id]; exists {
		return fmt.Errorf("%w: duplicate product id %q", ErrInvalidRegistry, p.id)
	}
	if _, exists := seenResources[p.resource]; exists {
		return fmt.Errorf("%w: duplicate access resource %q", ErrInvalidRegistry, p.resource)
	}
	return nil
}
