package core

import (
	"fmt"
	"sort"
	"sync"
)

// Registry stores model metadata for one application instance.
type Registry struct {
	mu     sync.RWMutex
	models map[string]ModelDefinition
}

func NewRegistry() *Registry {
	return &Registry{models: make(map[string]ModelDefinition)}
}

// Register adds one model definition.
func (r *Registry) Register(model ModelDefinition) error {
	return r.RegisterMany([]ModelDefinition{model})
}

// RegisterMany validates and registers a batch atomically. If any definition is
// invalid or conflicts with an existing model, the registry remains unchanged.
func (r *Registry) RegisterMany(models []ModelDefinition) error {
	seen := make(map[string]struct{}, len(models))
	copies := make([]ModelDefinition, len(models))
	for i, model := range models {
		if err := model.ValidateDefinition(); err != nil {
			return fmt.Errorf("model %q: %w", model.Name, err)
		}
		if _, exists := seen[model.Name]; exists {
			return fmt.Errorf("model %q appears more than once in registration batch", model.Name)
		}
		seen[model.Name] = struct{}{}
		copies[i] = cloneModelDefinition(model)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	for name := range seen {
		if _, exists := r.models[name]; exists {
			return fmt.Errorf("model %q is already registered", name)
		}
	}
	for _, model := range copies {
		r.models[model.Name] = model
	}
	return nil
}

func (r *Registry) Model(name string) (ModelDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	model, ok := r.models[name]
	if !ok {
		return ModelDefinition{}, false
	}
	return cloneModelDefinition(model), true
}

func (r *Registry) ModelNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.models))
	for name := range r.models {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func cloneModelDefinition(model ModelDefinition) ModelDefinition {
	model.Fields = append([]FieldDefinition(nil), model.Fields...)
	return model
}
