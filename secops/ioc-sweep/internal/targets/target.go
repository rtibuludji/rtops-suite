package targets

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	_ "modernc.org/sqlite"
)

type Target interface {
	Name() string
	Init(ctx context.Context, db *sql.DB) error
	Close(ctx context.Context) error

	InsertIOC(ctx context.Context, tx *sql.Tx, iocID int64) error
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

func (r *Registry) Init(ctx context.Context, db *sql.DB) ([]Target, error) {
	started := make([]Target, 0, len(r.order))
	for _, name := range r.order {
		m := r.byKey[name]
		if err := m.Init(ctx, db); err != nil {
			if closeErr := CloseAllTargets(ctx, started); closeErr != nil {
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

func (r *Registry) InsertIOC(ctx context.Context, tx *sql.Tx, iocID int64) error {
	for _, name := range r.order {
		m := r.byKey[name]
		if err := m.InsertIOC(ctx, tx, iocID); err != nil {
			return fmt.Errorf("insert ioc into %s: %w", name, err)
		}
	}
	return nil
}

func CloseAllTargets(ctx context.Context, mods []Target) error {
	var errs []error

	for _, m := range slices.Backward(mods) {
		if err := m.Close(ctx); err != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", m.Name(), err))
		}
	}

	return errors.Join(errs...)
}
