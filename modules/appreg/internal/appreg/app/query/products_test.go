package query

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"appreg/internal/appreg/domain"
)

const testAction = "view"

func newTestRegistry(t *testing.T) *domain.Registry {
	t.Helper()
	slides, err := domain.NewProduct("slides", "Slides", "описание", "slides", "/slides/", "slides", []string{testAction})
	require.NoError(t, err)
	cinema, err := domain.NewProduct("cinema", "Cinema", "описание", "cinema", "/cinema/", "cinema", []string{testAction})
	require.NoError(t, err)
	registry, err := domain.NewRegistry([]domain.Product{slides, cinema})
	require.NoError(t, err)
	return registry
}

func TestQueryServiceListsProductsSorted(t *testing.T) {
	service := NewProductQueryService(newTestRegistry(t))

	products := service.ListProducts(context.Background())
	require.Len(t, products, 2)
	require.Equal(t, "Cinema", products[0].Name())
	require.Equal(t, "Slides", products[1].Name())
}

func TestQueryServiceGetsProduct(t *testing.T) {
	service := NewProductQueryService(newTestRegistry(t))

	product, err := service.GetProduct(context.Background(), "slides")
	require.NoError(t, err)
	require.Equal(t, "Slides", product.Name())

	_, err = service.GetProduct(context.Background(), "missing")
	require.ErrorIs(t, err, domain.ErrProductNotFound)
}
