package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testProductName       = "Slides"
	testProductNameAgain  = "Slides again"
	testProductResourceID = "slides"
)

func newTestProduct(t *testing.T, id, name, resource string) Product {
	t.Helper()
	product, err := NewProduct(id, name, "", "", "", resource, nil)
	require.NoError(t, err)
	return product
}

func TestNewRegistrySortsAndFindsProducts(t *testing.T) {
	registry, err := NewRegistry([]Product{
		newTestProduct(t, "slides", testProductName, testProductResourceID),
		newTestProduct(t, "cinema", "Cinema", "cinema"),
	})
	require.NoError(t, err)

	products := registry.List()
	require.Len(t, products, 2)
	require.Equal(t, "Cinema", products[0].Name())
	require.Equal(t, testProductName, products[1].Name())

	product, err := registry.FindByID("slides")
	require.NoError(t, err)
	require.Equal(t, "slides", product.ID())

	_, err = registry.FindByID("missing")
	require.ErrorIs(t, err, ErrProductNotFound)
}

func TestNewRegistryRejectsDuplicates(t *testing.T) {
	_, err := NewRegistry([]Product{
		newTestProduct(t, "slides", testProductName, testProductResourceID),
		newTestProduct(t, "slides", testProductNameAgain, "slides-other"),
	})
	require.ErrorIs(t, err, ErrInvalidRegistry)

	_, err = NewRegistry([]Product{
		newTestProduct(t, "slides", testProductName, testProductResourceID),
		newTestProduct(t, "cinema", "Cinema", testProductResourceID),
	})
	require.ErrorIs(t, err, ErrInvalidRegistry)
}

func TestNewProductValidation(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		product   string
		resource  string
		expectErr error
	}{
		{name: "invalid id", id: testProductName, product: testProductName, resource: testProductResourceID, expectErr: ErrInvalidProduct},
		{name: "empty name", id: "slides", product: "", resource: testProductResourceID, expectErr: ErrInvalidProduct},
		{name: "empty resource", id: "slides", product: testProductName, resource: "", expectErr: ErrInvalidProduct},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewProduct(test.id, test.product, "", "", "", test.resource, nil)
			require.ErrorIs(t, err, test.expectErr)
		})
	}
}

func TestProductActionsCopy(t *testing.T) {
	actions := []string{"view", "edit"}
	product, err := NewProduct("slides", testProductName, "", "", "", testProductResourceID, actions)
	require.NoError(t, err)

	stored := product.Actions()
	stored[0] = "mutated"
	require.Equal(t, []string{"view", "edit"}, product.Actions())
}
