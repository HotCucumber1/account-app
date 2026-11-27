package registry

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"appreg/internal/appreg/domain"
)

const Kind = "appreg/products/v1"

type file struct {
	Kind     string       `yaml:"kind"`
	Products []productDef `yaml:"products"`
}

type productDef struct {
	ID          string     `yaml:"id"`
	Name        string     `yaml:"name"`
	Description string     `yaml:"description"`
	Icon        string     `yaml:"icon"`
	Entrypoint  string     `yaml:"entrypoint"`
	Access      *accessDef `yaml:"access"`
}

type accessDef struct {
	Resource string   `yaml:"resource"`
	Actions  []string `yaml:"actions"`
}

func Load(path string) (*domain.Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read product registry %q: %w", path, err)
	}

	var parsed file
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	err = decoder.Decode(&parsed)
	if err != nil {
		return nil, fmt.Errorf("%w: parse %q: %w", domain.ErrInvalidRegistry, path, err)
	}
	if parsed.Kind != Kind {
		return nil, fmt.Errorf("%w: unsupported kind %q in %q, expected %q", domain.ErrInvalidRegistry, parsed.Kind, path, Kind)
	}

	products := make([]domain.Product, 0, len(parsed.Products))
	for index, definition := range parsed.Products {
		resource, actions := "", []string{}
		if definition.Access != nil {
			resource = definition.Access.Resource
			actions = definition.Access.Actions
		}
		product, err := domain.NewProduct(
			definition.ID,
			definition.Name,
			definition.Description,
			definition.Icon,
			definition.Entrypoint,
			resource,
			actions,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: product #%d: %w", domain.ErrInvalidRegistry, path, index, err)
		}
		products = append(products, product)
	}

	registry, err := domain.NewRegistry(products)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", domain.ErrInvalidRegistry, path, err)
	}
	return registry, nil
}
