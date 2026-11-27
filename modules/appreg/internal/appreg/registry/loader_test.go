package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeRegistry(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "products.yaml")
	err := os.WriteFile(path, []byte(content), 0o600)
	require.NoError(t, err)
	return path
}

func TestLoadValidRegistry(t *testing.T) {
	path := writeRegistry(t, `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
    description: Презентации
    icon: slides
    entrypoint: /slides/
    access:
      resource: slides
      actions: [ view, edit ]
  - id: cinema
    name: Cinema
    access:
      resource: cinema
`)

	registry, err := Load(path)
	require.NoError(t, err)

	products := registry.List()
	require.Len(t, products, 2)
	require.Equal(t, "Cinema", products[0].Name())
	require.Equal(t, "Slides", products[1].Name())

	slides, err := registry.FindByID("slides")
	require.NoError(t, err)
	require.Equal(t, "slides", slides.ID())
	require.Equal(t, "Презентации", slides.Description())
	require.Equal(t, "slides", slides.Icon())
	require.Equal(t, "/slides/", slides.Entrypoint())
	require.Equal(t, "slides", slides.Resource())
	require.Equal(t, []string{"view", "edit"}, slides.Actions())

	cinema, err := registry.FindByID("cinema")
	require.NoError(t, err)
	require.Equal(t, "cinema", cinema.Resource())
	require.Empty(t, cinema.Actions())
	require.Empty(t, cinema.Icon())
	require.Empty(t, cinema.Entrypoint())
}

func TestLoadEmptyRegistry(t *testing.T) {
	path := writeRegistry(t, "kind: appreg/products/v1\nproducts: []\n")

	registry, err := Load(path)
	require.NoError(t, err)
	require.Empty(t, registry.List())
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	require.Error(t, err)
}

func TestLoadInvalidRegistry(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "unsupported kind",
			content: "kind: other/v1\nproducts: []\n",
		},
		{
			name: "duplicate product id",
			content: `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
    access:
      resource: slides
  - id: slides
    name: Slides again
    access:
      resource: slides-other
`,
		},
		{
			name: "duplicate access resource",
			content: `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
    access:
      resource: slides
  - id: cinema
    name: Cinema
    access:
      resource: slides
`,
		},
		{
			name: "invalid product id",
			content: `kind: appreg/products/v1
products:
  - id: Slides
    name: Slides
    access:
      resource: slides
`,
		},
		{
			name: "missing product name",
			content: `kind: appreg/products/v1
products:
  - id: slides
    access:
      resource: slides
`,
		},
		{
			name: "missing access resource",
			content: `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
`,
		},
		{
			name: "unknown field",
			content: `kind: appreg/products/v1
products:
  - id: slides
    name: Slides
    unknown: value
    access:
      resource: slides
`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Load(writeRegistry(t, test.content))
			require.Error(t, err)
		})
	}
}
