package core

import (
	"fmt"
	"sync"
)

type Extension interface {
	Name() string
	Register(*ExtensionRegistry) error
}

type ExtensionRegistry struct {
	mu      sync.RWMutex
	entries map[string]any
}

func NewExtensionRegistry() *ExtensionRegistry {
	return &ExtensionRegistry{entries: make(map[string]any)}
}

func (r *ExtensionRegistry) Register(name string, value any) error {
	if name == "" {
		return fmt.Errorf("extension name is required")
	}
	if value == nil {
		return fmt.Errorf("extension value cannot be nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.entries[name]; exists {
		return fmt.Errorf("extension %q is already registered", name)
	}
	r.entries[name] = value
	return nil
}

func (r *ExtensionRegistry) Get(name string) (any, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.entries[name]
	return value, ok
}

func (r *ExtensionRegistry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.entries))
	for name := range r.entries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

type PluginManager struct {
	mu        sync.Mutex
	extensions *ExtensionRegistry
	loaded    []string
}

func NewPluginManager(registry *ExtensionRegistry) *PluginManager {
	if registry == nil {
		registry = NewExtensionRegistry()
	}
	return &PluginManager{extensions: registry}
}

func (m *PluginManager) Load(plugin Extension) error {
	if plugin == nil {
		return fmt.Errorf("plugin cannot be nil")
	}
	name := plugin.Name()
	if name == "" {
		return fmt.Errorf("plugin name is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, loaded := range m.loaded {
		if loaded == name {
			return fmt.Errorf("plugin %q is already loaded", name)
		}
	}
	if err := plugin.Register(m.extensions); err != nil {
		return fmt.Errorf("load plugin %q: %w", name, err)
	}
	m.loaded = append(m.loaded, name)
	return nil
}

func (m *PluginManager) Loaded() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.loaded...)
}

var _ = sort.Strings
