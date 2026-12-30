package core

import (
	"context"
	"fmt"
	"sync"
)

type Lifecycle string

const (
	BeforeCreate Lifecycle = "before_create"
	AfterCreate  Lifecycle = "after_create"
	BeforeUpdate Lifecycle = "before_update"
	AfterUpdate  Lifecycle = "after_update"
	BeforeDelete Lifecycle = "before_delete"
	AfterDelete  Lifecycle = "after_delete"
)

type Hook func(context.Context, map[string]any) error

// HookRegistry executes registered hooks in registration order.
type HookRegistry struct {
	mu    sync.RWMutex
	hooks map[Lifecycle][]Hook
}

func NewHookRegistry() *HookRegistry {
	return &HookRegistry{hooks: make(map[Lifecycle][]Hook)}
}

func (r *HookRegistry) Register(event Lifecycle, hook Hook) error {
	if hook == nil {
		return fmt.Errorf("hook cannot be nil")
	}
	switch event {
	case BeforeCreate, AfterCreate, BeforeUpdate, AfterUpdate, BeforeDelete, AfterDelete:
	default:
		return fmt.Errorf("unsupported lifecycle event %q", event)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hooks[event] = append(r.hooks[event], hook)
	return nil
}

func (r *HookRegistry) Run(ctx context.Context, event Lifecycle, values map[string]any) error {
	r.mu.RLock()
	hooks := append([]Hook(nil), r.hooks[event]...)
	r.mu.RUnlock()

	for _, hook := range hooks {
		if err := hook(ctx, values); err != nil {
			return fmt.Errorf("%s hook: %w", event, err)
		}
	}
	return nil
}
