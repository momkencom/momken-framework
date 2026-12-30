package orm

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

type Registry struct {
	mu     sync.RWMutex
	models map[string]Model
}

func NewRegistry() *Registry {
	return &Registry{models: map[string]Model{}}
}

func (r *Registry) Register(m Model) error {
	m.Name = strings.TrimSpace(m.Name)
	m.Table = strings.TrimSpace(m.Table)
	if m.Name == "" {
		return fmt.Errorf("model name is required")
	}
	if m.Table == "" {
		return fmt.Errorf("model %q table is required", m.Name)
	}
	if len(m.Fields) == 0 {
		return fmt.Errorf("model %q must define at least one field", m.Name)
	}

	fields := map[string]struct{}{}
	primary := 0
	for _, f := range m.Fields {
		if strings.TrimSpace(f.Name) == "" {
			return fmt.Errorf("model %q has a field without a name", m.Name)
		}
		col := f.Column
		if col == "" {
			col = f.Name
		}
		if _, ok := fields[col]; ok {
			return fmt.Errorf("model %q has duplicate column %q", m.Name, col)
		}
		fields[col] = struct{}{}
		if f.PrimaryKey {
			primary++
		}
		if f.Type == "" {
			return fmt.Errorf("model %q field %q has no type", m.Name, f.Name)
		}
	}
	if primary > 1 {
		return fmt.Errorf("model %q has more than one primary key", m.Name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.models[m.Name]; ok {
		return fmt.Errorf("model %q is already registered", m.Name)
	}
	m.Fields = append([]Field(nil), m.Fields...)
	m.Relations = append([]Relation(nil), m.Relations...)
	r.models[m.Name] = m
	return nil
}

func (r *Registry) Get(name string) (Model, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.models[name]
	if !ok {
		return Model{}, false
	}
	m.Fields = append([]Field(nil), m.Fields...)
	m.Relations = append([]Relation(nil), m.Relations...)
	return m, true
}

func (r *Registry) Models() []Model {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.models))
	for n := range r.models {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]Model, 0, len(names))
	for _, n := range names {
		m := r.models[n]
		m.Fields = append([]Field(nil), m.Fields...)
		m.Relations = append([]Relation(nil), m.Relations...)
		out = append(out, m)
	}
	return out
}
