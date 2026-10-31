package catalog

import (
	"GeoBingo/internal/engine"
	"GeoBingo/internal/models"
	"context"
	"errors"
	"fmt"
)

// A theme supplies a consistent catalog; the engine never knows its entity schema.
type Domain interface {
	Load(context.Context) (*engine.Catalog, error)
	Normalize(string) (string, error)
	ValidateCategory(models.Category) error
}
type Registry struct{ domains map[string]Domain }

func NewRegistry() *Registry { return &Registry{domains: map[string]Domain{}} }
func (r *Registry) Register(name string, d Domain) error {
	if name == "" || d == nil {
		return errors.New("tema e implementação são obrigatórios")
	}
	if _, ok := r.domains[name]; ok {
		return fmt.Errorf("tema %s já registrado", name)
	}
	r.domains[name] = d
	return nil
}
func (r *Registry) Domain(name string) (Domain, error) {
	d, ok := r.domains[name]
	if !ok {
		return nil, engine.ErrUnsupportedTheme
	}
	return d, nil
}
