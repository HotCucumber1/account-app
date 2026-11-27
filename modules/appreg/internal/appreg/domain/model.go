package domain

import (
	"fmt"
	"regexp"
)

var productIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type Product struct {
	id          string
	name        string
	description string
	icon        string
	entrypoint  string
	resource    string
	actions     []string
}

func NewProduct(id, name, description, icon, entrypoint, resource string, actions []string) (Product, error) {
	if !productIDPattern.MatchString(id) {
		return Product{}, fmt.Errorf("%w: product id %q must match %s", ErrInvalidProduct, id, productIDPattern)
	}
	if name == "" {
		return Product{}, fmt.Errorf("%w: product %q name must not be empty", ErrInvalidProduct, id)
	}
	if resource == "" {
		return Product{}, fmt.Errorf("%w: product %q access resource must not be empty", ErrInvalidProduct, id)
	}
	if actions == nil {
		actions = []string{}
	}
	return Product{
		id:          id,
		name:        name,
		description: description,
		icon:        icon,
		entrypoint:  entrypoint,
		resource:    resource,
		actions:     actions,
	}, nil
}

func (p Product) ID() string {
	return p.id
}

func (p Product) Name() string {
	return p.name
}

func (p Product) Description() string {
	return p.description
}

func (p Product) Icon() string {
	return p.icon
}

func (p Product) Entrypoint() string {
	return p.entrypoint
}

func (p Product) Resource() string {
	return p.resource
}

func (p Product) Actions() []string {
	return append([]string(nil), p.actions...)
}

func (p Product) Equal(other Product) bool {
	if p.id != other.id || p.name != other.name || p.description != other.description ||
		p.icon != other.icon || p.entrypoint != other.entrypoint || p.resource != other.resource {
		return false
	}
	if len(p.actions) != len(other.actions) {
		return false
	}
	for index := range p.actions {
		if p.actions[index] != other.actions[index] {
			return false
		}
	}
	return true
}
