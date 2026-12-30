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

func (r *Registry) Register(model ModelDefinition) error {
	if err := model.ValidateDefinition(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.models[model.Name]; exists {
		return fmt.Errorf("model %q is already registered", model.Name)
	}
	model.Fields = append([]FieldDefinition(nil), model.Fields...)
	r.models[model.Name] = model
	return nil
}

func (r *Registry) Model(name string) (ModelDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	model, ok := r.models[name]
	if !ok {
		return ModelDefinition{}, false
	}
	model.Fields = append([]FieldDefinition(nil), model.Fields...)
	return model, true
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
