package hx

import (
	"context"
	"fmt"
	"retlinx/secops/ioc-sweep/internal/store"
	"retlinx/secops/ioc-sweep/internal/targets"
	"sync"
)

var _ targets.Target = (*Target)(nil)

type Target struct {
	store *store.Store
	mu    sync.Mutex
	init  bool
}

const name = "trellix-hx"

func New() *Target {
	return &Target{store: nil}
}

func (m *Target) Name() string {
	return name
}

func (m *Target) Init(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.init {
		return nil
	}

	if m.store == nil {
		return fmt.Errorf("Target %s: store is nil", m.Name())
	}

	m.init = true
	return nil
}

func (m *Target) Close(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.init {
		return nil
	}

	// Release module-specific resources here (workers, listeners, prepared stmts).
	m.init = false
	return nil
}
