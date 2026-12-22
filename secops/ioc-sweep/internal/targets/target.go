package targets

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

type Target interface {
	Name() string
	Init(ctx context.Context) error
	Close(ctx context.Context) error
}

type Registry struct {
	order []string
	byKey map[string]Target
}

func NewRegistry(targets ...Target) (*Registry, error) {
	r := &Registry{
		order: make([]string, 0, len(targets)),
		byKey: make(map[string]Target, len(targets)),
	}
	for _, m := range targets {
		name := m.Name()
		if _, exists := r.byKey[name]; exists {
			return nil, fmt.Errorf("duplicate target %q", name)
		}
		r.order = append(r.order, name)
		r.byKey[name] = m
	}
	return r, nil
}

func (r *Registry) Get(name string) (Target, bool) {
	m, ok := r.byKey[name]
	return m, ok
}

func (r *Registry) InitAll(ctx context.Context) ([]Target, error) {
	started := make([]Target, 0, len(r.order))
	for _, name := range r.order {
		m := r.byKey[name]
		if err := m.Init(ctx); err != nil {
			if closeErr := CloseAll(ctx, started); closeErr != nil {
				return nil, errors.Join(
					fmt.Errorf("init %s: %w", name, err),
					fmt.Errorf("rollback: %w", closeErr),
				)
			}
			return nil, fmt.Errorf("init %s: %w", name, err)
		}
		started = append(started, m)
	}
	return started, nil
}

func CloseAll(ctx context.Context, mods []Target) error {
	var errs []error

	for _, m := range slices.Backward(mods) {
		if err := m.Close(ctx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", m.Name(), err))
		}
	}

	return errors.Join(errs...)
}
